# HTTP authority inventory

This inventory defines the role boundary implemented by the API security
layer.

| Surface | Learner | Educator | Content admin | System admin |
| --- | --- | --- | --- | --- |
| Health, runtime configuration | read | read | read | read |
| Learner-safe catalog and course content | paid account read | read | read | read |
| Own profile, plan, work, answers, assistance, artifacts | read/write | tenant-scoped read | no | read/write |
| Own onboarding, learning contract, and Today selection | read/write | tenant-scoped read | no | read/write |
| Knowledge map, placement report, debrief, weekly outlook | read | tenant-scoped read | no | read |
| Raw course graphs and answer keys | no | no | read | read |
| Course mutation and release administration | no | no | write | write |
| Aggregate content analytics | no | no | tenant-scoped read | global or tenant-scoped read |
| Raw learner events and quality signals | no | no | no | read |
| Content report resolution | no | no | write | write |
| Remediation resolution/adjudication | no | no | write | write |
| Own study consent, assignment treatment, withdrawal | read/write | tenant-scoped read | no | read/write |
| Study definitions, aggregate outcomes, model evaluation, launch gates | no | no | read/write | read/write |
| Debug routes | own learner tools in explicit local debug mode | no | local debug only | local debug only |
| Public username/password self-registration | create own account | no | no | no |
| Administrative password account creation | no | no | no | write |
| Stripe Checkout, status, and customer portal | own account | no | no | no |

Learner identity is derived from authenticated request context, never trusted
from a body or path alone. Every mutation accepts an idempotency key scoped to
principal, method, and route. Development mode may use explicit local bearer
tokens; the learner frontend uses only its HttpOnly cookie session.

Unauthenticated clients may read health and runtime configuration, load static
frontend assets, register, sign in, inspect their cookie session, sign out, and
deliver signed Stripe webhooks. Catalog and course content are no longer public.
In Stripe billing modes, every other learner route passes a server-side paid
subscription check. Billing self-service stays reachable so an unpaid learner
can complete Checkout or manage an existing Stripe customer.

When `--debug-ui` is explicit, an authenticated learner may use the debug
controls rendered in their own learner UI: raw page inspection, forced review,
and skip-as-correct. Learner-scoped mutations still enforce the path learner,
tenant, active queue, and current problem. Debug mode does not grant educator
access or any `/admin` authority, and every debug handler retains its own
service-level gate. A content admin may invoke learner debug mutations only for
learners in the admin's tenant. The production `serve` command permits debug
mode only on a loopback listen address.
