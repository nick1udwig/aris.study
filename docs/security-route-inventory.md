# HTTP authority inventory

This inventory defines the role boundary implemented by the API security
layer.

| Surface | Learner | Educator | Content admin | System admin |
| --- | --- | --- | --- | --- |
| Health, runtime configuration | read | read | read | read |
| Learner-safe catalog and course content | read | read | read | read |
| Own profile, plan, work, answers, assistance, artifacts | read/write | read when assigned | read metadata | read |
| Own onboarding, learning contract, and Today selection | read/write | read when assigned | read metadata | read/write |
| Knowledge map, placement report, debrief, weekly outlook | read | read when assigned | read metadata | read |
| Raw course graphs and answer keys | no | no | read | read |
| Course mutation and release administration | no | no | write | write |
| Raw learner events and content analytics | no | assigned/aggregate | aggregate | read |
| Content report resolution | no | assigned | write | write |
| Remediation resolution/adjudication | no | assigned | write | write |
| Own study consent, assignment treatment, withdrawal | read/write | read when assigned | no | read |
| Study definitions, aggregate outcomes, model evaluation, launch gates | no | no | read/write | read/write |
| Debug routes | own learner tools in explicit local debug mode | no | local debug only | local debug only |
| Username/password account creation | no | no | no | write |

Learner identity is derived from authenticated request context, never trusted
from a body or path alone. Every mutation accepts an idempotency key scoped to
principal, method, and route. Development mode may use explicit local bearer
tokens; the learner frontend uses only its HttpOnly cookie session.

When `--debug-ui` is explicit, an authenticated learner may use the debug
controls rendered in their own learner UI: raw page inspection, forced review,
and skip-as-correct. Learner-scoped mutations still enforce the path learner,
tenant, active queue, and current problem. Debug mode does not grant educator
access or any `/admin` authority, and every debug handler retains its own
service-level gate.
