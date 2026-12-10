package billstrato

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

type recorded struct {
	method, path, query, idem, auth string
	body                            map[string]any
}

// fake answers with a queue of (status, header, body) and records the requests.
type fake struct {
	mu      sync.Mutex
	reqs    []recorded
	answers []answer
	srv     *httptest.Server
}

type answer struct {
	status int
	header map[string]string
	body   string
}

func newFake(t *testing.T, answers ...answer) (*fake, *Client) {
	t.Helper()
	f := &fake{answers: answers}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		f.mu.Lock()
		f.reqs = append(f.reqs, recorded{r.Method, r.URL.Path, r.URL.RawQuery, r.Header.Get("Idempotency-Key"), r.Header.Get("Authorization"), body})
		a := answer{status: 200, body: `{"result":{}}`}
		if len(f.answers) > 0 {
			a, f.answers = f.answers[0], f.answers[1:]
		}
		f.mu.Unlock()
		for k, v := range a.header {
			w.Header().Set(k, v)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(a.status)
		_, _ = io.WriteString(w, a.body)
	}))
	t.Cleanup(f.srv.Close)
	c, err := New("sk_test_abc", WithBaseURL(f.srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	c.sleep = func(context.Context, time.Duration) error { return nil }
	return f, c
}

func TestKeysAndEnvironment(t *testing.T) {
	if _, err := New("pk_test_x"); !errors.Is(err, ErrPublishableKey) {
		t.Fatal("a publishable key must be refused:", err)
	}
	if _, err := New(" "); err == nil {
		t.Fatal("an empty key must be refused")
	}
	c, _ := New("sk_test_x")
	l, _ := New("sk_live_x")
	if c.Environment() != Sandbox || l.Environment() != Production {
		t.Fatal(c.Environment(), l.Environment())
	}
}

func TestInfoUnwrapsResultAndSendsTheKey(t *testing.T) {
	f, c := newFake(t, answer{200, nil, `{"result":{"customer":{"app_user_id":"u1"},"entitlements":{"pro":{"identifier":"pro","active":true,"expires_at":null}},"credits":{"coins":7}}}`})
	info, err := c.Customers.Info(context.Background(), "u 1")
	if err != nil {
		t.Fatal(err)
	}
	if !info.HasEntitlement("pro") || info.HasEntitlement("team") || info.Balance("coins") != 7 {
		t.Fatalf("%+v", info)
	}
	r := f.reqs[0]
	if r.auth != "Bearer sk_test_abc" || r.path != "/customers/info" || r.query != "app_user_id=u+1" || r.idem != "" {
		t.Fatalf("%+v", r)
	}
}

func TestExpiredEntitlementIsNotActive(t *testing.T) {
	past := time.Now().Add(-time.Hour)
	i := &CustomerInfo{Entitlements: map[string]Entitlement{"pro": {Active: true, ExpiresAt: &past}}}
	if i.HasEntitlement("pro") {
		t.Fatal("an expired entitlement must not count")
	}
}

func TestListsAnswerBare(t *testing.T) {
	_, c := newFake(t, answer{200, nil, `[{"uuid":"a","app_user_id":"u1","credits":{"coins":3}}]`}, answer{200, nil, `{"total":4,"anonymous":1}`})
	list, err := c.Customers.List(context.Background(), CustomerListParams{Search: "u"})
	if err != nil || len(list) != 1 || list[0].Credits["coins"] != 3 {
		t.Fatal(list, err)
	}
	n, err := c.Customers.Count(context.Background())
	if err != nil || n.Total != 4 {
		t.Fatal(n, err)
	}
}

func TestErrorsCarryCodeFieldsAndRequestID(t *testing.T) {
	_, c := newFake(t,
		answer{402, map[string]string{"X-Request-Id": "req-1"}, `{"error":"The balance is 5, 10 needed","error_code":"billstrato.insufficient_credits"}`},
		answer{400, nil, `{"error":"invalid request","error_code":"invalid_request","field_errors":{"delta":["required"]}}`},
	)
	_, err := c.Credits.Consume(context.Background(), "u1", "coins", 10, "k1", "")
	if !errors.Is(err, ErrInsufficientCredits) || !IsCode(err, CodeInsufficientCredits) {
		t.Fatal(err)
	}
	var e *Error
	if !errors.As(err, &e) || e.StatusCode != 402 || e.RequestID != "req-1" || e.Retryable() {
		t.Fatalf("%+v", e)
	}
	_, err = c.Credits.Adjust(context.Background(), CreditParams{AppUserID: "u1"})
	if !errors.As(err, &e) || e.FieldErrors["delta"][0] != "required" {
		t.Fatalf("%+v", err)
	}
}

func TestConsumeSendsANegativeDeltaAndTheKey(t *testing.T) {
	f, c := newFake(t, answer{200, nil, `{"result":{"entitlement":"coins","balance":90,"replayed":false}}`})
	b, err := c.Credits.Consume(context.Background(), "u1", "coins", 10, "render-1", "image")
	if err != nil || b.Balance != 90 {
		t.Fatal(b, err)
	}
	body := f.reqs[0].body
	if body["delta"].(float64) != -10 || body["idempotency_key_body"] != "render-1" {
		t.Fatal(body)
	}
}

func TestRetriesKeepTheIdempotencyKey(t *testing.T) {
	f, c := newFake(t,
		answer{429, map[string]string{"Retry-After": "1"}, `{"error":"slow down","error_code":"rate_limited"}`},
		answer{503, nil, `{}`},
		answer{200, nil, `{"result":{"id":"g1","entitlement":"pro"}}`},
	)
	g, err := c.Customers.Grant(context.Background(), GrantParams{AppUserID: "u1", Entitlement: "pro"})
	if err != nil || g.ID != "g1" {
		t.Fatal(g, err)
	}
	if len(f.reqs) != 3 || f.reqs[0].idem == "" || f.reqs[0].idem != f.reqs[1].idem || f.reqs[1].idem != f.reqs[2].idem {
		t.Fatalf("%+v", f.reqs)
	}
}

func TestGrantPeriodsCompsAndCreditGrants(t *testing.T) {
	f, c := newFake(t,
		answer{200, nil, `{"result":{"id":"g1","entitlement":"pro","starts_at":"2027-01-01T00:00:00Z","expires_at":"2027-02-01T00:00:00Z","status":"scheduled"}}`},
		answer{200, nil, `{"result":{"id":"c1","product":"pro_monthly","price_id":null,"interval":"month","interval_count":1,"starts_at":"2027-01-01T00:00:00Z","expires_at":null,"status":"active","next_refill_at":null}}`},
		answer{200, nil, `{"result":{"id":"cg1","entitlement":"coins","amount":100,"interval":"month","mode":"top_up","expires_after":"period","status":"active","periods_booked":1}}`},
		answer{200, nil, `{"result":{"id":"g1","entitlement":"pro","revoked":true}}`},
		answer{200, nil, `{"result":{"customer":{"id":"x","app_user_id":"u1"},"grants":[{"id":"g2","source":"comp","comp_id":"c1","status":"active","editable":false}],"comps":[],"credit_grants":[],"expiring_credits":[{"entitlement":"coins","amount":5,"expires_at":"2027-01-31T00:00:00Z","lot_id":"l1"}]}}`},
	)
	ctx := context.Background()
	start := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0)
	g, err := c.Customers.Grant(ctx, GrantParams{AppUserID: "u1", Entitlement: "pro", StartsAt: &start, ExpiresAt: &end})
	if err != nil || g.Status != "scheduled" || !g.StartsAt.Equal(start) {
		t.Fatal(g, err)
	}
	if f.reqs[0].body["starts_at"] != "2027-01-01T00:00:00Z" || f.reqs[0].body["expires_at"] != "2027-02-01T00:00:00Z" || f.reqs[0].idem == "" {
		t.Fatalf("%+v", f.reqs[0])
	}
	comp, err := c.Customers.CreateComp(ctx, CompParams{AppUserID: "u1", Product: "pro_monthly"}, WithIdempotencyKey("comp-1"))
	if err != nil || comp.ID != "c1" || comp.PriceID != nil || f.reqs[1].idem != "comp-1" || f.reqs[1].body["product"] != "pro_monthly" {
		t.Fatal(comp, err, f.reqs[1])
	}
	cg, err := c.Credits.CreateGrant(ctx, CreditGrantParams{AppUserID: "u1", Entitlement: "coins", Amount: 100, Interval: CreditGrantMonthly, Mode: CreditGrantTopUp, ExpiresAfter: "period"})
	if err != nil || cg.Mode != CreditGrantTopUp || cg.PeriodsBooked != 1 || f.reqs[2].body["interval"] != "month" || f.reqs[2].idem == "" {
		t.Fatal(cg, err, f.reqs[2])
	}
	r, err := c.Customers.RevokeGrant(ctx, "g1", "")
	if err != nil || !r.Revoked || f.reqs[3].body["grant_uuid"] != "g1" || f.reqs[3].body["reason"] != nil {
		t.Fatal(r, err, f.reqs[3])
	}
	all, err := c.Customers.Grants(ctx, "u1")
	if err != nil || all.Grants[0].CompID != "c1" || all.Grants[0].Editable || all.ExpiringCredits[0].Amount != 5 || f.reqs[4].query != "app_user_id=u1" {
		t.Fatal(all, err)
	}
}

func TestOwnIdempotencyKey(t *testing.T) {
	f, c := newFake(t)
	_, _ = c.Checkout.Create(context.Background(), CheckoutParams{AppUserID: "u1", Items: []CheckoutItem{{PriceID: "p"}}}, WithIdempotencyKey("order-42"))
	if f.reqs[0].idem != "order-42" || f.reqs[0].body["provider"] != "auto" {
		t.Fatalf("%+v", f.reqs[0])
	}
	items := f.reqs[0].body["items"].([]any)
	if items[0].(map[string]any)["quantity"].(float64) != 1 {
		t.Fatal(items)
	}
}

func TestUnsafeWritesAreNotRepeatedAfterAServerError(t *testing.T) {
	f, c := newFake(t, answer{502, nil, `{}`}, answer{200, nil, `{"result":{"subscription":{"id":"s"}}}`})
	_, err := c.Subscriptions.Extend(context.Background(), "s", 7)
	var e *Error
	if !errors.As(err, &e) || e.StatusCode != 502 || len(f.reqs) != 1 {
		t.Fatalf("%v %d", err, len(f.reqs))
	}
}

func TestRetriesStop(t *testing.T) {
	f, c := newFake(t, answer{500, nil, `{}`}, answer{500, nil, `{}`}, answer{500, nil, `{}`}, answer{200, nil, `{"result":{}}`})
	_, err := c.Project.Context(context.Background())
	if err == nil || len(f.reqs) != 3 {
		t.Fatalf("%v %d", err, len(f.reqs))
	}
}

func TestRequestInProgressIsRetried(t *testing.T) {
	f, c := newFake(t, answer{409, nil, `{"error":"running","error_code":"billstrato.request_in_progress"}`}, answer{200, nil, `{"result":{"refunded_minor":100}}`})
	r, err := c.Refunds.Create(context.Background(), RefundParams{TransactionID: "t"})
	if err != nil || r.RefundedMinor != 100 || len(f.reqs) != 2 {
		t.Fatal(r, err, len(f.reqs))
	}
}

func TestNetworkErrorsAreRetriedForSafeCalls(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			hj, _ := w.(http.Hijacker)
			conn, _, _ := hj.Hijack()
			conn.Close() // the connection drops
			return
		}
		_, _ = io.WriteString(w, `{"result":{"environment":"sandbox"}}`)
	}))
	defer srv.Close()
	c, _ := New("sk_test_x", WithBaseURL(srv.URL))
	c.sleep = func(context.Context, time.Duration) error { return nil }
	p, err := c.Project.Context(context.Background())
	if err != nil || p.Environment != Sandbox || calls != 2 {
		t.Fatal(p, err, calls)
	}
}

func TestCanceledContextStops(t *testing.T) {
	_, c := newFake(t, answer{503, nil, `{}`}, answer{503, nil, `{}`})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := c.Project.Context(ctx)
	if err == nil {
		t.Fatal("a canceled context must fail")
	}
}

func TestAllWalksEveryPage(t *testing.T) {
	page := func(n int) answer {
		items := make([]map[string]any, n)
		for i := range items {
			items[i] = map[string]any{"uuid": "x"}
		}
		b, _ := json.Marshal(items)
		return answer{200, nil, string(b)}
	}
	f, c := newFake(t, page(2), page(2), page(1))
	n := 0
	for _, err := range c.Customers.All(context.Background(), CustomerListParams{Page: Page{Limit: 2}}) {
		if err != nil {
			t.Fatal(err)
		}
		n++
	}
	if n != 5 || len(f.reqs) != 3 || f.reqs[2].query != "entry_offset=4&max_entries=2" {
		t.Fatalf("%d %+v", n, f.reqs)
	}
}

// The API answers objects, not ids: {"id", "provider"}.
func TestEraseNamesSubscriptions(t *testing.T) {
	f, c := newFake(t, answer{200, nil, `{"result":{"erased":true,"customer_id":"c1","renewals_stopped":[{"id":"s1","provider":"stripe"}],"still_renewing":[{"id":"s2","provider":"app_store"}]}}`},
		answer{200, nil, `{"result":{"erased":true,"customer_id":"c1"}}`})
	r, err := c.Customers.Erase(context.Background(), "u", true)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Erased || len(r.RenewalsStopped) != 1 || r.RenewalsStopped[0] != (ErasedSubscription{"s1", ProviderStripe}) || len(r.StillRenewing) != 1 || r.StillRenewing[0].Provider != ProviderAppStore {
		t.Fatalf("%+v", r)
	}
	if f.reqs[0].body["force"] != true {
		t.Fatalf("%+v", f.reqs[0].body)
	}
	if r, err = c.Customers.Erase(context.Background(), "u", false); err != nil || !r.Erased || r.RenewalsStopped != nil {
		t.Fatalf("an erased customer answers without lists: %+v %v", r, err)
	}
}

func TestInfoCarriesReceipts(t *testing.T) {
	links := `"receipt_url":"https://pay.example/r","invoice_url":"https://pay.example/i","invoice_pdf":""`
	_, c := newFake(t, answer{200, nil, `{"result":{"customer":{"id":"c1","billing_country":"DE","tax_id":"DE123"},"transactions":[{"id":"t1","kind":"charge",` + links + `}],"receipts":[{"id":"t1","provider":"stripe","amount_minor":999,"currency":"EUR","status":"succeeded","occurred_at":"2026-12-01T10:00:00Z",` + links + `}]}}`})
	info, err := c.Customers.Info(context.Background(), "u")
	if err != nil {
		t.Fatal(err)
	}
	tx, rc := info.Transactions[0], info.Receipts[0]
	if tx.ReceiptURL != "https://pay.example/r" || tx.InvoiceURL != "https://pay.example/i" || tx.InvoicePDF != "" || rc.InvoiceURL != tx.InvoiceURL || rc.AmountMinor != 999 {
		t.Fatalf("%+v %+v", tx, rc)
	}
	if info.Customer.BillingCountry != "DE" || info.Customer.TaxID != "DE123" {
		t.Fatalf("%+v", info.Customer)
	}
}

func TestCodeWithAnotherValueIsRefused(t *testing.T) {
	_, c := newFake(t, answer{409, nil, `{"error":"The code X already exists","error_code":"billstrato.discount_value_fixed"}`})
	_, err := c.Catalog.Discounts.Upsert(context.Background(), DiscountParams{Code: "X", Name: "X", DiscountType: DiscountPercentage, PercentBps: Int32(1000)})
	if !IsCode(err, CodeDiscountValueFixed) {
		t.Fatal(err)
	}
}
