const { writeCoursePackage } = require('../sol-u-v1-builder');

function visual(id, title, subtitle, alt, caption, stages, accent = '#4f46e5') {
  return { id, title, subtitle, alt, caption, stages, accent, eyebrow: 'ARISTUTOR OWNER TOUR' };
}

const nodes = [
  {
    id: 'aristutor-owner-map',
    title: 'System promise',
    summary: 'Explain Aristutor’s product promise and locate the five runtime areas that jointly keep that promise.',
    tags: ['orientation', 'architecture', 'ownership'],
    visual: visual(
      'aristutor-v1-owner-map',
      'The repository at owner altitude',
      'Start with responsibilities; open implementation files only after the path is clear.',
      'Five numbered cards flow from authored course files through catalog loading, learner policy, HTTP delivery, and browser or CLI clients. Each card names its repository area and responsibility.',
      'Use the map to decide which subsystem owns a change before opening a large implementation file.',
      [
        { heading: 'Course truth', body: 'course-graphs plus schema define teachable content' },
        { heading: 'Catalog', body: 'store and graph code validate connected curriculum' },
        { heading: 'Learner policy', body: 'service code chooses valid adaptive work' },
        { heading: 'Delivery', body: 'server exposes the policy as HTTP operations' },
        { heading: 'Clients', body: 'browser and CLI project the same work cycle' },
      ],
    ),
    knowledgePoints: [{
      id: 'aristutor-system-contract',
      title: 'Responsibility map',
      exposition: `Aristutor is an MVP for an **agent-assisted tutor**, but the model is not the source of truth. A *course graph* is a set of lesson nodes connected by learning relationships. Each lesson node is a schedulable unit; each knowledge point inside it is an independently assessable capability; each problem supplies evidence about that capability. The graph says what may be taught. Learner records say what has happened. Deterministic policy says what is currently valid. Models may propose or explain within those boundaries.

At owner altitude, the repository has five responsibility areas:

1. \`course-graphs/\` and the course-builder skill contain authored curriculum truth and its quality checks.
2. \`pkg/aristutor/store.go\`, \`graph.go\`, and \`curriculum_graph.go\` load that truth and reject invalid IDs, endpoints, cycles, media paths, or problem partitions.
3. \`pkg/aristutor/service.go\` coordinates learner work. Focused policy files compute readiness, review timing, remediation, queue selection, tutoring, grading, and content versions.
4. \`pkg/aristutor/server.go\` maps those service operations to HTTP. \`cmd/aristutor/\` supplies the executable, operational commands, developer server, and trajectory harnesses.
5. \`frontends/learn/\` is the learner application; \`frontends/view-graph/\` is a separate inspection tool.

The central design rule is **constrained assistance**: authored graphs and stored evidence establish invariants; deterministic code enforces them; a model operates only on sanitized context and its output is validated. This explains why a queue planner belongs behind the service rather than inside the browser, and why changing a lesson file can affect both presentation and content-version evidence.`,
      example: `A maintainer reports, “The learner sees a lesson whose prerequisites are not mastered.” Start from the responsibility map. The browser rendered a work item, but it did not decide eligibility. The HTTP handler delivered the item, but the service owns the work-cycle decision. The service obtains readiness from the curriculum graph and obtains learner mastery from the repository. The first investigation path is therefore \`service.NextWorkItem\` or queue construction → curriculum frontier calculation → learner projection. Opening CSS or the model prompt first would inspect consumers rather than the owner of the invariant.`,
      problemContext: `Aristutor separates authored course truth, catalog validation, learner policy, HTTP delivery, and clients. Authored graphs and stored learner evidence establish invariants; deterministic service code enforces them; models may assist only within validated boundaries.`,
      cases: [
        {
          prompt: 'A learner card displays the wrong course description, while the API response already contains that same wrong description. Identify the first repository area to inspect and explain why.',
          rubric: 'The response must begin with authored course truth or catalog loading, distinguish the API payload from client rendering, and justify the ownership choice.',
          answer: 'Inspect the canonical JSON under course-graphs first, then its loading path if the file is correct. Because the API already carries the wrong text, the browser is faithfully projecting upstream course data rather than inventing the description.',
        },
        {
          prompt: 'A proposed fix moves prerequisite eligibility checks into frontends/learn so the UI can hide invalid lessons. Which assessment best matches the architecture?',
          choices: [
            'Accept it because the learner frontend owns every visible lesson decision.',
            'Reject it as the sole fix because service and graph policy must prevent invalid work for every client.',
            'Move all course JSON into the frontend so no backend eligibility check is needed.',
            'Ask the queue-planning model to remember prerequisites without deterministic validation.',
          ],
          correct: 1,
          rubric: 'Choice B is correct because learner eligibility is a backend invariant shared by browser and CLI clients; UI hiding may be supplementary but cannot be the enforcement boundary.',
        },
        {
          prompt: 'A model proposes a queue item for a node outside the current frontier. Name the component that may propose the item, the component that must reject it, and the source of the frontier fact.',
          rubric: 'The response must assign proposal to the planner/model, rejection to deterministic service or graph validation, and frontier truth to the course graph combined with learner mastery.',
          answer: 'The planner model may propose the item. The service/curriculum validation boundary must reject it. The frontier is computed from authored prerequisite edges and the learner’s stored mastery projection.',
        },
        {
          prompt: 'A change adds an audio lesson asset. List the minimum owner-level path the asset must cross before a learner can use it safely.',
          rubric: 'The path must include declaration beside course truth, confined catalog/media validation, service delivery, an HTTP media route, and a client renderer or fallback.',
          answer: 'Declare the asset and reference in the course graph, pass graph and confined-path validation, resolve it through the store/service media boundary, serve it through the course-media route, and render it in the learner client with the required accessibility data.',
        },
        {
          prompt: 'A maintainer wants to change how overdue reviews outrank new lessons. Give the high-level investigation order without naming more than three implementation files.',
          rubric: 'The response must start at deterministic learner policy, include the state inputs it consumes, and leave client or model code until after the policy owner.',
          answer: 'Start in queue_selector.go for ranking, then review_scheduler.go or the review records it defines, then service.go where the selector is coordinated. Inspect the client or planner only if the selected queue is correct but later displayed or merged incorrectly.',
        },
        {
          prompt: 'An engineer says, “Aristutor is an LLM wrapper, so any incorrect next lesson is primarily a prompt bug.” Evaluate that claim using the system contract.',
          rubric: 'The response must reject the blanket claim and explain both deterministic local selection and validation of model-planned work.',
          answer: 'The claim is wrong. Aristutor can create a deterministic local queue floor, and model additions remain constrained by frontier, due-review, deduplication, and stale-state checks. A bad next lesson can arise in graph data, learner state, selector policy, validation, or only then the prompt/model.',
        },
      ],
    }],
  },
  {
    id: 'aristutor-golden-path',
    title: 'Golden request path',
    summary: 'Trace one learner action from the browser through HTTP, service policy, persistence, and back to the next screen.',
    tags: ['architecture', 'http', 'golden-path'],
    visual: visual(
      'aristutor-v1-golden-path',
      'One answer, end to end',
      'A narrow trace gives maintainers a stable reading order through the repository.',
      'Five numbered cards show a learner answer moving from frontend state to an HTTP answer route, service validation and evaluation, transactional persistence, then refreshed work and profile state.',
      'Follow this path before branching into individual scheduling or grading algorithms.',
      [
        { heading: 'Browser event', body: 'main.js packages current work identifiers and answer' },
        { heading: 'HTTP route', body: 'server decodes the request and supplies route IDs' },
        { heading: 'Service gate', body: 'submission is matched to current queue and content' },
        { heading: 'Repository', body: 'attempt event and projection commit together' },
        { heading: 'Next state', body: 'profile and work refresh drive the next screen' },
      ],
      '#0f766e',
    ),
    knowledgePoints: [{
      id: 'aristutor-request-trace',
      title: 'Boundary trace',
      exposition: `The quickest way to understand Aristutor is to trace one complete learner action. A **boundary** is the point where data changes owner or representation. For a submitted answer, the important boundaries are browser state → HTTP JSON → service command → repository transaction → refreshed projection.

In \`frontends/learn/src/main.js\`, the current work item supplies course, queue, node, knowledge-point, and problem IDs. \`api.js\` sends a JSON request. The route in \`pkg/aristutor/server.go\` decodes the body, fills authoritative path IDs, and calls \`Service.SubmitAnswer\`. The service verifies that the problem belongs to the current course and work context, verifies the content version that was actually served, chooses deterministic multiple-choice grading or the written-answer evaluator, and records the attempt. The SQLite repository appends the immutable event and updates affected projections in one transaction. The client then marks satisfactory work locally and refreshes the learner profile or next work item.

This path is deliberately layered. The handler should not recreate mastery policy. The frontend should not receive hidden calibration answers. The repository should not choose pedagogical work. The model evaluator should not decide which problem was served. When diagnosing a defect, find the first boundary at which observed data diverges from expected data; that boundary sharply reduces the search space.`,
      example: `Suppose the browser sends answer \`B\` for problem \`p7\`, but the response says “problem does not belong to the active item.” Inspect the browser payload first: it names queue \`q2\`, while the current work response names \`q3\`. The HTTP route merely forwards both identifiers. The service correctly rejects stale work. The first divergence is browser state → HTTP JSON, so the likely fix is stale client state or a missing work refresh, not evaluator calibration.`,
      problemContext: `For an Aristutor answer, the normal ownership path is browser state → HTTP JSON route → Service.SubmitAnswer validation/evaluation → one repository transaction → refreshed learner/work projection. Diagnose a defect at the first boundary where actual data differs from expected data.`,
      cases: [
        {
          prompt: 'The browser request names the correct problem, and the HTTP handler logs the correct IDs, but the service reports that the queue ID is stale. Where is the first failing boundary, and which invariant is protecting the learner?',
          rubric: 'The response must place the failure at the handler-to-service/current-state boundary and explain that answers cannot be attributed to a replaced queue attempt.',
          answer: 'The request crosses the browser and HTTP boundaries correctly; it fails when the service compares it with current learner state. The queue-scope invariant prevents an answer from an old attempt being counted in a newly rotated queue.',
        },
        {
          prompt: 'A written answer is stored as satisfactory, but the response shown in the browser says unsatisfactory. Logs show the evaluator returned satisfactory and the transaction stored it. Which observation should be checked next?',
          choices: [
            'The course prerequisite edges, because they render evaluation text.',
            'The tokenizer used by the compiler comparison course.',
            'The response payload and frontend state update after the repository commit.',
            'The planner prompt, because every browser string comes from queue planning.',
          ],
          correct: 2,
          rubric: 'Choice C follows the first-divergence method: evaluation and persistence are correct, so inspect the outbound response and client projection rather than earlier policy.',
        },
        {
          prompt: 'A developer adds rubric text to the learner work response to simplify client-side grading. Identify two boundary violations this creates.',
          rubric: 'The response must identify exposure of hidden calibration data and relocation of authoritative grading from the service/evaluator into an untrusted client.',
          answer: 'It leaks the answer-calibration rubric to the learner and invites the browser to make or imitate an authoritative grading decision. The service should keep calibration data private and return only the evaluation result and allowed hint.',
        },
        {
          prompt: 'Put these observations in the order a submitted answer encounters them: event/projection commit, JSON body decoding, content-version check, DOM click handler, profile refresh.',
          rubric: 'The exact order must be DOM click handler, JSON body decoding, content-version check, event/projection commit, profile refresh.',
          answer: 'DOM click handler → JSON body decoding → content-version check → event/projection commit → profile refresh.',
        },
        {
          prompt: 'A learner double-submits the same visible answer after the first request rotated the queue. Explain why checking only problem ID is insufficient.',
          rubric: 'The response must include queue/attempt scope and explain how identical content IDs can occur in different learner-state moments.',
          answer: 'The same problem ID may be visible across retries or reviews. The queue ID, node and knowledge-point context, current work state, and content version identify the actual attempt. After rotation, the old submission must not count toward the new attempt.',
        },
        {
          prompt: 'An API integration test gets a 400 response before any repository event appears. Give a two-step localization procedure using the golden path.',
          rubric: 'The response must inspect route decoding/path identity first and then service precondition validation, while explaining why persistence is downstream.',
          answer: 'First check whether the route and JSON decoder accepted the required fields and overlaid the path IDs. If so, inspect the first service precondition that rejected the command. No event is expected because the request never reached the transactional recording boundary.',
        },
      ],
    }],
  },
  {
    id: 'aristutor-course-truth',
    title: 'Course truth',
    summary: 'Validate a course artifact and explain how canonical discovery becomes a catalog-wide curriculum graph.',
    tags: ['course-graph', 'catalog', 'validation'],
    visual: visual(
      'aristutor-v1-course-truth',
      'From JSON files to trusted curriculum',
      'Validation becomes broader at each boundary.',
      'Five cards flow from canonical course JSON through strict decoding, local graph validation, catalog assembly, and a trusted curriculum used by services.',
      'A later validation stage may reject relationships that no single course can see.',
      [
        { heading: 'Discovery', body: 'canonical v0 files win over comparison artifacts' },
        { heading: 'Decode', body: 'unknown fields and malformed records fail' },
        { heading: 'Local graph', body: 'IDs edges media and problem banks validate' },
        { heading: 'Catalog graph', body: 'global IDs endpoints and cycles validate' },
        { heading: 'Runtime truth', body: 'services query one trusted curriculum' },
      ],
      '#7c3aed',
    ),
    knowledgePoints: [{
      id: 'aristutor-catalog-contract',
      title: 'Catalog assembly',
      exposition: `A course file is not trusted merely because it is valid JSON. Aristutor turns files into runtime truth in widening validation stages.

Discovery recursively scans the configured course root. A file ending \`-sol-u-v0.json\` is **canonical** in its directory: if one or more canonical files exist there, comparison JSON such as \`-sol-u-v1.json\` is ignored at runtime. Source-map sidecars are also ignored. Strict decoding then rejects unknown fields and trailing data. \`NewGraph\` validates one course: stable IDs, structured problems, explicit acquisition/review partitions, local edges, media declarations, and node references. \`NewCurriculumGraph\` combines all loaded courses, creates qualified cross-course edges, requires catalog-wide node-ID uniqueness while learner projections use bare node IDs, and detects prerequisite cycles spanning files.

Three edge kinds have different behavioral meanings. A **prerequisite** points from required earlier work to dependent later work and gates readiness. An **encompassing** edge points from richer later work back to an earlier capability it necessarily practices, granting weighted implicit review. An **association** records a useful connection but neither gates nor grants mastery. A dependency label should name the task witness: the exact step in the later task that uses the earlier capability.

The result is a catalog that policy code may query without rechecking basic structural truth on every request.`,
      example: `Directory \`course-graphs/logic/\` contains \`logic-sol-u-v0.json\`, \`logic-sol-u-v1.json\`, and \`logic-sol-u-v1.source-map.json\`. Discovery selects only the v0 course. If that course declares node \`truth-table\` and another canonical course also declares bare node ID \`truth-table\`, each local graph is individually valid, but catalog assembly fails with both origins. Renaming or qualifying learner-state keys is required; silent override would corrupt mastery attribution.`,
      problemContext: `Aristutor discovers canonical *-sol-u-v0.json files, strictly decodes them, validates each local graph, then validates the combined catalog. Prerequisite edges gate readiness, encompassing edges grant weighted practice from richer work to earlier work, and associations do neither.`,
      cases: [
        {
          prompt: 'A directory contains alpha.json, alpha-sol-u-v0.json, alpha-sol-u-v1.json, and alpha-sol-u-v1.source-map.json. Which files become runtime course entries, and why?',
          rubric: 'The response must select only alpha-sol-u-v0.json and explain canonical precedence plus sidecar exclusion.',
          answer: 'Only alpha-sol-u-v0.json is loaded. The canonical suffix takes precedence over comparison JSON in the same directory, and the source-map sidecar is never a course entry.',
        },
        {
          prompt: 'Course A and Course B each pass validate-course, but both contain node ID common-root. What should validate-catalog do?',
          choices: [
            'Keep whichever file sorts last.',
            'Merge the two nodes because their IDs match.',
            'Allow the collision when course titles differ.',
            'Fail and report both origins because learner projections still use bare node IDs.',
          ],
          correct: 3,
          rubric: 'Choice D is required by catalog-wide node identity; local validity cannot prove uniqueness across course files.',
        },
        {
          prompt: 'A later synthesis lesson necessarily performs an earlier estimation procedure. Write the edge direction and kind that can grant implicit review of the earlier lesson.',
          rubric: 'The response must use an encompassing edge from the later synthesis node to the earlier estimation node and mention a weight at most 1 if supplied.',
          answer: 'Declare later-synthesis → earlier-estimation with kind encompassing. Its label should name the estimation step performed by the synthesis problems; an optional positive weight no greater than 1 discounts the credit.',
        },
        {
          prompt: 'Two course files form prerequisite edges A→B and B→C locally. A cross-course edge adds C→A. Explain which validator can see the decisive defect.',
          rubric: 'The response must identify catalog validation and explain that the cycle is visible only after local and cross-course edges are assembled.',
          answer: 'Each course may be locally acyclic, but validate-catalog/NewCurriculumGraph sees A→B→C→A across the assembled catalog and must reject it.',
        },
        {
          prompt: 'A course author connects “fractions” to “probability” only because learners often study them near each other. Choose an edge kind and state what it must not do.',
          rubric: 'The response must choose association and deny both readiness gating and implicit mastery/review credit.',
          answer: 'Use an association. It may support navigation or similarity, but it must not block probability until fractions is mastered and must not treat probability practice as fraction review without a task witness.',
        },
        {
          prompt: 'A new problem omits reserved_for_review. The JSON parser can still decode the null pointer field. Explain why the course must nevertheless fail local graph validation.',
          rubric: 'The response must tie the explicit flag to the acquisition/review partition contract and prevent accidental exposure or starvation of review items.',
          answer: 'Every problem must explicitly state whether it is available during acquisition or held for later review. An omitted flag makes that instructional partition ambiguous, so NewGraph must reject the bank rather than guess.',
        },
      ],
    }],
  },
  {
    id: 'aristutor-frontier-policy',
    title: 'Readiness frontier',
    summary: 'Calculate the selected course’s unmastered nodes whose complete prerequisite set is mastered.',
    tags: ['curriculum', 'frontier', 'readiness'],
    visual: visual(
      'aristutor-v1-frontier-policy',
      'Readiness is a graph query',
      'Only prerequisites gate; course scope controls what the query returns.',
      'Four cards flow from catalog prerequisite edges and mastery records through a readiness predicate to a sorted course-local frontier.',
      'External prerequisites may gate a local node without appearing in the returned frontier.',
      [
        { heading: 'Catalog edges', body: 'qualified prerequisite links define required work' },
        { heading: 'Mastery map', body: 'learner projection marks completed node IDs' },
        { heading: 'Predicate', body: 'unmastered node plus every prerequisite mastered' },
        { heading: 'Course frontier', body: 'eligible local node IDs return in stable order' },
      ],
      '#2563eb',
    ),
    knowledgePoints: [{
      id: 'aristutor-readiness-calculation',
      title: 'Frontier calculation',
      exposition: `The **knowledge frontier** is the set of new lesson nodes a learner may begin now. For a selected course, a node belongs to the frontier exactly when (1) the node is not mastered and (2) every prerequisite node is mastered. Root nodes have no prerequisites, so an unmastered root is eligible. Results are sorted for determinism.

Readiness uses only prerequisite edges. Association edges may affect similarity; encompassing edges may affect review coverage. Neither unlocks a lesson. In the curriculum-wide graph, a prerequisite may live in another course. That external mastery can gate a local node, but the frontier result remains scoped to nodes in the selected course. This avoids returning work from a different course while still honoring connected curriculum truth.

The frontier is not the same as “the next item.” Queue policy may prefer due review or active remediation. The frontier is an eligibility set consumed by later policy. Keeping the query pure makes bugs easier to localize: if the set is wrong, inspect graph direction, qualified endpoints, and mastery. If the set is right but selection is wrong, inspect the queue selector.`,
      example: `Course M contains roots A and B, with A→C and B→C as prerequisites. It also contains D with external prerequisite X from Course N. The learner has mastered A and X, but not B, C, or D. A and B are roots; A is already mastered, so B is frontier. C is blocked by B. D is frontier because X is mastered. The selected Course M frontier is [B, D]; external node X never appears in the result.`,
      problemContext: `For a selected course, Aristutor’s frontier contains each unmastered local node whose every qualified prerequisite is mastered. Roots have no prerequisites. Association and encompassing edges do not gate readiness, and external prerequisites can gate a local node without being returned.`,
      cases: [
        {
          prompt: 'Nodes R and S are roots. R→T and S→T are prerequisites. The learner has mastered R only. Calculate the frontier.',
          rubric: 'The response must return S only and explain that T remains blocked by its unmastered prerequisite S.',
          answer: 'The frontier is [S]. R is already mastered, S is an unmastered root, and T is blocked because not every prerequisite is mastered.',
        },
        {
          prompt: 'Local node L has one prerequisite, external node E in another course. E is mastered and L is not. What does the selected local-course frontier contain?',
          choices: [
            'Both E and L, because the edge crosses courses.',
            'Only E, because prerequisites always replace dependents.',
            'Only L, because E gates readiness but is outside the selected course.',
            'Neither node, because cross-course prerequisites cannot unlock lessons.',
          ],
          correct: 2,
          rubric: 'Choice C applies qualified gating while preserving course-local output scope.',
        },
        {
          prompt: 'A is associated with B, and A is mastered while B is not. B has no prerequisite edges. Decide whether B is frontier and justify the edge semantics.',
          rubric: 'The response must include B because it is an unmastered root and state that association is not a readiness gate.',
          answer: 'B is frontier. Its association with A may support relatedness calculations, but B has no prerequisites and remains an eligible unmastered root.',
        },
        {
          prompt: 'A learner’s frontier is correctly [P, Q], but the next queue contains due review R. Is that evidence of a frontier bug?',
          rubric: 'The response must say no and distinguish eligibility for new lessons from queue policy that may prioritize due review.',
          answer: 'No. P and Q are eligible new lessons; R can still be the next item because queue selection may prioritize due or remediation work over frontier lessons.',
        },
        {
          prompt: 'Edges are A→C and B→C. The learner record accidentally marks C mastered but leaves A and B unmastered. Calculate the frontier without “repairing” the inconsistent record.',
          rubric: 'The response must return A and B, exclude mastered C, and avoid inferring prerequisite mastery from dependent mastery.',
          answer: 'The frontier is [A, B]. Both roots are unmastered. C is excluded because its record says it is mastered; the frontier query does not backfill mastery into A or B.',
        },
        {
          prompt: 'A proposed implementation treats an encompassing edge S→P as another incoming prerequisite for S. Explain the observable readiness error.',
          rubric: 'The response must explain that encompassing points from richer S back to earlier P for review credit and must not require P through that edge; actual prerequisite edges alone gate S.',
          answer: 'It reverses the policy meaning. S→P says successful S may practice P; it does not make P a prerequisite merely by being encompassing. Counting it as a gate can incorrectly block S or conflate credit with readiness.',
        },
      ],
    }],
  },
  {
    id: 'aristutor-state-transaction',
    title: 'Durable learner state',
    summary: 'Explain how immutable events and transactional SQL projections provide both history and fast current-state reads.',
    tags: ['events', 'sqlite', 'state'],
    visual: visual(
      'aristutor-v1-state-transaction',
      'One fact, two durable views',
      'The event explains history; projections make current policy cheap to query.',
      'Five cards show a validated command becoming an immutable event and several SQL projection updates inside one transaction before a committed learner profile is returned.',
      'A commit publishes the audit event and all affected current-state rows together.',
      [
        { heading: 'Validated command', body: 'service supplies learner course queue and evidence' },
        { heading: 'Immutable event', body: 'typed payload records what happened and when' },
        { heading: 'Projection writes', body: 'mastery review queue attempts and metadata update' },
        { heading: 'Commit', body: 'event and projections become visible atomically' },
        { heading: 'Current profile', body: 'policy reads indexed state without replaying history' },
      ],
      '#b45309',
    ),
    knowledgePoints: [{
      id: 'aristutor-event-projection-contract',
      title: 'Atomic projection',
      exposition: `Aristutor stores learner history in SQLite. An **event** is an immutable, typed record of something that happened, such as \`problem_answered\`, \`lesson_completed\`, or \`diagnostic_cancelled\`. A **projection** is current state derived from those facts, such as a mastery row, review schedule, active queue, or work position.

Events and projections solve different problems. The event log supports explanation and replay. Normalized SQL projections support fast policy queries and transactional constraints. The repository interface keeps service code independent of SQLite-specific DDL and query syntax. In the SQLite implementation, a command’s event append and every affected projection write occur in one transaction. If any projection update fails, the event must not commit alone; if the event append fails, projections must not claim the action occurred.

\`ApplyEvent\` is the semantic reducer: it describes how an event changes an in-memory learner profile and provides replay behavior. The SQL repository mirrors those state transitions transactionally. This dual view makes an invariant testable: replayed state and persisted projection should agree.

Course graphs remain file-backed. Learner state is database-backed. That boundary matters for future PostgreSQL migration: a new repository can own learner data while delegating course loading to the existing file store.`,
      example: `A satisfactory answer produces a \`problem_answered\` event with queue, knowledge-point, problem, evaluator, duration, and content-version evidence. In the same transaction, the attempt table gains a row and the learner’s completed-problem projection changes. If the insert violates a constraint, rolling back both prevents a later queue finish from seeing completion that has no audit event—or an audit event whose completion was lost.`,
      problemContext: `Aristutor records immutable typed learner events and maintains normalized current-state projections in SQLite. The event append and every projection affected by one command must commit or roll back together. ApplyEvent defines replay semantics; the repository provides fast transactional reads and writes.`,
      cases: [
        {
          prompt: 'A transaction appends lesson_completed but crashes before updating mastery, then commits the event anyway. Name the violated contract and one user-visible consequence.',
          rubric: 'The response must identify loss of atomicity/event-projection agreement and describe inconsistent mastery, frontier, review, or replay behavior.',
          answer: 'It violates the atomic event-plus-projection contract. The current profile may keep the lesson unmastered and offer it again even though replaying the event log would mark it complete.',
        },
        {
          prompt: 'Which storage assignment matches the repository boundary?',
          choices: [
            'Put canonical course JSON and learner attempts in one browser local-storage object.',
            'Keep course graphs file-backed and access learner state through the Repository interface.',
            'Ask the planner model to reconstruct all learner state from chat history.',
            'Store only projections and discard the event log after every request.',
          ],
          correct: 1,
          rubric: 'Choice B matches the explicit boundary: file-backed curriculum plus repository-backed learner history and projections.',
        },
        {
          prompt: 'A replay test produces a different review due time than the row loaded from SQLite after the same event sequence. What comparison has localized the defect?',
          rubric: 'The response must identify disagreement between semantic reducer/replay and transactional SQL projection, with scheduling logic or projection persistence as likely owners.',
          answer: 'The test has localized an event-reducer versus SQL-projection mismatch. Inspect the review transition applied by ApplyEvent and the corresponding SQLite projection update for different inputs or rounding.',
        },
        {
          prompt: 'A page refresh needs current mastery and queue state. Explain why reading normalized projections is preferable to replaying every learner event on each request while retaining the event log.',
          rubric: 'The response must mention query efficiency/current indexes and preserve audit/replay value rather than treating either representation as redundant.',
          answer: 'Indexed projections make routine current-state reads bounded and direct. The event log remains valuable for audit, explanation, replay tests, and rebuilding projections, so both representations serve distinct purposes.',
        },
        {
          prompt: 'A future PostgreSQL repository is introduced. Identify one layer that should remain unchanged and one implementation area that must change.',
          rubric: 'The response must keep service policy behind the Repository interface and move SQL dialect, migrations, concurrency, or transaction code into the new repository.',
          answer: 'Service methods should continue to call the Repository interface. PostgreSQL-specific schema, placeholders, transaction implementation, locking, and data migration belong in the new repository, while course files may still use the file store.',
        },
        {
          prompt: 'An engineer proposes deleting events after updating projections because “the rows are the truth.” Give two repository capabilities that would be lost.',
          rubric: 'The response must name at least two of audit explanation, deterministic replay, projection reconstruction, causal debugging, or comparison of semantic and SQL state.',
          answer: 'Deleting events removes the causal audit trail and deterministic replay/rebuild path. It also makes it harder to explain why mastery changed or test that projection code still matches event semantics.',
        },
      ],
    }],
  },
  {
    id: 'aristutor-work-delivery',
    title: 'Work delivery',
    summary: 'Derive the learner-visible screen sequence and preserve queue-scoped progress across refreshes without exposing calibration data.',
    tags: ['work-item', 'progress', 'frontend-contract'],
    visual: visual(
      'aristutor-v1-work-delivery',
      'A work item becomes resumable screens',
      'The server sanitizes content; the client derives order; progress stays queue-scoped.',
      'Five cards flow from a selected queue item through sanitized lesson content, ordered screens, stored progress, and the next resumable work response.',
      'Problem completion and screen position are tied to the active queue attempt.',
      [
        { heading: 'Queue item', body: 'type and node identify lesson review remedy or retest' },
        { heading: 'Sanitized node', body: 'hidden answers are removed from learner work' },
        { heading: 'Screen model', body: 'exposition examples then eligible problems' },
        { heading: 'Progress event', body: 'queue node and screen index are recorded' },
        { heading: 'Resume', body: 'refresh restores current screen and completions' },
      ],
      '#0891b2',
    ),
    knowledgePoints: [{
      id: 'aristutor-work-resume-contract',
      title: 'Queue-scoped progress',
      exposition: `A **work item** combines a queue, one queue item, its lesson node, referenced media, content-version fingerprints, and a saved position. Queue item types determine what the learner receives. A new lesson includes exposition, examples, and acquisition problems. Retrieval-only work—review or retest—uses problems without reteaching the lesson. Reserved review problems are withheld during initial acquisition and become eligible later.

Before delivery, the service sanitizes learner-facing content: correct answers, grading rubrics, and sample answers do not belong in ordinary work responses. The client’s screen model creates a stable order for each knowledge point: exposition, normalized examples, then eligible problems. Successful problem IDs and the current screen index are persisted with course, queue, and node context.

That queue scope prevents evidence leakage. If a failed lesson rotates to a fresh queue, completed-problem markers from the previous attempt must not make the retry appear partially complete. A refresh within the same attempt should resume; a new attempt should start clean. Media references are resolved only from the assets included for that work item.

The work-delivery contract is therefore more than rendering: it binds learner-visible content to an attempt identity and a specific content version.`,
      example: `Queue q7 contains a new lesson with one exposition, two examples, four acquisition problems, and two reserved review problems. The learner completes the first problem and refreshes on the second. The work response for q7 restores that screen and completion marker. If the lesson later fails and the service creates q8, the same node’s q7 marker is ignored; q8 begins with a fresh acquisition attempt. Neither response includes correct answers or rubrics.`,
      problemContext: `An Aristutor work item is queue-scoped. New lessons show exposition, examples, and non-reserved acquisition problems; reviews and retests are retrieval-only and can use reserved problems. The service removes calibration answers. Screen position and satisfactory problem completion resume only within the same queue attempt.`,
      cases: [
        {
          prompt: 'A knowledge point has one exposition, two distinct examples, four acquisition problems, and two reserved review problems. How many learner screens appear in a new lesson for that knowledge point?',
          rubric: 'The response must count 1 exposition + 2 examples + 4 acquisition problems = 7 and exclude the reserved problems.',
          answer: 'Seven screens appear: one exposition, two examples, and four acquisition problems. The two reserved problems are withheld from initial acquisition.',
        },
        {
          prompt: 'After a failed lesson, a fresh queue is created for the same node. Which saved state may carry into the new attempt?',
          choices: [
            'All completed-problem markers because the node ID is unchanged.',
            'Only hidden correct answers so the retry can grade locally.',
            'The old screen index but not the old problem completions.',
            'Neither old queue-scoped screen progress nor completed-problem markers.',
          ],
          correct: 3,
          rubric: 'Choice D enforces fresh attempt scope; both position and completion keys include the queue identity.',
        },
        {
          prompt: 'A normal work response includes a written problem rubric and sample answer. Explain the security and learning defect.',
          rubric: 'The response must state that calibration data is learner-hidden and that exposure can leak the expected answer or corrupt authentic evidence.',
          answer: 'Rubrics and sample answers are evaluator calibration, not learner-facing work. Exposing them can reveal what to submit and make the resulting success unusable as independent mastery evidence.',
        },
        {
          prompt: 'A review queue item returns the lesson exposition before its problems. Diagnose the contract mismatch.',
          rubric: 'The response must identify retrieval-only behavior for review and explain that reteaching changes the evidence or lookup status.',
          answer: 'Review work should be problem-only. Showing the exposition immediately before retrieval turns the attempt into supported practice and overstates memory unless explicitly recorded as a lookup or lapse.',
        },
        {
          prompt: 'A learner refreshes within queue q9 after completing problem p1. The service returns q9, the same node, screen 4, and p1 in completed problems. Describe the expected client behavior.',
          rubric: 'The response must restore screen 4, render p1 as completed, and continue the same attempt without resubmitting it.',
          answer: 'The client should resume at screen 4 and treat p1 as already completed for q9. It should not send p1 again or reset to the exposition because the attempt identity matches.',
        },
        {
          prompt: 'An asset reference exists in the course, but the current work item’s media_assets list omits that asset. Should the client construct a file path from the reference ID?',
          rubric: 'The response must say no and require media resolution through the supplied asset declaration/HTTP route rather than guessing paths.',
          answer: 'No. The client should render only references backed by the work item’s resolved asset declarations and course-media URL. Guessing a path bypasses confinement, MIME, accessibility, and version-fingerprint contracts.',
        },
      ],
    }],
  },
  {
    id: 'aristutor-evidence-loop',
    title: 'Evidence loop',
    summary: 'Turn ordered problem attempts into mastery or a targeted remediation case while keeping retries independent.',
    tags: ['mastery', 'attempts', 'remediation'],
    visual: visual(
      'aristutor-v1-evidence-loop',
      'Evidence closes the loop',
      'Attempts determine completion; repeated localized failure determines intervention.',
      'Five cards show ordered problem attempts becoming completion statistics, a mastery decision, localized failure tracking, and either prerequisite remediation or a clean retry.',
      'The weakest knowledge point, not the whole course, identifies the remediation target.',
      [
        { heading: 'Ordered attempts', body: 'answers retain outcome duration and content version' },
        { heading: 'Completion stats', body: 'mistakes efficiency and trailing success are derived' },
        { heading: 'Decision', body: 'strong recovery passes otherwise the lesson fails' },
        { heading: 'Localization', body: 'weakest knowledge point accumulates failures' },
        { heading: 'Intervention', body: 'key prerequisites precede a target retest' },
      ],
      '#dc2626',
    ),
    knowledgePoints: [{
      id: 'aristutor-mastery-remediation-decision',
      title: 'Localized recovery',
      exposition: `Mastery is based on **ordered evidence**, not merely the final count of distinct problems eventually answered. Aristutor stores every attempt and derives mistakes, satisfactory attempts, completed problems, time, and the trailing run of satisfactory answers. A learner who corrects mistakes and finishes with a representative success streak can pass conservatively; a learner whose last answers remain weak cannot hide that pattern behind earlier successes.

When an item fails, the service identifies the weakest knowledge point from attempt statistics and records a queue-scoped lesson failure. That closes the attempt. Before work resumes, the service rotates to a fresh queue so completed-problem and scoring evidence cannot leak into the retry.

Repeated failure on the same node and knowledge point can open a durable **remediation case**: a tracked intervention with a target, authored key prerequisites, completed steps, and target-retest attempts. Mastered prerequisites receive retrieval practice; an unmastered prerequisite must itself be on the frontier before instruction. Only after required steps succeed does the target retest become actionable. One failed target retest keeps the case open; a second escalates it instead of repeating an ineffective loop forever.

This is why knowledge points and key prerequisites must be narrow and task-witnessed: they determine what recovery work the system can prescribe.`,
      example: `A two-knowledge-point lesson has attempts: KP-a wrong, KP-a correct, KP-b correct, KP-b correct. Completion statistics show one mistake but a two-answer satisfactory tail, so policy may pass with conservative scheduling. In another attempt, KP-a is wrong twice and the final answer is also wrong. The lesson fails, KP-a is localized, and a second such failure opens remediation using KP-a’s authored prerequisite. The retry gets a new queue ID.`,
      problemContext: `Aristutor derives mastery from ordered attempts, including mistakes and the trailing satisfactory run. A failed item closes its queue-scoped attempt and a retry gets a new queue. Repeated failure localized to one knowledge point can open remediation: authored prerequisite steps must succeed before a target retest; two failed target retests escalate the case.`,
      cases: [
        {
          prompt: 'Two learners eventually complete all four problems. Learner A succeeds on the first attempt each time. Learner B makes three mistakes but ends with two satisfactory answers. Explain why their next scheduling evidence should differ.',
          rubric: 'The response must use ordered efficiency/mistakes and trailing recovery, recognizing B’s possible pass but weaker evidence.',
          answer: 'Both may finish successfully, but A supplied clean first-pass evidence. B’s mistakes lower the performance score even though the satisfactory tail demonstrates recovery, so B should receive a more conservative next interval.',
        },
        {
          prompt: 'A lesson fails twice, but each failure is localized to a different knowledge point. What remediation conclusion follows?',
          choices: [
            'Open one remediation case because any two failures are enough.',
            'Open a case for both points and skip all prerequisites.',
            'Do not infer the same localized misconception from failures on different points.',
            'Mark the whole course mastered to avoid a retry loop.',
          ],
          correct: 2,
          rubric: 'Choice C follows the same-node, same-knowledge-point localization requirement; different weak points do not establish one repeated cause.',
        },
        {
          prompt: 'A failed attempt used queue q4. The service plans the retry in q5. Why must q4’s completed problem IDs be excluded even if the content version is unchanged?',
          rubric: 'The response must explain independent attempt evidence and prevent partial completion or scores from leaking across queue scopes.',
          answer: 'Content identity is not attempt identity. q5 must measure a fresh recovery attempt; importing q4 completions would let the learner skip evidence and could make the failed node permanently appear nearly finished.',
        },
        {
          prompt: 'A remediation target has two key prerequisites. One is mastered and one is unmastered but blocked by its own prerequisite. Determine the immediately valid remediation work.',
          rubric: 'The response must allow retrieval of the mastered prerequisite, block instruction for the non-frontier prerequisite, and withhold the target retest.',
          answer: 'Queue retrieval for the mastered prerequisite if needed. The unmastered prerequisite cannot yet be instructed because it is not on the frontier, and the target retest stays locked until every required remediation step succeeds.',
        },
        {
          prompt: 'A learner passes all prerequisite steps, fails the first target retest, then returns. State the case status and next permitted intervention.',
          rubric: 'The response must keep the case open, count one retest failure, and permit one more target retest rather than restarting completed prerequisites automatically.',
          answer: 'The case remains open with one failed target-retest attempt. Completed prerequisites remain complete, and one further target retest may be queued.',
        },
        {
          prompt: 'A learner fails the target retest a second time. Explain why escalation is safer than silently generating the same remediation cycle again.',
          rubric: 'The response must mark the case escalated and connect escalation to ineffective intervention/content or need for human review.',
          answer: 'The case becomes escalated. Repeating the same steps after two failed retests would trap the learner in a loop without new evidence; escalation exposes a likely content, prerequisite, accessibility, or human-support need.',
        },
      ],
      keyPrerequisites: ['aristutor-work-delivery'],
    }],
  },
  {
    id: 'aristutor-review-memory',
    title: 'Review memory',
    summary: 'Update due time and memory strength from explicit retrieval, lookup, lapse, recovery, or encompassing practice.',
    tags: ['review', 'spacing', 'implicit-credit'],
    visual: visual(
      'aristutor-v1-review-memory',
      'Evidence changes the next due time',
      'Successful spacing expands; lookup or lapse contracts; encompassing practice is discounted.',
      'Five numbered cards show initial mastery scheduling, a successful spaced retrieval, optional weighted encompassing credit, a failed or looked-up review, and a short recovery interval.',
      'Review state records why the next interval grew or contracted.',
      [
        { heading: 'Initial mastery', body: 'schedule the first retrieval near one day' },
        { heading: 'Spaced success', body: 'increase repetitions ease and interval' },
        { heading: 'Implicit practice', body: 'add discounted credit using edge weight and timing' },
        { heading: 'Lapse or lookup', body: 'record failure and contract retained interval' },
        { heading: 'Recovery', body: 'retry soon before normal growth resumes' },
      ],
      '#9333ea',
    ),
    knowledgePoints: [{
      id: 'aristutor-review-transition',
      title: 'Memory transition',
      exposition: `A **review record** is the current scheduling state for one mastered node: due time, interval, explicit and effective repetitions, implicit credit, ease, lapses, last score, and whether the learner looked up material. Review policy is deterministic; no model chooses the interval.

Initial mastery schedules retrieval at roughly one day, with somewhat shorter delay for barely passing performance. A successful, unassisted review increases the interval and modestly adjusts ease. A failed review, weak ending, or lookup is a lapse: it contracts retained strength and schedules a short recovery, about 45 minutes in the current policy. Passing that immediate recovery restores the memory but does not pretend it was a fully spaced repetition; later spaced success resumes growth.

An encompassing edge can grant **implicit review credit** when richer work necessarily performs an earlier capability. Credit is multiplied by the edge weight and discounted when it arrives too early relative to the earlier node’s interval. It may extend the due state but must never exceed the evidence actually supplied. Prerequisite edges do not grant this credit.

Scheduling consumes quality evidence from ordered attempts, not only a correct/total ratio. This prevents repeated guessing followed by one correct response from earning the same interval as fluent retrieval.`,
      example: `Node P was mastered yesterday with a 24-hour interval. A clean due review succeeds, so its interval expands. Later, richer node S has an encompassing edge S→P with weight 0.5. Completing S well before P is due adds only discounted implicit credit. If the learner then opens the reference during P’s next explicit review, that attempt is recorded as looked up and schedules short recovery even if the submitted answers are correct.`,
      problemContext: `Aristutor schedules review deterministically. Clean spaced retrieval grows interval and ease. Failure, weak recovery evidence, or looking up material records a lapse and schedules short recovery. Encompassing edges from richer work to earlier work grant weighted, timing-discounted implicit credit; prerequisite edges grant none.`,
      cases: [
        {
          prompt: 'A learner answers every due review problem correctly but first opens the lesson reference. Should the result grow the interval as an unassisted success?',
          rubric: 'The response must say no, treat lookup as a lapse/supported retrieval, and schedule short recovery.',
          answer: 'No. Correct answers after lookup do not demonstrate independent retrieval. The review records looked_up, contracts or resets retained strength according to policy, and schedules a short recovery attempt.',
        },
        {
          prompt: 'Which edge can grant implicit review of earlier node P after completing richer node S?',
          choices: [
            'A prerequisite edge P→S, solely because P unlocks S.',
            'An association between P and S, solely because their titles overlap.',
            'An encompassing edge S→P whose problems actually perform P.',
            'Any edge incident to P when S receives a passing score.',
          ],
          correct: 2,
          rubric: 'Choice C is the only relation whose semantics and direction support weighted implicit practice.',
        },
        {
          prompt: 'A successful encompassing task arrives very early in P’s interval. Explain why full credit would overstate memory evidence.',
          rubric: 'The response must connect timing discount to the lack of meaningful forgetting and delayed retrieval difficulty.',
          answer: 'Practice immediately after learning is easier because little forgetting has occurred. Timing discount prevents that early use from counting like an independent retrieval near P’s due time.',
        },
        {
          prompt: 'Learner A passes a review on the first attempt. Learner B makes four mistakes and ends with one correct answer. Both have correct=1,total=1 in a naive final snapshot. Explain the scheduling defect of using only that snapshot.',
          rubric: 'The response must use attempt history or trailing evidence and state that B would receive an unjustifiably long interval.',
          answer: 'The snapshot erases B’s unsuccessful attempts. Ordered performance should lower B’s score or fail the review, while A earns normal growth; otherwise guessing and clean retrieval become indistinguishable.',
        },
        {
          prompt: 'A learner fails a normally spaced review and passes the 45-minute recovery. Should successful_reps increase exactly as if both attempts were widely spaced?',
          rubric: 'The response must deny full spaced-repetition credit for immediate recovery while recognizing restored short-term success.',
          answer: 'No. The recovery shows the item is accessible again but does not supply another long-delay retrieval. It restores the memory state conservatively; a later genuinely spaced success resumes interval growth.',
        },
        {
          prompt: 'An encompassing edge has weight 0.4. A proposal adds 1.0 implicit repetition every time the richer node is completed. Diagnose the error without computing a specific timing discount.',
          rubric: 'The response must cap base credit by the 0.4 edge weight and also mention possible further timing discount.',
          answer: 'The proposal ignores the declared evidence strength. Base implicit credit cannot exceed 0.4 for that completion and may be smaller when practice occurs early relative to the target’s due interval.',
        },
      ],
      keyPrerequisites: ['aristutor-evidence-loop'],
    }],
  },
  {
    id: 'aristutor-local-queue',
    title: 'Deterministic queue',
    summary: 'Select immediately actionable work by prioritizing remediation, compressing due review, or choosing a noninterfering frontier lesson.',
    tags: ['queue', 'selection', 'determinism'],
    visual: visual(
      'aristutor-v1-local-queue',
      'The learner never waits for a model',
      'A deterministic local floor chooses valid work before asynchronous planning begins.',
      'Five cards show active remediation checked first, then due-review coverage, then frontier eligibility, a scored deterministic choice, and an immediately actionable queue head.',
      'Urgency, problem cost, encompassing coverage, and recent similarity shape the local choice.',
      [
        { heading: 'Remediation first', body: 'open cases interrupt ordinary backlog' },
        { heading: 'Due coverage', body: 'choose urgency weighted coverage per problem cost' },
        { heading: 'Frontier choice', body: 'consider only eligible unmastered lessons' },
        { heading: 'Stable scoring', body: 'seed breaks ties after policy scores' },
        { heading: 'Local floor', body: 'serve valid work without model latency' },
      ],
      '#15803d',
    ),
    knowledgePoints: [{
      id: 'aristutor-deterministic-selection',
      title: 'Local selection',
      exposition: `The **lesson queue** is an ordered plan of lesson, review, remedy, or retest items. Aristutor creates an immediate deterministic queue floor before asking a model for additions, so a learner does not wait for model latency or failure.

Selection follows policy priority. An open remediation case interrupts ordinary work. Otherwise, due review is considered across the connected curriculum component. Each candidate’s benefit is the urgency-weighted due nodes it covers; direct review covers itself, while an eligible encompassing task may cover earlier nodes. Estimated problem count is the cost. A greedy benefit-per-cost choice builds a compact set, while severe overdue time and lapse count increase urgency enough to preserve neglected items.

When nothing is due, the selector chooses from the frontier. With no history, a stored seed provides reproducible random choice. With history, encompassing coverage can raise a candidate’s value, while **interference**—recent practice of a very similar concept—lowers it when a dissimilar eligible option exists. Similarity uses graph adjacency and shared content terms.

The selector returns only valid work. It does not change mastery or review records. The service later merges deterministic due coverage with validated planner additions, removes duplicates, and keeps a bounded actionable queue.`,
      example: `Due nodes A, B, and C have urgencies 6, 3, and 1. Candidate X costs two problems and covers A plus B through encompassing relations; candidate Y costs one and covers C; candidate Z costs four and covers only B. X has high urgency coverage per cost, Y cheaply covers the remaining node, and Z adds no marginal coverage after X. The local set is X then Y, subject to the queue limit.`,
      problemContext: `Aristutor creates a deterministic local queue before model planning. Open remediation has priority. Due work is compressed by urgency-weighted coverage per estimated problem cost, including valid encompassing coverage. With no due work, a frontier lesson is selected, penalizing similarity to recently studied nodes when a dissimilar valid choice exists.`,
      cases: [
        {
          prompt: 'A learner has an open remediation case, two overdue reviews, and three frontier lessons. Which class of work is considered first, and why?',
          rubric: 'The response must prioritize actionable remediation and explain that recovery interrupts unrelated backlog.',
          answer: 'Actionable remediation is considered first. The active case represents an unresolved causal failure, so its prerequisite or retest steps interrupt ordinary due and new-lesson backlog.',
        },
        {
          prompt: 'Candidate X covers due A with urgency 8 and costs 4 problems. Candidate Y covers due B and C with urgencies 3 and 3 and costs 2 problems. Ignoring all other factors, which has higher coverage per cost?',
          choices: [
            'X, because 8/4 = 2 while Y has (3+3)/2 = 3.',
            'Y, because (3+3)/2 = 3 while X has 8/4 = 2.',
            'They tie because each candidate is one queue item.',
            'Neither; due work can only be selected by a model.',
          ],
          correct: 1,
          rubric: 'Choice B correctly computes the simplified marginal gain per estimated problem cost.',
        },
        {
          prompt: 'After selecting X, planned review Z covers only nodes already covered by X. Explain why mergeQueueItems may discard Z.',
          rubric: 'The response must identify zero marginal due coverage or duplication and preserve bounded efficient queues.',
          answer: 'Z adds no uncovered due node, so it consumes a queue slot without increasing review coverage. The merge step may discard that redundant planned review.',
        },
        {
          prompt: 'Frontier lessons P and Q have equal policy value. P is nearly identical to the five most recent lessons; Q is unrelated but still valid. Which should the non-interference rule prefer?',
          rubric: 'The response must prefer Q while emphasizing that both first passed prerequisite eligibility.',
          answer: 'Prefer Q. Both are on the frontier, but the recent-similarity penalty lowers P to avoid immediate conceptual interference when a dissimilar valid lesson is available.',
        },
        {
          prompt: 'A learner has no history, no due reviews, and roots A, B, C on the frontier. Explain the role of the stored session seed.',
          rubric: 'The response must describe reproducible tie/random choice without claiming the seed changes graph validity.',
          answer: 'The seed chooses reproducibly among the valid frontier roots, enabling deterministic tests and repeatable trajectories. It never makes a blocked node eligible.',
        },
        {
          prompt: 'A badly overdue node has high lapse count but is covered only by an expensive direct review. A cheap synthesis covers several mildly due nodes. Explain why pure set-size minimization is insufficient.',
          rubric: 'The response must include urgency from overdue time/lapses and allow the neglected node to outrank stronger compression.',
          answer: 'Counting nodes alone would favor the cheap synthesis and could starve the fragile overdue memory. Urgency weights overdue time and lapses, so the expensive direct review can win when its risk-adjusted benefit is larger.',
        },
      ],
      keyPrerequisites: ['aristutor-review-memory'],
    }],
  },
  {
    id: 'aristutor-model-boundary',
    title: 'Planner boundary',
    summary: 'Constrain asynchronous model suggestions with sanitized context, structural output, eligibility checks, and stale-state rejection.',
    tags: ['planner', 'model', 'validation'],
    visual: visual(
      'aristutor-v1-model-boundary',
      'A suggestion is not a queue item yet',
      'Every model result crosses deterministic gates before it may extend the local floor.',
      'Five cards flow from sanitized planning context to schema-constrained model output, current-state validation, revision comparison, and a deduplicated queue append.',
      'A state change during planning invalidates otherwise plausible output.',
      [
        { heading: 'Sanitized context', body: 'course frontier due state and bounded history only' },
        { heading: 'Structured output', body: 'schema limits item type node reason and rank' },
        { heading: 'Policy gates', body: 'frontier due remediation and duplicate checks run' },
        { heading: 'Revision gate', body: 'discard output if learner state changed in flight' },
        { heading: 'Queue merge', body: 'append only valid marginal work after local items' },
      ],
      '#c2410c',
    ),
    knowledgePoints: [{
      id: 'aristutor-planner-validation',
      title: 'Suggestion validation',
      exposition: `The queue planner is an optional model-backed extension, not an authority over curriculum or learner state. The service builds a bounded request containing sanitized course structure, the current frontier, due review, learner summary, current queue, seed, and tutor rules. It does not give the model a writable repository.

The Codex app-server adapter requests structured output. Parsing proves shape, not pedagogical validity. The service must still verify item type, node existence, frontier membership for new lessons, due or remediation status for retrieval work, queue limits, and duplicates. Deterministic due coverage is merged before planner additions.

Planning is asynchronous, so the starting learner state can become stale. A per-process in-flight guard avoids redundant calls for the same learner/course. More importantly, a persisted **planning revision** acts as a compare-and-swap token: if mastery, review, remediation, or queue state changes before the model returns, the result is discarded rather than overwriting newer local work.

This pattern is a reusable architecture lesson: constrain input, constrain output shape, revalidate domain truth, and reject stale results at the mutation boundary. Model confidence is never a substitute for current-state comparison.`,
      example: `The planner starts when node A is frontier at revision 12. While it reasons, the learner completes A locally; revision becomes 13 and B becomes frontier. The model returns a well-formed lesson item for A. Schema parsing succeeds, but the revision comparison fails. The service discards the result and preserves the queue based on revision 13.`,
      problemContext: `Aristutor’s model planner receives sanitized bounded context and returns schema-constrained suggestions. The service revalidates frontier, due/remediation state, duplicates, and limits. A planning revision compare-and-swap discards output if learner or queue state changed while the model was running.`,
      cases: [
        {
          prompt: 'A planner returns valid JSON for lesson L, but L is no longer on the frontier. Should structural parsing be treated as sufficient?',
          rubric: 'The response must say no and require current domain validation of frontier eligibility.',
          answer: 'No. JSON/schema validity proves only representation shape. The service must compare L with the current frontier and reject it when prerequisites or mastery make it ineligible.',
        },
        {
          prompt: 'Planning starts at revision 21. A review completion changes due state to revision 22 before output arrives. What should happen to the model result?',
          choices: [
            'Append it because model work is expensive.',
            'Replace revision 22 with the older planned queue.',
            'Discard it because its context was revision 21.',
            'Mark every suggested node mastered.',
          ],
          correct: 2,
          rubric: 'Choice C applies the compare-and-swap stale-state gate.',
        },
        {
          prompt: 'Explain the different jobs of the structured-output schema and ValidateQueue.',
          rubric: 'The response must distinguish syntactic/type shape from current graph and learner-state invariants.',
          answer: 'The output schema limits fields and value shapes. ValidateQueue checks semantic truth: existing nodes, valid item types, readiness, due/remediation conditions, and compatibility with the current learner profile.',
        },
        {
          prompt: 'A planner suggests review R, but deterministic local items already cover every due capability R would cover. Give the merge decision and reason.',
          rubric: 'The response must discard or skip R for zero marginal coverage while preserving any distinct valid planner work.',
          answer: 'Skip R because it adds no uncovered due work and consumes a bounded queue slot. Other planner items may still append if valid, nonduplicate, and marginally useful.',
        },
        {
          prompt: 'A maintainer removes the per-process in-flight guard but keeps the planning revision check. Describe what correctness remains and what efficiency risk returns.',
          rubric: 'The response must preserve stale-write safety through revision comparison but identify duplicate concurrent model calls and wasted work.',
          answer: 'The revision gate can still prevent an older result from overwriting newer state. Without the in-flight guard, several identical planner calls may run concurrently, increasing cost and contention even if stale results are later discarded.',
        },
        {
          prompt: 'A prompt instruction says “never choose blocked nodes,” but service validation is removed. Evaluate the safety of that design.',
          rubric: 'The response must reject prompt-only enforcement and explain that instructions are probabilistic while graph validation is authoritative and current.',
          answer: 'It is unsafe. The model can misunderstand stale or incomplete context, and prompts cannot prove current prerequisites. Deterministic validation must enforce the rule at the queue mutation boundary.',
        },
      ],
      keyPrerequisites: ['aristutor-local-queue'],
    }],
  },
  {
    id: 'aristutor-placement-control',
    title: 'Placement lifecycle',
    summary: 'Run or cancel a bounded diagnostic without trapping the learner or converting provisional evidence into unsupported permanent state.',
    tags: ['diagnostic', 'placement', 'cancellation'],
    visual: visual(
      'aristutor-v1-placement-control',
      'Placement is a cancellable state machine',
      'Every entry path has an explicit exit path, including learner cancellation.',
      'Five cards flow from an optional placement start through a boundary probe, recorded provisional evidence, completion or cancellation, and an ordinary course page with no diagnostic queue.',
      'Cancellation removes active diagnostic work and preserves a durable cancelled status.',
      [
        { heading: 'Optional start', body: 'learner explicitly enters bounded placement' },
        { heading: 'Boundary probe', body: 'choose an untested node near inferred depth' },
        { heading: 'Record evidence', body: 'passed closures remain provisional until completion' },
        { heading: 'Finish or cancel', body: 'both transitions close active diagnostic state' },
        { heading: 'Normal course', body: 'queue and screens return to ordinary learning' },
      ],
      '#be123c',
    ),
    knowledgePoints: [{
      id: 'aristutor-diagnostic-lifecycle',
      title: 'Cancellable placement',
      exposition: `A **placement diagnostic** is a bounded sequence of problem-only probes used to estimate where a learner should begin. It is optional work with an explicit lifecycle, not a permanent course mode. Starting it records an active diagnostic with a maximum question count and creates a diagnostic queue.

The selector chooses an untested node near the current prerequisite boundary. A passing probe can provisionally mark the node and its prerequisite closure; a failed probe narrows the boundary. **Provisional mastery** means evidence accepted for placement but distinguishable from normal lesson completion. The diagnostic completes when it reaches its bound or has no useful remaining probe.

Cancellation is equally important. \`CancelDiagnostic\` requires an active diagnostic, records a \`diagnostic_cancelled\` event, marks the record cancelled with completion time, deletes the course’s diagnostic queue, and clears saved course work. The HTTP route accepts the cancellation command, and the learner frontend exposes an exit action. The learner then returns to an ordinary course page and local queue selection can resume.

A reliable state machine defines all reachable exits. Hiding an exit in the UI while leaving an active backend record—or changing only the screen without clearing the queue—would recreate a trap on refresh.`,
      example: `A learner starts a six-question diagnostic and answers two probes, then selects Exit placement. The browser sends the diagnostic DELETE request. The service appends diagnostic_cancelled. Event application changes status from active to cancelled, sets CompletedAt, removes the course queue, and clears work metadata. The browser resets diagnostic work and reloads the profile. Refreshing now shows the course page rather than the abandoned probe.`,
      problemContext: `Aristutor placement is optional and bounded. An active diagnostic owns a diagnostic queue and records provisional probe evidence. Completion or cancellation must close active status. Cancellation records diagnostic_cancelled, removes the course queue, clears saved course work, and returns the client to ordinary course navigation.`,
      cases: [
        {
          prompt: 'A learner cancels placement in the browser, but only local JavaScript state is cleared. What failure appears after refresh?',
          rubric: 'The response must explain that backend active status/diagnostic queue remains and therefore traps the learner back in placement.',
          answer: 'Refresh reloads the still-active diagnostic and its queue, so the learner re-enters placement. Cancellation must be a persisted service transition, not only a screen change.',
        },
        {
          prompt: 'Which backend effects form a complete diagnostic cancellation?',
          choices: [
            'Hide the exit button and leave the queue active.',
            'Mark every untested node failed and finish the course.',
            'Record cancellation, close diagnostic status, remove its queue, and clear course work progress.',
            'Delete the learner profile so placement cannot resume.',
          ],
          correct: 2,
          rubric: 'Choice C covers the durable state transition and cleanup required for a refresh-safe exit.',
        },
        {
          prompt: 'A passing high-level probe marks prerequisite nodes during placement. Why should those mastery records remain identifiable as provisional?',
          rubric: 'The response must distinguish inferred placement evidence from direct normal lesson/review evidence and support later policy or audit.',
          answer: 'The prerequisites were inferred from one boundary probe rather than directly demonstrated. Provisional flags preserve that provenance so later policy, review, or diagnostics can treat the confidence differently.',
        },
        {
          prompt: 'A cancellation request arrives when no active diagnostic exists. Should the service silently delete the ordinary lesson queue?',
          rubric: 'The response must say no, require the active-state precondition, and protect unrelated work.',
          answer: 'No. Cancellation is valid only for an active diagnostic. Without that precondition, a stale or accidental request could destroy ordinary course work.',
        },
        {
          prompt: 'After cancellation, the next call asks for course work. Describe the correct source of that work.',
          rubric: 'The response must exclude the deleted diagnostic queue and use ordinary local queue policy from remediation, due review, or frontier state.',
          answer: 'The service should build or read an ordinary queue: active remediation first, otherwise due review, otherwise a valid frontier lesson. The cancelled diagnostic queue is no longer a source.',
        },
        {
          prompt: 'A UI offers “Start placement” but no visible exit once the first question loads. Evaluate the lifecycle even if the backend has CancelDiagnostic.',
          rubric: 'The response must find the product-level trap and require a reachable learner action wired to the backend transition.',
          answer: 'The state machine is technically cancellable but operationally trapped. The learner needs a visible exit on placement screens that calls cancellation and returns to normal navigation; an unreachable backend method does not satisfy the lifecycle.',
        },
      ],
      keyPrerequisites: ['aristutor-work-delivery'],
    }],
  },
  {
    id: 'aristutor-guidance-grading',
    title: 'Model role separation',
    summary: 'Keep tutoring Socratic and learner-visible while grading uses hidden calibration and returns a constrained judgment.',
    tags: ['tutor', 'evaluator', 'safety'],
    visual: visual(
      'aristutor-v1-guidance-grading',
      'Tutor and evaluator have different authority',
      'Separate inputs and outputs prevent answer leakage and self-confirming evidence.',
      'Five cards show learner-visible context entering the tutor, a Socratic hint returning, the exact problem and hidden rubric entering the evaluator, a structured judgment returning, and deterministic recording by the service.',
      'The tutor never receives calibration answers; the evaluator never mutates mastery directly.',
      [
        { heading: 'Tutor context', body: 'visible lesson screen attempts and learner question' },
        { heading: 'Socratic help', body: 'one next step without disclosing the answer' },
        { heading: 'Evaluator context', body: 'exact prompt answer rubric and sample calibration' },
        { heading: 'Judgment', body: 'satisfactory feedback and nonleaking hint' },
        { heading: 'Service record', body: 'validated result becomes attempt evidence' },
      ],
      '#0369a1',
    ),
    knowledgePoints: [{
      id: 'aristutor-role-separation',
      title: 'Authority separation',
      exposition: `Aristutor uses model assistance in two learner-facing roles with deliberately different information.

The **tutor** helps while work is in progress. Its prompt contains learner-visible course and screen context, previous attempts, and the learner’s question. It should diagnose the misconception and offer a Socratic next step: a question, contrast, or partial procedure that advances thinking without revealing the answer. The course is sanitized so hidden correct answers, rubrics, and sample answers are not available to the tutor.

The **evaluator** judges a submitted written answer. It receives the exact problem prompt, rubric, optional sample answer, learner response, and relevant course context. It returns structured fields such as satisfactory, feedback, and a hint. It must accept defensible interpretations that satisfy the rubric rather than demand wording identity. Post-processing rejects hints that leak calibrated answers or incorrect choice text. Multiple-choice grading is deterministic and needs no model.

Neither role mutates mastery. The service verifies content and attempt context, calls the appropriate role, validates the response, then records evidence. This prevents a chat model from declaring mastery and prevents a grading model from selecting future work.`,
      example: `Problem: “Explain why queue q2 cannot reuse q1’s completed-problem markers.” A learner asks the tutor, “Is it because the node changed?” The tutor may ask, “Which identifier distinguishes an attempt when the node stays the same?” It must not quote the sample answer. After submission, the evaluator sees the hidden rubric requiring queue scope and independent evidence; it can accept “the retry must not inherit old successes” even if the learner never uses the phrase queue-scoped.`,
      problemContext: `In Aristutor, the tutor receives only learner-visible context and should provide a Socratic next step without the answer. The evaluator receives the exact prompt plus hidden rubric/sample calibration and returns a structured judgment. Multiple choice is graded deterministically. The service, not either model, validates context and records mastery evidence.`,
      cases: [
        {
          prompt: 'A tutor response quotes the problem’s sample answer verbatim. Identify the upstream boundary failure and the instructional failure.',
          rubric: 'The response must identify leaked calibration in tutor context or prompt construction and loss of independent learner evidence.',
          answer: 'The tutor should never receive the sample answer, so sanitization or prompt construction failed. Quoting it converts help into answer disclosure and makes later success dependent on leaked calibration.',
        },
        {
          prompt: 'A multiple-choice answer selects choice C. Which grading path is appropriate?',
          choices: [
            'Compare C with correct_answer deterministically and return feedback without a model call.',
            'Ask the queue planner whether C feels plausible.',
            'Send the full course catalog to the tutor and let it mutate mastery.',
            'Accept C whenever the learner spent more than one minute.',
          ],
          correct: 0,
          rubric: 'Choice A matches the deterministic multiple-choice evaluator boundary.',
        },
        {
          prompt: 'A written response uses different terminology from the sample answer but satisfies every rubric criterion with a defensible argument. How should the evaluator decide?',
          rubric: 'The response must accept the answer and reject exact-string or vocabulary matching as the criterion.',
          answer: 'Mark it satisfactory. The rubric defines the concept evidence; the sample is calibration, not a required wording template.',
        },
        {
          prompt: 'A model evaluator returns satisfactory=true and also proposes the learner’s next lesson. Which part may the service use?',
          rubric: 'The response must accept only the validated evaluation fields and reject queue authority as outside the evaluator role.',
          answer: 'The service may use the validated satisfactory judgment, feedback, and allowed hint. It must ignore or reject the lesson proposal because queue selection belongs to deterministic/planner policy under separate validation.',
        },
        {
          prompt: 'A learner asks for help on a numeric problem. Write one property of an acceptable tutor response and one property that would make it unacceptable.',
          rubric: 'The response must require a next-step scaffold tied to visible work and forbid disclosure of the final numeric or calibrated answer.',
          answer: 'Acceptable help could ask the learner to identify the invariant or compute an intermediate value from their attempt. It becomes unacceptable if it states the final answer or reproduces hidden rubric/sample text.',
        },
        {
          prompt: 'The evaluator produces a hint containing the exact correct choice text for an incorrect multiple-choice response. Explain why post-processing should reject it.',
          rubric: 'The response must connect exact choice leakage to compromised retry evidence and the evaluator’s constrained output contract.',
          answer: 'The hint reveals what to select on the next attempt, so a later correct response no longer shows understanding. The service should replace or reject the leaking hint even if the evaluator’s satisfaction field is otherwise valid.',
        },
      ],
      keyPrerequisites: ['aristutor-model-boundary'],
    }],
  },
  {
    id: 'aristutor-browser-shell',
    title: 'Learner client',
    summary: 'Project backend work into accessible screens, navigation, media, overlays, and refresh-safe client state without duplicating policy.',
    tags: ['frontend', 'state', 'media'],
    visual: visual(
      'aristutor-v1-browser-shell',
      'The browser is a projection, not the policy engine',
      'API facts enter one state model and render into mutually exclusive pages and overlays.',
      'Five cards show API methods loading profile and work, pure model helpers deriving screens, the central render switch choosing a page, event handlers issuing commands, and refreshed state reconciling the view.',
      'Image media opens in a full viewport viewer where drag pans and a click closes.',
      [
        { heading: 'API facts', body: 'courses profile work and runtime config load' },
        { heading: 'Pure model', body: 'screen order progress and image sizing derive' },
        { heading: 'Render switch', body: 'dashboard course work profile or overlay shows' },
        { heading: 'Event command', body: 'click submit drag or exit calls one handler' },
        { heading: 'Reconcile', body: 'server response replaces optimistic client state' },
      ],
      '#4f46e5',
    ),
    knowledgePoints: [{
      id: 'aristutor-frontend-state-flow',
      title: 'Client projection',
      exposition: `The learner frontend is a small stateful JavaScript application. \`api.js\` centralizes HTTP paths and JSON/error handling. \`model.js\` contains pure transformations such as building work screens, counting progress, selecting current queue nodes, and calculating an image size that covers a viewport. \`main.js\` owns application state, chooses the current page, renders HTML, and handles commands.

The client should project backend facts rather than reproduce policy. It may derive screen order from a sanitized node, optimistically mark a just-accepted problem complete, and then refresh authoritative profile/work state. It must not unlock nodes, schedule review, or grade written answers.

Media is declared data, not arbitrary HTML. Image references resolve through the course-media API with alt text and captions. A zoomable image opens a viewport-filling viewer. Its initial scale covers the viewport, pointer drag changes pan offsets, and a click/tap that did not become a drag closes the viewer. Escape and the close button also exit. Keeping the close action available anywhere avoids trapping touch users behind a large image.

Overlay state—tutor, report, debug, image viewer—must be explicitly cleared on navigation. A stale overlay tied to a previous work item can otherwise submit commands with mismatched context.`,
      example: `A learner taps a diagram. \`openImageViewer\` stores source, alt, asset ID, and reset pan state, then render shows the full-viewport viewer. Pointer down records the origin; movement beyond the threshold pans the image and suppresses click-to-close. A tap with no drag reaches the viewer click handler and closes it. On course navigation, viewer state is cleared so the old asset cannot obscure the new page.`,
      problemContext: `Aristutor’s learner frontend centralizes HTTP in api.js, pure derivations in model.js, and state/render/event handling in main.js. The browser projects sanitized backend work and must not reproduce readiness, grading, or scheduling policy. Zoomable images fill the viewport, drag to pan, and close on a non-drag tap/click anywhere, Escape, or the close control.`,
      cases: [
        {
          prompt: 'A developer adds a frontend function that marks prerequisites mastered when a learner opens a dependent course card. Identify the architecture violation.',
          rubric: 'The response must state that browser navigation is not mastery evidence and that graph/service/repository policy owns mastery transitions.',
          answer: 'Opening a card is presentation behavior, not assessed evidence. The browser may request work, but only validated service commands and recorded events may change mastery.',
        },
        {
          prompt: 'A pointer starts on an enlarged image, moves 80 pixels, then releases. What should the viewer do?',
          choices: [
            'Pan the image and remain open because the gesture became a drag.',
            'Close immediately because every pointer-up is a tap.',
            'Submit the current lesson answer.',
            'Reset the learner queue to the first node.',
          ],
          correct: 0,
          rubric: 'Choice A distinguishes a drag from a click/tap and preserves the requested pan interaction.',
        },
        {
          prompt: 'A learner taps the enlarged image without moving. The only close button is outside the visible crop. State the required fallback interaction.',
          rubric: 'The response must close on the non-drag tap/click anywhere in the viewer, with Escape or button as additional paths.',
          answer: 'The viewer itself should close on that non-drag tap, so the crop cannot trap the learner. Escape and a visible close control remain redundant exits.',
        },
        {
          prompt: 'A new screen-order rule is a pure transformation from sanitized node data and queue item type. Should it begin in main.js event code or model.js, and why?',
          rubric: 'The response must choose model.js for a pure testable derivation and leave effects/state transitions in main.js.',
          answer: 'Put the derivation in model.js so it can be unit-tested without DOM or network state. main.js should call it while managing rendering and effects.',
        },
        {
          prompt: 'The client optimistically marks problem p3 complete after a satisfactory response, but the subsequent work refresh omits p3. Which state wins?',
          rubric: 'The response must choose refreshed server state and mention logging/investigation of the disagreement rather than preserving stale optimism.',
          answer: 'The authoritative refreshed work state wins. The optimistic marker keeps interaction responsive, but it must reconcile to repository-backed state; the mismatch should be investigated along the answer transaction path.',
        },
        {
          prompt: 'Navigation switches from course A to course B while a report overlay still holds A’s queue and problem IDs. Describe the safe client transition.',
          rubric: 'The response must clear or close contextual overlays before/while changing course and prevent submission with stale identifiers.',
          answer: 'Close and reset the report overlay, tutor context, image viewer, and current work before loading B. A later submit must derive IDs from B’s active screen, not retained A state.',
        },
      ],
      keyPrerequisites: ['aristutor-guidance-grading'],
    }],
  },
  {
    id: 'aristutor-maintainer-change',
    title: 'Maintainer change path',
    summary: 'Scope a feature to its owner, update one vertical slice, and verify graph, state, API, and learner behavior at the appropriate boundaries.',
    tags: ['maintenance', 'testing', 'quality'],
    visual: visual(
      'aristutor-v1-maintainer-change',
      'Change one contract, verify every boundary',
      'Start with the owner and expand only along consumers of the changed contract.',
      'Five cards show writing an invariant, choosing its owning layer, implementing a narrow vertical slice, running focused and catalog tests, then exercising a learner trajectory and content signals.',
      'Verification grows from pure logic to persisted behavior and the learner-visible path.',
      [
        { heading: 'State invariant', body: 'describe observable before and after behavior' },
        { heading: 'Find owner', body: 'graph policy service repository server or client' },
        { heading: 'Vertical slice', body: 'change contract plus required consumers only' },
        { heading: 'Layered checks', body: 'unit integration catalog frontend and Go tests' },
        { heading: 'Trajectory', body: 'exercise the complete learner outcome without a model' },
      ],
      '#334155',
    ),
    knowledgePoints: [{
      id: 'aristutor-change-verification',
      title: 'Vertical verification',
      exposition: `A maintainer should begin with an observable invariant, not a file list. Ask: what must be true before the command, what event or state transition occurs, and what must the learner see afterward? Then choose the narrowest owning layer.

Use focused seams. Pure graph, scheduler, selector, evaluator, and frontend-model functions have unit tests. Repository behavior needs SQLite integration tests that prove transaction and replay agreement. HTTP contracts need handler tests. Course changes need the course-builder auditor, \`validate-course\`, and catalog validation. Frontend changes need workspace tests/build. Cross-layer learner behavior belongs in a checked-in **trajectory**: a deterministic scenario that drives production HTTP handlers and SQLite without binding a port or calling a model.

Content changes also have an evidence boundary. Problems, tutor chats, and reports carry SHA-256 content-version fingerprints, including referenced media bytes. Analytics must not aggregate pre-edit and post-edit attempts into one row. A learner report moves through explicit triage states; closing it requires a resolution note.

This workflow keeps investigation owner-first while still verifying the whole vertical slice. It also limits “fixes” that patch presentation but leave durable state inconsistent.`,
      example: `Feature: “Exit an active placement diagnostic.” Invariant: after exit, status is cancelled, diagnostic queue/work metadata are gone, and the course page is reachable after refresh. Owner: service/event transition. Slice: event type and reducer, repository persistence, HTTP DELETE route, API method, visible frontend action. Checks: reducer/service and SQLite tests, handler test, frontend model/UI test, then a learner trajectory that starts, answers, exits, refreshes, and resumes ordinary work.`,
      problemContext: `For an Aristutor change, first state observable before/after invariants and identify the owning layer. Verify pure policy with focused tests, persistence with SQLite integration, HTTP with handler tests, course JSON with the linter plus course/catalog validation, frontend behavior with workspace tests/build, and full learner outcomes with deterministic trajectories. Content analytics must keep different content-version fingerprints separate.`,
      cases: [
        {
          prompt: 'A selector scoring bug changes which due node is chosen but not any HTTP shape. Name the smallest first test and one later integration check.',
          rubric: 'The response must start with a focused queue-selector unit test and later exercise service/trajectory behavior without requiring unrelated UI changes.',
          answer: 'First add a queue_selector test with fixed due records, costs, edges, time, and seed. Then run a service or learner-trajectory case proving the resulting queue head through production state and handlers.',
        },
        {
          prompt: 'Which validation sequence is required for a new comparison course JSON with a source map?',
          choices: [
            'Only open the JSON in an editor because comparison files never load.',
            'Run the course auditor with 6/2 floors and source map, validate-course, then validate the canonical catalog.',
            'Run the tutor model and accept the file if it can summarize it.',
            'Rename the comparison to canonical before any checks.',
          ],
          correct: 1,
          rubric: 'Choice B covers content/schema, application loading, and catalog-wide invariants while leaving the v0 baseline canonical.',
        },
        {
          prompt: 'A lesson image changes but the text and problem IDs do not. Should post-change outcomes share the old content-version analytics row?',
          rubric: 'The response must say no because referenced media bytes participate in the fingerprint and explain clean before/after comparison.',
          answer: 'No. The asset digest changes the served content fingerprint, so new exposures and attempts belong to a new version row. Combining them would hide whether the visual edit improved outcomes.',
        },
        {
          prompt: 'An HTTP test passes for diagnostic cancellation, but refresh still restores the old queue in SQLite-backed use. Name the missing verification layer.',
          rubric: 'The response must identify repository/projection integration or trajectory testing beyond a mocked handler response.',
          answer: 'Add a SQLite-backed service/handler integration or learner trajectory that reloads the profile after cancellation. The route response alone does not prove the event and queue deletion committed correctly.',
        },
        {
          prompt: 'A learner report is moved directly from open to resolved with an empty resolution. Evaluate the transition.',
          rubric: 'The response must reject closure without a resolution note and preserve explicit triage/audit semantics.',
          answer: 'Reject it. Closing a report as resolved or dismissed requires a resolution note so the status-change event and triage history explain the decision.',
        },
        {
          prompt: 'A maintainer plans to understand a bug by reading all 2,000 lines of service.go first. Give a more efficient owner-first investigation procedure.',
          rubric: 'The response must state the observable invariant, trace one golden path to the first divergence, open the focused policy owner, and then test the vertical slice.',
          answer: 'Write the expected before/after behavior, reproduce it through the browser/API/service/repository golden path, and stop at the first divergent boundary. Open the focused graph, selector, scheduler, evaluator, or repository function that owns that invariant, then add a focused test and one end-to-end trajectory check.',
        },
      ],
      keyPrerequisites: ['aristutor-browser-shell'],
    }],
  },
];

const prerequisiteEdges = nodes.slice(0, -1).map((node, index) => ({
  from: node.id,
  to: nodes[index + 1].id,
  kind: 'prerequisite',
  metadata: {
    label: `The ${nodes[index + 1].title.toLowerCase()} tasks require the ${node.title.toLowerCase()} capability demonstrated earlier.`,
  },
}));

const edges = [
  ...prerequisiteEdges,
  {
    from: 'aristutor-maintainer-change',
    to: 'aristutor-owner-map',
    kind: 'encompassing',
    weight: 0.45,
    metadata: { label: 'Scoping a repository change necessarily reuses the responsibility map.' },
  },
  {
    from: 'aristutor-maintainer-change',
    to: 'aristutor-golden-path',
    kind: 'encompassing',
    weight: 0.5,
    metadata: { label: 'Vertical verification traces a change through the golden request path.' },
  },
  {
    from: 'aristutor-browser-shell',
    to: 'aristutor-work-delivery',
    kind: 'encompassing',
    weight: 0.4,
    metadata: { label: 'Client-state tasks reconstruct learner-visible screens from the work-delivery contract.' },
  },
  {
    from: 'aristutor-model-boundary',
    to: 'aristutor-local-queue',
    kind: 'encompassing',
    weight: 0.55,
    metadata: { label: 'Validating model additions requires reapplying deterministic queue eligibility and coverage.' },
  },
  {
    from: 'aristutor-placement-control',
    to: 'aristutor-frontier-policy',
    kind: 'encompassing',
    weight: 0.35,
    metadata: { label: 'Placement boundary probes reuse prerequisite depth and readiness reasoning.' },
  },
  {
    from: 'aristutor-guidance-grading',
    to: 'aristutor-evidence-loop',
    kind: 'encompassing',
    weight: 0.4,
    metadata: { label: 'Grading-role tasks reuse the distinction between feedback and recorded mastery evidence.' },
  },
  {
    from: 'aristutor-course-truth',
    to: 'aristutor-state-transaction',
    kind: 'association',
    metadata: { label: 'File-backed course truth and database-backed learner truth form adjacent persistence boundaries.' },
  },
  {
    from: 'aristutor-frontier-policy',
    to: 'aristutor-local-queue',
    kind: 'association',
    metadata: { label: 'The frontier is an eligibility input to, but not the final result of, queue selection.' },
  },
  {
    from: 'aristutor-state-transaction',
    to: 'aristutor-maintainer-change',
    kind: 'association',
    metadata: { label: 'Persistent state changes require replay and integration verification in maintainer workflows.' },
  },
  {
    from: 'aristutor-placement-control',
    to: 'aristutor-browser-shell',
    kind: 'association',
    metadata: { label: 'A cancellable backend lifecycle needs a reachable client exit and refresh reconciliation.' },
  },
];

const sourceFiles = [
  'README.md',
  'docs/course-graph-authoring.md',
  'docs/learner-state.md',
  'docs/learner-trajectories.md',
  'docs/tutor-harness.md',
  'pkg/aristutor/types.go',
  'pkg/aristutor/store.go',
  'pkg/aristutor/graph.go',
  'pkg/aristutor/curriculum_graph.go',
  'pkg/aristutor/events.go',
  'pkg/aristutor/sqlite_store.go',
  'pkg/aristutor/service.go',
  'pkg/aristutor/review_scheduler.go',
  'pkg/aristutor/queue_selector.go',
  'pkg/aristutor/planner.go',
  'pkg/aristutor/tutor.go',
  'pkg/aristutor/evaluator.go',
  'pkg/aristutor/codex_app_server.go',
  'pkg/aristutor/content_analytics.go',
  'pkg/aristutor/server.go',
  'cmd/aristutor/main.go',
  'cmd/aristutor/dev_serve.go',
  'cmd/aristutor/learner_trajectory.go',
  'frontends/learn/src/api.js',
  'frontends/learn/src/model.js',
  'frontends/learn/src/main.js',
  'skills/course-graph-builder/SKILL.md',
  'skills/course-graph-builder/references/repository-guided-tour.md',
  'skills/course-graph-builder/references/quality-rubric.md',
];

const sourceEntries = [
  ['README.md lines 3-15 and 141-181; repository directories named in those sections', 'The product is graph-grounded adaptive tutoring with deterministic learner policy, model assistance behind validation, file-backed courses, SQLite-backed learner state, and browser/CLI clients.', 'Explain the repository responsibility map and route a defect to its owning subsystem.', 'aristutor-owner-map', 'aristutor-system-contract', 'direct'],
  ['frontends/learn/src/main.js lines 1391-1785; pkg/aristutor/server.go lines 391-610; pkg/aristutor/service.go lines 1166-1772', 'A submitted answer crosses browser, HTTP, service validation/evaluation, transactional persistence, and refreshed projection boundaries.', 'Trace a concrete submission and localize the first divergent boundary.', 'aristutor-golden-path', 'aristutor-request-trace', 'synthesis'],
  ['pkg/aristutor/types.go lines 7-130; pkg/aristutor/store.go lines 61-88 and 208-258; pkg/aristutor/graph.go lines 22-245; pkg/aristutor/curriculum_graph.go lines 34-214', 'Canonical discovery, strict decoding, local graph validation, and catalog assembly create trusted curriculum truth with distinct edge semantics.', 'Audit course files and relationships at the narrowest validator that can observe a defect.', 'aristutor-course-truth', 'aristutor-catalog-contract', 'direct'],
  ['pkg/aristutor/curriculum_graph.go lines 224-245; pkg/aristutor/graph.go lines 334-365', 'The selected-course frontier is the sorted set of unmastered local nodes whose complete qualified prerequisite set is mastered.', 'Calculate readiness from a supplied graph and mastery map.', 'aristutor-frontier-policy', 'aristutor-readiness-calculation', 'direct'],
  ['pkg/aristutor/service.go lines 30-43; pkg/aristutor/events.go lines 35-216; pkg/aristutor/sqlite_store.go lines 337-571; docs/learner-state.md lines 3-63', 'Immutable events and normalized learner projections commit together behind the Repository interface and must agree under replay.', 'Diagnose an event/projection mismatch and choose the correct persistence boundary.', 'aristutor-state-transaction', 'aristutor-event-projection-contract', 'synthesis'],
  ['pkg/aristutor/service.go lines 725-954 and 1924-2052; frontends/learn/src/model.js lines 10-97; pkg/aristutor/types.go lines 426-472', 'Work delivery sanitizes calibration, partitions acquisition from review, and scopes screen progress and completed problems to one queue attempt.', 'Derive screen order and determine whether saved work may resume across a supplied queue transition.', 'aristutor-work-delivery', 'aristutor-work-resume-contract', 'direct'],
  ['pkg/aristutor/service.go lines 1556-1865; pkg/aristutor/events.go lines 264-430; docs/learner-state.md lines 208-224', 'Ordered attempts drive completion, failures localize to a knowledge point, retries rotate queue scope, and repeated failure opens bounded prerequisite remediation with escalation.', 'Decide mastery or the next remediation step from a concrete attempt and case history.', 'aristutor-evidence-loop', 'aristutor-mastery-remediation-decision', 'synthesis'],
  ['pkg/aristutor/review_scheduler.go lines 13-149; pkg/aristutor/events.go lines 333-368 and 543-571; docs/learner-state.md lines 114-152', 'Explicit retrieval, lookup, lapse, recovery, and weighted timing-discounted encompassing practice update review state deterministically.', 'Apply the correct qualitative review transition to supplied evidence.', 'aristutor-review-memory', 'aristutor-review-transition', 'direct'],
  ['pkg/aristutor/queue_selector.go lines 28-445; docs/learner-state.md lines 154-206', 'The local selector prioritizes remediation, compresses due work by urgency-weighted coverage per cost, and chooses valid noninterfering frontier work before model planning.', 'Rank concrete candidates and justify the local queue head.', 'aristutor-local-queue', 'aristutor-deterministic-selection', 'direct'],
  ['pkg/aristutor/service.go lines 207-526 and 689-723; pkg/aristutor/planner.go lines 11-215; pkg/aristutor/codex_app_server.go lines 29-88 and 348-455', 'Model queue suggestions use bounded context and structured output but must pass current semantic validation, deduplication, and planning-revision compare-and-swap.', 'Reject a well-formed suggestion that is stale or outside current policy.', 'aristutor-model-boundary', 'aristutor-planner-validation', 'synthesis'],
  ['pkg/aristutor/service.go lines 1015-1144; pkg/aristutor/events.go lines 145-172 and 439-501; pkg/aristutor/server.go lines 610-638; frontends/learn/src/main.js lines 1537-1588', 'Placement is a bounded cancellable lifecycle whose exit records cancellation, closes status, removes diagnostic queue/work, and returns the learner to normal navigation.', 'Trace start, probe, completion, and cancellation states without trapping the learner.', 'aristutor-placement-control', 'aristutor-diagnostic-lifecycle', 'direct'],
  ['pkg/aristutor/tutor.go lines 12-158; pkg/aristutor/evaluator.go lines 12-362; pkg/aristutor/service.go lines 1166-1466', 'Tutor and evaluator roles receive different contexts and authority; the service sanitizes, validates, and records their constrained outputs.', 'Classify an allowed hint or judgment and reject answer leakage or model authority expansion.', 'aristutor-guidance-grading', 'aristutor-role-separation', 'synthesis'],
  ['frontends/learn/src/api.js lines 1-105; frontends/learn/src/model.js lines 1-175; frontends/learn/src/main.js lines 89-1309', 'The learner client projects API facts through pure screen helpers and stateful rendering, including a full-viewport click-to-close and drag-to-pan image viewer.', 'Place a frontend change in API, pure model, or state/render code and predict its interaction behavior.', 'aristutor-browser-shell', 'aristutor-frontend-state-flow', 'direct'],
  ['docs/course-graph-authoring.md lines 36-91; docs/learner-trajectories.md; docs/tutor-harness.md; pkg/aristutor/content_analytics.go lines 416-661', 'Owner-first maintenance states an invariant, changes a narrow vertical slice, verifies each boundary, and separates content analytics by served-content fingerprint.', 'Design a focused-to-integrated verification path for a supplied change.', 'aristutor-maintainer-change', 'aristutor-change-verification', 'synthesis'],
];

const result = writeCoursePackage({
  directory: 'aristutor',
  fileStem: 'aristutor-theory-and-practice',
  id: 'aristutor-theory-and-practice',
  title: 'Owning Aristutor: Architecture, Policy, and Change Paths',
  description: 'An owner-first guided tour of Aristutor that begins with the product contract and one golden learner request, then explains curriculum truth, durable evidence, adaptive policy, constrained model roles, the learner client, and safe maintainer workflows.',
  source: 'Current Aristutor working-tree snapshot on 2026-07-12; exact scoped file digests are recorded in aristutor-theory-and-practice-sol-u-v1.source-map.json.',
  sourceFiles,
  nodes,
  edges,
  sourceMap: ({ sourceFingerprint }) => ({
    course_id: 'aristutor-theory-and-practice',
    candidate_version: 'sol-u-v1',
    publication_status: 'comparison-only; noncanonical; requires an intentional learner-state reset or explicit migration before replacement',
    comparison_baseline: 'course-graphs/aristutor/aristutor-theory-and-practice-sol-u-v0.json',
    source_revision: {
      repository: 'aristutor',
      base_commit: '441aa543027711cf8592a39e420f030a4bc29b4b',
      snapshot_date: '2026-07-12',
      snapshot_kind: 'dirty working tree',
      ...sourceFingerprint,
    },
    scope: sourceFiles.map((file) => `${file} (exact bytes pinned in source_revision.files)`),
    target_learner: 'A new Aristutor maintainer who can read ordinary Go, JavaScript, JSON, HTTP, and SQL but has not studied this repository or adaptive tutoring architecture.',
    available_modalities: ['owner-level architecture prose', 'small repository traces and supplied state artifacts', 'collision-preflight SVG flows', 'short numeric queue and review cases'],
    tools_required: [],
    assumed_knowledge: [
      'Trace basic Go functions, interfaces, structs, maps, switch statements, errors, and transactions.',
      'Read JavaScript modules, object and array operations, async HTTP calls, DOM events, and pointer events.',
      'Interpret JSON records, HTTP request paths, SQL tables/transactions, directed edges, ratios, and timestamps.',
    ],
    terminology_ledger: [
      { term: 'course graph; lesson node; knowledge point; problem', first_use_node_id: 'aristutor-owner-map', knowledge_point_id: 'aristutor-system-contract', disposition: 'defined-locally', definition_anchor: 'The opening exposition defines all four content entities before using them to describe repository responsibilities.' },
      { term: 'boundary', first_use_node_id: 'aristutor-golden-path', knowledge_point_id: 'aristutor-request-trace', disposition: 'defined-locally', definition_anchor: 'Defined as a point where data changes owner or representation.' },
      { term: 'canonical course; prerequisite; encompassing; association', first_use_node_id: 'aristutor-course-truth', knowledge_point_id: 'aristutor-catalog-contract', disposition: 'defined-locally', definition_anchor: 'The exposition defines discovery precedence and all three behavioral edge meanings.' },
      { term: 'knowledge frontier', first_use_node_id: 'aristutor-frontier-policy', knowledge_point_id: 'aristutor-readiness-calculation', disposition: 'defined-locally', definition_anchor: 'Defined by an explicit two-condition readiness predicate.' },
      { term: 'event; projection', first_use_node_id: 'aristutor-state-transaction', knowledge_point_id: 'aristutor-event-projection-contract', disposition: 'defined-locally', definition_anchor: 'The exposition contrasts immutable historical facts with derived current state.' },
      { term: 'work item; retrieval-only; queue scope', first_use_node_id: 'aristutor-work-delivery', knowledge_point_id: 'aristutor-work-resume-contract', disposition: 'defined-locally', definition_anchor: 'The exposition defines the work bundle and its attempt identity before using it in resume cases.' },
      { term: 'remediation case', first_use_node_id: 'aristutor-evidence-loop', knowledge_point_id: 'aristutor-mastery-remediation-decision', disposition: 'defined-locally', definition_anchor: 'Defined as a tracked intervention with a target, prerequisite steps, and bounded retests.' },
      { term: 'review record; implicit review credit', first_use_node_id: 'aristutor-review-memory', knowledge_point_id: 'aristutor-review-transition', disposition: 'defined-locally', definition_anchor: 'The exposition enumerates the state and defines credit from encompassing practice.' },
      { term: 'lesson queue; interference', first_use_node_id: 'aristutor-local-queue', knowledge_point_id: 'aristutor-deterministic-selection', disposition: 'defined-locally', definition_anchor: 'The exposition defines the ordered plan and recent-concept similarity penalty.' },
      { term: 'planning revision; compare-and-swap', first_use_node_id: 'aristutor-model-boundary', knowledge_point_id: 'aristutor-planner-validation', disposition: 'defined-locally', definition_anchor: 'The exposition defines the persisted token and exact stale-result rejection behavior.' },
      { term: 'placement diagnostic; provisional mastery', first_use_node_id: 'aristutor-placement-control', knowledge_point_id: 'aristutor-diagnostic-lifecycle', disposition: 'defined-locally', definition_anchor: 'The exposition defines optional bounded probing and the provenance of inferred mastery.' },
      { term: 'tutor; evaluator; Socratic', first_use_node_id: 'aristutor-guidance-grading', knowledge_point_id: 'aristutor-role-separation', disposition: 'defined-locally', definition_anchor: 'The exposition defines role-specific inputs, outputs, and authority.' },
      { term: 'Go, JavaScript, JSON, HTTP, SQL, transaction, directed edge', first_use_node_id: 'learner-contract', knowledge_point_id: 'learner-contract', disposition: 'explicitly-assumed', definition_anchor: 'The assumed_knowledge list names the exact programming and data-reading background not retaught.' },
    ],
    representation_ledger: nodes.map((node) => ({
      node_id: node.id,
      relationship: node.visual.title,
      representation: 'deterministic left-to-right SVG flow',
      placement: `canonical worked example for ${node.knowledgePoints[0].id}`,
      overlap_control: 'fixed card geometry, wrapped-line limits, gutter-only connectors, and generation-time collision assertions',
    })),
    coverage_notes: [
      'The progression is intentionally owner-first: product promise and a golden request path precede graph, persistence, scheduling, model, and frontend internals.',
      'The source snapshot is an uncommitted working tree, so exact SHA-256 digests—not only the base commit—pin every scoped source file.',
      'Generated course graphs and vendored course sources are excluded as implementation theory; this candidate and its baseline are referenced only for comparison metadata.',
      'All problems supply their own setup and required action because placement and review may present them without lesson context.',
      'No inter-course edge is declared: the repository-tour tasks do not require another loaded subject course as a learner prerequisite.',
    ],
    entries: [
      ...sourceEntries.map(([source_anchor, source_atom, learner_action, node_id, knowledge_point_id, source_role]) => ({ source_anchor, source_atom, learner_action, disposition: 'teach', source_role, node_id, knowledge_point_id })),
      {
        source_anchor: 'course-sources/** and course-graphs/** except the two Aristutor comparison artifacts',
        source_atom: 'Vendored teaching sources and generated curriculum content are data consumed by Aristutor, not implementation authority for the repository tour.',
        learner_action: 'Keep implementation claims anchored to runtime, docs, skill, and frontend sources.',
        disposition: 'excluded-with-reason',
        source_role: 'direct',
        reason: 'Including subject-matter course content would bury the owner-level repository architecture in unrelated domain details.',
      },
    ],
  }),
});

console.log(JSON.stringify(result, null, 2));
