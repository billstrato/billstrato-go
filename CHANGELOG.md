# Changelog

## 0.1.8 (2027-01-01)

- `CheckoutParams.EligibilityChecked`: your server vouches that this customer may buy products with `RequiresEntitlement`, e.g. because it gave them the plan itself.

## 0.1.7 (2026-12-29)

- `ProjectContext.Tax` (`TaxInfo`): the VAT that checkouts and receipts carry; `Charged()` is false for a small business with both rates at 0.

## 0.1.6 (2026-12-29)

- Event type `subscription.price_change_reminder` (`EventPriceChangeReminder`): a week before an increase the customer has not answered. All price change events name the `Customer`.

## 0.1.5 (2026-12-29)

- Maintenance release.

## 0.1.4 (2026-12-29)

- Maintenance release.

## 0.1.3 (2026-12-28)

- `ProjectContext.AIClientsSeePersonalData`: whether the workspace shows names, e-mail addresses and the like to its AI clients.

## 0.1.2 (2026-12-17)

- `CreditsResetPlan`: a refill takes back only what is left of the plan's own credits; top-ups the customer bought stay. `CreditsReset` still clears the whole balance.
- `Analytics.PaymentMethods`, `Analytics.TopProducts` and `Analytics.TopCustomers`.
- Products for some customers only, e.g. credit top-ups for Pro: `ProductParams.RequiresEntitlement` (nil keeps the rule, `String("")` removes it), also on `ProductResult` and `ProductListItem`. Anyone else gets `ErrEntitlementRequiredToBuy` (409) at the checkout.

## 0.1.1 (2026-12-10)

- **Fixed:** `Customers.Erase` failed with `billstrato.unreadable_answer` whenever a renewal was stopped, although the customer was erased. `EraseResult.RenewalsStopped` and `StillRenewing` are `[]ErasedSubscription` (`ID`, `Provider`) now, as the API answers.
- `ReceiptURL`, `InvoiceURL` and `InvoicePDF` on `Transaction` and `EventTransaction`; `CustomerInfo.Receipts`; `Customer.BillingCountry` and `TaxID`; `Checkout.TaxMinor` and `TaxBehavior`; `SubscriptionResult.Simulated`.
- `CodeDiscountValueFixed`: the API refuses an upsert that would change what a known promotion code is worth.

## 0.1.0 (2026-11-26)

First release.

- Client for every route a secret key may call: customers, credits, checkout, subscriptions, refunds, orders, transactions, catalog, endpoints, events, analytics, referrals, legal, project, providers
- Retries with backoff on 429, 5xx and network errors, honoring Retry-After; an idempotency key on every write
- Typed errors with the API's code, field errors and request id
- Webhook signature verification, typed events and `WebhookHandler`
- `All` iterators for long lists

Also in this release:
- Price migrations: move subscribers to another price with notice, `opt_in` consent for increases, and the customer's decision.
- Owner policy for product changes (`existing_owners`: apply_now, at_renewal, keep; `notify`; `remove_from_lifetime`) and the owner count of a product.
- Imports from RevenueCat (CSV and API), Stripe, App Store transaction ids, Google Play purchase tokens and CSV, with dry run and row report.
- Notification forwarding to a second URL, verifying one app of a store connection, sandbox reset, the revenue report and CSV/DATEV bookings export, the readiness check.
- Personal `cancel_url` / `withdraw_url` on manage links.
- Event types: subscription.action_required, subscription.trial_ending, subscription.price_change_*, product.entitlements_changed, customer.product_changed, refund.requested.
- Grant periods: `GrantParams.StartsAt` (scheduled grants) and `ExpiresAt`; `GrantResult` carries `StartsAt` and `Status`.
- `Customers.Grants` lists grants, comps, credit grants and expiring credits; `Customers.UpdateGrant` / `RevokeGrant` change or end one manual or referral grant.
- Comps (a product for free, credits refilled each period): `Customers.CreateComp`, `UpdateComp`, `RevokeComp`.
- Credit grants (credits once or every day, week, month or year; `add` or `top_up`; optional lapse): `Credits.CreateGrant`, `UpdateGrant`, `RevokeGrant`.
- Credits that lapse: `CreditParams.ExpiresAt`; `CustomerInfo` gains `Comps`, `CreditGrants`, `ExpiringCredits`; ledger entries `ExpiresAt`, `ExpiredAt`, `GrantID`; grants `Status`, `Editable`, `CompID`.
- Event type `credits.expired` (`EventCreditsExpired`, with `LotID`); `credits.granted` from comps and credit grants carries `GrantID` and `ExpiresAt`.
- Error codes `CodeGrantNotEditable`, `CodeInvalidPeriod`, `CodeInvalidExpiry`.
- `Subscriptions.ChangeAtPeriodEnd`: a plan change (downgrade) that waits for the end of the paid period; `Subscription.PendingPriceID`, `PendingExternalProductID`, `PendingChangeAt`; `ApprovalURL` after a PayPal plan change.
- `DiscountParams.MaxPerCustomer` and `FirstPurchaseOnly`; `ManageLink.ChangeURL`.
- Event types `subscription.change_scheduled` and `subscription.change_canceled`.
- `PriceMigrationResult.SkippedReasons` / `PriceMigration.SkippedReasons`: subscriptions with a scheduled plan change are skipped (`change_scheduled`).
- `409 change_scheduled` from `Pause` and `Extend` while a plan change waits for the period end.
