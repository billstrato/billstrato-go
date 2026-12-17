package billstrato

// Provider is a payment provider or store.
type Provider string

const (
	ProviderAuto      Provider = "auto" // checkout only: the first connected provider that can sell it
	ProviderStripe    Provider = "stripe"
	ProviderPayPal    Provider = "paypal"
	ProviderMollie    Provider = "mollie"
	ProviderKlarna    Provider = "klarna"
	ProviderAppStore  Provider = "app_store"
	ProviderPlayStore Provider = "play_store"
	ProviderManual    Provider = "manual" // grants and sandbox scenarios
)

// SubscriptionStatus is the same for every provider.
type SubscriptionStatus string

const (
	StatusPending     SubscriptionStatus = "pending"
	StatusTrialing    SubscriptionStatus = "trialing"
	StatusActive      SubscriptionStatus = "active"
	StatusGracePeriod SubscriptionStatus = "grace_period"
	StatusPastDue     SubscriptionStatus = "past_due"
	StatusPaused      SubscriptionStatus = "paused"
	StatusExpired     SubscriptionStatus = "expired"
	StatusRevoked     SubscriptionStatus = "revoked"
)

// HasAccess reports whether a subscription in this status unlocks its entitlements.
func (s SubscriptionStatus) HasAccess() bool {
	return s == StatusTrialing || s == StatusActive || s == StatusGracePeriod
}

// ProductKind says how a product is sold.
type ProductKind string

const (
	KindSubscription  ProductKind = "subscription"
	KindConsumable    ProductKind = "consumable"
	KindNonConsumable ProductKind = "non_consumable"
	KindPhysical      ProductKind = "physical"
)

// EntitlementKind is on/off access or a credit balance.
type EntitlementKind string

const (
	EntitlementFeature EntitlementKind = "feature"
	EntitlementCredits EntitlementKind = "credits"
)

// CancelMode says when a cancellation takes effect.
type CancelMode string

const (
	CancelAtPeriodEnd CancelMode = "at_period_end"
	CancelImmediately CancelMode = "immediately"
)

// Effective says when a plan change takes effect.
type Effective string

const (
	EffectiveNow       Effective = "now"
	EffectivePeriodEnd Effective = "period_end"
)

// Proration says how a plan change is charged.
type Proration string

const (
	Prorate     Proration = "prorate"
	ProrateNone Proration = "none"
)

// DiscountType of a promotion code.
type DiscountType string

const (
	DiscountPercentage  DiscountType = "percentage"
	DiscountFixedAmount DiscountType = "fixed_amount"
)

// DiscountDuration says how long a code applies to a subscription.
type DiscountDuration string

const (
	DurationOnce      DiscountDuration = "once"
	DurationRepeating DiscountDuration = "repeating"
	DurationForever   DiscountDuration = "forever"
)

// Store is an app store for store offers.
type Store string

const (
	StoreAppStore  Store = "app_store"
	StorePlayStore Store = "play_store"
)

// StoreOfferKind is how a promotion code works in a store.
type StoreOfferKind string

const (
	OfferCodePool    StoreOfferKind = "offer_code_pool"   // one App Store one-time code per customer
	CustomOfferCode  StoreOfferKind = "custom_offer_code" // one shared App Store code
	PromotionalOffer StoreOfferKind = "promotional_offer" // App Store, current or past subscribers
	DeveloperOffer   StoreOfferKind = "developer_offer"   // Google Play offer on a base plan
)

// LegalAction resolves a cancellation or withdrawal declaration.
type LegalAction string

const (
	LegalExecute LegalAction = "execute"
	LegalReject  LegalAction = "reject"
)

// CreditInterval says how often a subscription books its credits.
type CreditInterval string

const (
	CreditsEveryPeriod CreditInterval = "period" // with each payment
	CreditsEveryMonth  CreditInterval = "month"  // monthly, also on yearly plans
)

// CreditGrantInterval says how often a credit grant books.
type CreditGrantInterval string

const (
	CreditGrantOnce    CreditGrantInterval = "once"
	CreditGrantDaily   CreditGrantInterval = "day"
	CreditGrantWeekly  CreditGrantInterval = "week"
	CreditGrantMonthly CreditGrantInterval = "month"
	CreditGrantYearly  CreditGrantInterval = "year"
)

// CreditGrantMode says how a credit grant books.
type CreditGrantMode string

const (
	CreditGrantAdd   CreditGrantMode = "add"    // adds the amount each period
	CreditGrantTopUp CreditGrantMode = "top_up" // raises the balance to the amount, never lowers it
)

// CreditPolicy says what happens to unused credits at the next booking.
type CreditPolicy string

const (
	CreditsAccumulate CreditPolicy = "accumulate" // a refill adds to the balance (default)
	CreditsReset      CreditPolicy = "reset"      // a refill starts from zero, bought top-ups included
	CreditsResetPlan  CreditPolicy = "reset_plan" // a refill takes back only what is left of the plan's own credits
)
