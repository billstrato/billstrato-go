# billstrato-go

[![ci](https://github.com/billstrato/billstrato-go/actions/workflows/ci.yml/badge.svg)](https://github.com/billstrato/billstrato-go/actions/workflows/ci.yml) [![Go Reference](https://pkg.go.dev/badge/github.com/billstrato/billstrato-go.svg)](https://pkg.go.dev/github.com/billstrato/billstrato-go)

The Go library for [Billstrato](https://billstrato.com): one billing layer for Stripe, PayPal, Mollie, Klarna, the App Store and Google Play.

- Every route a secret key may call, typed, with `context` support
- Safe retries on rate limits and network errors, an idempotency key on every write
- Errors carry the API's code: `errors.Is(err, billstrato.ErrInsufficientCredits)`
- Webhook signature checks and typed events, plus a ready `http.Handler`
- Standard library only

```sh
go get github.com/billstrato/billstrato-go
```

Requires Go 1.23 or newer.

## Quickstart

```go
client, err := billstrato.New(os.Getenv("BILLSTRATO_SECRET_KEY")) // sk_test_… or sk_live_…
if err != nil { log.Fatal(err) }

info, err := client.Customers.Info(ctx, "user_42")
if err != nil { log.Fatal(err) }
if info.HasEntitlement("pro") {
	// unlock
}
```

Ask for entitlements, never for products or prices. Then you can change prices and plans without touching code.

The secret key belongs on your server. Browsers and apps get the publishable key (`pk_`) and a customer token from your server:

```go
session, err := client.Customers.Session(ctx, "user_42", 60) // minutes
// send session.Token to the app
```

## Credits

Only your server knows what was used, so bookings happen there. Give every booking its own key: a retry counts once, and a balance never drops below zero.

```go
balance, err := client.Credits.Consume(ctx, "user_42", "coins", 5, "render-8812", "image render")
switch {
case errors.Is(err, billstrato.ErrInsufficientCredits):
	// ask the user to top up
case err != nil:
	return err
}
fmt.Println("left:", balance.Balance)
```

## Grants, comps and credit grants

Give access or credits for free, for support cases and promotions. Every create is safe to retry.

```go
start := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
end := start.AddDate(0, 1, 0)
// one entitlement for January
_, err := client.Customers.Grant(ctx, billstrato.GrantParams{AppUserID: "user_42", Entitlement: "pro", StartsAt: &start, ExpiresAt: &end})
// a whole product, its credits refilled each period, until revoked
comp, err := client.Customers.CreateComp(ctx, billstrato.CompParams{AppUserID: "user_42", Product: "pro_monthly"})
// 100 coins every month that lapse at the end of the month
_, err = client.Credits.CreateGrant(ctx, billstrato.CreditGrantParams{AppUserID: "user_42", Entitlement: "coins", Amount: 100,
	Interval: billstrato.CreditGrantMonthly, ExpiresAfter: "period"})
// everything a customer was given
given, err := client.Customers.Grants(ctx, "user_42")
```

`UpdateGrant`/`RevokeGrant`, `UpdateComp`/`RevokeComp` and `Credits.UpdateGrant`/`Credits.RevokeGrant` change or end them. `CreditParams.ExpiresAt` lets credits added with `Credits.Adjust` lapse.

## Checkout

```go
co, err := client.Checkout.Create(ctx, billstrato.CheckoutParams{
	AppUserID:  "user_42",
	Provider:   billstrato.ProviderAuto, // or ProviderStripe, ProviderMollie, …
	Items:      []billstrato.CheckoutItem{{PriceID: priceID}},
	SuccessURL: "https://example.com/thanks",
	CancelURL:  "https://example.com/pricing",
}, billstrato.WithIdempotencyKey("order-1001"))
if errors.Is(err, billstrato.ErrAlreadySubscribed) {
	// the customer already pays for this access, maybe in another store
}
http.Redirect(w, r, co.URL, http.StatusSeeOther)
```

The buyer pays on the provider's own page. To let customers manage or cancel later, send them one link that leads to the right place (Stripe portal, PayPal, App Store, Google Play, or a hosted page):

```go
link, err := client.Subscriptions.ManageLink(ctx, billstrato.ManageLinkParams{AppUserID: "user_42", ReturnURL: "https://example.com/account"})
```

## Webhooks

```go
http.Handle("/billstrato/webhook", billstrato.WebhookHandler(func(ctx context.Context, e *billstrato.Event) error {
	switch e.Type {
	case billstrato.EventEntitlementsChanged:
		d, err := e.Decode()
		if err != nil {
			return err
		}
		return store.SetAccess(ctx, d.Customer.AppUserID, d.Active)
	}
	return nil
}, os.Getenv("BILLSTRATO_WEBHOOK_SECRET")))
```

The handler reads the raw body, checks the `Billstrato-Signature` header (five minutes tolerance), and answers 400 on a bad signature, 500 when your function fails (Billstrato retries) and 200 otherwise. Deliveries may repeat: remember `e.ID`. During a secret rotation pass both secrets.

With your own router use `billstrato.ConstructEvent(body, r.Header.Get(billstrato.SignatureHeader), secret)`. In tests, sign your own payloads with `billstrato.SignPayload`.

## Catalog as code

Writes are declarative: send them on every deploy.

```go
_, err = client.Catalog.Entitlements.Upsert(ctx, billstrato.EntitlementParams{Identifier: "pro", DisplayName: "Pro"})
_, err = client.Catalog.Products.Upsert(ctx, billstrato.ProductParams{
	Identifier:   "pro_monthly",
	Name:         "Pro",
	Kind:         billstrato.KindSubscription,
	Entitlements: []billstrato.ProductEntitlementParams{{Identifier: "pro"}},
	Prices:       []billstrato.PriceParams{{Currency: "EUR", AmountMinor: 999, Interval: "month", TrialDays: 7}},
})
// A top-up only Pro customers can buy. Everybody else gets ErrEntitlementRequiredToBuy at the checkout.
_, err = client.Catalog.Products.Upsert(ctx, billstrato.ProductParams{
	Identifier:          "coins_500",
	Name:                "500 coins",
	Kind:                billstrato.KindConsumable,
	Entitlements:        []billstrato.ProductEntitlementParams{{Identifier: "coins", Credits: 500}},
	Prices:              []billstrato.PriceParams{{Currency: "EUR", AmountMinor: 499}},
	RequiresEntitlement: billstrato.String("pro"),
})
```

## Lists

```go
for c, err := range client.Customers.All(ctx, billstrato.CustomerListParams{Search: "@example.com"}) {
	if err != nil {
		return err
	}
	fmt.Println(c.AppUserID, c.Entitlements)
}
```

## Errors and retries

Every refusal is a `*billstrato.Error` with `StatusCode`, `Code`, `Message`, `FieldErrors` and `RequestID`. Compare codes with `errors.Is(err, billstrato.ErrX)` or `billstrato.IsCode(err, "billstrato.already_owned")`.

Calls are retried twice by default (`WithMaxRetries`) on 429, 5xx and network errors, honoring `Retry-After`. Writes keep their idempotency key across retries, so they happen once. A few writes the API cannot deduplicate (extend, replay, test event, ordering offer codes) are only retried after a 429.

## Options

```go
billstrato.New(key,
	billstrato.WithTimeout(10*time.Second),
	billstrato.WithMaxRetries(3),
	billstrato.WithHTTPClient(myClient),
	billstrato.WithAppInfo("my-shop", "1.4.0"),
	billstrato.WithBaseURL("http://localhost:8090/api/v1"), // a local API
)
```

## Covered API

Customers (info, upsert, session, grant, revoke, grants, comps, alias, export, erase, list, count), credits (including credit grants), checkout, subscriptions (cancel, resume, pause, extend, change, manage link, list), refunds, orders, transactions, catalog (products, entitlements, offerings, discounts, store offers, mappings, sync, import), webhook endpoints, events (list, replay, reprocess, simulate, types, inbound), analytics (including the revenue report and CSV/DATEV bookings export), referrals, legal declarations, price migrations and the owner policy for product changes, imports from RevenueCat, Stripe and the stores, notification forwarding, sandbox reset, project, providers and the readiness check. Connecting providers, keys, team, data processing agreement and billing stay in the console on purpose.

A test compares the library with the API definition, so no route is left out.

## Development

```sh
go test ./...
# against a local API with a sandbox key (full preset):
BILLSTRATO_TEST_API=http://127.0.0.1:8090/api/v1 BILLSTRATO_TEST_SECRET_KEY=sk_test_… go test -run Integration ./...
```

## Releasing

Releases are made by the Billstrato monorepo, which this repository mirrors: after each deploy of the API, an SDK that changed gets the next version (the `Version` constant and `CHANGELOG.md` are updated in the release commit) and the tag `vX.Y.Z`. The `release` workflow then tests the tag, makes proxy.golang.org fetch it (pkg.go.dev shows it within minutes) and creates the GitHub release.

Nothing to configure: Go modules are served straight from the tags of this repository. Module path and repository must stay `github.com/billstrato/billstrato-go`.

## License

MIT
