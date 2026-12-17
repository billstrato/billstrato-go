package billstrato

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"reflect"
	"testing"
	"time"
)

// recorder keeps the last answer, so a test can read it again more strictly.
type recorder struct {
	status int
	body   []byte
}

func (r *recorder) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := http.DefaultTransport.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	b, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		return nil, err
	}
	r.status, r.body = resp.StatusCode, b
	resp.Body = io.NopCloser(bytes.NewReader(b))
	return resp, nil
}

// TestIntegrationContract compares the result types with what the API really
// answers: a field the API sends and the library does not know fails here, so
// a type cannot drift away unnoticed. Same environment as TestIntegration.
func TestIntegrationContract(t *testing.T) {
	api, key := os.Getenv("BILLSTRATO_TEST_API"), os.Getenv("BILLSTRATO_TEST_SECRET_KEY")
	if api == "" || key == "" {
		t.Skip("BILLSTRATO_TEST_API and BILLSTRATO_TEST_SECRET_KEY are not set")
	}
	rec := &recorder{}
	c, err := New(key, WithBaseURL(api), WithHTTPClient(&http.Client{Timeout: 30 * time.Second, Transport: rec}))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	run := fmt.Sprintf("contract%d", time.Now().UnixNano())
	// same checks the last answer against the type of v.
	same := func(name string, v any, err error) {
		t.Helper()
		if err != nil {
			t.Errorf("%s: %v: %s", name, err, rec.body)
			return
		}
		out := reflect.New(reflect.TypeOf(v))
		d := json.NewDecoder(bytes.NewReader(unwrap(rec.body)))
		d.DisallowUnknownFields()
		if err := d.Decode(out.Interface()); err != nil {
			t.Errorf("%s: the type does not match the answer: %v\n%s", name, err, rec.body)
		}
	}

	ctxInfo, err := c.Project.Context(ctx)
	same("project context", ctxInfo, err)
	ent, err := c.Catalog.Entitlements.Upsert(ctx, EntitlementParams{Identifier: "contract_pro", DisplayName: "Pro", Description: "All"})
	same("entitlements upsert", ent, err)
	ents, err := c.Catalog.Entitlements.List(ctx)
	same("entitlements list", ents, err)
	product := func(id string, amount int64) *ProductResult {
		p, err := c.Catalog.Products.Upsert(ctx, ProductParams{Identifier: id, Name: id, Description: "d", Kind: KindSubscription,
			Entitlements: []ProductEntitlementParams{{Identifier: "contract_pro"}}, Prices: []PriceParams{{Currency: "EUR", AmountMinor: amount, Interval: "month", TrialDays: 7}}})
		same("products upsert "+id, p, err)
		return p
	}
	old := product("contract_monthly", 999)
	product("contract_monthly", 999) // unchanged
	now := product("contract_monthly", time.Now().Unix()%1000+1000)
	if t.Failed() {
		t.FailNow()
	}
	products, err := c.Catalog.Products.List(ctx, ProductListParams{Search: "contract_monthly"})
	same("products list", products, err)
	mapping, err := c.Catalog.SetMapping(ctx, MappingParams{PriceID: now.Prices[0].ID, Provider: ProviderAppStore, ExternalProductID: "pro.monthly"})
	same("mappings set", mapping, err)
	off, err := c.Catalog.Offerings.Upsert(ctx, OfferingParams{Identifier: "contract", Name: "Contract", Packages: []Package{{Identifier: "monthly", PriceID: now.Prices[0].ID}}})
	same("offerings upsert", off, err)
	offs, err := c.Catalog.Offerings.List(ctx)
	same("offerings list", offs, err)
	mig, err := c.Catalog.Prices.Migrate(ctx, MigrateParams{FromPriceID: old.Prices[0].ID, ToPriceID: now.Prices[0].ID, Mode: MigrationOptIn, EffectiveAt: time.Now().AddDate(0, 0, 40)})
	same("prices migrate", mig, err)
	migs, err := c.Catalog.Prices.Migrations(ctx)
	if err != nil || len(migs) == 0 {
		t.Errorf("migrations: %v %d", err, len(migs))
	}
	var migAnswer struct {
		Migrations []PriceMigration `json:"migrations"`
	}
	same("prices migrations", migAnswer, err)
	if mig.ID != "" {
		if err := c.Catalog.Prices.CancelMigration(ctx, mig.ID); err != nil {
			t.Errorf("migrations cancel: %v", err)
		}
	}

	code := fmt.Sprintf("CONTRACT%d", time.Now().UnixNano()%1_000_000_000)
	disc, err := c.Catalog.Discounts.Upsert(ctx, DiscountParams{Code: code, Name: "Contract", DiscountType: DiscountPercentage, PercentBps: Int32(2000)})
	same("discounts upsert", disc, err)
	if _, err = c.Catalog.Discounts.Upsert(ctx, DiscountParams{Code: code, Name: "Contract", DiscountType: DiscountPercentage, PercentBps: Int32(2500)}); !IsCode(err, CodeDiscountValueFixed) {
		t.Errorf("another value for a known code must be refused, got %v", err)
	}
	discs, err := c.Catalog.Discounts.List(ctx)
	same("discounts list", discs, err)
	if _, err = c.Catalog.StoreOffers.Upsert(ctx, StoreOfferParams{Code: code, Store: StorePlayStore, Kind: DeveloperOffer, StoreProductID: "pro", OfferID: "launch", BasePlanID: "monthly"}); err != nil {
		t.Errorf("store offer: %v", err)
	}
	if err = c.Catalog.Discounts.Archive(ctx, code); err != nil {
		t.Errorf("discounts archive: %v", err)
	}

	ep, err := c.Endpoints.Upsert(ctx, EndpointParams{URL: "https://example.com/" + run})
	same("endpoints upsert", ep, err)
	eps, err := c.Endpoints.List(ctx)
	same("endpoints list", eps, err)
	if ep.ID != "" {
		_ = c.Endpoints.Delete(ctx, ep.ID)
	}
	conns, err := c.Providers.Connections(ctx)
	same("providers connections", conns, err)

	user := run + "_user"
	cust, err := c.Customers.Upsert(ctx, CustomerParams{AppUserID: user, Email: user + "@example.com", DisplayName: "C", Country: "DE", Locale: "de-DE", Attributes: json.RawMessage(`{"a":"b"}`)})
	same("customers upsert", cust, err)
	sess, err := c.Customers.Session(ctx, user, 10)
	same("customers session", sess, err)
	_, err = c.Events.Simulate(ctx, SimulateParams{Scenario: "subscription_started", AppUserID: user, ProductIdentifier: "contract_monthly"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Customers.Grant(ctx, GrantParams{AppUserID: user, Entitlement: "contract_pro", Days: Int32(3), Note: "n"})
	if err != nil {
		t.Fatal(err)
	}
	info, err := c.Customers.Info(ctx, user)
	same("customers info", info, err)
	methods, err := c.Analytics.PaymentMethods(ctx, 30)
	same("payment methods", methods, err)
	best, err := c.Analytics.TopProducts(ctx, 30)
	same("top products", best, err)
	people, err := c.Analytics.TopCustomers(ctx, 30)
	same("top customers", people, err)
	if len(methods) == 0 || len(best) == 0 || len(people) == 0 {
		t.Errorf("no revenue reported: %v %v %v", methods, best, people)
	}
	if len(info.Subscriptions) != 1 || len(info.Transactions) == 0 {
		t.Fatalf("%+v", info)
	}
	sub := info.Subscriptions[0].ID
	action := func(name string, run func() (*Subscription, error)) {
		t.Helper()
		if _, err := run(); err != nil {
			t.Errorf("%s: %v", name, err)
			return
		}
		same(name, SubscriptionResult{}, nil)
	}
	action("extend", func() (*Subscription, error) { return c.Subscriptions.Extend(ctx, sub, 3) })
	action("cancel", func() (*Subscription, error) { return c.Subscriptions.Cancel(ctx, sub, CancelAtPeriodEnd, "r") })
	action("resume", func() (*Subscription, error) { return c.Subscriptions.Resume(ctx, sub) })
	link, err := c.Subscriptions.ManageLink(ctx, ManageLinkParams{AppUserID: user})
	same("manage link", link, err)
	rv, err := c.Customers.Revoke(ctx, user, "contract_pro", "r")
	same("customers revoke", rv, err)

	// The subscription still renews: erasing stops it and says which one.
	er, err := c.Customers.Erase(ctx, user, true)
	same("customers erase", er, err)
	if !er.Erased || len(er.RenewalsStopped) != 1 || er.RenewalsStopped[0].ID != sub || er.RenewalsStopped[0].Provider == "" {
		t.Errorf("%+v: %s", er, rec.body)
	}
}
