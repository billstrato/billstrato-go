package billstrato

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"time"
)

// CheckoutService starts hosted checkouts. The buyer pays on the provider's
// own page (Stripe Checkout, PayPal, Mollie, Klarna); Billstrato only creates it.
type CheckoutService struct{ c *Client }

// CheckoutItem is a catalog price (PriceID) or, for one-time sales, an ad-hoc
// line (Name, AmountMinor, Currency).
type CheckoutItem struct {
	PriceID     string `json:"price_uuid,omitempty"`
	Quantity    int32  `json:"quantity,omitempty"`
	Name        string `json:"name,omitempty"`
	AmountMinor int64  `json:"amount_minor,omitempty"`
	Currency    string `json:"currency,omitempty"`
	Physical    bool   `json:"physical,omitempty"`
}

// CheckoutParams starts a checkout.
type CheckoutParams struct {
	AppUserID string         `json:"app_user_id"`
	Provider  Provider       `json:"provider"` // ProviderAuto picks the first connected one that can sell it
	Items     []CheckoutItem `json:"items"`
	// SuccessURL and CancelURL are where the buyer returns to.
	SuccessURL     string          `json:"success_url"`
	CancelURL      string          `json:"cancel_url"`
	DiscountCode   string          `json:"discount_code,omitempty"`
	PaymentMethods []string        `json:"payment_methods,omitempty"` // e.g. card, sepa_debit, paypal
	Locale         string          `json:"locale,omitempty"`
	Metadata       json.RawMessage `json:"metadata,omitempty"`
	// EligibilityChecked says that your server has checked itself that this
	// customer may buy products with RequiresEntitlement, for example because it
	// gave them the plan and Billstrato does not know about it.
	EligibilityChecked bool `json:"eligibility_checked,omitempty"`
}

// Create starts a hosted checkout and returns its URL. An identical open
// checkout is returned again instead of a second one (Reused is then true).
// A second subscription for access the customer already pays for fails with
// ErrAlreadySubscribed, a lifetime product they own with ErrAlreadyOwned.
func (s *CheckoutService) Create(ctx context.Context, p CheckoutParams, opts ...RequestOption) (*Checkout, error) {
	if p.Provider == "" {
		p.Provider = ProviderAuto
	}
	for i := range p.Items {
		if p.Items[i].PriceID != "" && p.Items[i].Quantity == 0 {
			p.Items[i].Quantity = 1
		}
	}
	var out Checkout
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/checkout/create", body: p}, &out, opts)
	return &out, err
}

// SubscriptionsService changes subscriptions at the provider that bills them.
type SubscriptionsService struct{ c *Client }

func (s *SubscriptionsService) action(ctx context.Context, path string, body map[string]any, unsafe bool, opts []RequestOption) (*Subscription, error) {
	var out SubscriptionResult
	if err := s.c.do(ctx, call{method: http.MethodPost, path: path, body: body, unsafe: unsafe}, &out, opts); err != nil {
		return nil, err
	}
	out.Subscription.ApprovalURL = out.ApprovalURL
	return &out.Subscription, nil
}

// Cancel ends a subscription at the period end or immediately.
func (s *SubscriptionsService) Cancel(ctx context.Context, subscriptionID string, mode CancelMode, reason string, opts ...RequestOption) (*Subscription, error) {
	if mode == "" {
		mode = CancelAtPeriodEnd
	}
	body := map[string]any{"subscription_uuid": subscriptionID, "mode": mode}
	if reason != "" {
		body["reason"] = reason
	}
	return s.action(ctx, "/subscriptions/cancel", body, false, opts)
}

// Resume undoes a cancellation at period end, or a pause.
func (s *SubscriptionsService) Resume(ctx context.Context, subscriptionID string, opts ...RequestOption) (*Subscription, error) {
	return s.action(ctx, "/subscriptions/resume", map[string]any{"subscription_uuid": subscriptionID}, false, opts)
}

// Pause stops collection, until resumesAt if given.
func (s *SubscriptionsService) Pause(ctx context.Context, subscriptionID string, resumesAt *time.Time, opts ...RequestOption) (*Subscription, error) {
	body := map[string]any{"subscription_uuid": subscriptionID}
	if resumesAt != nil {
		body["resumes_at"] = resumesAt.UTC().Format(time.RFC3339)
	}
	return s.action(ctx, "/subscriptions/pause", body, false, opts)
}

// Extend gives free days. Not retried after a network error, because a second
// call would extend twice.
func (s *SubscriptionsService) Extend(ctx context.Context, subscriptionID string, days int32, opts ...RequestOption) (*Subscription, error) {
	return s.action(ctx, "/subscriptions/extend", map[string]any{"subscription_uuid": subscriptionID, "days": days}, true, opts)
}

// Change moves a subscription to another price (upgrade, downgrade, crossgrade).
func (s *SubscriptionsService) Change(ctx context.Context, subscriptionID, priceID string, proration Proration, opts ...RequestOption) (*Subscription, error) {
	body := map[string]any{"subscription_uuid": subscriptionID, "price_uuid": priceID}
	if proration != "" {
		body["proration"] = proration
	}
	return s.action(ctx, "/subscriptions/change", body, false, opts)
}

// ChangeAtPeriodEnd moves a subscription to another price when the paid
// period ends, typically a downgrade: nothing is charged or credited now.
// Until then the subscription shows PendingPriceID and PendingChangeAt.
// Passing the current price drops a scheduled change. Mollie switches at the
// next payment anyway; PayPal needs the customer's consent (ApprovalURL); the
// stores refuse, their customers change plans in the app.
func (s *SubscriptionsService) ChangeAtPeriodEnd(ctx context.Context, subscriptionID, priceID string, opts ...RequestOption) (*Subscription, error) {
	body := map[string]any{"subscription_uuid": subscriptionID, "price_uuid": priceID, "effective": EffectivePeriodEnd}
	return s.action(ctx, "/subscriptions/change", body, false, opts)
}

// ManageLinkParams asks for a link where the customer manages a subscription.
type ManageLinkParams struct {
	AppUserID      string `json:"app_user_id"`
	SubscriptionID string `json:"subscription_uuid,omitempty"`
	ReturnURL      string `json:"return_url,omitempty"`
	// ExpiresInHours is 1 to 720 (default 24).
	ExpiresInHours int32 `json:"expires_in_hours,omitempty"`
}

// ManageLink returns one signed link that leads to the right place: the Stripe
// portal, PayPal, the App Store, Google Play, or a hosted page for Mollie.
func (s *SubscriptionsService) ManageLink(ctx context.Context, p ManageLinkParams, opts ...RequestOption) (*ManageLink, error) {
	var out ManageLink
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/subscriptions/manage_link", body: p}, &out, opts)
	return &out, err
}

// SubscriptionListParams filters the subscription list.
type SubscriptionListParams struct {
	Page
	Status   SubscriptionStatus
	Provider Provider
	Search   string
}

// List returns one page of subscriptions.
func (s *SubscriptionsService) List(ctx context.Context, p SubscriptionListParams, opts ...RequestOption) ([]SubscriptionListItem, error) {
	q := p.Page.query(nil)
	setOpt(q, "status", string(p.Status))
	setOpt(q, "provider", string(p.Provider))
	setOpt(q, "search", p.Search)
	var out []SubscriptionListItem
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/console_commerce/subscriptions", query: q}, &out, opts)
	return out, err
}

// All walks every subscription that matches.
func (s *SubscriptionsService) All(ctx context.Context, p SubscriptionListParams) iter.Seq2[SubscriptionListItem, error] {
	return all(ctx, p.Limit, func(ctx context.Context, pg Page) ([]SubscriptionListItem, error) {
		p.Page = pg
		return s.List(ctx, p)
	})
}

// RefundsService refunds charges.
type RefundsService struct{ c *Client }

// RefundParams refunds a charge in full (AmountMinor nil) or in part.
type RefundParams struct {
	TransactionID string `json:"transaction_uuid"`
	AmountMinor   *int64 `json:"amount_minor,omitempty"`
	Reason        string `json:"reason,omitempty"`
	// RevokeAccess ends what the purchase unlocked.
	RevokeAccess bool `json:"revoke_access,omitempty"`
}

// Create refunds a charge. Retries reuse the idempotency key, so a refund
// happens once. App Store and Google Play refunds are decided by the store.
func (s *RefundsService) Create(ctx context.Context, p RefundParams, opts ...RequestOption) (*Refund, error) {
	var out Refund
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/refunds/create", body: p}, &out, opts)
	return &out, err
}

// OrdersService lists one-time purchases.
type OrdersService struct{ c *Client }

// OrderListParams filters the order list.
type OrderListParams struct {
	Page
	Status   string
	Provider Provider
	Search   string
}

// List returns one page of orders.
func (s *OrdersService) List(ctx context.Context, p OrderListParams, opts ...RequestOption) ([]OrderListItem, error) {
	q := p.Page.query(nil)
	setOpt(q, "status", p.Status)
	setOpt(q, "provider", string(p.Provider))
	setOpt(q, "search", p.Search)
	var out []OrderListItem
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/console_commerce/orders", query: q}, &out, opts)
	return out, err
}

// All walks every order that matches.
func (s *OrdersService) All(ctx context.Context, p OrderListParams) iter.Seq2[OrderListItem, error] {
	return all(ctx, p.Limit, func(ctx context.Context, pg Page) ([]OrderListItem, error) {
		p.Page = pg
		return s.List(ctx, p)
	})
}

// TransactionsService lists money movements.
type TransactionsService struct{ c *Client }

// TransactionListParams filters the transaction list.
type TransactionListParams struct {
	Page
	Kind     string // charge, refund, chargeback, chargeback_reversal
	Provider Provider
	Search   string
}

// List returns one page of transactions.
func (s *TransactionsService) List(ctx context.Context, p TransactionListParams, opts ...RequestOption) ([]TransactionListItem, error) {
	q := p.Page.query(nil)
	setOpt(q, "kind", p.Kind)
	setOpt(q, "provider", string(p.Provider))
	setOpt(q, "search", p.Search)
	var out []TransactionListItem
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/console_commerce/transactions", query: q}, &out, opts)
	return out, err
}

// All walks every transaction that matches.
func (s *TransactionsService) All(ctx context.Context, p TransactionListParams) iter.Seq2[TransactionListItem, error] {
	return all(ctx, p.Limit, func(ctx context.Context, pg Page) ([]TransactionListItem, error) {
		p.Page = pg
		return s.List(ctx, p)
	})
}
