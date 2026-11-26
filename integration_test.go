package billstrato

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"
)

// Runs against a real API when BILLSTRATO_TEST_API and BILLSTRATO_TEST_SECRET_KEY
// (a sandbox key with the full preset) are set:
//
//	python ../scripts/bootstrap_test_key.py http://127.0.0.1:8090/api/v1 postgresql://… > .env
//	BILLSTRATO_TEST_API=… BILLSTRATO_TEST_SECRET_KEY=… go test -run Integration ./...
func TestIntegration(t *testing.T) {
	api, key := os.Getenv("BILLSTRATO_TEST_API"), os.Getenv("BILLSTRATO_TEST_SECRET_KEY")
	if api == "" || key == "" {
		t.Skip("BILLSTRATO_TEST_API and BILLSTRATO_TEST_SECRET_KEY are not set")
	}
	c, err := New(key, WithBaseURL(api), WithAppInfo("integration-test", "1"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	run := fmt.Sprintf("go%d", time.Now().UnixNano())
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}

	pc, err := c.Project.Context(ctx)
	must(err)
	if pc.Environment != Sandbox || pc.Project.ID == "" {
		t.Fatalf("%+v", pc)
	}

	// Catalog, declarative.
	_, err = c.Catalog.Entitlements.Upsert(ctx, EntitlementParams{Identifier: "pro", DisplayName: "Pro"})
	must(err)
	_, err = c.Catalog.Entitlements.Upsert(ctx, EntitlementParams{Identifier: "coins", DisplayName: "Coins", Kind: EntitlementCredits})
	must(err)
	prod, err := c.Catalog.Products.Upsert(ctx, ProductParams{Identifier: "pro_monthly", Name: "Pro", Kind: KindSubscription,
		Entitlements: []ProductEntitlementParams{{Identifier: "pro"}, {Identifier: "coins", Credits: 100, CreditPolicy: CreditsReset, CreditInterval: CreditsEveryPeriod}},
		Prices:       []PriceParams{{Currency: "EUR", AmountMinor: 999, Interval: "month"}}})
	must(err)
	if len(prod.Prices) != 1 || prod.Prices[0].ID == "" {
		t.Fatalf("%+v", prod)
	}
	_, err = c.Catalog.Offerings.Upsert(ctx, OfferingParams{Identifier: "default", Name: "Default", IsDefault: true, Packages: []Package{{Identifier: "monthly", PriceID: prod.Prices[0].ID}}})
	must(err)
	offerings, err := c.Catalog.Offerings.List(ctx)
	must(err)
	if len(offerings) == 0 || offerings[0].Packages[0].PriceID != prod.Prices[0].ID {
		t.Fatalf("%+v", offerings)
	}
	products, err := c.Catalog.Products.List(ctx, ProductListParams{Search: "pro_monthly"})
	must(err)
	if len(products) != 1 || products[0].Entitlements[0].Identifier == "" {
		t.Fatalf("%+v", products)
	}

	// A customer, a grant, credits.
	user := run + "_user"
	_, err = c.Customers.Upsert(ctx, CustomerParams{AppUserID: user, Email: user + "@example.com", Country: "DE"})
	must(err)
	ok, err := c.Customers.HasEntitlement(ctx, user, "pro")
	must(err)
	if ok {
		t.Fatal("a new customer owns nothing")
	}
	_, err = c.Customers.Grant(ctx, GrantParams{AppUserID: user, Entitlement: "pro", Days: Int32(7), Note: "support"})
	must(err)
	ok, err = c.Customers.HasEntitlement(ctx, user, "pro")
	must(err)
	if !ok {
		t.Fatal("the grant did not unlock pro")
	}
	b, err := c.Credits.Add(ctx, user, "coins", 50, run+"-bonus", "welcome")
	must(err)
	again, err := c.Credits.Add(ctx, user, "coins", 50, run+"-bonus", "welcome")
	must(err)
	if b.Balance != 50 || again.Balance != 50 || !again.Replayed {
		t.Fatalf("the same key must count once: %+v %+v", b, again)
	}
	_, err = c.Credits.Consume(ctx, user, "coins", 500, run+"-too-much", "")
	if !errors.Is(err, ErrInsufficientCredits) {
		t.Fatal("overdraw must fail with ErrInsufficientCredits:", err)
	}
	b, err = c.Credits.Consume(ctx, user, "coins", 20, run+"-render-1", "image")
	must(err)
	if bal, _ := c.Credits.Balance(ctx, user, "coins"); b.Balance != 30 || bal != 30 {
		t.Fatalf("%+v %d", b, bal)
	}
	sess, err := c.Customers.Session(ctx, user, 10)
	must(err)
	if sess.Token == "" || sess.Customer.AppUserID != user {
		t.Fatalf("%+v", sess)
	}

	// A sandbox purchase with real events.
	buyer := run + "_buyer"
	sim, err := c.Events.Simulate(ctx, SimulateParams{Scenario: "subscription_started", AppUserID: buyer, ProductIdentifier: "pro_monthly"})
	must(err)
	if !sim.Customer.HasEntitlement("pro") || len(sim.Customer.Subscriptions) != 1 || sim.Customer.Subscriptions[0].Status != StatusActive {
		t.Fatalf("%+v", sim.Customer)
	}
	sub := sim.Customer.Subscriptions[0]
	// Scenario subscriptions belong to no real provider: depending on the API version the
	// cancel is carried out in the sandbox or refused with a provider code, never anything else.
	_, err = c.Subscriptions.Cancel(ctx, sub.ID, CancelAtPeriodEnd, "too expensive")
	if err != nil && !IsCode(err, CodeProviderCannot) && !IsCode(err, CodeProviderNotConnected) {
		t.Fatalf("cancel of a simulated subscription: %v", err)
	}
	subs, err := c.Subscriptions.List(ctx, SubscriptionListParams{Search: buyer})
	must(err)
	if len(subs) != 1 || subs[0].AppUserID != buyer {
		t.Fatalf("%+v", subs)
	}
	n := 0
	for tx, err := range c.Transactions.All(ctx, TransactionListParams{Search: buyer, Page: Page{Limit: 1}}) {
		must(err)
		if tx.AppUserID != buyer {
			t.Fatalf("%+v", tx)
		}
		n++
	}
	if n == 0 {
		t.Fatal("the purchase booked no transaction")
	}

	// Lists, events, analytics.
	count, err := c.Customers.Count(ctx)
	must(err)
	if count.Total < 2 {
		t.Fatalf("%+v", count)
	}
	types, err := c.Events.Types(ctx)
	must(err)
	if len(types.Events) < 20 || types.SignatureHeader != SignatureHeader {
		t.Fatalf("%+v", types)
	}
	events, err := c.Events.List(ctx, EventListParams{EventType: EventEntitlementsChanged})
	must(err)
	if len(events) == 0 {
		t.Fatal("no entitlement events")
	}
	_, err = c.Analytics.Overview(ctx, 30)
	must(err)
	_, err = c.Analytics.Subscriptions(ctx, 30)
	must(err)
	_, err = c.Project.SetupStatus(ctx)
	must(err)

	// An endpoint.
	ep, err := c.Endpoints.Upsert(ctx, EndpointParams{URL: "https://example.com/" + run, EventTypes: []EventType{EventEntitlementsChanged}})
	must(err)
	if ep.ID == "" || ep.Secret == "" {
		t.Fatalf("%+v", ep)
	}
	eps, err := c.Endpoints.List(ctx)
	must(err)
	found := false
	for _, e := range eps {
		found = found || e.ID == ep.ID
	}
	if !found {
		t.Fatal("the endpoint is not listed")
	}
	must(c.Endpoints.Delete(ctx, ep.ID))

	// Errors carry the API code.
	_, err = c.Customers.Info(ctx, run+"_nobody")
	var apiErr *Error
	if !errors.As(err, &apiErr) || apiErr.Code != CodeCustomerNotFound || apiErr.StatusCode != 404 || apiErr.RequestID == "" {
		t.Fatalf("%+v", err)
	}

	// GDPR.
	exp, err := c.Customers.Export(ctx, user)
	must(err)
	if len(exp) < 10 {
		t.Fatal("empty export")
	}
	er, err := c.Customers.Erase(ctx, user, false)
	must(err)
	if !er.Erased {
		t.Fatalf("%+v", er)
	}

	// Lifecycle, imports and reports: the newer routes answer and decode.
	owners, err := c.Catalog.Products.Owners(ctx, "pro_monthly")
	must(err)
	if owners.Product != "pro_monthly" || len(owners.Policies) != 3 {
		t.Fatalf("%+v", owners)
	}
	_, err = c.Catalog.Prices.Migrations(ctx)
	must(err)
	job, err := c.Imports.Start(ctx, ImportParams{Source: ImportCSV, DryRun: true, CSV: "app_user_id,provider,store_id,product_id,email,entitlements,expires_at\n" + run + "_imp,grant,,,,pro,\n"})
	must(err)
	if job.ID == "" || !job.DryRun {
		t.Fatalf("%+v", job)
	}
	got, err := c.Imports.Get(ctx, job.ID)
	must(err)
	if got.ID != job.ID {
		t.Fatalf("%+v", got)
	}
	_, err = c.Imports.List(ctx)
	must(err)
	rep, err := c.Analytics.Report(ctx, 30)
	must(err)
	if rep.Days != 30 || rep.Currency == "" {
		t.Fatalf("%+v", rep)
	}
	day := time.Now().UTC().Format("2006-01-02")
	ex, err := c.Analytics.ExportBookings(ctx, ExportParams{From: day, To: day, Format: ExportCSV})
	must(err)
	if ex.Filename == "" || len(ex.Bytes()) == 0 {
		t.Fatalf("%+v", ex)
	}
	ready, err := c.Health.Ready(ctx)
	if err != nil && ready.Status == "" {
		t.Fatal(err)
	}
}
