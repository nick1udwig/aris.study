# Authentication and mutation integrity

The HTTP server requires PostgreSQL through `DATABASE_URL`; see
[PostgreSQL operations](postgresql.md).

aris.study uses database-backed username/password accounts for learners and
opaque cookie sessions for the browser. Learners can create accounts through
the public registration form. In Stripe billing modes, a new account receives
a session immediately but learner content remains inaccessible until its paid
subscription is active. See [Billing](billing.md).

A `system_admin` bearer token may also create an account through the
`create-learner` CLI. Operational roles are not converted into public learner
accounts and are not subject to the learner subscription gate.

## Password handling

The browser converts the UTF-8 password to a lowercase SHA-256 digest before
sending the login request. The backend never receives the original password.
It decodes that digest and stores only a uniquely salted Argon2id PHC string
using 64 MiB of memory, three iterations, and four lanes. SHA-256 is only the
browser-to-server input format; it is not the database password hash.

The browser digest is a password-equivalent: anyone who obtains it can replay
it as a login credential. HTTPS is therefore mandatory outside loopback
development. Browser-side hashing does not replace transport security.

## Create a learner account administratively

Keep at least one long, random `system_admin` token in the static auth config.
Copy `auth.example.json` outside version control, replace every blank token,
and restrict the file to its owner. Blank, non-ASCII, whitespace-containing,
and plaintext tokens shorter than 32 bytes are rejected at startup. For
example, generate a secret with `openssl rand -base64 32`; alternatively
configure its lowercase SHA-256 digest as `token_sha256` so the bearer secret
is not stored in the file. Start the backend with that file:

```sh
go run ./cmd/aris.study serve \
  --auth-config /secure/path/auth.json \
  --secure-cookies
```

Generate the same SHA-256 hex value the browser will generate, then pass it to
the admin CLI. The username is also the learner ID:

```sh
read -rsp 'New learner password: ' ARIS_STUDY_NEW_PASSWORD; echo
ARIS_STUDY_PASSWORD_SHA256="$(printf %s "$ARIS_STUDY_NEW_PASSWORD" | sha256sum | cut -d' ' -f1)"
unset ARIS_STUDY_NEW_PASSWORD

ARIS_STUDY_TOKEN="$SYSTEM_ADMIN_TOKEN" \
  go run ./cmd/aris.study create-learner learner "$ARIS_STUDY_PASSWORD_SHA256" \
  --api https://learn.example.com

unset ARIS_STUDY_PASSWORD_SHA256
```

Alternatively, pass the raw password with `--raw-password`; the CLI converts it
to the same lowercase SHA-256 digest before sending the request:

```sh
read -rsp 'New learner password: ' ARIS_STUDY_NEW_PASSWORD; echo
ARIS_STUDY_TOKEN="$SYSTEM_ADMIN_TOKEN" \
  go run ./cmd/aris.study create-learner learner "$ARIS_STUDY_NEW_PASSWORD" \
  --raw-password --api https://learn.example.com
unset ARIS_STUDY_NEW_PASSWORD
```

Because the raw value is a command-line argument, it may be visible briefly in
the local process list. Prefer the pre-hashed workflow on shared machines.

The command calls `POST /admin/learners`; ordinary learner and content-admin
principals cannot use that route. The browser registration form instead calls
`POST /auth/register`. Reusing an existing username is rejected by either
route.
Public registration also rejects a username belonging to a pre-provisioned
learner profile, so it cannot claim operationally created learner data. Only
the authenticated administrative workflow may attach a login to such a profile.
The server creates the learner profile and login account in its configured
PostgreSQL database. If that learner profile already exists, its tenant and
learning state are preserved while the login account is added.

Newly created password accounts are marked for the short first-login
onboarding flow. Completing that interview durably clears the marker. The
schema migration leaves pre-existing accounts unmarked, so an upgrade does not
force established learners through a new-user tour.

The SHA-256 value is a reusable credential. Do not commit it, log it, paste it
into chat, or retain it in shell history. On a shared server, prefer running
this one-time command from a protected administrative shell.

## Browser sessions

Successful login creates a random 256-bit opaque session token. Only its
SHA-256 digest is stored in PostgreSQL. The browser receives the token in a
host-only cookie with `HttpOnly`, `SameSite=Strict`, and a seven-day expiry.
HTTPS deployments use the `__Host-aris_study_session` cookie name and the
`Secure` attribute, preventing a sibling host from setting a competing Domain
cookie. A non-loopback `--addr` is rejected unless `--secure-cookies` is
present; omit it only for loopback HTTP development.

`POST /auth/logout` deletes the server-side session and expires the cookie.
Login failures return a generic message, unknown usernames take the same
Argon2id verification path, and repeated failures are throttled per
username/address pair, per username across addresses, and across usernames at
one address for fifteen minutes.
The in-memory limiter has a fixed entry bound, and concurrent memory-hard
password checks are bounded to protect server resources. Login requires an
explicit same-origin `Origin` or `Referer`. Cookie-authenticated mutations also
require browser provenance, and protected requests reject cross-site and
same-site Fetch Metadata values. These checks complement the strict SameSite
cookie rather than replacing it.

Public registrations are also capped per observed address for fifteen minutes,
and successful registrations count toward that cap to bound account creation.

When TLS terminates at a reverse proxy, preserve the original `Host` header so
same-origin validation sees the public application host. The built-in login and
registration limiters observe the TCP peer address; multi-instance or
reverse-proxy deployments should also enforce account-entry throttling at the
trusted edge.

## Operational bearer tokens

Static bearer tokens remain available for system administration, content
operations, educators, and automated CLI workflows. They are not used by the
learner frontend. Token entries may use `token_sha256` so the bearer secret is
not present in the config file. CLI requests read `ARIS_STUDY_TOKEN`.

Roles are:

- `learner`: may read and mutate only its own learner ID in its tenant.
- `educator`: may read learners in its tenant; raw event access remains
  separate from normal progress views.
- `content_admin`: may inspect raw course content, aggregate quality data,
  same-tenant learner debug tools in explicit local debug mode, and
  adjudication routes, but cannot create password accounts or read the global
  raw learner-event stream.
- `system_admin`: full operational access, including learner account creation
  and the global raw event stream.

Aggregate content analytics are tenant-scoped for content administrators.
`/analytics/signals` contains learner identifiers and raw learner/tutor text,
so HTTP access to that surface is restricted to system administrators; system
administrators may optionally select one tenant with the `tenant` query.

`--debug-ui` exposes answer keys and forced learner mutations, so `serve`
accepts it only on a loopback listen address. It must never be enabled on a
shared or public deployment.

## Idempotent mutations

Authenticated application POST, PUT, PATCH, and DELETE requests require an
`Idempotency-Key`. Keys are scoped to principal, method, and route. The server
hashes the request, durably stores the completed status, headers, and body, and
returns the stored response for an exact replay. Reusing a key with different
request bytes is rejected. Ambiguous keys and mutation bodies larger than 8
MiB are rejected. The browser and CLI generate keys automatically. Fetching
the next work item is state-changing and therefore uses `POST`, not `GET`.

All responses receive clickjacking, MIME-sniffing, referrer, and permissions
headers. Secure-cookie deployments also emit HSTS. The HTTP server bounds
request headers and read, write, and idle time. The write limit is fifteen
minutes to accommodate model-backed requests; deployments should set matching
or stricter proxy timeouts for their model latency.

## Current assurance boundaries

Sessions have a seven-day absolute lifetime but no separate idle timeout. The
account system does not yet provide email verification, MFA, or self-service
password change and recovery. Usernames are therefore not a recovery channel.
Educator authority is tenant-wide rather than assignment-specific.
Deployments that need those controls must add them before treating this as a
high-assurance or multi-school identity system.
