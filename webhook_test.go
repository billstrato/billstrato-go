package billstrato

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const sampleEvent = `{"id":"e1","type":"customer.entitlements_changed","api_version":"2026-11-01","environment":"sandbox","project_id":"p1","created_at":"2026-11-26T10:00:00Z","data":{"customer":{"id":"c1","app_user_id":"u1"},"active":["pro"],"granted":["pro"],"revoked":[]}}`

func TestSignatureRoundTrip(t *testing.T) {
	body := []byte(sampleEvent)
	h := SignPayload(body, "whsec_a", time.Now())
	ev, err := ConstructEvent(body, h, "whsec_a")
	if err != nil {
		t.Fatal(err)
	}
	d, err := ev.Decode()
	if err != nil || ev.Type != EventEntitlementsChanged || d.Customer.AppUserID != "u1" || d.Active[0] != "pro" {
		t.Fatalf("%+v %+v %v", ev, d, err)
	}
}

func TestSignatureFailures(t *testing.T) {
	body := []byte(sampleEvent)
	now := time.Now()
	if err := VerifySignature(body, SignPayload(body, "other", now), 0, "whsec_a"); !errors.Is(err, ErrSignatureMismatch) {
		t.Fatal(err)
	}
	if err := VerifySignature(body, SignPayload(body, "whsec_a", now.Add(-10*time.Minute)), 0, "whsec_a"); !errors.Is(err, ErrSignatureExpired) {
		t.Fatal(err)
	}
	if err := VerifySignature(body, "", 0, "whsec_a"); !errors.Is(err, ErrSignatureMissing) {
		t.Fatal(err)
	}
	tampered := []byte(strings.Replace(sampleEvent, `"pro"`, `"team"`, 1))
	if err := VerifySignature(tampered, SignPayload(body, "whsec_a", now), 0, "whsec_a"); !errors.Is(err, ErrSignatureMismatch) {
		t.Fatal(err)
	}
}

// The server signs with two secrets while a rotation runs: either one passes.
func TestRotationHeaderWithTwoSignatures(t *testing.T) {
	body := []byte(sampleEvent)
	now := time.Now()
	h := SignPayload(body, "new", now) + ",v1=" + strings.Split(SignPayload(body, "old", now), "v1=")[1]
	for _, s := range []string{"new", "old"} {
		if err := VerifySignature(body, h, 0, s); err != nil {
			t.Fatal(s, err)
		}
	}
}

// HMAC-SHA256("secret", "1700000000.{\"a\":1}") as server/billstrato/sign computes it.
func TestMatchesServerScheme(t *testing.T) {
	const want = "t=1700000000,v1=49f24e537407743fa4a0242bb63b94b9a47ee99cbbe071ccd8a22550ae411686"
	at := time.Unix(1700000000, 0)
	if got := SignPayload([]byte(`{"a":1}`), "secret", at); got != want {
		t.Fatal(got)
	}
	if err := verifyAt([]byte(`{"a":1}`), want, time.Minute, at, []string{"secret"}); err != nil {
		t.Fatal(err)
	}
}

func TestWebhookHandler(t *testing.T) {
	var got *Event
	h := WebhookHandler(func(_ context.Context, e *Event) error { got = e; return nil }, "whsec_a")
	body := sampleEvent
	req := httptest.NewRequest(http.MethodPost, "/hook", strings.NewReader(body))
	req.Header.Set(SignatureHeader, SignPayload([]byte(body), "whsec_a", time.Now()))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 || got == nil || got.ID != "e1" {
		t.Fatal(rec.Code, got)
	}
	bad := httptest.NewRequest(http.MethodPost, "/hook", strings.NewReader(body))
	bad.Header.Set(SignatureHeader, "t=1,v1=00")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, bad)
	if rec.Code != 400 {
		t.Fatal(rec.Code)
	}
	failing := WebhookHandler(func(context.Context, *Event) error { return errors.New("db down") }, "whsec_a")
	req = httptest.NewRequest(http.MethodPost, "/hook", strings.NewReader(body))
	req.Header.Set(SignatureHeader, SignPayload([]byte(body), "whsec_a", time.Now()))
	rec = httptest.NewRecorder()
	failing.ServeHTTP(rec, req)
	if rec.Code != 500 {
		t.Fatal("a failing handler must answer 500 so Billstrato retries", rec.Code)
	}
}

func TestNewEventShapesDecode(t *testing.T) {
	cases := map[string]func(*EventData) bool{
		`{"product":{"id":"p1","identifier":"pro"},"existing_owners":{"policy":"keep","subscribers":3,"lifetime_buyers":1,"added":["team"],"removed":[],"notify":true}}`: func(d *EventData) bool {
			return d.Product() == "pro" && d.ExistingOwners.Policy == OwnersKeep && d.ExistingOwners.Subscribers == 3
		},
		`{"customer":{"id":"c","app_user_id":"u"},"product":"pro","policy":"at_renewal","effective":"renewal","added":["team"],"removed":["x"]}`: func(d *EventData) bool {
			return d.Product() == "pro" && d.Policy == OwnersAtRenewal && d.Removed[0] == "x"
		},
		`{"migration_id":"m","mode":"opt_in","effective_at":"2027-01-01T00:00:00Z","old_price":{"id":"a","amount_minor":999,"currency":"EUR"},"new_price":{"id":"b","amount_minor":1299,"currency":"EUR"},"handled_by":"billstrato","consent_url":"https://x"}`: func(d *EventData) bool {
			return d.NewPrice.AmountMinor == 1299 && d.Mode == MigrationOptIn && d.ConsentURL != "" && d.EffectiveAt != nil
		},
		`{"invoice_id":"in_1","hosted_invoice_url":"https://pay","amount_minor":999,"currency":"EUR"}`: func(d *EventData) bool {
			return d.HostedInvoiceURL == "https://pay" && d.AmountMinor == 999
		},
		`{"legal_request":{"id":"l","reference":"K-1","kind":"withdrawal","received_at":"2026-11-26T10:00:00Z","matched_subscription":null,"order":"o"}}`: func(d *EventData) bool {
			return d.LegalRequest.Kind == "withdrawal" && *d.LegalRequest.Order == "o"
		},
		`{"provider":"app_store","transaction_id":"t","answered":true,"consumption_percent":0.4}`: func(d *EventData) bool {
			return d.Answered && *d.ConsumptionPercent == 0.4
		},
		`{"customer":{"id":"c","app_user_id":"u"},"entitlement":"coins","delta":-5,"balance":10,"reason":"expired","lot_id":"l1"}`: func(d *EventData) bool {
			return d.Delta == -5 && d.Reason == "expired" && d.LotID == "l1"
		},
		`{"customer":{"id":"c","app_user_id":"u"},"entitlement":"coins","delta":100,"balance":100,"reason":"grant","grant_id":"cg1","expires_at":"2027-02-01T00:00:00Z"}`: func(d *EventData) bool {
			return d.GrantID == "cg1" && d.ExpiresAt != nil
		},
	}
	for raw, check := range cases {
		e := Event{Data: json.RawMessage(raw)}
		d, err := e.Decode()
		if err != nil || !check(d) {
			t.Errorf("%s: %v %+v", raw, err, d)
		}
	}
}

func TestPaymentEventCarriesDocuments(t *testing.T) {
	e := Event{Type: EventPaymentSucceeded, Data: []byte(`{"transaction":{"id":"t1","receipt_url":"https://pay.example/r","invoice_url":"","invoice_pdf":"https://pay.example/i.pdf"}}`)}
	d, err := e.Decode()
	if err != nil || d.Transaction.ReceiptURL != "https://pay.example/r" || d.Transaction.InvoicePDF != "https://pay.example/i.pdf" {
		t.Fatalf("%+v %v", d.Transaction, err)
	}
}
