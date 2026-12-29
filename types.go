package billstrato

import (
	"encoding/json"
	"time"
)

// CustomerRef is how events and small answers name a customer.
type CustomerRef struct {
	ID        string `json:"id"`
	AppUserID string `json:"app_user_id"`
	// Aliases are other ids of the same customer: merged after the sign-in, or
	// imported. An account of yours may be named here only.
	Aliases []string `json:"aliases,omitempty"`
}

// Customer is a person or account in your app.
type Customer struct {
	ID           string          `json:"id"`
	AppUserID    string          `json:"app_user_id"`
	Email        string          `json:"email,omitempty"`
	DisplayName  string          `json:"display_name,omitempty"`
	Country      string          `json:"country,omitempty"`
	Locale       string          `json:"locale,omitempty"`
	Attributes   json.RawMessage `json:"attributes,omitempty"`
	IsAnonymous  bool            `json:"is_anonymous"`
	ReferralCode string          `json:"referral_code"`
	FirstSeenAt  time.Time       `json:"first_seen_at"`
	LastSeenAt   time.Time       `json:"last_seen_at"`
	ErasedAt     *time.Time      `json:"erased_at,omitempty"`
	// BillingCountry and TaxID are what the buyer entered at a checkout.
	BillingCountry string `json:"billing_country,omitempty"`
	TaxID          string `json:"tax_id,omitempty"`
}

// Entitlement is something the customer may use right now.
type Entitlement struct {
	Identifier string     `json:"identifier"`
	Active     bool       `json:"active"`
	Source     string     `json:"source"` // subscription, order, manual, referral
	ExpiresAt  *time.Time `json:"expires_at"`
	Since      time.Time  `json:"since"`
	// Set when a subscription grants it.
	Provider  Provider           `json:"provider,omitempty"`
	WillRenew bool               `json:"will_renew,omitempty"`
	Status    SubscriptionStatus `json:"status,omitempty"`
	Ownership string             `json:"ownership,omitempty"` // purchased or family_shared
}

// Subscription of a customer at one provider.
type Subscription struct {
	ID                 string             `json:"id"`
	Provider           Provider           `json:"provider"`
	ExternalID         string             `json:"external_id,omitempty"`
	Status             SubscriptionStatus `json:"status"`
	Ownership          string             `json:"ownership"`
	AutoRenew          bool               `json:"auto_renew"`
	Quantity           int32              `json:"quantity"`
	Currency           string             `json:"currency"`
	AmountMinor        int64              `json:"amount_minor"`
	ProductID          *string            `json:"product_id"`
	PriceID            *string            `json:"price_id"`
	Product            string             `json:"product,omitempty"`
	ProductName        string             `json:"product_name,omitempty"`
	ExternalProductID  string             `json:"external_product_id"`
	StartedAt          time.Time          `json:"started_at"`
	CurrentPeriodStart time.Time          `json:"current_period_start"`
	CurrentPeriodEnd   *time.Time         `json:"current_period_end"`
	TrialEnd           *time.Time         `json:"trial_end"`
	GraceUntil         *time.Time         `json:"grace_until"`
	ResumesAt          *time.Time         `json:"resumes_at"`
	CanceledAt         *time.Time         `json:"canceled_at"`
	EndedAt            *time.Time         `json:"ended_at"`
	CancelReason       string             `json:"cancel_reason"`
	ManagementURL      string             `json:"management_url,omitempty"`
	// PendingPriceID is the price the subscription switches to at
	// PendingChangeAt (the end of the period); PendingExternalProductID is the
	// provider's id of it, also for store downgrades that are not in the catalog.
	PendingPriceID           *string    `json:"pending_price_id,omitempty"`
	PendingExternalProductID string     `json:"pending_external_product_id,omitempty"`
	PendingChangeAt          *time.Time `json:"pending_change_at,omitempty"`
	// ApprovalURL is set by a plan change the customer has to approve at the
	// provider first (PayPal).
	ApprovalURL string `json:"-"`
}

// OrderItem is one line of an order.
type OrderItem struct {
	ProductID       *string `json:"product_id"`
	PriceID         *string `json:"price_id"`
	Description     string  `json:"description"`
	Quantity        int32   `json:"quantity"`
	UnitAmountMinor int64   `json:"unit_amount_minor"`
}

// Order is a one-time purchase.
type Order struct {
	ID            string      `json:"id"`
	Provider      Provider    `json:"provider"`
	ExternalID    string      `json:"external_id,omitempty"`
	Status        string      `json:"status"` // pending, paid, partially_refunded, refunded, disputed, canceled, failed
	Ownership     string      `json:"ownership"`
	Currency      string      `json:"currency"`
	TotalMinor    int64       `json:"total_minor"`
	TaxMinor      int64       `json:"tax_minor"`
	DiscountMinor int64       `json:"discount_minor"`
	RefundedMinor int64       `json:"refunded_minor"`
	PaidAt        *time.Time  `json:"paid_at"`
	CreatedAt     time.Time   `json:"created_at"`
	Items         []OrderItem `json:"items"`
}

// Transaction is money that moved: a charge, refund or chargeback.
type Transaction struct {
	ID             string    `json:"id"`
	Provider       Provider  `json:"provider"`
	ExternalID     string    `json:"external_id"`
	Kind           string    `json:"kind"`   // charge, refund, chargeback, chargeback_reversal
	Status         string    `json:"status"` // pending, succeeded, failed
	AmountMinor    int64     `json:"amount_minor"`
	Currency       string    `json:"currency"`
	PaymentMethod  string    `json:"payment_method"`
	Reason         string    `json:"reason,omitempty"`
	OccurredAt     time.Time `json:"occurred_at"`
	SubscriptionID *string   `json:"subscription_id"`
	OrderID        *string   `json:"order_id"`
	// ReceiptURL, InvoiceURL and InvoicePDF are the provider's documents for the
	// buyer, empty when it has none (see "Invoices and receipts" in the docs).
	ReceiptURL string `json:"receipt_url,omitempty"`
	InvoiceURL string `json:"invoice_url,omitempty"`
	InvoicePDF string `json:"invoice_pdf,omitempty"`
}

// CreditEntry is one booking on a credit balance.
type CreditEntry struct {
	Entitlement string    `json:"entitlement"`
	Delta       int64     `json:"delta"`
	Reason      string    `json:"reason"`
	Note        string    `json:"note"`
	CreatedAt   time.Time `json:"created_at"`
	// ExpiresAt is when added credits lapse; ExpiredAt when they did.
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	ExpiredAt *time.Time `json:"expired_at,omitempty"`
	// GrantID is the comp or credit grant that booked it (reason "grant").
	GrantID *string `json:"grant_id,omitempty"`
}

// Grant is one reason a customer has an entitlement.
type Grant struct {
	ID          string `json:"id"`
	Entitlement string `json:"entitlement"`
	// Source is subscription, order, manual, referral or comp.
	Source       string     `json:"source"`
	CompID       string     `json:"comp_id,omitempty"` // for source comp
	StartsAt     time.Time  `json:"starts_at"`
	ExpiresAt    *time.Time `json:"expires_at"`
	RevokedAt    *time.Time `json:"revoked_at"`
	RevokeReason string     `json:"revoke_reason"`
	Note         string     `json:"note"`
	// Status is scheduled, active, expired or revoked.
	Status string `json:"status"`
	// Editable is true for manual and referral grants (UpdateGrant, RevokeGrant).
	Editable bool `json:"editable"`
}

// Comp is a product given for free.
type Comp struct {
	ID            string     `json:"id"`
	Product       string     `json:"product"`
	ProductName   string     `json:"product_name"`
	PriceID       *string    `json:"price_id"`
	Interval      string     `json:"interval"`
	IntervalCount int32      `json:"interval_count"`
	StartsAt      time.Time  `json:"starts_at"`
	ExpiresAt     *time.Time `json:"expires_at"`
	RevokedAt     *time.Time `json:"revoked_at"`
	RevokeReason  string     `json:"revoke_reason"`
	Note          string     `json:"note"`
	// Status is scheduled, active, expired or revoked.
	Status       string     `json:"status"`
	NextRefillAt *time.Time `json:"next_refill_at"`
	CreatedAt    time.Time  `json:"created_at"`
}

// CreditGrant books credits once or every period.
type CreditGrant struct {
	ID           string              `json:"id"`
	Entitlement  string              `json:"entitlement"`
	Amount       int64               `json:"amount"`
	Interval     CreditGrantInterval `json:"interval"`
	Mode         CreditGrantMode     `json:"mode"`
	StartsAt     time.Time           `json:"starts_at"`
	EndsAt       *time.Time          `json:"ends_at"`
	ExpiresAfter string              `json:"expires_after"`
	ExpiresAt    *time.Time          `json:"expires_at"`
	RevokedAt    *time.Time          `json:"revoked_at"`
	RevokeReason string              `json:"revoke_reason"`
	Note         string              `json:"note"`
	// Status is scheduled, active, ended or revoked.
	Status        string     `json:"status"`
	NextBookingAt *time.Time `json:"next_booking_at"`
	PeriodsBooked int64      `json:"periods_booked"`
	CreatedAt     time.Time  `json:"created_at"`
}

// ExpiringCredit is a booking of credits that lapses, with what is left of it.
type ExpiringCredit struct {
	Entitlement string    `json:"entitlement"`
	Amount      int64     `json:"amount"`
	ExpiresAt   time.Time `json:"expires_at"`
	LotID       string    `json:"lot_id"`
}

// CustomerGrants is everything a customer was given.
type CustomerGrants struct {
	Customer        CustomerRef      `json:"customer"`
	Grants          []Grant          `json:"grants"`
	Comps           []Comp           `json:"comps"`
	CreditGrants    []CreditGrant    `json:"credit_grants"`
	ExpiringCredits []ExpiringCredit `json:"expiring_credits"`
}

// RevokedResult answers a revoke of one grant, comp or credit grant. Revoked
// is false when it already was revoked.
type RevokedResult struct {
	ID          string `json:"id"`
	Entitlement string `json:"entitlement,omitempty"` // not for comps
	Revoked     bool   `json:"revoked"`
}

// CustomerInfo is everything about one customer: the one call most integrations need.
type CustomerInfo struct {
	Customer         Customer               `json:"customer"`
	Entitlements     map[string]Entitlement `json:"entitlements"`
	Credits          map[string]int64       `json:"credits"`
	Subscriptions    []Subscription         `json:"subscriptions"`
	Orders           []Order                `json:"orders"`
	Transactions     []Transaction          `json:"transactions,omitempty"`
	CreditLedger     []CreditEntry          `json:"credit_ledger,omitempty"`
	Grants           []Grant                `json:"grants,omitempty"`
	Comps            []Comp                 `json:"comps,omitempty"`
	CreditGrants     []CreditGrant          `json:"credit_grants,omitempty"`
	ExpiringCredits  []ExpiringCredit       `json:"expiring_credits,omitempty"`
	Aliases          json.RawMessage        `json:"aliases,omitempty"`
	ProviderAccounts json.RawMessage        `json:"provider_accounts,omitempty"`
	// Receipts are the charges that have a receipt or an invoice.
	Receipts    []Receipt `json:"receipts,omitempty"`
	GeneratedAt time.Time `json:"generated_at"`
}

// Receipt links the provider's documents of one charge, for a "Download
// invoice" button. A link the provider does not have is empty.
type Receipt struct {
	ID          string    `json:"id"`
	Provider    Provider  `json:"provider"`
	AmountMinor int64     `json:"amount_minor"`
	Currency    string    `json:"currency"`
	Status      string    `json:"status"`
	OccurredAt  time.Time `json:"occurred_at"`
	ReceiptURL  string    `json:"receipt_url"`
	InvoiceURL  string    `json:"invoice_url"`
	InvoicePDF  string    `json:"invoice_pdf"`
}

// HasEntitlement reports whether the customer may use this entitlement now.
// Ask for entitlements, never for products or prices: then prices can change
// without a code change.
func (i *CustomerInfo) HasEntitlement(identifier string) bool {
	if i == nil {
		return false
	}
	e, ok := i.Entitlements[identifier]
	return ok && e.Active && (e.ExpiresAt == nil || e.ExpiresAt.After(time.Now()))
}

// Balance returns the credit balance of a credit entitlement (0 if none).
func (i *CustomerInfo) Balance(identifier string) int64 {
	if i == nil {
		return 0
	}
	return i.Credits[identifier]
}

// Session is a customer token for browsers and apps.
type Session struct {
	Token     string      `json:"token"`
	ExpiresAt time.Time   `json:"expires_at"`
	Customer  CustomerRef `json:"customer"`
}

// GrantResult is the answer to a manual grant.
type GrantResult struct {
	ID          string     `json:"id"`
	Entitlement string     `json:"entitlement"`
	StartsAt    time.Time  `json:"starts_at"`
	ExpiresAt   *time.Time `json:"expires_at"`
	Status      string     `json:"status"` // scheduled or active
}

// RevokeResult says how many manual grants ended.
type RevokeResult struct {
	Revoked int64 `json:"revoked"`
}

// CreditBalance is the balance after a booking.
type CreditBalance struct {
	Entitlement string `json:"entitlement"`
	Balance     int64  `json:"balance"`
	// Replayed is true when the idempotency key was booked before: nothing changed.
	Replayed bool `json:"replayed"`
}

// AliasResult tells whether two customers were merged.
type AliasResult struct {
	Customer CustomerRef `json:"customer"`
	Merged   bool        `json:"merged"`
}

// EraseResult reports a GDPR erasure.
type EraseResult struct {
	Erased     bool   `json:"erased"`
	CustomerID string `json:"customer_id"`
	// RenewalsStopped are the subscriptions that no longer renew.
	RenewalsStopped []ErasedSubscription `json:"renewals_stopped,omitempty"`
	// StillRenewing are subscriptions only the buyer can end, such as App Store
	// ones after a forced erasure. Tell the customer.
	StillRenewing []ErasedSubscription `json:"still_renewing,omitempty"`
}

// ErasedSubscription names a subscription of an erased customer.
type ErasedSubscription struct {
	ID       string   `json:"id"`
	Provider Provider `json:"provider"`
}

// Checkout is a hosted payment page at the provider.
type Checkout struct {
	ID            string    `json:"id"`
	URL           string    `json:"url"`
	Provider      Provider  `json:"provider"`
	Mode          string    `json:"mode"` // payment or subscription
	Currency      string    `json:"currency"`
	SubtotalMinor int64     `json:"subtotal_minor"`
	DiscountMinor int64     `json:"discount_minor"`
	TotalMinor    int64     `json:"total_minor"`
	ExpiresAt     time.Time `json:"expires_at"`
	// Reused is true when an identical open checkout was returned instead of a new one.
	Reused bool `json:"reused,omitempty"`
	// TaxMinor is the VAT in TotalMinor, TaxBehavior inclusive or exclusive.
	// Both are missing on a reused checkout.
	TaxMinor    int64  `json:"tax_minor,omitempty"`
	TaxBehavior string `json:"tax_behavior,omitempty"`
}

// SubscriptionResult wraps the subscription after an action.
type SubscriptionResult struct {
	Subscription Subscription `json:"subscription"`
	ApprovalURL  string       `json:"approval_url,omitempty"`
	// Simulated is true when the sandbox played the action without a provider.
	Simulated bool `json:"simulated,omitempty"`
}

// ManageLink leads the customer to where their subscription is managed.
type ManageLink struct {
	URL       string    `json:"url"`
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	// DirectURL opens the provider right away (Stripe portal, App Store, …).
	DirectURL string `json:"direct_url,omitempty"`
	Kind      string `json:"kind,omitempty"`
	// CancelURL and WithdrawURL open personal pages where this customer cancels
	// (BGB 312k) or withdraws (BGB 356a) with one click, without typing a name.
	CancelURL   string `json:"cancel_url,omitempty"`
	WithdrawURL string `json:"withdraw_url,omitempty"`
	// ChangeURL opens a page where the customer picks a cheaper plan from the
	// end of the period on (Stripe, Mollie).
	ChangeURL string `json:"change_url,omitempty"`
}

// Refund is the outcome of a refund.
type Refund struct {
	RefundedMinor  int64  `json:"refunded_minor"`
	Currency       string `json:"currency"`
	RemainingMinor int64  `json:"remaining_minor"`
}

// Money is an amount in the smallest unit of a currency.
type Money struct {
	Currency    string `json:"currency"`
	AmountMinor int64  `json:"amount_minor"`
}

// CustomerListItem is one row of a customer search.
type CustomerListItem struct {
	ID                  string           `json:"uuid"`
	AppUserID           string           `json:"app_user_id"`
	Email               string           `json:"email"`
	DisplayName         string           `json:"display_name"`
	Country             string           `json:"country"`
	IsAnonymous         bool             `json:"is_anonymous"`
	FirstSeenAt         time.Time        `json:"first_seen_at"`
	LastSeenAt          time.Time        `json:"last_seen_at"`
	ErasedAt            *time.Time       `json:"erased_at"`
	ActiveSubscriptions int64            `json:"active_subscriptions"`
	LifetimeValue       []Money          `json:"lifetime_value"`
	Entitlements        []string         `json:"entitlements"`
	Credits             map[string]int64 `json:"credits"`
}

// CustomerCount is the number of customers.
type CustomerCount struct {
	Total     int64 `json:"total"`
	Anonymous int64 `json:"anonymous"`
}

// SubscriptionListItem is one row of the subscription list.
type SubscriptionListItem struct {
	ID                     string             `json:"uuid"`
	Provider               Provider           `json:"provider"`
	ExternalSubscriptionID string             `json:"external_subscription_id"`
	Status                 SubscriptionStatus `json:"status"`
	Ownership              string             `json:"ownership"`
	AutoRenew              bool               `json:"auto_renew"`
	Quantity               int32              `json:"quantity"`
	Currency               string             `json:"currency"`
	AmountMinor            int64              `json:"amount_minor"`
	StartedAt              time.Time          `json:"started_at"`
	CurrentPeriodStart     time.Time          `json:"current_period_start"`
	CurrentPeriodEnd       *time.Time         `json:"current_period_end"`
	CancelReason           string             `json:"cancel_reason"`
	CustomerID             string             `json:"customer_uuid"`
	AppUserID              string             `json:"app_user_id"`
	Email                  string             `json:"email"`
	ProductName            string             `json:"product_name"`
	ProductIdentifier      string             `json:"product_identifier"`
	ExternalProductID      string             `json:"external_product_id"`
}

// OrderListItem is one row of the order list.
type OrderListItem struct {
	ID              string          `json:"uuid"`
	Provider        Provider        `json:"provider"`
	ExternalOrderID string          `json:"external_order_id"`
	Status          string          `json:"status"`
	Currency        string          `json:"currency"`
	TotalMinor      int64           `json:"total_minor"`
	TaxMinor        int64           `json:"tax_minor"`
	DiscountMinor   int64           `json:"discount_minor"`
	RefundedMinor   int64           `json:"refunded_minor"`
	PaidAt          *time.Time      `json:"paid_at"`
	CreatedAt       time.Time       `json:"created_at"`
	Ownership       string          `json:"ownership"`
	Shipping        json.RawMessage `json:"shipping"`
	CustomerID      string          `json:"customer_uuid"`
	AppUserID       string          `json:"app_user_id"`
	Email           string          `json:"email"`
	Items           []OrderItem     `json:"items"`
}

// TransactionListItem is one row of the money list.
type TransactionListItem struct {
	ID                    string    `json:"uuid"`
	Provider              Provider  `json:"provider"`
	ExternalTransactionID string    `json:"external_transaction_id"`
	Kind                  string    `json:"kind"`
	Status                string    `json:"status"`
	AmountMinor           int64     `json:"amount_minor"`
	Currency              string    `json:"currency"`
	TaxMinor              int64     `json:"tax_minor"`
	FeeMinor              int64     `json:"fee_minor"`
	PaymentMethod         string    `json:"payment_method"`
	Country               string    `json:"country"`
	Reason                string    `json:"reason"`
	OccurredAt            time.Time `json:"occurred_at"`
	SubscriptionID        string    `json:"subscription_uuid"`
	OrderID               string    `json:"order_uuid"`
	CustomerID            string    `json:"customer_uuid"`
	AppUserID             string    `json:"app_user_id"`
}

// Price of a product. A changed amount is a new price; running subscriptions keep theirs.
type Price struct {
	ID            string `json:"id"`
	Currency      string `json:"currency"`
	AmountMinor   int64  `json:"amount_minor"`
	Interval      string `json:"interval,omitempty"`
	IntervalCount int32  `json:"interval_count"`
	TrialDays     int32  `json:"trial_days"`
}

// ProductResult is the answer to a product upsert.
type ProductResult struct {
	ID         string  `json:"id"`
	Identifier string  `json:"identifier"`
	Prices     []Price `json:"prices"`
	// RequiresEntitlement is the entitlement a buyer must hold, empty if everybody may buy.
	RequiresEntitlement string `json:"requires_entitlement"`
}

// EntitlementResult is the answer to an entitlement upsert.
type EntitlementResult struct {
	ID         string          `json:"id"`
	Identifier string          `json:"identifier"`
	Kind       EntitlementKind `json:"kind"`
}

// IdentifiedResult is the answer to an offering upsert.
type IdentifiedResult struct {
	ID         string `json:"id"`
	Identifier string `json:"identifier"`
}

// DiscountResult is the answer to a discount upsert.
type DiscountResult struct {
	ID   string `json:"id"`
	Code string `json:"code"`
}

// MappingResult is a price linked to a provider product.
type MappingResult struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

// Done is the answer of calls that only confirm.
type Done struct {
	Archived bool `json:"archived,omitempty"`
	Deleted  bool `json:"deleted,omitempty"`
	Queued   bool `json:"queued,omitempty"`
	Enabled  bool `json:"enabled,omitempty"`
}

// ImportResult counts imported prices.
type ImportResult struct {
	Imported int64 `json:"imported"`
}

// ProductEntitlement as listed with a product.
type ProductEntitlement struct {
	Identifier     string          `json:"identifier"`
	DisplayName    string          `json:"display_name"`
	Kind           EntitlementKind `json:"kind"`
	Credits        int64           `json:"credits"`
	CreditPolicy   CreditPolicy    `json:"credit_policy"`
	CreditInterval CreditInterval  `json:"credit_interval"`
}

// ProductListItem is a product with its prices and sync state.
type ProductListItem struct {
	ID           string               `json:"uuid"`
	Identifier   string               `json:"identifier"`
	Name         string               `json:"name"`
	Description  string               `json:"description"`
	Kind         ProductKind          `json:"kind"`
	ImageURL     string               `json:"image_url"`
	TaxCategory  string               `json:"tax_category"`
	Status       string               `json:"status"`
	Metadata     json.RawMessage      `json:"metadata"`
	CreatedAt    time.Time            `json:"created_at"`
	Entitlements []ProductEntitlement `json:"entitlements"`
	Prices       []PriceListItem      `json:"prices"`
	// RequiresEntitlement is the entitlement a buyer must hold, empty if everybody may buy.
	RequiresEntitlement string `json:"requires_entitlement"`
}

// PriceListItem is a price with its state at every provider.
type PriceListItem struct {
	ID            string      `json:"uuid"`
	Nickname      string      `json:"nickname"`
	Currency      string      `json:"currency"`
	AmountMinor   int64       `json:"amount_minor"`
	Interval      string      `json:"interval"`
	IntervalCount int32       `json:"interval_count"`
	TrialDays     int32       `json:"trial_days"`
	Status        string      `json:"status"`
	Sync          []PriceSync `json:"sync"`
}

// PriceSync is the state of one price at one provider.
type PriceSync struct {
	ID                string     `json:"uuid"`
	Provider          Provider   `json:"provider"`
	Status            string     `json:"status"`
	ExternalProductID string     `json:"external_product_id"`
	ExternalPriceID   string     `json:"external_price_id"`
	LastError         string     `json:"last_error"`
	LastSyncedAt      *time.Time `json:"last_synced_at"`
	Attempts          int32      `json:"attempts"`
}

// OfferingPackage is one price shown in an offering.
type OfferingPackage struct {
	Identifier        string `json:"identifier"`
	PriceID           string `json:"price_uuid"`
	ProductName       string `json:"product_name"`
	ProductIdentifier string `json:"product_identifier"`
	Currency          string `json:"currency"`
	AmountMinor       int64  `json:"amount_minor"`
	Interval          string `json:"interval"`
	IntervalCount     int32  `json:"interval_count"`
	TrialDays         int32  `json:"trial_days"`
}

// OfferingListItem is an offering with its packages.
type OfferingListItem struct {
	ID         string            `json:"uuid"`
	Identifier string            `json:"identifier"`
	Name       string            `json:"name"`
	IsDefault  bool              `json:"is_default"`
	Metadata   json.RawMessage   `json:"metadata"`
	CreatedAt  time.Time         `json:"created_at"`
	Packages   []OfferingPackage `json:"packages"`
}

// DiscountListItem is a promotion code with its sync state.
type DiscountListItem struct {
	ID                string           `json:"uuid"`
	Code              string           `json:"code"`
	Name              string           `json:"name"`
	DiscountType      DiscountType     `json:"discount_type"`
	PercentBps        *int32           `json:"percent_bps"`
	AmountMinor       *int64           `json:"amount_minor"`
	Currency          *string          `json:"currency"`
	Duration          DiscountDuration `json:"duration"`
	DurationMonths    *int32           `json:"duration_months"`
	MaxRedemptions    *int32           `json:"max_redemptions"`
	TimesRedeemed     int32            `json:"times_redeemed"`
	ExpiresAt         *time.Time       `json:"expires_at"`
	Status            string           `json:"status"`
	CreatedAt         time.Time        `json:"created_at"`
	ProductIdentifier *string          `json:"product_identifier"`
	Sync              json.RawMessage  `json:"sync"`
	MaxPerCustomer    *int32           `json:"max_per_customer"`
	FirstPurchaseOnly bool             `json:"first_purchase_only"`
}

// EndpointListItem is a webhook endpoint, without its secret.
type EndpointListItem struct {
	ID                  string      `json:"uuid"`
	URL                 string      `json:"url"`
	Description         *string     `json:"description"`
	EventTypes          []EventType `json:"event_types"`
	SecretHint          string      `json:"secret_hint"`
	Status              string      `json:"status"`
	ConsecutiveFailures int32       `json:"consecutive_failures"`
	LastSuccessAt       *time.Time  `json:"last_success_at"`
	LastFailureAt       *time.Time  `json:"last_failure_at"`
	PreviousValidUntil  *time.Time  `json:"previous_valid_until"`
	CreatedAt           time.Time   `json:"created_at"`
}

// Delivery is one attempt to hand an event to an endpoint.
type Delivery struct {
	ID            string     `json:"uuid"`
	EndpointID    string     `json:"endpoint_uuid"`
	URL           string     `json:"url"`
	Status        string     `json:"status"`
	Attempts      int32      `json:"attempts"`
	HTTPStatus    *int32     `json:"http_status"`
	Error         *string    `json:"error"`
	Response      *string    `json:"response"`
	DurationMS    *int64     `json:"duration_ms"`
	NextAttemptAt *time.Time `json:"next_attempt_at"`
	DeliveredAt   *time.Time `json:"delivered_at"`
}

// EventListItem is a sent event with its deliveries.
type EventListItem struct {
	ID               string          `json:"uuid"`
	EventType        EventType       `json:"event_type"`
	Payload          json.RawMessage `json:"payload"`
	OccurredAt       time.Time       `json:"occurred_at"`
	InboundEventID   string          `json:"inbound_event_uuid"`
	AppUserID        string          `json:"app_user_id"`
	InboundProvider  string          `json:"inbound_provider"`
	InboundEventType string          `json:"inbound_event_type"`
	Deliveries       []Delivery      `json:"deliveries"`
}

// InboundEvent is a webhook a provider sent to Billstrato.
type InboundEvent struct {
	ID              string          `json:"uuid"`
	Provider        Provider        `json:"provider"`
	ExternalEventID string          `json:"external_event_id"`
	EventType       string          `json:"event_type"`
	Payload         json.RawMessage `json:"payload"`
	Status          string          `json:"status"`
	AttemptCount    int32           `json:"attempt_count"`
	LastError       *string         `json:"last_error"`
	IsSimulated     bool            `json:"is_simulated"`
	ReceivedAt      time.Time       `json:"received_at"`
	ProcessedAt     *time.Time      `json:"processed_at"`
	ProducedEvents  int64           `json:"produced_events"`
}

// LegalRequest is a cancellation or withdrawal declaration from a hosted page.
type LegalRequest struct {
	ID                   string     `json:"uuid"`
	Reference            string     `json:"reference"`
	Kind                 string     `json:"kind"`
	DeclarantName        string     `json:"declarant_name"`
	Email                string     `json:"email"`
	ContractReference    *string    `json:"contract_reference"`
	Statement            *string    `json:"statement"`
	DesiredDate          *string    `json:"desired_date"`
	Status               string     `json:"status"`
	ResolutionNote       *string    `json:"resolution_note"`
	ReceivedAt           time.Time  `json:"received_at"`
	ResolvedAt           *time.Time `json:"resolved_at"`
	SubscriptionID       *string    `json:"subscription_uuid"`
	AppUserID            *string    `json:"app_user_id"`
	ProductName          *string    `json:"product_name"`
	SubscriptionProvider *string    `json:"subscription_provider"`
}

// ReferralProgram is the referral setup of a project.
type ReferralProgram struct {
	Enabled               bool    `json:"enabled"`
	ReferrerCredits       *int64  `json:"referrer_credits"`
	RefereeCredits        *int64  `json:"referee_credits"`
	ReferrerDays          *int32  `json:"referrer_days"`
	RefereeDays           *int32  `json:"referee_days"`
	MaxRewardsPerReferrer int32   `json:"max_rewards_per_referrer"`
	Entitlement           *string `json:"entitlement"`
	Attributed            int64   `json:"attributed"`
	Rewarded              int64   `json:"rewarded"`
}

// ProviderConnection is a connected provider, without credentials.
type ProviderConnection struct {
	ID             string          `json:"uuid"`
	Provider       Provider        `json:"provider"`
	Status         string          `json:"status"`
	PublicConfig   json.RawMessage `json:"public_config"`
	WebhookToken   string          `json:"webhook_token"`
	WebhookMode    string          `json:"webhook_mode"`
	LastVerifiedAt *time.Time      `json:"last_verified_at"`
	LastEventAt    *time.Time      `json:"last_event_at"`
	LastError      *string         `json:"last_error"`
	CreatedAt      time.Time       `json:"created_at"`
}

// EntitlementListItem is an entitlement with its usage.
type EntitlementListItem struct {
	ID              string          `json:"uuid"`
	Identifier      string          `json:"identifier"`
	DisplayName     string          `json:"display_name"`
	Description     string          `json:"description"`
	Kind            EntitlementKind `json:"kind"`
	CreatedAt       time.Time       `json:"created_at"`
	ProductCount    int64           `json:"product_count"`
	ActiveCustomers int64           `json:"active_customers"`
}

// EndpointSecret is the signing secret of an endpoint. It is shown once.
type EndpointSecret struct {
	ID                 string     `json:"id"`
	Secret             string     `json:"secret,omitempty"`
	PreviousValidUntil *time.Time `json:"previous_valid_until,omitempty"`
}

// TestDelivery is the answer of the endpoint behind a test event.
type TestDelivery struct {
	Delivered  bool   `json:"delivered"`
	HTTPStatus int    `json:"http_status"`
	DurationMS int64  `json:"duration_ms"`
	Response   string `json:"response"`
	Error      string `json:"error,omitempty"`
}

// Replay says how many deliveries were queued again.
type Replay struct {
	Queued int64 `json:"queued"`
}

// SimulationResult is the customer after a sandbox scenario.
type SimulationResult struct {
	Scenario string       `json:"scenario"`
	Customer CustomerInfo `json:"customer"`
}

// EventType describes one event.
type EventTypeInfo struct {
	Type        EventType `json:"type"`
	Description string    `json:"description"`
}

// EventTypes lists every event type and sandbox scenario.
type EventTypes struct {
	Events          []EventTypeInfo `json:"events"`
	Scenarios       json.RawMessage `json:"scenarios"`
	Example         json.RawMessage `json:"example"`
	SignatureHeader string          `json:"signature_header"`
}

// ProjectContext tells which project and rights a key has.
type ProjectContext struct {
	APIVersion  string      `json:"api_version"`
	Environment Environment `json:"environment"`
	KeyPreset   string      `json:"key_preset"`
	Project     struct {
		ID              string `json:"id"`
		Name            string `json:"name"`
		Slug            string `json:"slug"`
		Kind            string `json:"kind"`
		DefaultCurrency string `json:"default_currency"`
		Country         string `json:"country"`
	} `json:"project"`
	// AIClientsSeePersonalData: the workspace shows names, e-mail addresses and the like to its AI clients.
	AIClientsSeePersonalData bool `json:"ai_clients_see_personal_data"`
	// Tax is the VAT that checkouts and receipts carry. Nil: the server does not say.
	Tax *TaxInfo `json:"tax"`
}

// TaxInfo is the VAT of a project's checkouts.
type TaxInfo struct {
	// Behavior: "inclusive" (prices hold the VAT) or "exclusive" (it comes on top).
	Behavior string `json:"behavior"`
	// Rates in basis points: 1900 is 19 %. 0 charges none.
	RateBps        int32 `json:"rate_bps"`
	ReducedRateBps int32 `json:"reduced_rate_bps"`
	// Automatic: Stripe Tax works out the VAT.
	Automatic bool `json:"automatic"`
	// NoteDe and NoteEn go next to a price, e.g. "inkl. MwSt." or "Endpreis".
	NoteDe string `json:"note_de"`
	NoteEn string `json:"note_en"`
}

// Charged tells whether checkouts can carry VAT at all.
func (t TaxInfo) Charged() bool {
	return t.Automatic || t.RateBps > 0 || t.ReducedRateBps > 0
}

// SetupStatus counts what a project has set up.
type SetupStatus struct {
	Providers         int64 `json:"providers"`
	Products          int64 `json:"products"`
	Entitlements      int64 `json:"entitlements"`
	Offerings         int64 `json:"offerings"`
	Webhooks          int64 `json:"webhooks"`
	APIKeys           int64 `json:"api_keys"`
	Events            int64 `json:"events"`
	OpenLegalRequests int64 `json:"open_legal_requests"`
}

// RevenueOverview is revenue per currency over a period.
type RevenueOverview struct {
	Currency                string `json:"currency"`
	MRRMinor                int64  `json:"mrr_minor"`
	NetRevenueMinor         int64  `json:"net_revenue_minor"`
	PreviousNetRevenueMinor int64  `json:"previous_net_revenue_minor"`
	RefundedMinor           int64  `json:"refunded_minor"`
	Charges                 int64  `json:"charges"`
}

// RevenuePoint is net revenue of one day and provider.
type RevenuePoint struct {
	Day          string   `json:"day"`
	Currency     string   `json:"currency"`
	Provider     Provider `json:"provider"`
	AmountMinor  int64    `json:"amount_minor"`
	Transactions int64    `json:"transactions"`
}

// SubscriptionStats counts subscriptions by state.
type SubscriptionStats struct {
	Active        int64 `json:"active"`
	Trialing      int64 `json:"trialing"`
	AtRisk        int64 `json:"at_risk"`
	Paused        int64 `json:"paused"`
	SetToCancel   int64 `json:"set_to_cancel"`
	Churned       int64 `json:"churned"`
	Started       int64 `json:"started"`
	ActiveAtStart int64 `json:"active_at_start"`
	FamilyShared  int64 `json:"family_shared"`
}

// ProviderRevenue is revenue of one provider.
type ProviderRevenue struct {
	Provider     Provider `json:"provider"`
	Currency     string   `json:"currency"`
	AmountMinor  int64    `json:"amount_minor"`
	Transactions int64    `json:"transactions"`
}

// PaymentMethodRevenue is what buyers paid with one method in one currency.
type PaymentMethodRevenue struct {
	PaymentMethod string `json:"payment_method"` // empty if the provider named none
	Currency      string `json:"currency"`
	AmountMinor   int64  `json:"amount_minor"`
	Payments      int64  `json:"payments"`
}

// TopProduct is one of the five products with the highest net revenue per currency.
type TopProduct struct {
	ProductName string `json:"product_name"` // empty for purchases no product is mapped to
	Currency    string `json:"currency"`
	AmountMinor int64  `json:"amount_minor"`
	Payments    int64  `json:"payments"`
}

// TopCustomer is one of the five customers with the highest net revenue per currency.
type TopCustomer struct {
	AppUserID   string `json:"app_user_id"`
	Email       string `json:"email"`
	Currency    string `json:"currency"`
	AmountMinor int64  `json:"amount_minor"`
	Payments    int64  `json:"payments"`
	Providers   string `json:"providers"` // comma separated
}

// AttributionResult tells whether a referral was recorded.
type AttributionResult struct {
	Attributed bool   `json:"attributed"`
	Reason     string `json:"reason,omitempty"`
}
