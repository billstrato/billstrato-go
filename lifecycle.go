package billstrato

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"time"
)

// --- Product changes and price migrations ---------------------------------------

// OwnersPolicy says what happens to people who already own a product when its
// entitlements change.
type OwnersPolicy string

// What existing owners get after an entitlement change.
const (
	// OwnersApplyNow moves every owner to the new list at once (the default).
	OwnersApplyNow OwnersPolicy = "apply_now"
	// OwnersAtRenewal moves subscribers at their next renewal; lifetime buyers keep what they bought.
	OwnersAtRenewal OwnersPolicy = "at_renewal"
	// OwnersKeep grandfathers everyone: only new buyers get the new list.
	OwnersKeep OwnersPolicy = "keep"
)

// ProductOwners counts who owns a product, before you change it.
type ProductOwners struct {
	Product        string         `json:"product"`
	Subscribers    int64          `json:"subscribers"`
	LifetimeBuyers int64          `json:"lifetime_buyers"`
	Policies       []OwnersPolicy `json:"policies"`
}

// Owners counts the subscribers and lifetime buyers of a product.
func (s *ProductsService) Owners(ctx context.Context, identifier string, opts ...RequestOption) (*ProductOwners, error) {
	var out ProductOwners
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/catalog/products/owners", query: url.Values{"identifier": {identifier}}}, &out, opts)
	return &out, err
}

// PricesService moves existing subscribers to another price.
type PricesService struct{ c *Client }

// MigrationMode says whether customers must agree.
type MigrationMode string

// Price migration modes.
const (
	// MigrationNotify informs customers; the new price applies on the date. Not allowed for increases.
	MigrationNotify MigrationMode = "notify"
	// MigrationOptIn asks every customer; without a yes the subscription ends with the paid period.
	MigrationOptIn MigrationMode = "opt_in"
)

// MigrateParams moves the subscribers of one price to another of the same
// currency and period, with at least 30 days notice.
type MigrateParams struct {
	FromPriceID string        `json:"from_price_uuid"`
	ToPriceID   string        `json:"to_price_uuid"`
	Mode        MigrationMode `json:"mode,omitempty"`
	EffectiveAt time.Time     `json:"effective_at"`
	Note        string        `json:"note,omitempty"`
}

// PriceMigrationResult is the answer to Migrate. Stores holds instructions
// for App Store and Google Play subscribers, where the store asks the customer.
type PriceMigrationResult struct {
	ID            string            `json:"id"`
	Mode          MigrationMode     `json:"mode"`
	EffectiveAt   time.Time         `json:"effective_at"`
	Subscriptions map[string]int64  `json:"subscriptions"`
	Stores        map[string]string `json:"stores,omitempty"`
	// SkippedReasons says why skipped subscriptions are left alone:
	// "change_scheduled" when the customer scheduled another plan.
	SkippedReasons map[string]int64 `json:"skipped_reasons,omitempty"`
}

// Migrate schedules the move. Each affected subscription gets a
// subscription.price_change_scheduled event (with consent_url for opt_in).
func (s *PricesService) Migrate(ctx context.Context, p MigrateParams, opts ...RequestOption) (*PriceMigrationResult, error) {
	var out PriceMigrationResult
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/catalog/prices/migrate", body: p}, &out, opts)
	return &out, err
}

// PriceMigration is one scheduled or finished migration.
type PriceMigration struct {
	ID          string           `json:"uuid"`
	FromPriceID string           `json:"from_price_uuid"`
	ToPriceID   string           `json:"to_price_uuid"`
	Mode        MigrationMode    `json:"mode"`
	EffectiveAt time.Time        `json:"effective_at"`
	Status      string           `json:"status"`
	Note        string           `json:"note"`
	CreatedAt   time.Time        `json:"created_at"`
	Counts      map[string]int64 `json:"counts"`
	// SkippedReasons counts the skipped subscriptions by reason (change_scheduled).
	SkippedReasons map[string]int64 `json:"skipped_reasons,omitempty"`
}

// Migrations lists the price migrations of the project.
func (s *PricesService) Migrations(ctx context.Context, opts ...RequestOption) ([]PriceMigration, error) {
	var out struct {
		Migrations []PriceMigration `json:"migrations"`
	}
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/catalog/prices/migrations"}, &out, opts)
	return out.Migrations, err
}

// CancelMigration stops a migration that has not run yet. Store migrations
// already handed to Google or Apple are not undone.
func (s *PricesService) CancelMigration(ctx context.Context, migrationID string, opts ...RequestOption) error {
	return s.c.do(ctx, call{method: http.MethodPost, path: "/catalog/prices/migrations/cancel", body: map[string]string{"migration_uuid": migrationID}}, nil, opts)
}

// PriceChangeDecision is the state after a customer answered.
type PriceChangeDecision struct {
	Status      string     `json:"status"` // accepted, declined, or the unchanged state
	EffectiveAt *time.Time `json:"effective_at,omitempty"`
}

// DecidePriceChange records the customer's answer to an opt-in price increase
// that you collected in your own app. A no ends the subscription with the paid period.
func (s *SubscriptionsService) DecidePriceChange(ctx context.Context, subscriptionID string, accept bool, opts ...RequestOption) (*PriceChangeDecision, error) {
	var out PriceChangeDecision
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/subscriptions/price_change/decide", body: map[string]any{"subscription_uuid": subscriptionID, "accept": accept}}, &out, opts)
	return &out, err
}

// --- Imports ------------------------------------------------------------------------

// ImportsService moves existing customers and purchases into Billstrato.
type ImportsService struct{ c *Client }

// ImportSource names where the data comes from.
type ImportSource string

// Import sources.
const (
	ImportRevenueCatCSV ImportSource = "revenuecat_csv"
	ImportRevenueCatAPI ImportSource = "revenuecat_api"
	ImportStripe        ImportSource = "stripe"
	ImportAppStore      ImportSource = "app_store"
	ImportPlayStore     ImportSource = "play_store"
	ImportCSV           ImportSource = "csv"
)

// ImportParams starts an import job. Run it with DryRun first.
type ImportParams struct {
	Source ImportSource `json:"source"`
	DryRun bool         `json:"dry_run,omitempty"`
	// SendEvents delivers webhooks for imported purchases (off by default).
	SendEvents bool `json:"send_events,omitempty"`
	// CSV is the file content for revenuecat_csv and csv.
	CSV string `json:"csv,omitempty"`
	// IDs are original transaction ids (app_store) or purchase tokens (play_store, "product_id:token" for one-time products).
	IDs []string `json:"ids,omitempty"`
	// Options are source specific, e.g. {"project_id": "…"} for revenuecat_api or {"match": "metadata:user_id"} for stripe.
	Options json.RawMessage `json:"options,omitempty"`
	// APIKey is the RevenueCat secret key for revenuecat_api. It is sealed for the run and wiped afterwards.
	APIKey string `json:"api_key,omitempty"`
}

// ImportJob is the state of an import.
type ImportJob struct {
	ID         string           `json:"id"`
	Source     ImportSource     `json:"source"`
	Status     string           `json:"status"`
	DryRun     bool             `json:"dry_run"`
	SendEvents bool             `json:"send_events"`
	Position   int64            `json:"position"`
	Total      int64            `json:"total"`
	Counts     map[string]int64 `json:"counts"`
	LastError  string           `json:"last_error"`
	CreatedAt  time.Time        `json:"created_at"`
	FinishedAt *time.Time       `json:"finished_at"`
	// Report lists the outcome per row (Get only).
	Report json.RawMessage `json:"report,omitempty"`
}

// Start queues an import. The worker runs it; poll Get for progress.
func (s *ImportsService) Start(ctx context.Context, p ImportParams, opts ...RequestOption) (*ImportJob, error) {
	var out ImportJob
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/imports/start", body: p, unsafe: true}, &out, opts)
	return &out, err
}

// Get returns one import with its row report.
func (s *ImportsService) Get(ctx context.Context, importID string, opts ...RequestOption) (*ImportJob, error) {
	var out ImportJob
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/imports/get", query: url.Values{"import_id": {importID}}}, &out, opts)
	return &out, err
}

// List returns the imports of the project, newest first.
func (s *ImportsService) List(ctx context.Context, opts ...RequestOption) ([]ImportJob, error) {
	var out []ImportJob
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/imports/list"}, &out, opts)
	return out, err
}

// Cancel stops a running import. Rows done so far stay.
func (s *ImportsService) Cancel(ctx context.Context, importID string, opts ...RequestOption) (*ImportJob, error) {
	var out ImportJob
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/imports/cancel", body: map[string]string{"import_id": importID}}, &out, opts)
	return &out, err
}

// --- Reports and bookkeeping ----------------------------------------------------------

// Report is the revenue report in the project's reporting currency and time zone.
// Series, ByProvider and Cohorts stay raw: their shape follows the console charts.
type Report struct {
	Currency              string          `json:"currency"`
	TimeZone              string          `json:"time_zone"`
	Days                  int             `json:"days"`
	From                  string          `json:"from"`
	To                    string          `json:"to"`
	RevenueMinor          int64           `json:"revenue_minor"`
	PreviousRevenueMinor  int64           `json:"previous_revenue_minor"`
	TaxMinor              int64           `json:"tax_minor"`
	NetOfTaxMinor         int64           `json:"net_of_tax_minor"`
	ProviderFeesMinor     int64           `json:"provider_fees_minor"`
	RefundsMinor          int64           `json:"refunds_minor"`
	RefundRate            float64         `json:"refund_rate"`
	Charges               int64           `json:"charges"`
	MRRMinor              int64           `json:"mrr_minor"`
	MRRAtRiskMinor        int64           `json:"mrr_at_risk_minor"`
	MRRInTrialMinor       int64           `json:"mrr_in_trial_minor"`
	PayingSubscriptions   int64           `json:"paying_subscriptions"`
	TrialingSubscriptions int64           `json:"trialing_subscriptions"`
	ARPUMinor             int64           `json:"arpu_minor"`
	LTVMinor              int64           `json:"ltv_minor"`
	Churn                 ReportChurn     `json:"churn"`
	Trials                ReportTrials    `json:"trials"`
	Series                json.RawMessage `json:"series"`
	ByProvider            json.RawMessage `json:"by_provider"`
	Cohorts               json.RawMessage `json:"cohorts"`
	Unconverted           json.RawMessage `json:"unconverted"`
}

// ReportChurn is logo and revenue churn over the period.
type ReportChurn struct {
	LogosStart      int64   `json:"logos_start"`
	LogosLost       int64   `json:"logos_lost"`
	LogoRate        float64 `json:"logo_rate"`
	MonthlyLogoRate float64 `json:"monthly_logo_rate"`
	MRRStartMinor   int64   `json:"mrr_start_minor"`
	MRRLostMinor    int64   `json:"mrr_lost_minor"`
	RevenueRate     float64 `json:"revenue_rate"`
}

// ReportTrials is trial conversion over the period.
type ReportTrials struct {
	Started        int64   `json:"started"`
	Converted      int64   `json:"converted"`
	Running        int64   `json:"running"`
	ConversionRate float64 `json:"conversion_rate"`
}

// Report returns revenue, MRR, churn, trial conversion and cohorts for the
// last days (1 to 400, default 30).
func (s *AnalyticsService) Report(ctx context.Context, lastDays int, opts ...RequestOption) (*Report, error) {
	var out Report
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/analytics/report", query: days(lastDays)}, &out, opts)
	return &out, err
}

// ExportFormat names a bookings export format.
type ExportFormat string

// Export formats.
const (
	ExportCSV ExportFormat = "csv"
	// ExportDATEV is a DATEV Buchungsstapel. The chart of accounts (SKR03 or
	// SKR04), consultant and client number come from the project's bookkeeping settings.
	ExportDATEV ExportFormat = "datev"
)

// BookingsExport is a bookkeeping file. Use Bytes for the file content.
type BookingsExport struct {
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	// Encoding is "utf-8", or "latin1-bytes" for DATEV (each rune of Content is one byte).
	Encoding  string `json:"encoding"`
	Content   string `json:"content"`
	Rows      int    `json:"rows"`
	Truncated bool   `json:"truncated"`
}

// Bytes returns the file exactly as it should be written to disk.
func (e *BookingsExport) Bytes() []byte {
	if e.Encoding != "latin1-bytes" {
		return []byte(e.Content)
	}
	out := make([]byte, 0, len(e.Content))
	for _, r := range e.Content {
		out = append(out, byte(r))
	}
	return out
}

// ExportParams chooses the period (days as YYYY-MM-DD, at most a year) and format.
type ExportParams struct {
	From   string
	To     string
	Format ExportFormat
}

// ExportBookings returns the transactions of a period as CSV or a DATEV
// Buchungsstapel for your tax advisor.
func (s *AnalyticsService) ExportBookings(ctx context.Context, p ExportParams, opts ...RequestOption) (*BookingsExport, error) {
	if p.Format == "" {
		p.Format = ExportCSV
	}
	var out BookingsExport
	q := url.Values{"from": {p.From}, "to": {p.To}, "format": {string(p.Format)}}
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/analytics/export", query: q}, &out, opts)
	return &out, err
}

// --- Project, providers and health -------------------------------------------------------

// SandboxReset counts what a sandbox reset deleted.
type SandboxReset struct {
	Customers          int64 `json:"customers"`
	Events             int64 `json:"events"`
	Deliveries         int64 `json:"deliveries"`
	InboundEvents      int64 `json:"inbound_events"`
	LegalRequests      int64 `json:"legal_requests"`
	IdempotencyRecords int64 `json:"idempotency_records"`
}

// ResetSandbox deletes every sandbox customer, event and booking of the
// project. Catalog and connections stay. confirm must be the project's slug.
func (s *ProjectService) ResetSandbox(ctx context.Context, confirm string, opts ...RequestOption) (*SandboxReset, error) {
	var out SandboxReset
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/projects/sandbox/reset", body: map[string]string{"confirm": confirm}, unsafe: true}, &out, opts)
	return &out, err
}

// Forwarding is where store notifications are passed on.
type Forwarding struct {
	Provider   Provider `json:"provider"`
	AppID      string   `json:"app_id"`
	ForwardURL string   `json:"forward_url"`
}

// SetForwarding passes every App Store or Google Play notification on to a
// second https URL, unchanged and still signed — for example to RevenueCat
// while you switch. An empty url turns it off. appID picks the app when the
// project has several (empty for the only one).
func (s *ProvidersService) SetForwarding(ctx context.Context, provider Provider, appID, forwardURL string, opts ...RequestOption) (*Forwarding, error) {
	body := map[string]any{"provider": provider}
	if appID != "" {
		body["app_id"] = appID
	}
	if forwardURL != "" {
		body["url"] = forwardURL
	}
	var out Forwarding
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/providers/forwarding", body: body}, &out, opts)
	return &out, err
}

// VerifyApp checks the credentials of one app of a store connection.
func (s *ProvidersService) VerifyApp(ctx context.Context, provider Provider, appID string, opts ...RequestOption) (json.RawMessage, error) {
	var out json.RawMessage
	err := s.c.do(ctx, call{method: http.MethodPost, path: "/providers/verify", body: map[string]any{"provider": provider, "app_id": appID}}, &out, opts)
	return out, err
}

// HealthService reads the API's readiness. It needs no key.
type HealthService struct{ c *Client }

// Readiness is the answer of /health/ready.
type Readiness struct {
	Status string                    `json:"status"` // ok, degraded, down
	Checks map[string]ReadinessCheck `json:"checks"`
}

// ReadinessCheck is one dependency.
type ReadinessCheck struct {
	Status string  `json:"status"`
	Value  float64 `json:"value,omitempty"`
	Unit   string  `json:"unit,omitempty"`
	Detail string  `json:"detail,omitempty"`
}

// Ready checks database, Redis, worker and queues. A "down" API answers 503:
// the method then returns an *Error whose Body holds the same JSON.
func (s *HealthService) Ready(ctx context.Context, opts ...RequestOption) (*Readiness, error) {
	var out Readiness
	err := s.c.do(ctx, call{method: http.MethodGet, path: "/health/ready"}, &out, opts)
	return &out, err
}
