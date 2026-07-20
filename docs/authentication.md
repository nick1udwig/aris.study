# Authentication and mutation integrity

Aristutor requires bearer authentication for learner data, raw content,
debugging, analytics, adjudication, and every mutation. Public course
representations are redacted; raw answer keys are available only from the
admin course routes.

## Configure principals

Copy `auth.example.json` outside version control, replace every example token
with a long random value, and restrict the file to its owner. A token entry may
instead use `token_sha256` so the bearer secret is not present in the file.

Roles are:

- `learner`: may read and mutate only its own learner ID in its tenant.
- `educator`: may read learners in its tenant; raw event access is
  deliberately separate from normal progress views.
- `content_admin`: may inspect raw course content, content quality data,
  debug tools, and adjudication routes, but not ordinary learner records.
- `system_admin`: full operational access.

Start the server with the explicit configuration:

```sh
go run ./cmd/aristutor serve --auth-config /secure/path/auth.json
```

Open the learner application once with the matching learner and token:

```text
http://127.0.0.1:8080/?learner=learner&access_token=YOUR_TOKEN
```

The browser moves the token to session storage and removes it from the URL.
CLI commands read `ARISTUTOR_TOKEN`.

## Idempotent mutations

All POST, PUT, PATCH, and DELETE requests require an `Idempotency-Key`.
Keys are scoped to principal, method, and route. The server hashes the entire
request, durably stores the completed status, headers, and body, and returns
the stored response for an exact replay. Reusing a key with different request
bytes is rejected. The browser and CLI generate keys automatically.
