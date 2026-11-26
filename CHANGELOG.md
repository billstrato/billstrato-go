# Changelog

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

