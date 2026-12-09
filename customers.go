package billstrato

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
	"time"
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
	Days        *int32 `json:"days,omitempty"` // nil and no ExpiresAt = until revoked
	// StartsAt schedules the grant: the entitlement unlocks then. nil = now.
	StartsAt *time.Time `json:"starts_at,omitempty"`
	// ExpiresAt ends the grant at a fixed time, instead of Days.
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	Note      string     `json:"note,omitempty"`
}

// Grant gives an entitlement for free. Safe to retry with the same idempotency key.
func (s *CustomersService) Grant(ctx context.Context, p GrantParams, opts ...RequestOption) (*GrantResult, error) {
	var out GrantResult
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/customers/grant", body: p}, &out, opts)
	return &out, err
}

// Grants lists everything a customer was given: grants (with their source and
// status), comps, credit grants and credits that lapse.
func (s *CustomersService) Grants(ctx context.Context, appUserID string, opts ...RequestOption) (*CustomerGrants, error) {
	var out CustomerGrants
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/customers/grants", query: url.Values{"app_user_id": {appUserID}}}, &out, opts)
	return &out, err
}

// GrantUpdateParams changes one manual or referral grant.
type GrantUpdateParams struct {
	GrantID string `json:"grant_uuid"`
	// ExpiresAt sets a new end; a time in the past ends the grant now.
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	// UntilRevoked removes the end. Not together with ExpiresAt.
	UntilRevoked bool    `json:"until_revoked,omitempty"`
	Note         *string `json:"note,omitempty"`
}

// UpdateGrant changes the end or the note of a manual or referral grant.
// Grants from subscriptions, orders and comps answer CodeGrantNotEditable.
func (s *CustomersService) UpdateGrant(ctx context.Context, p GrantUpdateParams, opts ...RequestOption) (*Grant, error) {
	var out Grant
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/customers/grants/update", body: p}, &out, opts)
	return &out, err
}

// RevokeGrant ends one manual or referral grant now. Revoked is false when it
// already was.
func (s *CustomersService) RevokeGrant(ctx context.Context, grantID, reason string, opts ...RequestOption) (*RevokedResult, error) {
	body := map[string]any{"grant_uuid": grantID}
	if reason != "" {
		body["reason"] = reason
	}
	var out RevokedResult
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/customers/grants/revoke", body: body}, &out, opts)
	return &out, err
}

// CompParams gives a catalogue product for free: all its feature entitlements,
// and its credits each period like a subscription. No payment, no fee.
type CompParams struct {
	AppUserID string `json:"app_user_id"`
	// Product is the product identifier. Product or PriceID is required.
	Product string `json:"product,omitempty"`
	// PriceID picks the billing interval for the credit refills.
	PriceID  string     `json:"price_uuid,omitempty"`
	StartsAt *time.Time `json:"starts_at,omitempty"` // nil = now
	// ExpiresAt or Days ends the comp; neither = until revoked.
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	Days      *int32     `json:"days,omitempty"`
	Note      string     `json:"note,omitempty"`
}

// CreateComp gives a product for free. Safe to retry with the same idempotency key.
func (s *CustomersService) CreateComp(ctx context.Context, p CompParams, opts ...RequestOption) (*Comp, error) {
	var out Comp
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/customers/comps/create", body: p}, &out, opts)
	return &out, err
}

// CompUpdateParams changes a comp and all its grants.
type CompUpdateParams struct {
	CompID string `json:"comp_uuid"`
	// ExpiresAt sets a new end; a time in the past ends the comp now.
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	// UntilRevoked removes the end. Not together with ExpiresAt.
	UntilRevoked bool    `json:"until_revoked,omitempty"`
	Note         *string `json:"note,omitempty"`
}

// UpdateComp changes the end or the note of a comp.
func (s *CustomersService) UpdateComp(ctx context.Context, p CompUpdateParams, opts ...RequestOption) (*Comp, error) {
	var out Comp
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/customers/comps/update", body: p}, &out, opts)
	return &out, err
}

// RevokeComp ends all grants of a comp now and stops its refills. Credits
// already booked stay.
func (s *CustomersService) RevokeComp(ctx context.Context, compID, reason string, opts ...RequestOption) (*RevokedResult, error) {
	body := map[string]any{"comp_uuid": compID}
	if reason != "" {
		body["reason"] = reason
	}
	var out RevokedResult
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/customers/comps/revoke", body: body}, &out, opts)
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
	// ExpiresAt lets added credits lapse: what is not spent by then expires.
	// Only for a positive Delta.
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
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

// CreditGrantParams books credits automatically: once or every period.
type CreditGrantParams struct {
	AppUserID   string `json:"app_user_id"`
	Entitlement string `json:"entitlement"` // a credit entitlement
	Amount      int64  `json:"amount"`      // 1 to 10^12
	// Interval is how often it books; empty = once.
	Interval CreditGrantInterval `json:"interval,omitempty"`
	// Mode adds Amount each period (default) or tops the balance up to Amount.
	Mode     CreditGrantMode `json:"mode,omitempty"`
	StartsAt *time.Time      `json:"starts_at,omitempty"` // nil = now
	EndsAt   *time.Time      `json:"ends_at,omitempty"`   // nil = until revoked
	// ExpiresAfter lets each booking lapse: "period" (end of its period) or a
	// length like "30d", "2w", "3m", "1y". Or use ExpiresAt for one fixed time.
	ExpiresAfter string     `json:"expires_after,omitempty"`
	ExpiresAt    *time.Time `json:"expires_at,omitempty"`
	Note         string     `json:"note,omitempty"`
}

// CreateGrant creates a credit grant. Safe to retry with the same idempotency key.
func (s *CreditsService) CreateGrant(ctx context.Context, p CreditGrantParams, opts ...RequestOption) (*CreditGrant, error) {
	var out CreditGrant
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/customers/credit_grants/create", body: p}, &out, opts)
	return &out, err
}

// CreditGrantUpdateParams changes a credit grant from its next booking on.
// Bookings already made keep their amount and expiry.
type CreditGrantUpdateParams struct {
	CreditGrantID string          `json:"credit_grant_uuid"`
	Amount        *int64          `json:"amount,omitempty"`
	Mode          CreditGrantMode `json:"mode,omitempty"`
	// EndsAt stops bookings then; a time in the past stops them now.
	EndsAt *time.Time `json:"ends_at,omitempty"`
	// UntilRevoked removes the end. Not together with EndsAt.
	UntilRevoked bool `json:"until_revoked,omitempty"`
	// ExpiresAfter: "period", a length like "30d", or "none" to remove it.
	ExpiresAfter string     `json:"expires_after,omitempty"`
	ExpiresAt    *time.Time `json:"expires_at,omitempty"`
	Note         *string    `json:"note,omitempty"`
}

// UpdateGrant changes a credit grant.
func (s *CreditsService) UpdateGrant(ctx context.Context, p CreditGrantUpdateParams, opts ...RequestOption) (*CreditGrant, error) {
	var out CreditGrant
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/customers/credit_grants/update", body: p}, &out, opts)
	return &out, err
}

// RevokeGrant stops further bookings of a credit grant. Credits already booked
// stay and lapse as booked.
func (s *CreditsService) RevokeGrant(ctx context.Context, creditGrantID, reason string, opts ...RequestOption) (*RevokedResult, error) {
	body := map[string]any{"credit_grant_uuid": creditGrantID}
	if reason != "" {
		body["reason"] = reason
	}
	var out RevokedResult
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/customers/credit_grants/revoke", body: body}, &out, opts)
	return &out, err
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
