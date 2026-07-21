# Authentication and mutation integrity

aris.study uses database-backed username/password accounts for learners and
opaque cookie sessions for the browser. There is no public registration route.
Only a `system_admin` bearer token may create an account through the
`create-learner` CLI.

## Password handling

The browser converts the UTF-8 password to a lowercase SHA-256 digest before
sending the login request. The backend never receives the original password.
It decodes that digest and stores only a uniquely salted Argon2id PHC string
using 64 MiB of memory, three iterations, and four lanes. SHA-256 is only the
browser-to-server input format; it is not the database password hash.

The browser digest is a password-equivalent: anyone who obtains it can replay
it as a login credential. HTTPS is therefore mandatory outside loopback
development. Browser-side hashing does not replace transport security.

## Create a learner account

Keep at least one long, random `system_admin` token in the static auth config.
Copy `auth.example.json` outside version control, replace its sample values,
and restrict the file to its owner. Start the backend with that file:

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
principals cannot use that route. Reusing an existing username is rejected.
The server creates the learner profile and login account in its configured
SQLite data directory. If that learner profile already exists, its tenant and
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
SHA-256 digest is stored in SQLite. The browser receives the token in a
host-only cookie with `HttpOnly`, `SameSite=Strict`, and a seven-day expiry.
Pass `--secure-cookies` in every HTTPS deployment so the cookie also has the
`Secure` attribute; omit it only for local HTTP development.

`POST /auth/logout` deletes the server-side session and expires the cookie.
Login failures return a generic message, unknown usernames take the same
Argon2id verification path, and repeated failures for a username/address pair
are throttled for fifteen minutes. Concurrent memory-hard password checks are
bounded to protect the server from resource exhaustion. Browser mutations must
also carry a same-host `Origin`, complementing the strict SameSite cookie.

When TLS terminates at a reverse proxy, preserve the original `Host` header so
same-origin validation sees the public application host.

## Operational bearer tokens

Static bearer tokens remain available for system administration, content
operations, educators, and automated CLI workflows. They are not used by the
learner frontend. Token entries may use `token_sha256` so the bearer secret is
not present in the config file. CLI requests read `ARIS_STUDY_TOKEN`.

Roles are:

- `learner`: may read and mutate only its own learner ID in its tenant.
- `educator`: may read learners in its tenant; raw event access remains
  separate from normal progress views.
- `content_admin`: may inspect raw course content, quality data, debug tools,
  and adjudication routes, but cannot create password accounts.
- `system_admin`: full operational access, including learner account creation.

## Idempotent mutations

Authenticated application POST, PUT, PATCH, and DELETE requests require an
`Idempotency-Key`. Keys are scoped to principal, method, and route. The server
hashes the request, durably stores the completed status, headers, and body, and
returns the stored response for an exact replay. Reusing a key with different
request bytes is rejected. The browser and CLI generate keys automatically.
