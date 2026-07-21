# Today, learning contracts, and learner explanations

Proposal 1 is exposed as a proactive learning product rather than a course
picker plus chat. The same deterministic kernel now produces a learner-wide
plan, a capability map, placement explanations, debriefs, a weekly outlook,
and discovery across courses, bounded workspaces, and rights-cleared works.

## First-login onboarding

An authenticated learner whose newly provisioned password account still
requires onboarding and whose profile has no completed record sees a three-step
tour over the real learner interface. Existing accounts are migrated with the
requirement off, so this does not become a surprise tour for established
learners. The tour introduces the course
rhythm, spotlights the persistent tutor control and its question-time boundary,
points to the Studio & Reading curriculum, and then asks for one learning goal,
available course interests, and optional requests for courses that do not exist
yet. Completing the flow lands on the usable course library; it is not a
separate tutorial application.

`PUT /learners/{learner}/onboarding` completes the interview once. The
`onboarding_completed` event stores the versioned interview and completion
time. Selected catalog courses become a priority-four initial learning goal,
while the goal, selected course titles, and requested course ideas are added to
the learner's interests for recommendations and tutor context. The learning
contract, interests, and onboarding record update in the same event/projection
transaction and replay together. A repeated completion returns the existing
result instead of replacing the original interview. The same transaction also
clears the account's first-login requirement.

## Learning contract

`GET` and `PUT /learners/{learner}/learning-contract` read and replace the
authenticated learner's contract. A contract contains:

- a rolling weekly minute budget and default session length;
- prioritized goals targeting current course releases or exact capabilities;
- optional deadlines, motivations, preferred modalities, and constraints; and
- a server-assigned version, policy version, and update time.

Every target is validated against the active immutable catalog release. An
update is an idempotent `learning_contract_updated` event and is replayed into
the learner projection. Goals affect ranking but never make locked work
eligible.

## Today policy

`GET /learners/{learner}/today?minutes=20` is read-only and deterministic. It
collects candidates from every loaded course and applies this order:

1. resume an active course, Studio, dialogue, source-response, or Great Works
   attempt without losing its fresh-item boundary;
2. perform actionable remediation or a due clean confirmation;
3. protect due retrieval and active placement;
4. use remaining time for prerequisite-ready, goal-aligned acquisition.

Within those hard classes, candidates are ranked by expected durable gain per
estimated minute. Confidence, estimated recall, deadline proximity, goal
priority, and review cost avoided are visible inputs. The rolling weekly
budget caps available work. If required work does not fit, acquisition does not
silently displace it.

Each result states what, why now, goal served, prerequisite status, estimated
time, estimated recall, review cost avoided, and whether it is protected by a
hard learning constraint. Up to five valid alternatives explain why they were
not selected first.

`POST /learners/{learner}/today/start` revalidates the candidate against a
fresh plan, then creates exactly one validated course queue or activity
attempt. Delayed workspace stages remain visible with their availability time
but cannot be started early. Choosing something other than the first
recommendation is allowed and records a
`today_plan_overridden` event with the selected and recommended IDs. Agents do
not create eligibility or commit queues.

## Inspectable learner model

- `GET /learners/{learner}/knowledge-map` shows each course node's readiness,
  prerequisites, goal path, recovery/review state, and underlying capability
  acquisition, retention, transfer, fluency, independence, confidence, and
  evidence count.
- `GET /learners/{learner}/courses/{course}/placement-report` distinguishes
  sampled demonstrations, uncertainty, provisional inference, and the current
  recommended frontier.
- `GET /learners/{learner}/debrief?session={session}` summarizes active time,
  satisfactory attempts, independent versus assisted criterion evidence,
  capabilities practiced, required follow-up, and the next recommendation.
- `GET /learners/{learner}/weekly-outlook` reports the rolling workload budget,
  upcoming capability reviews, goal deadlines, suggested session count, and
  the next three focus items.

The learner frontend provides these as Today, Map, Plan, Placement report, and
Session debrief workspaces. It permits an explicit valid alternative instead
of hiding scheduling behind a model-generated answer.

`GET /learners/{learner}/search?q=...` searches learner-safe metadata for
courses, lessons, generic workspaces, Studio activities, reading guides, and
rights-cleared works. Results can begin or resume the relevant surface. Search
never indexes problem answers, rubrics hidden by a support policy, source
bodies, annotations, artifacts, or dialogue.
