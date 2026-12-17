package billstrato

import (
	"context"
	"encoding/json"
	"iter"
	"net/http"
	"net/url"
	"strconv"
)

// EndpointsService manages where Billstrato sends events.
type EndpointsService struct{ c *Client }

// EndpointParams creates (ID empty) or updates an endpoint.
type EndpointParams struct {
	ID          string      `json:"endpoint_uuid,omitempty"`
	URL         string      `json:"url"`
	Description string      `json:"description,omitempty"`
	EventTypes  []EventType `json:"event_types,omitempty"` // empty = every event
	Enabled     *bool       `json:"enabled,omitempty"`
}

// Upsert creates or updates an endpoint. A new endpoint's Secret is in this
// answer only: store it to verify signatures.
func (s *EndpointsService) Upsert(ctx context.Context, p EndpointParams, opts ...RequestOption) (*EndpointSecret, error) {
	var out EndpointSecret
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/endpoints/upsert", body: p}, &out, opts)
	return &out, err
}

// Rotate creates a new signing secret. For 24 hours both secrets sign, so you
// can deploy the new one without losing an event.
func (s *EndpointsService) Rotate(ctx context.Context, endpointID string, opts ...RequestOption) (*EndpointSecret, error) {
	var out EndpointSecret
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/endpoints/rotate", body: map[string]string{"endpoint_uuid": endpointID}, unsafe: true}, &out, opts)
	return &out, err
}

// Delete removes an endpoint.
func (s *EndpointsService) Delete(ctx context.Context, endpointID string, opts ...RequestOption) error {
	return s.c.do(ctx, call{method: http.MethodPost, path: "/endpoints/delete", body: map[string]string{"endpoint_uuid": endpointID}}, nil, opts)
}

// Test sends a signed test event now and reports what the endpoint answered.
func (s *EndpointsService) Test(ctx context.Context, endpointID string, opts ...RequestOption) (*TestDelivery, error) {
	var out TestDelivery
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/endpoints/test", body: map[string]string{"endpoint_uuid": endpointID}, unsafe: true}, &out, opts)
	return &out, err
}

// List returns every endpoint, without secrets.
func (s *EndpointsService) List(ctx context.Context, opts ...RequestOption) ([]EndpointListItem, error) {
	var out []EndpointListItem
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/console_webhooks/endpoints"}, &out, opts)
	return out, err
}

// EventsService reads, replays and simulates events.
type EventsService struct{ c *Client }

// Replay sends an event again, to one endpoint or to all. Not retried after a network error.
func (s *EventsService) Replay(ctx context.Context, eventID, endpointID string, opts ...RequestOption) (*Replay, error) {
	body := map[string]string{"event_uuid": eventID}
	if endpointID != "" {
		body["endpoint_uuid"] = endpointID
	}
	var out Replay
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/events/replay", body: body, unsafe: true}, &out, opts)
	return &out, err
}

// Reprocess processes a stored provider webhook again.
func (s *EventsService) Reprocess(ctx context.Context, inboundEventID string, opts ...RequestOption) error {
	return s.c.do(ctx, call{method: http.MethodPost, path: "/events/reprocess", body: map[string]string{"inbound_event_uuid": inboundEventID}}, nil, opts)
}

// SimulateParams plays a scenario. Sandbox keys only.
type SimulateParams struct {
	Scenario          string   `json:"scenario"` // see Types().Scenarios
	AppUserID         string   `json:"app_user_id,omitempty"`
	ProductIdentifier string   `json:"product_identifier,omitempty"`
	Provider          Provider `json:"provider,omitempty"`
}

// Simulate plays a purchase scenario in the sandbox: real events, real webhooks, no money.
func (s *EventsService) Simulate(ctx context.Context, p SimulateParams, opts ...RequestOption) (*SimulationResult, error) {
	var out SimulationResult
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/events/simulate", body: p, unsafe: true}, &out, opts)
	return &out, err
}

// Types lists every event type and sandbox scenario.
func (s *EventsService) Types(ctx context.Context, opts ...RequestOption) (*EventTypes, error) {
	var out EventTypes
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/events/types"}, &out, opts)
	return &out, err
}

// EventListParams filters the event list.
type EventListParams struct {
	Page
	EventType  EventType
	CustomerID string
}

// List returns one page of sent events with their deliveries.
func (s *EventsService) List(ctx context.Context, p EventListParams, opts ...RequestOption) ([]EventListItem, error) {
	q := p.Page.query(nil)
	setOpt(q, "event_type", string(p.EventType))
	setOpt(q, "customer_uuid", p.CustomerID)
	var out []EventListItem
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/console_webhooks/events", query: q}, &out, opts)
	return out, err
}

// All walks every event that matches.
func (s *EventsService) All(ctx context.Context, p EventListParams) iter.Seq2[EventListItem, error] {
	return all(ctx, p.Limit, func(ctx context.Context, pg Page) ([]EventListItem, error) {
		p.Page = pg
		return s.List(ctx, p)
	})
}

// InboundListParams filters provider webhooks.
type InboundListParams struct {
	Page
	Provider Provider
	Status   string
}

// Inbound returns one page of webhooks the providers sent.
func (s *EventsService) Inbound(ctx context.Context, p InboundListParams, opts ...RequestOption) ([]InboundEvent, error) {
	q := p.Page.query(nil)
	setOpt(q, "provider", string(p.Provider))
	setOpt(q, "status", p.Status)
	var out []InboundEvent
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/console_webhooks/inbound", query: q}, &out, opts)
	return out, err
}

// AnalyticsService reads revenue and subscription figures.
type AnalyticsService struct{ c *Client }

func days(d int) url.Values {
	if d <= 0 {
		d = 30
	}
	return url.Values{"days": {strconv.Itoa(d)}}
}

// Overview returns recurring and net revenue per currency over the last days.
func (s *AnalyticsService) Overview(ctx context.Context, lastDays int, opts ...RequestOption) ([]RevenueOverview, error) {
	var out []RevenueOverview
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/console_analytics/overview", query: days(lastDays)}, &out, opts)
	return out, err
}

// Series returns net revenue per day and provider.
func (s *AnalyticsService) Series(ctx context.Context, lastDays int, opts ...RequestOption) ([]RevenuePoint, error) {
	var out []RevenuePoint
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/console_analytics/series", query: days(lastDays)}, &out, opts)
	return out, err
}

// Subscriptions counts active, trialing, at-risk and churned subscriptions.
func (s *AnalyticsService) Subscriptions(ctx context.Context, lastDays int, opts ...RequestOption) (*SubscriptionStats, error) {
	var out SubscriptionStats
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/console_analytics/subscriptions", query: days(lastDays)}, &out, opts)
	return &out, err
}

// Providers returns revenue by provider.
func (s *AnalyticsService) Providers(ctx context.Context, lastDays int, opts ...RequestOption) ([]ProviderRevenue, error) {
	var out []ProviderRevenue
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/console_analytics/providers", query: days(lastDays)}, &out, opts)
	return out, err
}

// PaymentMethods returns what buyers paid with: charges per method and currency.
func (s *AnalyticsService) PaymentMethods(ctx context.Context, lastDays int, opts ...RequestOption) ([]PaymentMethodRevenue, error) {
	var out []PaymentMethodRevenue
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/console_analytics/payment_methods", query: days(lastDays)}, &out, opts)
	return out, err
}

// TopProducts returns the five products with the highest net revenue per currency.
func (s *AnalyticsService) TopProducts(ctx context.Context, lastDays int, opts ...RequestOption) ([]TopProduct, error) {
	var out []TopProduct
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/console_analytics/top_products", query: days(lastDays)}, &out, opts)
	return out, err
}

// TopCustomers returns the five customers with the highest net revenue per
// currency. It names people, so the key must be allowed to read payments.
func (s *AnalyticsService) TopCustomers(ctx context.Context, lastDays int, opts ...RequestOption) ([]TopCustomer, error) {
	var out []TopCustomer
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/console_commerce/top_customers", query: days(lastDays)}, &out, opts)
	return out, err
}

// Usage returns tracked production revenue and the Billstrato fee per month.
func (s *AnalyticsService) Usage(ctx context.Context, opts ...RequestOption) (json.RawMessage, error) {
	var out json.RawMessage
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/console_analytics/usage"}, &out, opts)
	return out, err
}

// ReferralsService runs the referral program.
type ReferralsService struct{ c *Client }

// ReferralProgramParams configures referral rewards.
type ReferralProgramParams struct {
	Enabled               bool   `json:"enabled"`
	Entitlement           string `json:"entitlement,omitempty"`
	ReferrerCredits       *int64 `json:"referrer_credits,omitempty"`
	RefereeCredits        *int64 `json:"referee_credits,omitempty"`
	ReferrerDays          *int32 `json:"referrer_days,omitempty"`
	RefereeDays           *int32 `json:"referee_days,omitempty"`
	MaxRewardsPerReferrer *int32 `json:"max_rewards_per_referrer,omitempty"`
}

// Configure sets the referral rewards.
func (s *ReferralsService) Configure(ctx context.Context, p ReferralProgramParams, opts ...RequestOption) error {
	return s.c.do(ctx, call{method: http.MethodPost, path: "/referrals/program", body: p}, nil, opts)
}

// Program returns the referral setup with its counts.
func (s *ReferralsService) Program(ctx context.Context, opts ...RequestOption) (*ReferralProgram, error) {
	var out []ReferralProgram
	if err := s.c.do(ctx, call{method: http.MethodGet, path: "/console_legal/referral_program"}, &out, opts); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return &ReferralProgram{}, nil
	}
	return &out[0], nil
}

// AttributeParams attributes a customer to a referral code. Pass the raw Google
// Play install referrer as InstallReferrer; Billstrato finds the code in it.
type AttributeParams struct {
	AppUserID       string `json:"app_user_id"`
	ReferralCode    string `json:"referral_code,omitempty"`
	InstallReferrer string `json:"install_referrer,omitempty"`
}

// Attribute records who referred a customer. Organic installs answer Attributed false.
func (s *ReferralsService) Attribute(ctx context.Context, p AttributeParams, opts ...RequestOption) (*AttributionResult, error) {
	var out AttributionResult
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/referrals/attribute", body: p}, &out, opts)
	return &out, err
}

// LegalService handles cancellation (§ 312k BGB) and withdrawal declarations
// from the hosted pages.
type LegalService struct{ c *Client }

// LegalListParams filters declarations.
type LegalListParams struct {
	Page
	Status string // open, executed, rejected
}

// Requests returns one page of declarations.
func (s *LegalService) Requests(ctx context.Context, p LegalListParams, opts ...RequestOption) ([]LegalRequest, error) {
	q := p.Page.query(nil)
	setOpt(q, "status", p.Status)
	var out []LegalRequest
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/console_legal/requests", query: q}, &out, opts)
	return out, err
}

// Resolve executes or rejects a declaration.
func (s *LegalService) Resolve(ctx context.Context, requestID string, action LegalAction, note string, opts ...RequestOption) (json.RawMessage, error) {
	body := map[string]any{"request_uuid": requestID, "action": action}
	if note != "" {
		body["note"] = note
	}
	var out json.RawMessage
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/legal/resolve", body: body}, &out, opts)
	return out, err
}

// ProjectService tells which project a key belongs to.
type ProjectService struct{ c *Client }

// Context returns the project, environment and rights of the key.
func (s *ProjectService) Context(ctx context.Context, opts ...RequestOption) (*ProjectContext, error) {
	var out ProjectContext
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/project/context"}, &out, opts)
	return &out, err
}

// SetupStatus counts what the project has set up.
func (s *ProjectService) SetupStatus(ctx context.Context, opts ...RequestOption) (*SetupStatus, error) {
	var out SetupStatus
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/console_setup/status"}, &out, opts)
	return &out, err
}

// ProvidersService reads provider connections. Connecting happens in the
// console on purpose: credentials never travel through your code.
type ProvidersService struct{ c *Client }

// Catalog lists every supported provider with its capabilities.
func (s *ProvidersService) Catalog(ctx context.Context, opts ...RequestOption) (json.RawMessage, error) {
	var out json.RawMessage
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/providers/catalog"}, &out, opts)
	return out, err
}

// Connections lists the connected providers, without credentials.
func (s *ProvidersService) Connections(ctx context.Context, opts ...RequestOption) ([]ProviderConnection, error) {
	var out []ProviderConnection
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/console_setup/providers"}, &out, opts)
	return out, err
}

// Verify checks the stored credentials of a provider.
func (s *ProvidersService) Verify(ctx context.Context, provider Provider, opts ...RequestOption) (json.RawMessage, error) {
	var out json.RawMessage
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/providers/verify", body: map[string]any{"provider": provider}}, &out, opts)
	return out, err
}
