package billstrato

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
)

// CustomersService reads and changes customers. Customers are identified by
// your own user id (app_user_id); unknown ids are created on first use.
type CustomersService struct{ c *Client }

// Info returns what a customer owns: entitlements, credits, subscriptions, orders.
func (s *CustomersService) Info(ctx context.Context, appUserID string, opts ...RequestOption) (*CustomerInfo, error) {
	var out CustomerInfo
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/customers/info", query: url.Values{"app_user_id": {appUserID}}}, &out, opts)
	return &out, err
}

// HasEntitlement is a shortcut for Info(…).HasEntitlement(identifier).
func (s *CustomersService) HasEntitlement(ctx context.Context, appUserID, identifier string) (bool, error) {
	info, err := s.Info(ctx, appUserID)
	if IsCode(err, CodeCustomerNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return info.HasEntitlement(identifier), nil
}

// CustomerParams creates or updates a customer.
type CustomerParams struct {
	AppUserID   string          `json:"app_user_id"`
	Email       string          `json:"email,omitempty"`
	DisplayName string          `json:"display_name,omitempty"`
	Country     string          `json:"country,omitempty"` // ISO 3166-1 alpha-2
	Locale      string          `json:"locale,omitempty"`  // e.g. de-DE
	Attributes  json.RawMessage `json:"attributes,omitempty"`
}

// Upsert creates or updates a customer.
func (s *CustomersService) Upsert(ctx context.Context, p CustomerParams, opts ...RequestOption) (*CustomerInfo, error) {
	var out CustomerInfo
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/customers/upsert", body: p}, &out, opts)
	return &out, err
}

// Session creates a customer token for a browser or app. ttlMinutes 0 uses the default.
func (s *CustomersService) Session(ctx context.Context, appUserID string, ttlMinutes int32, opts ...RequestOption) (*Session, error) {
	body := map[string]any{"app_user_id": appUserID}
	if ttlMinutes > 0 {
		body["ttl_minutes"] = ttlMinutes
	}
	var out Session
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/customers/session", body: body}, &out, opts)
	return &out, err
}

// GrantParams gives an entitlement for free, for support cases and promotions.
type GrantParams struct {
	AppUserID   string `json:"app_user_id"`
	Entitlement string `json:"entitlement"`
	Days        *int32 `json:"days,omitempty"` // nil = forever
	Note        string `json:"note,omitempty"`
}

// Grant gives an entitlement for free. Safe to retry with the same idempotency key.
func (s *CustomersService) Grant(ctx context.Context, p GrantParams, opts ...RequestOption) (*GrantResult, error) {
	var out GrantResult
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/customers/grant", body: p}, &out, opts)
	return &out, err
}

// Revoke ends the manual grants of an entitlement. Purchases are not touched.
func (s *CustomersService) Revoke(ctx context.Context, appUserID, entitlement, reason string, opts ...RequestOption) (*RevokeResult, error) {
	body := map[string]any{"app_user_id": appUserID, "entitlement": entitlement}
	if reason != "" {
		body["reason"] = reason
	}
	var out RevokeResult
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/customers/revoke", body: body}, &out, opts)
	return &out, err
}

// Alias merges an anonymous customer into an account after sign-in.
func (s *CustomersService) Alias(ctx context.Context, fromAppUserID, toAppUserID string, opts ...RequestOption) (*AliasResult, error) {
	var out AliasResult
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/customers/alias", body: map[string]string{"from_app_user_id": fromAppUserID, "to_app_user_id": toAppUserID}}, &out, opts)
	return &out, err
}

// Export returns everything stored about a customer (GDPR Art. 15 and 20) as JSON.
func (s *CustomersService) Export(ctx context.Context, appUserID string, opts ...RequestOption) (json.RawMessage, error) {
	var out json.RawMessage
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/customers/export", query: url.Values{"app_user_id": {appUserID}}}, &out, opts)
	return out, err
}

// Erase removes the personal data of a customer (GDPR Art. 17). Renewals are
// stopped at the provider first. While an App Store subscription renews the
// API refuses with CodeActiveStoreSubscription; force erases anyway.
func (s *CustomersService) Erase(ctx context.Context, appUserID string, force bool, opts ...RequestOption) (*EraseResult, error) {
	body := map[string]any{"app_user_id": appUserID}
	if force {
		body["force"] = true
	}
	var out EraseResult
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/customers/erase", body: body}, &out, opts)
	return &out, err
}

// CustomerListParams filters the customer list.
type CustomerListParams struct {
	Page
	Search string // app user id, e-mail or name
}

// List returns one page of customers, most recently seen first.
func (s *CustomersService) List(ctx context.Context, p CustomerListParams, opts ...RequestOption) ([]CustomerListItem, error) {
	q := p.Page.query(nil)
	setOpt(q, "search", p.Search)
	var out []CustomerListItem
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/console_customers/list", query: q}, &out, opts)
	return out, err
}

// All walks every customer that matches.
func (s *CustomersService) All(ctx context.Context, p CustomerListParams) iter.Seq2[CustomerListItem, error] {
	return all(ctx, p.Limit, func(ctx context.Context, pg Page) ([]CustomerListItem, error) {
		p.Page = pg
		return s.List(ctx, p)
	})
}

// Count returns the number of customers.
func (s *CustomersService) Count(ctx context.Context, opts ...RequestOption) (*CustomerCount, error) {
	var out CustomerCount
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/console_customers/count"}, &out, opts)
	return &out, err
}

// CreditsService books credits. Only your server knows what was used, so
// bookings happen here, each with its own key: a retry counts once and a
// balance never drops below zero.
type CreditsService struct{ c *Client }

// CreditParams is one booking.
type CreditParams struct {
	AppUserID   string `json:"app_user_id"`
	Entitlement string `json:"entitlement"`
	// Delta adds (positive) or consumes (negative) credits.
	Delta int64 `json:"delta"`
	// Key makes the booking count once, e.g. the id of the generated image. Required.
	Key  string `json:"idempotency_key_body"`
	Note string `json:"note,omitempty"`
}

// Adjust books a delta. Consuming more than the balance fails with ErrInsufficientCredits.
func (s *CreditsService) Adjust(ctx context.Context, p CreditParams, opts ...RequestOption) (*CreditBalance, error) {
	var out CreditBalance
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/customers/credits", body: p}, &out, opts)
	return &out, err
}

// Consume takes amount credits (a positive number) for the use identified by key.
func (s *CreditsService) Consume(ctx context.Context, appUserID, entitlement string, amount int64, key, note string, opts ...RequestOption) (*CreditBalance, error) {
	return s.Adjust(ctx, CreditParams{AppUserID: appUserID, Entitlement: entitlement, Delta: -abs(amount), Key: key, Note: note}, opts...)
}

// Add books amount credits (a positive number), e.g. a bonus or a support credit.
func (s *CreditsService) Add(ctx context.Context, appUserID, entitlement string, amount int64, key, note string, opts ...RequestOption) (*CreditBalance, error) {
	return s.Adjust(ctx, CreditParams{AppUserID: appUserID, Entitlement: entitlement, Delta: abs(amount), Key: key, Note: note}, opts...)
}

// Balance returns the current balance of one credit entitlement.
func (s *CreditsService) Balance(ctx context.Context, appUserID, entitlement string) (int64, error) {
	info, err := s.c.Customers.Info(ctx, appUserID)
	if err != nil {
		return 0, err
	}
	return info.Balance(entitlement), nil
}

func abs(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}
