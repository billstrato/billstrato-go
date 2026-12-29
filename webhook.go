package billstrato

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Webhook headers.
const (
	SignatureHeader = "Billstrato-Signature"
	EventIDHeader   = "Billstrato-Event-Id"
)

// DefaultTolerance is how old a signature may be before it is refused.
const DefaultTolerance = 5 * time.Minute

// Signature errors.
var (
	ErrSignatureMissing    = errors.New("billstrato: the Billstrato-Signature header is missing or malformed")
	ErrSignatureExpired    = errors.New("billstrato: the signature timestamp is outside the tolerance")
	ErrSignatureMismatch   = errors.New("billstrato: the signature does not match the endpoint secret")
	ErrWebhookBodyTooLarge = errors.New("billstrato: the webhook body is larger than 1 MB")
)

// EventType names an event. Listen to EventEntitlementsChanged if you listen to one only.
type EventType string

// Every event type.
const (
	EventEntitlementsChanged          EventType = "customer.entitlements_changed"
	EventCustomerErased               EventType = "customer.erased"
	EventCustomerMerged               EventType = "customer.merged"
	EventPurchaseShared               EventType = "customer.purchase_shared"
	EventPurchaseTransferred          EventType = "customer.purchase_transferred"
	EventSubscriptionPending          EventType = "subscription.pending"
	EventSubscriptionTrialStarted     EventType = "subscription.trial_started"
	EventSubscriptionTrialConverted   EventType = "subscription.trial_converted"
	EventSubscriptionActivated        EventType = "subscription.activated"
	EventSubscriptionRenewed          EventType = "subscription.renewed"
	EventSubscriptionExtended         EventType = "subscription.extended"
	EventSubscriptionCanceled         EventType = "subscription.canceled"
	EventSubscriptionUncanceled       EventType = "subscription.uncanceled"
	EventSubscriptionGracePeriod      EventType = "subscription.grace_period_entered"
	EventSubscriptionPaymentFailed    EventType = "subscription.payment_failed"
	EventSubscriptionBillingRecovered EventType = "subscription.billing_recovered"
	EventSubscriptionPaused           EventType = "subscription.paused"
	EventSubscriptionResumed          EventType = "subscription.resumed"
	EventSubscriptionProductChanged   EventType = "subscription.product_changed"
	EventSubscriptionChangeScheduled  EventType = "subscription.change_scheduled"
	EventSubscriptionChangeCanceled   EventType = "subscription.change_canceled"
	EventSubscriptionReplaced         EventType = "subscription.replaced"
	EventSubscriptionDuplicate        EventType = "subscription.duplicate"
	EventSubscriptionExpired          EventType = "subscription.expired"
	EventSubscriptionRevoked          EventType = "subscription.revoked"
	EventSubscriptionReactivated      EventType = "subscription.reactivated"
	EventSubscriptionActionRequired   EventType = "subscription.action_required"
	EventSubscriptionTrialEnding      EventType = "subscription.trial_ending"
	EventPriceChangeScheduled         EventType = "subscription.price_change_scheduled"
	EventPriceChangeReminder          EventType = "subscription.price_change_reminder"
	EventPriceChangePending           EventType = "subscription.price_change_pending"
	EventPriceChangeAccepted          EventType = "subscription.price_change_accepted"
	EventPriceChangeDeclined          EventType = "subscription.price_change_declined"
	EventPriceChangeApplied           EventType = "subscription.price_change_applied"
	EventProductEntitlementsChanged   EventType = "product.entitlements_changed"
	EventCustomerProductChanged       EventType = "customer.product_changed"
	EventRefundRequested              EventType = "refund.requested"
	EventOrderPending                 EventType = "order.pending"
	EventOrderPaid                    EventType = "order.paid"
	EventOrderPartiallyRefunded       EventType = "order.partially_refunded"
	EventOrderRefunded                EventType = "order.refunded"
	EventOrderDisputed                EventType = "order.disputed"
	EventOrderDisputeWon              EventType = "order.dispute_won"
	EventOrderCanceled                EventType = "order.canceled"
	EventOrderFailed                  EventType = "order.failed"
	EventOrderDuplicate               EventType = "order.duplicate"
	EventPaymentPending               EventType = "payment.pending"
	EventPaymentSucceeded             EventType = "payment.succeeded"
	EventPaymentFailed                EventType = "payment.failed"
	EventRefundPending                EventType = "refund.pending"
	EventRefundSucceeded              EventType = "refund.succeeded"
	EventRefundFailed                 EventType = "refund.failed"
	EventChargebackSucceeded          EventType = "chargeback.succeeded"
	EventChargebackReversed           EventType = "chargeback_reversal.succeeded"
	EventCreditsGranted               EventType = "credits.granted"
	EventCreditsConsumed              EventType = "credits.consumed"
	EventCreditsDeducted              EventType = "credits.deducted"
	EventCreditsExpired               EventType = "credits.expired"
	EventCheckoutCompleted            EventType = "checkout.completed"
	EventCheckoutProcessing           EventType = "checkout.processing"
	EventCheckoutExpired              EventType = "checkout.expired"
	EventCheckoutFailed               EventType = "checkout.failed"
	EventDiscountRedeemed             EventType = "discount.redeemed"
	EventReferralAttributed           EventType = "referral.attributed"
	EventReferralRewarded             EventType = "referral.rewarded"
	EventCancellationReceived         EventType = "legal.cancellation_received"
	EventWithdrawalReceived           EventType = "legal.withdrawal_received"
	EventCatalogSyncFailed            EventType = "catalog.sync_failed"
	EventTest                         EventType = "webhook.test"
)

// Event is one webhook delivery. Deliveries may repeat: remember ID and skip
// repeats. Order is not guaranteed: use the state inside the event.
type Event struct {
	ID          string          `json:"id"`
	Type        EventType       `json:"type"`
	APIVersion  string          `json:"api_version"`
	Environment Environment     `json:"environment"`
	ProjectID   string          `json:"project_id"`
	CreatedAt   time.Time       `json:"created_at"`
	Data        json.RawMessage `json:"data"`
}

// EventTransaction is the money movement in payment, refund and chargeback events.
type EventTransaction struct {
	ID             string    `json:"id"`
	Provider       Provider  `json:"provider"`
	ExternalID     string    `json:"external_id"`
	Kind           string    `json:"kind"`
	Status         string    `json:"status"`
	AmountMinor    int64     `json:"amount_minor"`
	Currency       string    `json:"currency"`
	PaymentMethod  string    `json:"payment_method"`
	SubscriptionID *string   `json:"subscription_id"`
	OrderID        *string   `json:"order_id"`
	OccurredAt     time.Time `json:"occurred_at"`
	// ReceiptURL, InvoiceURL and InvoicePDF are the provider's documents for the
	// buyer, empty when it has none (see "Invoices and receipts" in the docs).
	ReceiptURL string `json:"receipt_url,omitempty"`
	InvoiceURL string `json:"invoice_url,omitempty"`
	InvoicePDF string `json:"invoice_pdf,omitempty"`
}

// EventCheckout is the checkout in checkout events.
type EventCheckout struct {
	ID         string          `json:"id"`
	Provider   Provider        `json:"provider"`
	Status     string          `json:"status"`
	TotalMinor int64           `json:"total_minor"`
	Currency   string          `json:"currency"`
	Metadata   json.RawMessage `json:"metadata"`
}

// EventData holds the fields events carry. Which ones are set depends on the type:
//
//   - customer.entitlements_changed: Customer, Active, Granted, Revoked
//   - subscription.*: Customer, Subscription (and Existing for subscription.duplicate)
//   - order.*: Customer, Order
//   - payment.*, refund.*, chargeback*: Customer, Transaction
//   - credits.*: Customer, Entitlement, Delta, Balance, Reason; GrantID and ExpiresAt
//     when a comp or credit grant booked them (reason "grant")
//   - credits.expired: Customer, Entitlement, Delta (negative), Balance, Reason "expired", LotID
//   - checkout.*: Customer, Checkout
//   - subscription.action_required: Customer, Subscription, InvoiceID, HostedInvoiceURL, AmountMinor, Currency
//   - subscription.trial_ending: Customer, Subscription, TrialEnd
//   - subscription.price_change_*: Subscription, MigrationID, Mode, EffectiveAt, OldPrice, NewPrice, HandledBy, ConsentURL, DecidedBy
//   - product.entitlements_changed: Product(), ExistingOwners
//   - customer.product_changed: Customer, Product(), Policy, Effective, Added, Removed
//   - order.duplicate: Customer, Order, Product(), Hint
//   - discount.redeemed: Customer, Subscription, Discount
//   - refund.requested: Customer, Provider, TransactionID, ProductID, Reason, Answered, DeliveryStatus, ConsumptionPercent
//   - legal.cancellation_received, legal.withdrawal_received: LegalRequest
type EventData struct {
	Customer     *CustomerRef      `json:"customer,omitempty"`
	Active       []string          `json:"active,omitempty"`
	Granted      []string          `json:"granted,omitempty"`
	Revoked      []string          `json:"revoked,omitempty"`
	Subscription *Subscription     `json:"subscription,omitempty"`
	Existing     *Subscription     `json:"existing,omitempty"`
	Order        *Order            `json:"order,omitempty"`
	Transaction  *EventTransaction `json:"transaction,omitempty"`
	Checkout     *EventCheckout    `json:"checkout,omitempty"`
	Entitlement  string            `json:"entitlement,omitempty"`
	Delta        int64             `json:"delta,omitempty"`
	Balance      int64             `json:"balance,omitempty"`
	Reason       string            `json:"reason,omitempty"`
	GrantID      string            `json:"grant_id,omitempty"`
	LotID        string            `json:"lot_id,omitempty"`
	ExpiresAt    *time.Time        `json:"expires_at,omitempty"`
	Hint         string            `json:"hint,omitempty"`

	// ProductRaw is an object in product.entitlements_changed and the identifier
	// elsewhere; Product() reads both.
	ProductRaw     json.RawMessage    `json:"product,omitempty"`
	ExistingOwners *EventOwnersChange `json:"existing_owners,omitempty"`
	Policy         OwnersPolicy       `json:"policy,omitempty"`
	Effective      string             `json:"effective,omitempty"`
	Added          []string           `json:"added,omitempty"`
	Removed        []string           `json:"removed,omitempty"`

	InvoiceID        string     `json:"invoice_id,omitempty"`
	HostedInvoiceURL string     `json:"hosted_invoice_url,omitempty"`
	AmountMinor      int64      `json:"amount_minor,omitempty"`
	Currency         string     `json:"currency,omitempty"`
	TrialEnd         *time.Time `json:"trial_end,omitempty"`

	MigrationID string        `json:"migration_id,omitempty"`
	Mode        MigrationMode `json:"mode,omitempty"`
	EffectiveAt *time.Time    `json:"effective_at,omitempty"`
	OldPrice    *EventPrice   `json:"old_price,omitempty"`
	NewPrice    *EventPrice   `json:"new_price,omitempty"`
	HandledBy   string        `json:"handled_by,omitempty"` // billstrato or store
	ConsentURL  string        `json:"consent_url,omitempty"`
	DecidedBy   string        `json:"decided_by,omitempty"`

	Discount *EventDiscount `json:"discount,omitempty"`

	Provider           Provider `json:"provider,omitempty"`
	TransactionID      string   `json:"transaction_id,omitempty"`
	ProductID          string   `json:"product_id,omitempty"`
	Answered           bool     `json:"answered,omitempty"`
	DeliveryStatus     string   `json:"delivery_status,omitempty"`
	ConsumptionPercent *float64 `json:"consumption_percent,omitempty"`

	LegalRequest *EventLegalRequest `json:"legal_request,omitempty"`
}

// EventOwnersChange is what happened to the owners of a product.
type EventOwnersChange struct {
	Policy         OwnersPolicy `json:"policy"`
	Subscribers    int64        `json:"subscribers"`
	LifetimeBuyers int64        `json:"lifetime_buyers"`
	Added          []string     `json:"added"`
	Removed        []string     `json:"removed"`
	Notify         bool         `json:"notify"`
}

// EventPrice is a price in price change events.
type EventPrice struct {
	ID          string `json:"id"`
	AmountMinor int64  `json:"amount_minor"`
	Currency    string `json:"currency"`
}

// EventDiscount is the code a store purchase used.
type EventDiscount struct {
	Code         string `json:"code"`
	Store        Store  `json:"store"`
	Kind         string `json:"kind"`
	Offer        string `json:"offer"`
	PersonalCode bool   `json:"personal_code"`
}

// EventLegalRequest is a cancellation or withdrawal declared on a hosted page.
type EventLegalRequest struct {
	ID                  string    `json:"id"`
	Reference           string    `json:"reference"`
	Kind                string    `json:"kind"` // cancellation or withdrawal
	ReceivedAt          time.Time `json:"received_at"`
	MatchedSubscription *string   `json:"matched_subscription"`
	Order               *string   `json:"order"`
}

// Product returns the product identifier of the event, whatever its shape.
func (d *EventData) Product() string {
	if len(d.ProductRaw) == 0 {
		return ""
	}
	var s string
	if json.Unmarshal(d.ProductRaw, &s) == nil {
		return s
	}
	var ref struct {
		Identifier string `json:"identifier"`
	}
	_ = json.Unmarshal(d.ProductRaw, &ref)
	return ref.Identifier
}

// Decode reads the typed data of the event.
func (e *Event) Decode() (*EventData, error) {
	var d EventData
	if len(e.Data) == 0 {
		return &d, nil
	}
	if err := json.Unmarshal(e.Data, &d); err != nil {
		return nil, err
	}
	return &d, nil
}

// DecodeInto reads the data into your own struct.
func (e *Event) DecodeInto(v any) error { return json.Unmarshal(e.Data, v) }

// VerifySignature checks a Billstrato-Signature header against the raw body.
// Pass several secrets while you rotate. tolerance 0 uses DefaultTolerance.
func VerifySignature(payload []byte, header string, tolerance time.Duration, secrets ...string) error {
	return verifyAt(payload, header, tolerance, time.Now(), secrets)
}

func verifyAt(payload []byte, header string, tolerance time.Duration, now time.Time, secrets []string) error {
	if tolerance <= 0 {
		tolerance = DefaultTolerance
	}
	var ts int64
	var sigs [][]byte
	hasT := false
	for _, part := range strings.Split(header, ",") {
		k, v, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok {
			continue
		}
		switch k {
		case "t":
			n, err := strconv.ParseInt(v, 10, 64)
			if err != nil {
				return ErrSignatureMissing
			}
			ts, hasT = n, true
		case "v1":
			if b, err := hex.DecodeString(v); err == nil {
				sigs = append(sigs, b)
			}
		}
	}
	if !hasT || len(sigs) == 0 {
		return ErrSignatureMissing
	}
	if d := now.Sub(time.Unix(ts, 0)); d > tolerance || d < -tolerance {
		return ErrSignatureExpired
	}
	for _, secret := range secrets {
		if secret == "" {
			continue
		}
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write([]byte(strconv.FormatInt(ts, 10) + "."))
		mac.Write(payload)
		want := mac.Sum(nil)
		for _, got := range sigs {
			if hmac.Equal(want, got) {
				return nil
			}
		}
	}
	return ErrSignatureMismatch
}

// ConstructEvent verifies the signature and parses the event.
func ConstructEvent(payload []byte, header string, secrets ...string) (*Event, error) {
	if err := VerifySignature(payload, header, 0, secrets...); err != nil {
		return nil, err
	}
	var e Event
	if err := json.Unmarshal(payload, &e); err != nil {
		return nil, err
	}
	return &e, nil
}

// WebhookHandler returns an http.Handler that verifies each delivery and calls
// fn. It answers 400 on a bad signature, 500 when fn fails (Billstrato retries),
// and 200 otherwise. Do slow work outside fn: answer within 12 seconds.
//
//	http.Handle("/billstrato/webhook", billstrato.WebhookHandler(func(ctx context.Context, e *billstrato.Event) error {
//		if e.Type == billstrato.EventEntitlementsChanged { … }
//		return nil
//	}, os.Getenv("BILLSTRATO_WEBHOOK_SECRET")))
func WebhookHandler(fn func(context.Context, *Event) error, secrets ...string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20+1))
		if err != nil {
			http.Error(w, "cannot read body", http.StatusBadRequest)
			return
		}
		if len(body) > 1<<20 {
			http.Error(w, ErrWebhookBodyTooLarge.Error(), http.StatusRequestEntityTooLarge)
			return
		}
		ev, err := ConstructEvent(body, r.Header.Get(SignatureHeader), secrets...)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := fn(r.Context(), ev); err != nil {
			http.Error(w, "handler failed", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
}

// SignPayload builds a valid Billstrato-Signature header. Use it in your tests
// to send events to your own handler.
func SignPayload(payload []byte, secret string, at time.Time) string {
	t := strconv.FormatInt(at.Unix(), 10)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(t + "."))
	mac.Write(payload)
	return "t=" + t + ",v1=" + hex.EncodeToString(mac.Sum(nil))
}
