# HTTP authority inventory

This inventory freezes the pre-authentication baseline and defines the role
boundary implemented by the API security layer.

| Surface | Learner | Educator | Content admin | System admin |
| --- | --- | --- | --- | --- |
| Health, runtime configuration | read | read | read | read |
| Learner-safe catalog and course content | read | read | read | read |
| Own profile, plan, work, answers, assistance, artifacts | read/write | read when assigned | read metadata | read |
| Own learning contract and Today selection | read/write | read when assigned | read metadata | read/write |
| Knowledge map, placement report, debrief, weekly outlook | read | read when assigned | read metadata | read |
| Raw course graphs and answer keys | no | no | read | read |
| Course mutation and release administration | no | no | write | write |
| Raw learner events and content analytics | no | assigned/aggregate | aggregate | read |
| Content report resolution | no | assigned | write | write |
| Remediation resolution/adjudication | no | assigned | write | write |
| Own study consent, assignment treatment, withdrawal | read/write | read when assigned | no | read |
| Study definitions, aggregate outcomes, model evaluation, launch gates | no | no | read/write | read/write |
| Debug routes | no | no | local debug only | local debug only |

Learner identity is derived from authenticated request context, never trusted
from a body or path alone. Every mutation accepts an idempotency key scoped to
principal, method, and route. Development mode may use explicit local bearer
tokens, but insecure anonymous access is opt-in and visibly reported.
