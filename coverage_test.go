package billstrato

import (
	"context"
	"encoding/json"
	"net/url"
	"os"
	"sort"
	"testing"
	"time"
)

// testdata/routes.json is generated from the API definition
// (sdks/scripts/routes.py). Every route a secret key may call must be reachable
// through this library, and every field the library sends must exist.
func TestEveryRouteIsCoveredAndEveryFieldExists(t *testing.T) {
	raw, err := os.ReadFile("testdata/routes.json")
	if err != nil {
		t.Fatal(err)
	}
	var routes []struct {
		Method string `json:"method"`
		Path   string `json:"path"`
		Fields []struct {
			Name string `json:"name"`
		} `json:"fields"`
	}
	if err := json.Unmarshal(raw, &routes); err != nil {
		t.Fatal(err)
	}
	f, c := newFake(t)
	ctx := context.Background()
	now := time.Now()
	calls := []func(){
		func() { _, _ = c.Customers.Info(ctx, "u") },
		func() {
			_, _ = c.Customers.Upsert(ctx, CustomerParams{AppUserID: "u", Email: "e", DisplayName: "d", Country: "DE", Locale: "de", Attributes: json.RawMessage(`{}`)})
		},
		func() { _, _ = c.Customers.Session(ctx, "u", 10) },
		func() {
			_, _ = c.Customers.Grant(ctx, GrantParams{AppUserID: "u", Entitlement: "e", Days: Int32(1), StartsAt: &now, ExpiresAt: &now, Note: "n"})
		},
		func() { _, _ = c.Customers.Grants(ctx, "u") },
		func() {
			_, _ = c.Customers.UpdateGrant(ctx, GrantUpdateParams{GrantID: "g", ExpiresAt: &now, UntilRevoked: true, Note: String("n")})
		},
		func() { _, _ = c.Customers.RevokeGrant(ctx, "g", "r") },
		func() {
			_, _ = c.Customers.CreateComp(ctx, CompParams{AppUserID: "u", Product: "p", PriceID: "x", StartsAt: &now, ExpiresAt: &now, Days: Int32(1), Note: "n"})
		},
		func() {
			_, _ = c.Customers.UpdateComp(ctx, CompUpdateParams{CompID: "c", ExpiresAt: &now, UntilRevoked: true, Note: String("n")})
		},
		func() { _, _ = c.Customers.RevokeComp(ctx, "c", "r") },
		func() {
			_, _ = c.Credits.CreateGrant(ctx, CreditGrantParams{AppUserID: "u", Entitlement: "e", Amount: 1, Interval: CreditGrantMonthly, Mode: CreditGrantTopUp, StartsAt: &now, EndsAt: &now, ExpiresAfter: "period", ExpiresAt: &now, Note: "n"})
		},
		func() {
			_, _ = c.Credits.UpdateGrant(ctx, CreditGrantUpdateParams{CreditGrantID: "g", Amount: Int64(1), Mode: CreditGrantAdd, EndsAt: &now, UntilRevoked: true, ExpiresAfter: "none", ExpiresAt: &now, Note: String("n")})
		},
		func() { _, _ = c.Credits.RevokeGrant(ctx, "g", "r") },
		func() { _, _ = c.Customers.Revoke(ctx, "u", "e", "r") },
		func() { _, _ = c.Customers.Alias(ctx, "a", "b") },
		func() { _, _ = c.Customers.Export(ctx, "u") },
		func() { _, _ = c.Customers.Erase(ctx, "u", true) },
		func() { _, _ = c.Customers.List(ctx, CustomerListParams{Search: "s"}) },
		func() { _, _ = c.Customers.Count(ctx) },
		func() {
			_, _ = c.Credits.Adjust(ctx, CreditParams{AppUserID: "u", Entitlement: "e", Delta: 1, Key: "k", Note: "n", ExpiresAt: &now})
		},
		func() {
			_, _ = c.Checkout.Create(ctx, CheckoutParams{AppUserID: "u", Provider: ProviderStripe, Items: []CheckoutItem{{PriceID: "p"}}, SuccessURL: "s", CancelURL: "c", DiscountCode: "D", PaymentMethods: []string{"card"}, Locale: "de", Metadata: json.RawMessage(`{}`), EligibilityChecked: true})
		},
		func() { _, _ = c.Subscriptions.Cancel(ctx, "s", CancelImmediately, "r") },
		func() { _, _ = c.Subscriptions.Resume(ctx, "s") },
		func() { _, _ = c.Subscriptions.Pause(ctx, "s", &now) },
		func() { _, _ = c.Subscriptions.Extend(ctx, "s", 3) },
		func() { _, _ = c.Subscriptions.Change(ctx, "s", "p", Prorate) },
		func() { _, _ = c.Subscriptions.ChangeAtPeriodEnd(ctx, "s", "p") },
		func() {
			_, _ = c.Subscriptions.ManageLink(ctx, ManageLinkParams{AppUserID: "u", SubscriptionID: "s", ReturnURL: "r", ExpiresInHours: 2})
		},
		func() {
			_, _ = c.Subscriptions.List(ctx, SubscriptionListParams{Status: StatusActive, Provider: ProviderStripe, Search: "s"})
		},
		func() {
			_, _ = c.Refunds.Create(ctx, RefundParams{TransactionID: "t", AmountMinor: Int64(1), Reason: "r", RevokeAccess: true})
		},
		func() {
			_, _ = c.Orders.List(ctx, OrderListParams{Status: "paid", Provider: ProviderStripe, Search: "s"})
		},
		func() {
			_, _ = c.Transactions.List(ctx, TransactionListParams{Kind: "charge", Provider: ProviderStripe, Search: "s"})
		},
		func() {
			_, _ = c.Catalog.Products.Upsert(ctx, ProductParams{Identifier: "p", Name: "n", Kind: KindSubscription, Description: "d", ImageURL: "https://x", TaxCategory: "t",
				Entitlements: []ProductEntitlementParams{{Identifier: "e"}}, Prices: []PriceParams{{Currency: "EUR", AmountMinor: 1, Interval: "month"}}, Metadata: json.RawMessage(`{}`)})
		},
		func() { _ = c.Catalog.Products.Archive(ctx, "p") },
		func() { _, _ = c.Catalog.Products.List(ctx, ProductListParams{Search: "s"}) },
		func() {
			_, _ = c.Catalog.Entitlements.Upsert(ctx, EntitlementParams{Identifier: "e", DisplayName: "d", Description: "x", Kind: EntitlementCredits})
		},
		func() { _ = c.Catalog.Entitlements.Delete(ctx, "e") },
		func() { _, _ = c.Catalog.Entitlements.List(ctx) },
		func() {
			_, _ = c.Catalog.Offerings.Upsert(ctx, OfferingParams{Identifier: "o", Name: "n", Packages: []Package{{Identifier: "m", PriceID: "p"}}, IsDefault: true, Metadata: json.RawMessage(`{}`)})
		},
		func() { _ = c.Catalog.Offerings.Delete(ctx, "o") },
		func() { _, _ = c.Catalog.Offerings.List(ctx) },
		func() {
			_, _ = c.Catalog.Discounts.Upsert(ctx, DiscountParams{Code: "C", Name: "n", DiscountType: DiscountFixedAmount, PercentBps: Int32(1), AmountMinor: Int64(1), Currency: "EUR",
				Duration: DurationRepeating, DurationMonths: Int32(1), ProductIdentifier: "p", MaxRedemptions: Int32(1), ExpiresAt: &now, MaxPerCustomer: Int32(1), FirstPurchaseOnly: true})
		},
		func() { _ = c.Catalog.Discounts.Archive(ctx, "C") },
		func() { _, _ = c.Catalog.Discounts.List(ctx) },
		func() {
			_, _ = c.Catalog.StoreOffers.Upsert(ctx, StoreOfferParams{Code: "C", Store: StoreAppStore, Kind: OfferCodePool, StoreProductID: "p", OfferID: "o", BasePlanID: "b", ReferenceName: "r",
				CustomCode: "x", Active: Bool(true), LowWatermark: Int32(1), BatchSize: Int32(1), BatchValidityDays: Int32(1), DailyIssueCap: Int32(1), QuarterlyBudget: Int32(1)})
		},
		func() { _ = c.Catalog.StoreOffers.Remove(ctx, "C", StorePlayStore) },
		func() { _, _ = c.Catalog.StoreOffers.List(ctx) },
		func() { _, _ = c.Catalog.StoreOffers.RequestCodes(ctx, "C", 5) },
		func() { _, _ = c.Catalog.StoreOffers.ImportCodes(ctx, "C", "csv", now) },
		func() {
			_, _ = c.Catalog.SetMapping(ctx, MappingParams{PriceID: "p", Provider: ProviderAppStore, ExternalProductID: "x", ExternalPriceID: "y"})
		},
		func() { _ = c.Catalog.RetrySync(ctx) },
		func() { _, _ = c.Catalog.PreviewImport(ctx, ProviderStripe) },
		func() { _, _ = c.Catalog.Import(ctx, ProviderStripe, []string{"x"}) },
		func() {
			_, _ = c.Endpoints.Upsert(ctx, EndpointParams{ID: "e", URL: "https://x", Description: "d", EventTypes: []EventType{EventOrderPaid}, Enabled: Bool(true)})
		},
		func() { _, _ = c.Endpoints.Rotate(ctx, "e") },
		func() { _ = c.Endpoints.Delete(ctx, "e") },
		func() { _, _ = c.Endpoints.Test(ctx, "e") },
		func() { _, _ = c.Endpoints.List(ctx) },
		func() { _, _ = c.Events.Replay(ctx, "e", "x") },
		func() { _ = c.Events.Reprocess(ctx, "i") },
		func() {
			_, _ = c.Events.Simulate(ctx, SimulateParams{Scenario: "s", AppUserID: "u", ProductIdentifier: "p", Provider: ProviderStripe})
		},
		func() { _, _ = c.Events.Types(ctx) },
		func() { _, _ = c.Events.List(ctx, EventListParams{EventType: EventOrderPaid, CustomerID: "c"}) },
		func() { _, _ = c.Events.Inbound(ctx, InboundListParams{Provider: ProviderStripe, Status: "processed"}) },
		func() { _, _ = c.Analytics.Overview(ctx, 30) },
		func() { _, _ = c.Analytics.Series(ctx, 30) },
		func() { _, _ = c.Analytics.Subscriptions(ctx, 30) },
		func() { _, _ = c.Analytics.Providers(ctx, 30) },
		func() { _, _ = c.Analytics.PaymentMethods(ctx, 30) },
		func() { _, _ = c.Analytics.TopProducts(ctx, 30) },
		func() { _, _ = c.Analytics.TopCustomers(ctx, 30) },
		func() { _, _ = c.Analytics.Usage(ctx) },
		func() {
			_ = c.Referrals.Configure(ctx, ReferralProgramParams{Enabled: true, Entitlement: "e", ReferrerCredits: Int64(1), RefereeCredits: Int64(1), ReferrerDays: Int32(1), RefereeDays: Int32(1), MaxRewardsPerReferrer: Int32(1)})
		},
		func() { _, _ = c.Referrals.Program(ctx) },
		func() {
			_, _ = c.Referrals.Attribute(ctx, AttributeParams{AppUserID: "u", ReferralCode: "R", InstallReferrer: "code=R"})
		},
		func() { _, _ = c.Legal.Requests(ctx, LegalListParams{Status: "open"}) },
		func() { _, _ = c.Legal.Resolve(ctx, "r", LegalExecute, "n") },
		func() { _, _ = c.Project.Context(ctx) },
		func() { _, _ = c.Project.SetupStatus(ctx) },
		func() { _, _ = c.Providers.Catalog(ctx) },
		func() { _, _ = c.Providers.Connections(ctx) },
		func() { _, _ = c.Providers.Verify(ctx, ProviderStripe) },
		func() { _, _ = c.Providers.VerifyApp(ctx, ProviderAppStore, "com.example.app") },
		func() { _, _ = c.Providers.SetForwarding(ctx, ProviderAppStore, "com.example.app", "https://x") },
		func() {
			_, _ = c.Catalog.Products.Upsert(ctx, ProductParams{Identifier: "p", Name: "n", Kind: KindSubscription, ExistingOwners: OwnersKeep, Notify: true, RemoveFromLifetime: true, RequiresEntitlement: String("pro")})
		},
		func() { _, _ = c.Catalog.Products.Owners(ctx, "p") },
		func() {
			_, _ = c.Catalog.Prices.Migrate(ctx, MigrateParams{FromPriceID: "a", ToPriceID: "b", Mode: MigrationOptIn, EffectiveAt: now, Note: "n"})
		},
		func() { _, _ = c.Catalog.Prices.Migrations(ctx) },
		func() { _ = c.Catalog.Prices.CancelMigration(ctx, "m") },
		func() { _, _ = c.Subscriptions.DecidePriceChange(ctx, "s", true) },
		func() {
			_, _ = c.Imports.Start(ctx, ImportParams{Source: ImportCSV, DryRun: true, SendEvents: true, CSV: "x", IDs: []string{"1"}, Options: json.RawMessage(`{}`), APIKey: "k"})
		},
		func() { _, _ = c.Imports.Get(ctx, "i") },
		func() { _, _ = c.Imports.List(ctx) },
		func() { _, _ = c.Imports.Cancel(ctx, "i") },
		func() { _, _ = c.Analytics.Report(ctx, 30) },
		func() {
			_, _ = c.Analytics.ExportBookings(ctx, ExportParams{From: "2026-01-01", To: "2026-01-31", Format: ExportDATEV})
		},
		func() { _, _ = c.Project.ResetSandbox(ctx, "slug") },
		func() { _, _ = c.Health.Ready(ctx) },
	}
	for _, call := range calls {
		call()
	}
	seen := map[string]recorded{}
	for _, r := range f.reqs {
		seen[r.method+" "+r.path] = r
	}
	paging := map[string]bool{"max_entries": true, "entry_offset": true}
	var missing []string
	for _, r := range routes {
		got, ok := seen[r.Method+" "+r.Path]
		if !ok {
			missing = append(missing, r.Method+" "+r.Path)
			continue
		}
		fields := map[string]bool{}
		for _, fl := range r.Fields {
			fields[fl.Name] = true
		}
		for k := range got.body {
			if !fields[k] {
				t.Errorf("%s %s sends %q, which the API does not know", r.Method, r.Path, k)
			}
		}
		q, _ := url.ParseQuery(got.query)
		for k := range q {
			if !fields[k] && !paging[k] {
				t.Errorf("%s %s sends query %q, which the API does not know", r.Method, r.Path, k)
			}
		}
		delete(seen, r.Method+" "+r.Path)
	}
	sort.Strings(missing)
	for _, m := range missing {
		t.Errorf("no method calls %s", m)
	}
	for k := range seen {
		t.Errorf("the library calls %s, which is not in routes.json", k)
	}
}
