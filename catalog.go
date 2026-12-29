package billstrato

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
	"time"
)

// CatalogService describes what you sell. Writes are declarative: send them on
// every deploy, unchanged things stay as they are.
type CatalogService struct {
	Products     *ProductsService
	Entitlements *EntitlementsService
	Offerings    *OfferingsService
	Discounts    *DiscountsService
	StoreOffers  *StoreOffersService
	Prices       *PricesService
	c            *Client
}

func newCatalog(c *Client) *CatalogService {
	return &CatalogService{Products: &ProductsService{c}, Entitlements: &EntitlementsService{c}, Offerings: &OfferingsService{c}, Discounts: &DiscountsService{c}, StoreOffers: &StoreOffersService{c}, Prices: &PricesService{c}, c: c}
}

// MappingParams links a Billstrato price to a product that already exists at a provider.
type MappingParams struct {
	PriceID           string   `json:"price_uuid"`
	Provider          Provider `json:"provider"`
	ExternalProductID string   `json:"external_product_id"`
	ExternalPriceID   string   `json:"external_price_id,omitempty"`
}

// SetMapping links a price to a provider product, e.g. an App Store product id.
func (s *CatalogService) SetMapping(ctx context.Context, p MappingParams, opts ...RequestOption) (*MappingResult, error) {
	var out MappingResult
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/catalog/mappings/set", body: p}, &out, opts)
	return &out, err
}

// RetrySync tries failed provider syncs again.
func (s *CatalogService) RetrySync(ctx context.Context, opts ...RequestOption) error {
	return s.c.do(ctx, call{method: http.MethodPost, path: "/catalog/sync/retry", body: map[string]any{}}, nil, opts)
}

// PreviewImport lists products that exist at a provider.
func (s *CatalogService) PreviewImport(ctx context.Context, provider Provider, opts ...RequestOption) (json.RawMessage, error) {
	var out json.RawMessage
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/catalog/import/preview", query: url.Values{"provider": {string(provider)}}}, &out, opts)
	return out, err
}

// Import imports the selected provider prices into the catalog.
func (s *CatalogService) Import(ctx context.Context, provider Provider, externalPriceIDs []string, opts ...RequestOption) (*ImportResult, error) {
	var out ImportResult
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/catalog/import", body: map[string]any{"provider": provider, "external_price_ids": externalPriceIDs}}, &out, opts)
	return &out, err
}

// ProductsService manages products and their prices.
type ProductsService struct{ c *Client }

// PriceParams is one price of a product.
type PriceParams struct {
	Currency      string `json:"currency"`
	AmountMinor   int64  `json:"amount_minor"`
	Interval      string `json:"interval,omitempty"`       // day, week, month, year; empty for one-time
	IntervalCount int32  `json:"interval_count,omitempty"` // default 1
	TrialDays     int32  `json:"trial_days,omitempty"`
	Nickname      string `json:"nickname,omitempty"`
}

// ProductEntitlementParams says what a product unlocks.
type ProductEntitlementParams struct {
	Identifier     string         `json:"identifier"`
	Credits        int64          `json:"credits,omitempty"`
	CreditPolicy   CreditPolicy   `json:"credit_policy,omitempty"`
	CreditInterval CreditInterval `json:"credit_interval,omitempty"`
}

// ProductParams creates or updates a product. The given prices become the
// active ones: a changed amount is a new price and running subscriptions keep theirs.
type ProductParams struct {
	Identifier   string                     `json:"identifier"`
	Name         string                     `json:"name"`
	Kind         ProductKind                `json:"kind"`
	Description  string                     `json:"description,omitempty"`
	ImageURL     string                     `json:"image_url,omitempty"` // https only
	TaxCategory  string                     `json:"tax_category,omitempty"`
	Entitlements []ProductEntitlementParams `json:"entitlements,omitempty"`
	Prices       []PriceParams              `json:"prices,omitempty"`
	Metadata     json.RawMessage            `json:"metadata,omitempty"`
	// ExistingOwners decides what owners get when Entitlements change (default OwnersApplyNow).
	ExistingOwners OwnersPolicy `json:"existing_owners,omitempty"`
	// Notify emits customer.product_changed for every affected owner.
	Notify bool `json:"notify,omitempty"`
	// RemoveFromLifetime also takes removed entitlements from one-time buyers. Off by default.
	RemoveFromLifetime bool `json:"remove_from_lifetime,omitempty"`
	// RequiresEntitlement lets only customers who hold this entitlement buy the
	// product, e.g. String("pro") for a credit top-up; others get
	// ErrEntitlementRequiredToBuy at the checkout. nil keeps the current rule,
	// String("") removes it.
	RequiresEntitlement *string `json:"requires_entitlement,omitempty"`
}

// Upsert creates or updates a product and mirrors it to every connected provider.
func (s *ProductsService) Upsert(ctx context.Context, p ProductParams, opts ...RequestOption) (*ProductResult, error) {
	var out ProductResult
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/catalog/products/upsert", body: p}, &out, opts)
	return &out, err
}

// Archive stops selling a product. Owners keep it.
func (s *ProductsService) Archive(ctx context.Context, identifier string, opts ...RequestOption) error {
	return s.c.do(ctx, call{method: http.MethodPost, path: "/catalog/products/archive", body: map[string]string{"identifier": identifier}}, nil, opts)
}

// ProductListParams filters the product list.
type ProductListParams struct {
	Page
	Search string
}

// List returns one page of products with prices and sync state.
func (s *ProductsService) List(ctx context.Context, p ProductListParams, opts ...RequestOption) ([]ProductListItem, error) {
	q := p.Page.query(nil)
	setOpt(q, "search", p.Search)
	var out []ProductListItem
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/console_catalog/products", query: q}, &out, opts)
	return out, err
}

// All walks every product.
func (s *ProductsService) All(ctx context.Context, p ProductListParams) iter.Seq2[ProductListItem, error] {
	return all(ctx, p.Limit, func(ctx context.Context, pg Page) ([]ProductListItem, error) {
		p.Page = pg
		return s.List(ctx, p)
	})
}

// EntitlementsService manages entitlements: what your code checks.
type EntitlementsService struct{ c *Client }

// EntitlementParams creates or updates an entitlement.
type EntitlementParams struct {
	Identifier  string          `json:"identifier"`
	DisplayName string          `json:"display_name"`
	Description string          `json:"description,omitempty"`
	Kind        EntitlementKind `json:"kind,omitempty"` // feature (default) or credits
}

// Upsert creates or updates an entitlement.
func (s *EntitlementsService) Upsert(ctx context.Context, p EntitlementParams, opts ...RequestOption) (*EntitlementResult, error) {
	var out EntitlementResult
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/catalog/entitlements/upsert", body: p}, &out, opts)
	return &out, err
}

// Delete removes an entitlement that no product grants.
func (s *EntitlementsService) Delete(ctx context.Context, identifier string, opts ...RequestOption) error {
	return s.c.do(ctx, call{method: http.MethodPost, path: "/catalog/entitlements/delete", body: map[string]string{"identifier": identifier}}, nil, opts)
}

// List returns every entitlement.
func (s *EntitlementsService) List(ctx context.Context, opts ...RequestOption) ([]EntitlementListItem, error) {
	var out []EntitlementListItem
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/console_catalog/entitlements"}, &out, opts)
	return out, err
}

// OfferingsService manages offerings: the prices a paywall shows.
type OfferingsService struct{ c *Client }

// Package is one price in an offering.
type Package struct {
	Identifier string `json:"identifier"` // e.g. monthly, annual
	PriceID    string `json:"price_uuid"`
}

// OfferingParams creates or updates an offering.
type OfferingParams struct {
	Identifier string          `json:"identifier"`
	Name       string          `json:"name"`
	Packages   []Package       `json:"packages"`
	IsDefault  bool            `json:"is_default,omitempty"`
	Metadata   json.RawMessage `json:"metadata,omitempty"`
}

// Upsert creates or updates an offering. Apps see it on the next paywall load.
func (s *OfferingsService) Upsert(ctx context.Context, p OfferingParams, opts ...RequestOption) (*IdentifiedResult, error) {
	if p.Packages == nil {
		p.Packages = []Package{}
	}
	var out IdentifiedResult
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/catalog/offerings/upsert", body: p}, &out, opts)
	return &out, err
}

// Delete removes an offering.
func (s *OfferingsService) Delete(ctx context.Context, identifier string, opts ...RequestOption) error {
	return s.c.do(ctx, call{method: http.MethodPost, path: "/catalog/offerings/delete", body: map[string]string{"identifier": identifier}}, nil, opts)
}

// List returns every offering with its packages.
func (s *OfferingsService) List(ctx context.Context, opts ...RequestOption) ([]OfferingListItem, error) {
	var out []OfferingListItem
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/console_catalog/offerings"}, &out, opts)
	return out, err
}

// DiscountsService manages promotion codes.
type DiscountsService struct{ c *Client }

// DiscountParams creates or updates a promotion code.
type DiscountParams struct {
	Code              string           `json:"code"`
	Name              string           `json:"name"`
	DiscountType      DiscountType     `json:"discount_type"`
	PercentBps        *int32           `json:"percent_bps,omitempty"`  // 2000 = 20 %
	AmountMinor       *int64           `json:"amount_minor,omitempty"` // with Currency
	Currency          string           `json:"currency,omitempty"`
	Duration          DiscountDuration `json:"duration,omitempty"`
	DurationMonths    *int32           `json:"duration_months,omitempty"`
	ProductIdentifier string           `json:"product_identifier,omitempty"`
	MaxRedemptions    *int32           `json:"max_redemptions,omitempty"`
	ExpiresAt         *time.Time       `json:"expires_at,omitempty"`
	// MaxPerCustomer limits how often one customer uses the code; open
	// checkouts count until they expire.
	MaxPerCustomer *int32 `json:"max_per_customer,omitempty"`
	// FirstPurchaseOnly keeps the code for customers who never paid. On a code
	// for one subscription product, one-time purchases do not count.
	FirstPurchaseOnly bool `json:"first_purchase_only,omitempty"`
}

// Upsert creates or updates a promotion code and mirrors it to providers that support codes.
func (s *DiscountsService) Upsert(ctx context.Context, p DiscountParams, opts ...RequestOption) (*DiscountResult, error) {
	var out DiscountResult
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/catalog/discounts/upsert", body: p}, &out, opts)
	return &out, err
}

// Archive stops a promotion code.
func (s *DiscountsService) Archive(ctx context.Context, code string, opts ...RequestOption) error {
	return s.c.do(ctx, call{method: http.MethodPost, path: "/catalog/discounts/archive", body: map[string]string{"code": code}}, nil, opts)
}

// List returns every promotion code with its sync state.
func (s *DiscountsService) List(ctx context.Context, opts ...RequestOption) ([]DiscountListItem, error) {
	var out []DiscountListItem
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/console_catalog/discounts"}, &out, opts)
	return out, err
}

// StoreOffersService links promotion codes to App Store and Google Play offers.
type StoreOffersService struct{ c *Client }

// StoreOfferParams links a code to a store offer.
type StoreOfferParams struct {
	Code              string         `json:"code"`
	Store             Store          `json:"store"`
	Kind              StoreOfferKind `json:"kind"`
	StoreProductID    string         `json:"store_product_id"`
	OfferID           string         `json:"offer_id,omitempty"`
	BasePlanID        string         `json:"base_plan_id,omitempty"`
	ReferenceName     string         `json:"reference_name,omitempty"`
	CustomCode        string         `json:"custom_code,omitempty"`
	Active            *bool          `json:"active,omitempty"`
	LowWatermark      *int32         `json:"low_watermark,omitempty"`
	BatchSize         *int32         `json:"batch_size,omitempty"`
	BatchValidityDays *int32         `json:"batch_validity_days,omitempty"`
	DailyIssueCap     *int32         `json:"daily_issue_cap,omitempty"`
	QuarterlyBudget   *int32         `json:"quarterly_budget,omitempty"`
}

// Upsert links a promotion code to a store offer.
func (s *StoreOffersService) Upsert(ctx context.Context, p StoreOfferParams, opts ...RequestOption) (json.RawMessage, error) {
	var out json.RawMessage
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/catalog/discounts/store_offers/upsert", body: p}, &out, opts)
	return out, err
}

// Remove stops applying a code in one store.
func (s *StoreOffersService) Remove(ctx context.Context, code string, store Store, opts ...RequestOption) error {
	return s.c.do(ctx, call{method: http.MethodPost, path: "/catalog/discounts/store_offers/remove", body: map[string]any{"code": code, "store": store}}, nil, opts)
}

// List returns store offers with their offer code stock (never the codes).
func (s *StoreOffersService) List(ctx context.Context, opts ...RequestOption) (json.RawMessage, error) {
	var out json.RawMessage
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/catalog/discounts/store_offers"}, &out, opts)
	return out, err
}

// RequestCodes orders one-time-use offer codes from App Store Connect now
// (0 = the configured batch size). Not retried after a network error.
func (s *StoreOffersService) RequestCodes(ctx context.Context, code string, numberOfCodes int32, opts ...RequestOption) (json.RawMessage, error) {
	body := map[string]any{"code": code}
	if numberOfCodes > 0 {
		body["number_of_codes"] = numberOfCodes
	}
	var out json.RawMessage
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/catalog/discounts/store_offers/request_codes", body: body, unsafe: true}, &out, opts)
	return out, err
}

// ImportCodes adds offer codes from the CSV file App Store Connect gives out.
func (s *StoreOffersService) ImportCodes(ctx context.Context, code, csv string, expiresAt time.Time, opts ...RequestOption) (json.RawMessage, error) {
	var out json.RawMessage
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/catalog/discounts/store_offers/import_codes", body: map[string]any{"code": code, "csv": csv, "expires_at": expiresAt.UTC().Format(time.RFC3339)}}, &out, opts)
	return out, err
}
