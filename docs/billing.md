# Billing

Every `serve` example also requires PostgreSQL through `DATABASE_URL`; see
[PostgreSQL operations](postgresql.md). Stripe secrets and database credentials
should come from the same deployment secret-management boundary.

aris.study sells learner access as a Stripe subscription advertised as an
**introductory price of $10 per month**. The application uses Stripe-hosted
Checkout to start a subscription and Stripe's hosted customer portal for
billing management. In Stripe modes, the configured Stripe Price is the source
of truth: the server refuses to start unless it is active, recurring monthly,
and exactly USD $10.00.

## Environments and modes

`serve` accepts `--environment development|staging|production` and
`--billing-mode bypass|test|live`.

- Development defaults to `bypass`, so every authenticated learner has access
  without contacting Stripe.
- Staging also defaults to `bypass`. Pass `--billing-mode test` to exercise the
  complete Stripe flow with test objects and test cards.
- Production defaults to and requires `live`. The server rejects `bypass` and
  `test` in production, and rejects live Stripe credentials outside production.

This is an application safety boundary, not automatic deployment detection.
The deployment must pass `--environment production` for the production service.

## Stripe setup

Create separate $10/month recurring Prices in Stripe test and live mode. Store
their IDs and secrets in the deployment secret manager:

```sh
export STRIPE_SECRET_KEY=sk_test_...
export STRIPE_PRICE_ID=price_...
export STRIPE_WEBHOOK_SECRET=whsec_...
```

Configure a webhook endpoint at `https://your-host.example/billing/webhook`
for these events:

- `checkout.session.completed`
- `customer.subscription.created`
- `customer.subscription.updated`
- `customer.subscription.deleted`

Enable subscription cancellation in the Stripe customer portal configuration.
Never put the secret key or webhook signing secret in CLI arguments, frontend
configuration, or version control.

## Local development without Stripe

Billing is bypassed by default:

```sh
go run ./cmd/aris.study serve \
  --auth-config /secure/path/auth.json \
  --environment development \
  --billing-mode bypass
```

Public signup works normally and grants immediate access. No Stripe variables
are needed and the webhook route is unavailable.

## Stripe test mode

Run a local Stripe test flow with a Stripe CLI webhook forwarder or a staging
webhook endpoint:

```sh
export STRIPE_SECRET_KEY=sk_test_...
export STRIPE_PRICE_ID=price_...
export STRIPE_WEBHOOK_SECRET=whsec_...

go run ./cmd/aris.study serve \
  --auth-config /secure/path/auth.json \
  --environment development \
  --billing-mode test \
  --public-url http://127.0.0.1:8080
```

Stripe's standard successful test card is `4242 4242 4242 4242`, with any
future expiry and any CVC. Staging uses the same test credentials and requires
its browser-facing URL:

```sh
go run ./cmd/aris.study serve \
  --auth-config /secure/path/auth.json \
  --environment staging \
  --billing-mode test \
  --public-url https://staging.example.com \
  --secure-cookies \
  --addr 0.0.0.0:8080
```

## Production

Production requires HTTPS, live Stripe credentials, a live $10/month Price,
and a live webhook secret:

```sh
export STRIPE_SECRET_KEY=sk_live_...
export STRIPE_PRICE_ID=price_...
export STRIPE_WEBHOOK_SECRET=whsec_...

go run ./cmd/aris.study serve \
  --auth-config /secure/path/auth.json \
  --environment production \
  --billing-mode live \
  --public-url https://learn.example.com \
  --secure-cookies \
  --addr 0.0.0.0:8080
```

The server validates the Price against Stripe during startup. A missing or
misconfigured billing value prevents production startup.

## Access behavior

Only an `active` subscription for the configured Price grants learner access.
The server returns HTTP 402 for protected learner routes when an account is
unpaid, incomplete, trialing, past due, paused, or canceled. The gate is
enforced on the API; hiding content in the browser is not the security boundary.
Removing the configured Price from an existing subscription also revokes access.

Checkout and portal creation require an authenticated learner session. Webhook
signatures are verified against the unmodified request body, processed
idempotently, and used to update the durable local billing projection. System
administrators, content administrators, and educators keep their operational
access without a learner subscription.
