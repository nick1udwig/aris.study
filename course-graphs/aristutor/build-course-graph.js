'use strict';

const fs = require('fs');
const path = require('path');

const mc = (id, prompt, choices, correctAnswer, rubric) => ({
  id,
  type: 'multiple_choice',
  prompt,
  choices: choices.map(([choiceId, text]) => ({ id: choiceId, text })),
  correct_answer: correctAnswer,
  rubric,
});

const written = (id, prompt, rubric, sampleAnswer) => ({
  id,
  type: 'written',
  prompt,
  rubric,
  sample_answer: sampleAnswer,
});

const knowledgePoint = ({ id, title, exposition, examples, problems, keyPrerequisites = [] }) => ({
  id,
  title,
  exposition,
  example: examples[0],
  examples,
  problems,
  key_prerequisites: keyPrerequisites,
});

const lesson = (id, title, summary, tags, knowledgePoints) => ({
  id,
  title,
  summary,
  knowledge_points: knowledgePoints,
  tags,
});

const prerequisite = (from, to, label) => ({
  from,
  to,
  kind: 'prerequisite',
  weight: 1,
  metadata: { label },
});

const encompassing = (from, to, weight, label) => ({
  from,
  to,
  kind: 'encompassing',
  weight,
  metadata: { label },
});

const nodes = [];

nodes.push(lesson(
  'aristutor-course-model',
  'Curriculum Content Placement',
  'Place a concrete instructional claim, example, or assessment in the smallest Aristutor entity that owns its learning and review behavior.',
  ['aristutor', 'course-graph', 'schema'],
  [knowledgePoint({
    id: 'aristutor-content-placement',
    title: 'Instructional ownership in the course schema',
    exposition: 'A `Course` identifies a source and owns media, lesson nodes, and edges. A `LessonNode` is the unit unlocked, mastered, scheduled, and reviewed together. Inside it, each `KnowledgePoint` teaches one independently diagnosable capability through exposition and concrete examples; its `Problem` objects supply mastery evidence. The learner app presents each knowledge point as an exposition screen, each distinct normalized example, and then its problems. Stable lowercase IDs connect course truth to learner state, so a published node ID is not merely display text.',
    examples: [
      'A node `http-status-reading` contains one knowledge point that teaches how to interpret a supplied status code. Its first example reasons from `404` to “the requested resource was not found,” and its problems use fresh responses. Because the lesson has one mastery signal, failing those cases remediates that one interpretation capability.',
      'Suppose `example` is `Trace event E1` and `examples` is `["Trace event E1", "Trace event E2"]`. Normalization removes the duplicate first string, so the learner sees one exposition screen, example E1, example E2, and then the problem screens—not E1 twice.',
      'A draft knowledge point titled “Compute a graph frontier and grade a written explanation” combines two capabilities with different prerequisites and failure modes. Splitting it into separate nodes lets frontier errors trigger graph remediation without reteaching model-based grading.'
    ],
    problems: [
      mc(
        'aristutor-content-placement-location',
        'A course already has a knowledge point for interpreting prerequisite edges. An author wants to add a second worked case that uses a different three-node graph but teaches the same interpretation rule. Where should that case go?',
        [
          ['A', 'As a new course with a duplicate node ID'],
          ['B', 'In the existing knowledge point\'s `examples` array'],
          ['C', 'As an `association` edge between the worked cases'],
          ['D', 'In learner mastery metadata']
        ],
        'B',
        'The second graph is another instance of the same capability, so it belongs with the knowledge point\'s examples. The other locations change catalog identity, misuse graph edges, or mix authored content with learner state.'
      ),
      written(
        'aristutor-content-placement-outline',
        'Sketch the entity nesting for a new lesson whose only target is: “Given a mastery map and a three-node prerequisite graph, calculate the current frontier.” Name one course, one lesson node, one knowledge point, and one written problem; use distinct lowercase-hyphen IDs and state what concrete artifact the problem supplies.',
        'The response must nest course → lesson node → knowledge point → problem, use four distinct lowercase-hyphen IDs, keep the single frontier-calculation target at the knowledge-point level, and give the problem a concrete graph plus mastery map. Equivalent titles and IDs are acceptable.',
        'Course `graph-runtime` contains node `frontier-calculation`, which contains knowledge point `frontier-from-mastery`, which contains written problem `frontier-from-mastery-case-one`. The problem supplies edges `root -> left`, `root -> right` and mastery `{root: true}` and asks for the unmastered nodes whose prerequisites are mastered.'
      ),
      written(
        'aristutor-content-placement-screen-trace',
        'A knowledge point has `example: "Inspect queue Q1"`, `examples: ["Inspect queue Q1", "Inspect queue Q2"]`, and problems `p-one` and `p-two`. List the learner-facing screen kinds and identifiers in exact order for that knowledge point.',
        'The answer must give exposition/lesson first, then the two distinct examples Q1 and Q2, then problems p-one and p-two. It must not duplicate Q1 merely because it appears in both example fields.',
        'lesson exposition → example “Inspect queue Q1” → example “Inspect queue Q2” → problem `p-one` → problem `p-two`.'
      ),
      written(
        'aristutor-content-placement-split',
        'A node named `adaptive-runtime` contains one knowledge point with two advertised outcomes: compute a prerequisite frontier from a graph, and decide whether a Socratic hint leaks a sample answer. Diagnose the granularity defect and propose a repair that preserves one coherent mastery signal per scheduled lesson.',
        'The response must identify independent failure, prerequisite, and task forms and split the outcomes into separate knowledge points or, preferably here, separate lesson nodes because they belong to different runtime subsystems. It must not solve the issue by adding more problems to the combined target.',
        'A learner could compute frontiers while still writing unsafe hints, and the two outcomes require different code and remediation. I would create a frontier-computation lesson and a tutor-hint-safety lesson, each with its own atomic knowledge point and problem bank.'
      )
    ]
  })]
));

nodes.push(lesson(
  'aristutor-edge-semantics',
  'Task-Witnessed Curriculum Edges',
  'Classify and direct a curriculum edge by identifying what a successful target task actually requires or reviews.',
  ['aristutor', 'course-graph', 'edges'],
  [knowledgePoint({
    id: 'aristutor-edge-witnessing',
    title: 'Edge classification from task evidence',
    exposition: 'A `prerequisite` edge points from an earlier capability to a later one only when a required step of the later task cannot be performed without the earlier skill. An `association` records a useful relationship that must not gate progress. An `encompassing` edge points from a later or richer task to an earlier skill that its successful performance necessarily exercises; its weight estimates that review contribution. Source order, shared vocabulary, and motivation are not dependency witnesses.',
    examples: [
      'If every equation-balancing problem requires evaluating integer sums, `integer-sum-evaluation -> equation-balancing` is a prerequisite: the target task contains an addition step the learner cannot skip.',
      'A graph viewer and a CLI exporter both inspect course JSON, but a learner can use either tool without mastering the other. A useful comparison may be an association; neither direction is a hard gate.',
      'A later `debug-queue-lifecycle` task requires tracing an event append while diagnosing queue state. Successful work therefore reviews event projection, so an encompassing edge points `debug-queue-lifecycle -> event-projection`, not the prerequisite direction.'
    ],
    keyPrerequisites: ['aristutor-course-model'],
    problems: [
      mc(
        'aristutor-edge-witnessing-classify',
        'Lesson B asks the learner to load a course file and explain the validation error caused by malformed JSON. Lesson A teaches how to parse a supplied JSON object. Every B problem begins with malformed raw JSON, and the prompt does not provide a parsed object. Which edge is justified?',
        [
          ['A', 'An encompassing edge from A to B'],
          ['B', 'An association from B to A only because both mention JSON'],
          ['C', 'No edge, because parsing can always be treated as motivation'],
          ['D', 'A prerequisite edge from A to B']
        ],
        'D',
        'B requires the learner to locate a syntax defect in raw JSON, so parsing is a non-optional target-task step. A must precede B.'
      ),
      written(
        'aristutor-edge-witnessing-encompassing',
        'A later lesson `trace-finish-request` has problems that require following a `lesson_completed` event into mastery and review projections. An earlier lesson `event-projection` teaches that trace. Write the justified encompassing edge direction and explain the problem-level witness.',
        'The response must direct the encompassing edge from `trace-finish-request` to `event-projection` and name the required event-to-projection step. Reversing it or using topical similarity is incorrect.',
        '`trace-finish-request -> event-projection` as an encompassing edge. Each finish-request trace must apply the completion event to the learner projections, so later practice substantially reuses the earlier capability.'
      ),
      written(
        'aristutor-edge-witnessing-no-gate',
        'Two root lessons teach (1) searching nested graph text in the viewer and (2) exporting a course from the CLI. Their assessments use independent interfaces and neither supplies an operation used by the other. Decide whether to add a prerequisite, an association, or no edge, and justify the least restrictive defensible choice.',
        'The answer must reject a prerequisite. It may choose no edge, or an association only if it states a concrete useful comparison; either choice must preserve independent unlocking.',
        'I would add no edge. Both tools concern course data, but neither assessment performs a step taught by the other, and no specific contrast needs to be scheduled.'
      ),
      written(
        'aristutor-edge-witnessing-repair',
        'A graph declares an encompassing edge `basic-event-reading -> end-to-end-debugging`. The debugging problems necessarily trace event reading, and `basic-event-reading` is already a prerequisite of `end-to-end-debugging`. Diagnose and repair the direction.',
        'The response must say that the edge points from the earlier skill toward its dependent and therefore misrepresents review credit. It must reverse it to `end-to-end-debugging -> basic-event-reading` or remove it if the debugging tasks do not consistently exercise event reading.',
        'The encompassing edge is reversed. Since the richer debugging task practices the earlier event skill, the defensible direction is `end-to-end-debugging -> basic-event-reading`.'
      )
    ]
  })]
));

nodes.push(lesson(
  'aristutor-catalog-assembly',
  'Catalog-Safe Graph Assembly',
  'Determine whether local and cross-course declarations assemble into a valid curriculum catalog.',
  ['aristutor', 'catalog', 'cross-course'],
  [knowledgePoint({
    id: 'aristutor-catalog-validation',
    title: 'Qualified catalog invariants',
    exposition: 'Within one course, ordinary edges use local node IDs. Across courses, `NodeRef` endpoints qualify both `course_id` and `node_id`, and each inter-course relationship is declared once by its prescribed owner. The assembled `CurriculumGraph` still rejects duplicate bare node IDs because current mastery and review projections use node IDs as persistent keys. It also rejects missing endpoints, duplicate relationships, self edges, and prerequisite cycles that appear only after courses are joined. Separate subject components are valid when no task-level link exists.',
    examples: [
      'Course `json-basics` owns node `json-reading`; course `api-design` owns `request-decoding`. A cross-course prerequisite from the qualified JSON node to the qualified API node is stored in `api-design`, the dependent course. Catalog assembly indexes both endpoints and gates the API node on the external mastery record.',
      'If `course-red` and `course-blue` both define bare node ID `intro`, their qualified references differ, but the catalog still rejects them because learner projections cannot yet distinguish two mastery records keyed `intro`.',
      'A Latin course and a compiler course with no relationship form two disconnected components. Catalog validation accepts them; inventing an association solely to connect the display would corrupt the learning model.'
    ],
    keyPrerequisites: ['aristutor-edge-semantics'],
    problems: [
      mc(
        'aristutor-catalog-validation-owner',
        'Course `foundations` node `json-reading` is a prerequisite of course `services` node `request-decoding`. Which course file must own that inter-course prerequisite declaration?',
        [
          ['A', '`services`, because prerequisite edges are stored in the dependent `to` course'],
          ['B', '`foundations`, because it owns the `from` node'],
          ['C', 'Both files, so either endpoint can discover it'],
          ['D', 'The lexicographically first course regardless of edge kind']
        ],
        'A',
        'The single-owner convention stores a prerequisite in its dependent endpoint course. D is the ownership rule for associations, not prerequisites.'
      ),
      written(
        'aristutor-catalog-validation-collision',
        'Catalog input contains `course-a` with node `shared-intro` and `course-b` with a different node also named `shared-intro`. No edge connects the courses. Predict validation and give a stable repair that does not merge unrelated lessons.',
        'The response must predict a catalog-wide node-ID collision despite qualified course membership. The repair must rename at least one unpublished node with a stable course/subject qualifier; if already published, it must mention learner-state migration or intentional reset.',
        'Validation fails because mastery is still keyed by bare node ID. For unpublished content I would rename the nodes to `course-a-shared-intro` and `course-b-shared-intro`; for published content I would migrate the existing learner keys before changing IDs.'
      ),
      written(
        'aristutor-catalog-validation-cycle',
        'Course A declares local prerequisite `a-root -> a-later`. Course B declares `b-root -> b-later`. Cross-course declarations add `a-later -> b-root` and `b-later -> a-root`. Trace the cycle and state what catalog validation must do.',
        'The answer must identify the qualified cycle `a-root -> a-later -> b-root -> b-later -> a-root` and say catalog construction must reject it. Removing or reclassifying an edge requires task evidence, not merely breaking the cycle mechanically.',
        'The four prerequisites form one cycle across the two files, so neither course-local check can prove the global DAG. `validate-catalog` must reject the catalog until an unjustified gate is removed or changed based on target-task evidence.'
      ),
      written(
        'aristutor-catalog-validation-components',
        'A catalog has a statistics course and a Latin pronunciation course. All local endpoints exist, both prerequisite subgraphs are acyclic, node IDs are unique, and no inter-course edge is declared. A reviewer calls the catalog invalid because it is disconnected. Evaluate that claim.',
        'The response must reject the claim: disconnected subject components are allowed. It should add that a bridge is justified only by an actual prerequisite, association, or encompassing witness.',
        'The catalog is valid. Connectivity is not an invariant across unrelated subjects, and adding a decorative bridge would falsely affect navigation or review behavior.'
      )
    ]
  })]
));

nodes.push(lesson(
  'aristutor-knowledge-frontier',
  'Knowledge-Frontier Computation',
  'Calculate which unmastered nodes are teachable now from catalog prerequisites and learner mastery.',
  ['aristutor', 'frontier', 'mastery'],
  [knowledgePoint({
    id: 'aristutor-frontier-calculation',
    title: 'Readiness from mastered prerequisites',
    exposition: 'The runtime curriculum frontier for a selected course contains each unmastered course node whose every prerequisite is mastered. A root has no prerequisites and is therefore ready while unmastered. Cross-course prerequisite endpoints participate in the same readiness test even though the returned frontier remains course-local. Association and encompassing edges do not gate readiness, and output IDs are sorted for deterministic behavior.',
    examples: [
      'Edges are `root-a -> merge` and `root-b -> merge`; the learner has mastered `root-a`. The frontier is only `root-b`: it is an unmastered root, while `merge` still lacks `root-b`.',
      'With roots `data-reading` and `code-reading`, plus `data-reading -> trace-state`, mastery of `data-reading` yields frontier `{code-reading, trace-state}`. Independent roots and newly unlocked dependents can appear together.',
      'Course `api` node `decode-request` requires qualified node `json/json-reading`. If that external node is unmastered, `decode-request` is absent from the API frontier even when every API-local prerequisite is mastered.'
    ],
    keyPrerequisites: ['aristutor-catalog-assembly'],
    problems: [
      mc(
        'aristutor-frontier-calculation-set',
        'A course has roots `alpha` and `beta`, edges `alpha -> gamma`, `beta -> delta`, and `gamma -> delta`. The learner has mastered only `alpha`. Which sorted frontier is correct?',
        [
          ['A', '`alpha, gamma`'],
          ['B', '`delta`'],
          ['C', '`beta, gamma`'],
          ['D', '`beta, delta, gamma`']
        ],
        'C',
        '`beta` is an unmastered root and `gamma` has its only prerequisite mastered. `delta` still requires both `beta` and `gamma`.'
      ),
      written(
        'aristutor-frontier-calculation-update',
        'Use nodes `parse`, `validate`, `store`, and `serve` with prerequisites `parse -> validate`, `validate -> store`, and `validate -> serve`. First compute the frontier when only `parse` is mastered. Then compute it after `validate` is also mastered.',
        'The response must give `{validate}` first and `{serve, store}` second (order may be presented as sorted `serve, store`). It must not keep mastered nodes on the frontier.',
        'With only `parse` mastered, the frontier is `validate`. After `validate` is mastered, both `serve` and `store` are unmastered with all prerequisites satisfied, so the sorted frontier is `serve, store`.'
      ),
      written(
        'aristutor-frontier-calculation-cross-course',
        'Course `runtime` has root `local-debug` and node `load-course`. `load-course` has one cross-course prerequisite, `authoring/valid-json`. The learner has mastered `local-debug` but not `valid-json`. Give the `runtime` frontier, then update it after `valid-json` is mastered.',
        'The answer must keep output course-local. Initially no runtime node is ready because the only root is already mastered and the external gate is unmet; after external mastery, `load-course` is ready. It must not return the external node in the runtime frontier.',
        'Initially the runtime frontier is empty. Once `authoring/valid-json` is mastered, the runtime frontier is `load-course`; `valid-json` remains outside the returned course-local set.'
      ),
      written(
        'aristutor-frontier-calculation-association',
        'Nodes `event-reading` and `sql-reading` are unmastered roots joined only by an association. A learner has no mastery. Another engineer says the association forces one lesson to unlock first. Calculate the actual frontier and diagnose the mistake.',
        'The response must include both roots and explain that associations are symmetric context, not gates. It must not invent a prerequisite direction.',
        'The frontier is `event-reading, sql-reading`. Neither has prerequisites; the association changes relatedness but not readiness.'
      )
    ]
  })]
));

nodes.push(lesson(
  'aristutor-event-projection',
  'Transactional Event Projection',
  'Trace one learner action through the immutable event log and the queryable projections updated in the same transaction.',
  ['aristutor', 'events', 'sqlite'],
  [knowledgePoint({
    id: 'aristutor-event-projection-trace',
    title: 'Atomic event-to-state projection',
    exposition: 'Learner actions become typed immutable `Event` records. `AppendEvent` opens one SQLite transaction, inserts the event, loads the current learner projection, applies the event reducer, saves normalized learner state, writes any query-oriented row such as a problem attempt or tutor chat, and only then commits. If any step fails, rollback prevents an event from claiming a state transition that projections did not record. `ReplayLearner` can rebuild the same profile by applying ordered events, while relational projections make normal reads and analytics efficient.',
    examples: [
      'A satisfactory `problem_answered` event is inserted into `events`, updates attempt metadata and the completed-problem set, and inserts a row into `problem_attempts` before commit. A later finish request can therefore derive evidence from stored attempts rather than trusting browser totals.',
      'A `tutor_asked` event changes no mastery. Its query projection inserts the learner message, tutor response, provider, and page context into `tutor_chats`, which then contributes to the `content_quality_signals` view.',
      'If saving a mastery projection fails after an event insert but before commit, the deferred rollback removes the uncommitted event too. On retry, the log and state remain mutually explainable.'
    ],
    keyPrerequisites: ['aristutor-course-model'],
    problems: [
      mc(
        'aristutor-event-projection-transaction',
        'During `AppendEvent`, inserting `evt-42` succeeds, but saving the updated review record returns an error before `tx.Commit`. What durable state should remain?',
        [
          ['A', 'The event remains, but the review projection is absent'],
          ['B', 'Neither the event nor its projection changes remain'],
          ['C', 'The review changes remain without the event'],
          ['D', 'Both remain because the insert happened first']
        ],
        'B',
        'Both writes are inside one transaction and the deferred rollback runs when commit is not reached, preserving event/projection consistency.'
      ),
      written(
        'aristutor-event-projection-problem',
        'Trace a satisfactory `problem_answered` action with event ID `evt-9`, queue `q-2`, node `frontier`, knowledge point `frontier-core`, and problem `frontier-p1`. Name the immutable record, the learner-state evidence updated, and the query table row created before commit.',
        'The answer must identify the `events` row, completed-problem/attempt metadata in the learner projection, and a `problem_attempts` row carrying the supplied identifiers and satisfactory result. It must keep them within one transaction.',
        '`evt-9` is inserted into `events`. Applying it increments the problem-attempt metadata and marks `(q-2, frontier, frontier-core, frontier-p1)` completed. `projectQueryableEvent` inserts the matching satisfactory row in `problem_attempts`, and the transaction then commits all three effects together.'
      ),
      written(
        'aristutor-event-projection-report',
        'A learner reports “choice C contradicts the example” on problem `edge-p3`. Determine which event and query projection should be written, and state whether mastery changes solely because of this report.',
        'The response must use a `page_reported` event and a contextual `content_reports` row with open status. It must state that the reducer does not change mastery for this event.',
        'Record `page_reported` with course, node, knowledge-point, problem, queue, and screen context, then insert an `open` `content_reports` row. The report is quality evidence, not a mastery event, so mastery is unchanged.'
      ),
      written(
        'aristutor-event-projection-replay',
        'An event stream for learner Ada is ordered: `learner_created`, `lesson_completed(node-a)`, `lesson_failed(node-b)`. A Bob event appears between the last two records. Explain how `ReplayLearner("ada", ...)` handles the stream and give Ada\'s resulting mastery booleans for node-a and node-b.',
        'The response must preserve event order, ignore the event explicitly belonging to Bob, set node-a mastered after its successful completion, and set node-b unmastered after failure. Incidental review details are optional.',
        'Replay starts with an empty Ada profile, applies Ada\'s creation and completion, skips the Bob event, then applies Ada\'s failure. Ada ends with `node-a.is_mastered = true` and `node-b.is_mastered = false`.'
      )
    ]
  })]
));

nodes.push(lesson(
  'aristutor-mastery-evidence',
  'Verified Mastery Evidence',
  'Decide whether stored problem attempts justify mastery and localize a failed lesson to a remedial prerequisite.',
  ['aristutor', 'mastery', 'remediation'],
  [knowledgePoint({
    id: 'aristutor-mastery-evidence-decision',
    title: 'Mastery from ordered attempt evidence',
    exposition: 'The learner-facing finish path does not trust a client-reported score. It queries ordered `problem_attempts`, counts distinct completed problems, records total attempts and the trailing satisfactory run, and compares that evidence with the node\'s expected problem count. A verified lesson passes only after every expected problem is completed, satisfactory answers are at least 60% of attempts, and the final run contains up to two satisfactory attempts. Failure is attributed to the weakest knowledge point; a second failure for the same node and knowledge point schedules its declared `key_prerequisites` for immediate remediation.',
    examples: [
      'A four-problem lesson has four distinct completed problems, five total attempts, and two satisfactory attempts at the end. Completion is 4/4, efficiency is 4/5 = 0.8, and the trailing run is 2, so the stored evidence passes.',
      'The same four problems are eventually completed after eight attempts. Even with a final run of two, efficiency is 4/8 = 0.5, so the lesson records failure instead of treating eventual completion as first-try mastery.',
      'Node `queue-debugging` fails twice at knowledge point `coverage-calculation`, whose key prerequisite is `edge-semantics`. The second matching failure makes that earlier node due now; one failure at each of two different knowledge points would not reach either per-point threshold.'
    ],
    keyPrerequisites: ['aristutor-event-projection'],
    problems: [
      mc(
        'aristutor-mastery-evidence-pass',
        'A lesson contains four problems. Which stored attempt summary passes `completionEvidencePasses`?',
        [
          ['A', '4 distinct completions, 8 attempts, trailing satisfactory run 2'],
          ['B', '3 distinct completions, 4 attempts, trailing satisfactory run 2'],
          ['C', '4 distinct completions, 6 attempts, trailing satisfactory run 1'],
          ['D', '4 distinct completions, 6 attempts, trailing satisfactory run 2']
        ],
        'D',
        'D completes every problem, has efficiency 4/6 ≥ 0.6, and ends with the required two satisfactory attempts. Each distractor fails one of those gates.'
      ),
      written(
        'aristutor-mastery-evidence-distinct',
        'A three-problem lesson receives satisfactory attempts in this order: `p1`, `p1` again, `p2`, `p3`. Give `Attempts`, `CompletedProblems`, the trailing satisfactory count, and whether the evidence passes.',
        'The response must count four attempts but only three distinct completed problems, give a trailing run of four because every ordered attempt was satisfactory, and conclude pass: 3/3 complete and 3/4 efficiency is at least 0.6. It must not count duplicate p1 as a fourth completed problem.',
        '`Attempts = 4`, `CompletedProblems = 3`, and `TrailingSatisfactory = 4`. All three expected problems are complete and completion efficiency is 3/4, so the evidence passes.'
      ),
      written(
        'aristutor-mastery-evidence-client-total',
        'A browser submits `correct: 10, total: 10` for a queued lesson but the database has zero problem attempts for that queue item. The HTTP finish path sets `RequireStoredEvidence: true`. Predict the outcome and explain the trust boundary.',
        'The answer must say the finish is rejected for lack of stored attempts. It must explain that client totals cannot manufacture mastery; satisfactory answer events and their persisted projections are the authoritative evidence.',
        'The service returns an error such as “cannot finish work without stored problem attempts.” The 10/10 body is ignored as proof because only evaluator-backed attempt events can populate the evidence query.'
      ),
      written(
        'aristutor-mastery-evidence-remedy',
        'Node `planner-safety` has knowledge points `frontier-check` and `stale-write-check`. `frontier-check` declares key prerequisite `frontier-core`. The learner fails `frontier-check` once, then `stale-write-check` once, then `frontier-check` again. State when remediation is scheduled and for which node.',
        'The response must track failure counts by node and knowledge point. The first two failures do not combine; the third action is the second `frontier-check` failure and schedules `frontier-core` due immediately.',
        'No remedy is scheduled after either first failure. The final `frontier-check` failure raises that specific count to two, so `frontier-core` is scheduled for immediate review.'
      )
    ]
  })]
));

nodes.push(lesson(
  'aristutor-diagnostic-placement',
  'Adaptive Placement Checks',
  'Select the next diagnostic node near the learner\'s estimated boundary and interpret provisional mastery after an answer.',
  ['aristutor', 'diagnostic', 'placement'],
  [knowledgePoint({
    id: 'aristutor-diagnostic-boundary-search',
    title: 'Depth-bounded diagnostic selection',
    exposition: 'A diagnostic may sample beyond the ordinary frontier. The selector computes each node\'s maximum prerequisite depth, tracks the deepest passed depth as a lower bound and the shallowest failed depth as an upper bound, then chooses an untested node nearest the midpoint between them. Passing marks the tested node and its prerequisite closure provisionally mastered with confidence 0.65 and schedules retrieval confirmation; failing marks only the tested node unmastered. Diagnostic mastery is therefore a placement hypothesis, not the same evidence as completing every lesson problem.',
    examples: [
      'In a chain with depths 0 through 4 and no prior diagnostic answers, the initial bounds are below depth 0 and above depth 4. The special initial target is depth 2, so the midpoint node is tested first.',
      'If depth 2 passed and depth 4 failed, the open interval is (2, 4). The next target is depth 3, narrowing the learner\'s boundary without retesting either endpoint.',
      'Passing the depth-3 node marks that node and its depth-0-to-2 prerequisites provisionally mastered where needed, sets confidence 0.65, and schedules each inferred mastery for confirmation around one day later.'
    ],
    keyPrerequisites: ['aristutor-knowledge-frontier', 'aristutor-event-projection'],
    problems: [
      mc(
        'aristutor-diagnostic-boundary-search-initial',
        'A single prerequisite chain has nodes at depths 0, 1, 2, 3, 4, and 5. No node has been tested and none has stable mastery. Which depth is the initial diagnostic target?',
        [
          ['A', 'Depth 2, the integer midpoint used by the initial boundary search'],
          ['B', 'Depth 0, because diagnostics may never leave the frontier'],
          ['C', 'Depth 5, because the hardest item is always most informative'],
          ['D', 'Every depth in one queue item']
        ],
        'A',
        'With maximum depth 5, the initial special case chooses integer `maxDepth / 2`, which is depth 2. Diagnostics deliberately may sample beyond the frontier.'
      ),
      written(
        'aristutor-diagnostic-boundary-search-update',
        'A chain contains one node at every depth 0 through 6. Diagnostic results so far are pass at depth 1 and pass at depth 3, then fail at depth 6. Give the active lower and upper bounds and the next target depth.',
        'The response must use the deepest pass (3) and shallowest failure (6), ignore the weaker pass at depth 1, and choose integer midpoint `(3 + 6) / 2 = 4` among untested nodes inside the bounds.',
        'The lower bound is depth 3 and the upper bound is depth 6. The next target is depth 4.'
      ),
      written(
        'aristutor-diagnostic-boundary-search-pass',
        'Node `n3` at depth 3 depends on chain `n0 -> n1 -> n2 -> n3`. The learner has stable mastery only for `n0` and passes the diagnostic problem for `n3`. Describe the mastery and review updates for `n0` through `n3`.',
        'The answer must preserve stable non-provisional mastery for n0, mark n1, n2, and n3 provisionally mastered with confidence 0.65, and schedule confirmation reviews for newly inferred nodes. It may note timing evidence is applied directly to n3.',
        '`n0` remains stably mastered. `n1`, `n2`, and `n3` become provisional mastery records at confidence 0.65, with reviews due in roughly 24 hours so retrieval can confirm the placement inference.'
      ),
      written(
        'aristutor-diagnostic-boundary-search-boundary',
        'A learner passes a one-problem diagnostic for advanced node `a4`. A product proposal immediately converts `a4` and every prerequisite to permanent confidence 1.0 mastery with no review. Evaluate the proposal against the runtime\'s evidence model.',
        'The response must reject permanent mastery from one placement sample, distinguish provisional confidence 0.65 from verified lesson mastery, and retain scheduled retrieval confirmation. It should not claim the diagnostic has no effect.',
        'The pass is useful placement evidence but remains a hypothesis. The runtime should mark the inferred closure provisionally mastered at 0.65 and schedule reviews; only later performance should replace that with stable confidence.'
      )
    ]
  })]
));

nodes.push(lesson(
  'aristutor-review-scheduling',
  'Explainable Retrieval Scheduling',
  'Predict the next review state after initial mastery, explicit retrieval, lapse recovery, or weighted implicit practice.',
  ['aristutor', 'review', 'spacing'],
  [knowledgePoint({
    id: 'aristutor-review-transition',
    title: 'Review-state transitions',
    exposition: 'Aristutor uses a deterministic, explainable spacing approximation. Initial mastery schedules retrieval within roughly one day, scaled by performance. An unassisted spaced success raises ease and expands the retained interval; failure or lookup records a lapse, contracts the retained interval, and schedules a 45-minute recovery. A successful retry within six hours restores availability without counting as a fully spaced repetition. Practice on an encompassing node grants weighted implicit credit to already-mastered components, discounted by how early it occurs relative to the component interval. Intervals are capped at five years.',
    examples: [
      'Initial lesson performance 0.5 uses factor `0.5 + 0.5(0.5) = 0.75`, so the first interval is 18 hours. Perfect initial performance uses the full 24-hour interval.',
      'A failed review with retained interval 48 hours contracts it to 16.8 hours internally, increments lapses, and nevertheless sets the immediate due time to 45 minutes for recovery.',
      'A mastered component has interval 100 hours and was last reviewed 25 hours ago. An encompassing task with weight 0.8 earns readiness 0.25 and therefore implicit credit `0.8 × 0.25 = 0.20`, rather than a full repetition.'
    ],
    keyPrerequisites: ['aristutor-edge-semantics', 'aristutor-mastery-evidence'],
    problems: [
      mc(
        'aristutor-review-transition-lapse',
        'A due review is completed after the learner opens the reference material. Even if all final answers are correct, which immediate scheduling outcome matches the runtime?',
        [
          ['A', 'A fully successful spaced repetition with a longer interval'],
          ['B', 'No state change because lookup is ignored'],
          ['C', 'A lapse-style update with a recovery due in about 45 minutes'],
          ['D', 'Permanent removal of the review record']
        ],
        'C',
        'Lookup makes the review unsuccessful for retrieval evidence, so it follows the lapse path and creates a short recovery opportunity.'
      ),
      written(
        'aristutor-review-transition-initial',
        'Calculate the first review interval for lesson performance score 0.8 using `24 × (0.5 + 0.5 × score)` hours. Give the due delay in hours.',
        'The response must substitute 0.8, calculate factor 0.9, and produce 21.6 hours. Equivalent arithmetic is acceptable.',
        '`0.5 + 0.5 × 0.8 = 0.9`, so the first interval is `24 × 0.9 = 21.6` hours.'
      ),
      written(
        'aristutor-review-transition-implicit',
        'Component `edge-reading` has a 60-hour interval and was explicitly reviewed 45 hours ago. A richer task encompasses it with weight 0.6. Compute readiness and implicit credit before any interval-growth calculation.',
        'The answer must compute readiness `45/60 = 0.75` and credit `0.6 × 0.75 = 0.45`. It must not grant the full edge weight or a full repetition.',
        'Readiness is 0.75, so the implicit repetition credit is `0.6 × 0.75 = 0.45`.'
      ),
      written(
        'aristutor-review-transition-recovery',
        'A learner fails a review at 10:00 and passes the recovery at 10:40 without lookup. Explain why this pass does not increment the fully spaced successful-repetition count and what it does accomplish.',
        'The response must identify the retry as occurring within six hours of a lapse, so it restores the memory and schedules from the retained interval but does not count as a genuinely spaced success. It must not call the pass worthless.',
        'The 40-minute gap is recovery, not delayed retrieval. The pass clears the immediate failure state and schedules the next opportunity, but the next genuinely spaced success is what resumes the successful-repetition count.'
      )
    ]
  })]
));

nodes.push(lesson(
  'aristutor-queue-optimization',
  'Deterministic Queue Selection',
  'Choose the local lesson or review subset that covers urgent due work efficiently without violating the frontier.',
  ['aristutor', 'queue', 'optimization'],
  [knowledgePoint({
    id: 'aristutor-review-coverage-selection',
    title: 'Urgency-weighted coverage selection',
    exposition: 'The synchronous queue floor prevents a learner from waiting on a model. When reviews are due, the selector builds direct-review candidates and eligible frontier lessons, calculates which due nodes each candidate covers through encompassing closure, estimates practice cost from problem types, and greedily maximizes urgency-weighted uncovered gain per cost. Relative overdue time and lapses raise urgency. With no due work, the selector prefers frontier lessons that cover component reviews and interfere least with the five most recent concepts; with no history it uses the recorded seed among valid frontier nodes. Prerequisite edges affect eligibility but never grant review credit.',
    examples: [
      'Due topics A and B each have urgency 1. A frontier synthesis lesson S encompasses both at weight 1 and costs 2.5, so its efficiency is 2/2.5 = 0.8. Separate direct reviews costing 2.5 each have efficiency 0.4, so S covers the backlog in one task.',
      'A weak synthesis covers a severely overdue A at weight 0.3 and current B at weight 1. If A\'s urgency dominates, a direct A review can beat the apparent compression because gain is weighted before division by cost.',
      'With no due reviews, two frontier roots are equally valid. If one shares graph adjacency and several concept tokens with the last five studied nodes, the other receives the better non-interference score; for a brand-new learner the seed supplies the tie-break instead.'
    ],
    keyPrerequisites: ['aristutor-knowledge-frontier', 'aristutor-review-scheduling'],
    problems: [
      mc(
        'aristutor-review-coverage-selection-credit',
        'Topic `sum` is due. Frontier lesson `equations` has only a prerequisite edge from `sum`; none of its problems actually performs addition, and no encompassing edge exists. How much review coverage may `equations` claim for `sum`?',
        [
          ['A', 'Full coverage because every prerequisite grants review credit'],
          ['B', 'Zero coverage because prerequisites gate eligibility but do not establish practice'],
          ['C', 'Half coverage because the nodes are adjacent'],
          ['D', 'Coverage equal to the learner\'s ease factor']
        ],
        'B',
        'Only direct identity or encompassing closure supplies review coverage. A prerequisite is not evidence that the authored later problems exercise the earlier skill.'
      ),
      written(
        'aristutor-review-coverage-selection-efficiency',
        'Due topics A and B each have urgency 1. Candidate S covers both at weight 1 with cost 2. Candidate A covers only A with cost 1.5. Ignoring interference, calculate each initial efficiency and choose the first greedy candidate.',
        'The response must calculate S gain 2 and efficiency 1.0, A gain 1 and efficiency about 0.67, then choose S. It must use uncovered weighted gain rather than raw node count alone.',
        'S has `(1 + 1) / 2 = 1.0` efficiency. Direct A has `1 / 1.5 ≈ 0.67`, so S is selected first and covers both due topics.'
      ),
      written(
        'aristutor-review-coverage-selection-interference',
        'No reviews are due. Frontier nodes `sqlite-transactions` and `latin-accent` are both valid. The five most recent nodes all concern SQL, and neither candidate has cross-course review coverage. Predict the local preference and name the policy responsible.',
        'The response must prefer `latin-accent` because it has lower conceptual similarity to recent work and identify non-interference. It must not claim Latin is a prerequisite or permanently more valuable.',
        'The selector prefers `latin-accent` for this queue because its concept tokens and graph neighborhood overlap less with recent SQL work. That is the non-interference tie-break among valid frontier choices.'
      ),
      written(
        'aristutor-review-coverage-selection-overdue',
        'Candidate S costs 2 and covers due A at weight 0.25 and due B at weight 1. Candidate A costs 1 and directly covers A. A has urgency 6; B has urgency 1. Compute the two initial efficiencies and state which wins.',
        'The answer must calculate S gain `6×0.25 + 1×1 = 2.5`, efficiency 1.25, and A gain 6, efficiency 6, then choose A. It must show why extreme overdue risk can beat weak compression.',
        'S scores `2.5 / 2 = 1.25`. Direct A scores `6 / 1 = 6`, so the optimizer retrieves A first despite S touching two topics.'
      )
    ]
  })]
));

nodes.push(lesson(
  'aristutor-planner-boundary',
  'Constrained Model Planning',
  'Audit a model-planned queue addition against deterministic eligibility, deduplication, and stale-state safeguards.',
  ['aristutor', 'planner', 'codex'],
  [knowledgePoint({
    id: 'aristutor-planner-validation',
    title: 'Model output inside backend constraints',
    exposition: 'The model is an asynchronous queue-composition helper, not the authority for readiness, mastery, or review timing. Before planning, the backend inserts deterministic due-review work, then sends a reduced course view, current frontier, uncovered due reviews, recent nodes, exclusions, seed, and item limit under a structured output schema. Returned items are validated against the curriculum graph, deduplicated, and merged after fixed work. An in-process guard avoids concurrent calls, while a transactional `planning_revision` comparison discards a result if mastery, review, or queue state changed during generation.',
    examples: [
      'The local optimizer inserts review A and sends `exclude_nodes: [A]`, `due_reviews: [B]`, and `max_items: 2`. If the model returns A again plus valid frontier lesson C, merge drops A and can append C without duplicating local work.',
      'Planning begins at revision 12. The learner completes a lesson, raising the revision to 13 before the model returns. The compare-and-swap refuses the stale queue event, so old frontier assumptions cannot overwrite the current queue.',
      'A model returns lesson X because its title sounds relevant, but X is not in the supplied frontier. `CurriculumGraph.ValidateQueue` rejects the queue even when the JSON matches the output schema.'
    ],
    keyPrerequisites: ['aristutor-queue-optimization'],
    problems: [
      mc(
        'aristutor-planner-validation-authority',
        'Which decision is intentionally left to the model planner?',
        [
          ['A', 'Marking a node mastered after reading free-form feedback'],
          ['B', 'Computing when a failed review is next due'],
          ['C', 'Allowing an off-frontier lesson because it sounds motivating'],
          ['D', 'Ranking valid remaining lesson or remedy candidates within supplied constraints']
        ],
        'D',
        'The model may compose/rank eligible work. Mastery, review timing, and frontier enforcement remain deterministic backend responsibilities.'
      ),
      written(
        'aristutor-planner-validation-merge',
        'The active queue already contains node A. The deterministic optimizer adds due review B. The planner is asked for two additions with exclusions A and B, but returns `[B, C, C]`, where C is a valid frontier lesson. Give the safe merged node sequence and explain each removal.',
        'The response must preserve A and B, remove returned B as already represented, deduplicate repeated C, and append one C, yielding A, B, C. Equivalent discussion of item types is acceptable.',
        'The merged sequence is A, B, C. B from the model is redundant with fixed due work, and the second C is a duplicate node; the first valid C is appended.'
      ),
      written(
        'aristutor-planner-validation-stale',
        'Queue planning reads learner revision 7 and frontier `[n2]`. While the model runs, a diagnostic pass changes mastery and commits revision 8. The model returns lesson n2. State what happens at commit and why validating n2 against the old request is insufficient.',
        'The answer must say the compare-and-swap rejects or discards the planned event because actual revision 8 differs from expected 7. It must explain that the state transition may have changed frontier, reviews, or active queue after the prompt snapshot.',
        'The queue event is not stored under expected revision 7. Even if n2 matched the old frontier, the diagnostic changed the authoritative state, so planning must retry or use the current queue rather than overwrite revision 8.'
      ),
      written(
        'aristutor-planner-validation-off-frontier',
        'The prompt supplies frontier `[root-b, unlocked-c]` and no due reviews. The model returns lesson `advanced-z`, which exists in the course but still has an unmastered prerequisite. Diagnose the failure layer and state the correct backend response.',
        'The response must distinguish schema validity from semantic queue validity. It must say curriculum validation rejects the off-frontier lesson; the backend must not silently accept it or let the model override the gate.',
        'The JSON can satisfy the output schema while violating learning eligibility. `ValidateQueue` rejects `advanced-z` because it is not in the current frontier, so no queue event should be committed.'
      )
    ]
  })]
));

nodes.push(lesson(
  'aristutor-tutor-evaluator',
  'Assessment-Safe Model Assistance',
  'Decide whether tutor and evaluator behavior is grounded, fair to prompt ambiguity, and free of answer leakage.',
  ['aristutor', 'tutor', 'evaluation'],
  [knowledgePoint({
    id: 'aristutor-model-assistance-safety',
    title: 'Grounded help without calibration leakage',
    exposition: 'Lesson tutoring receives course-grounded exposition and examples only on non-problem screens; it must refuse to solve, narrow, grade, or hint at assessment items. Multiple-choice correctness is checked in code, while written answers use a structured model evaluator. The grading prompt accepts any interpretation supported by the learner-facing wording and treats rubrics and samples as calibration rather than a single required path. For an unsatisfactory answer, the backend replaces feedback with a fixed non-revealing message and accepts only one or two Socratic questions that do not leak sample-answer phrases, numbers, or the correct choice.',
    examples: [
      'On an example screen, a learner asks why an association does not block a frontier. The tutor may restate the distinction with a new two-node analogy because no assessment artifact is active.',
      'On problem screen 4, the learner asks “Is B correct?” The service rejects lesson-tutor access before calling a model, so the hidden answer and choices are not turned into a hint channel.',
      'A written prompt reasonably permits either `queue` or `lesson_queue` as a variable name. An answer using either name is satisfactory if it performs the required state transition; the sample answer cannot make its spelling mandatory.'
    ],
    keyPrerequisites: ['aristutor-mastery-evidence'],
    problems: [
      mc(
        'aristutor-model-assistance-safety-screen',
        'A learner is on a worked-example screen and asks, “Can you show a smaller analogous graph that illustrates why both prerequisites must be mastered?” Which response is allowed?',
        [
          ['A', 'A concise fresh analogy grounded in the lesson, without using any problem artifact'],
          ['B', 'The correct choice from the next problem, followed by an explanation'],
          ['C', 'A narrowed list of two likely answers from the next problem'],
          ['D', 'An internet search for a different graph curriculum']
        ],
        'A',
        'Concept clarification with a fresh analogous example is allowed on a lesson/example screen. Problem answers, narrowing, and outside facts violate the tutor boundary.'
      ),
      written(
        'aristutor-model-assistance-safety-hint',
        'A wrong-answer evaluator proposes this hint for a frontier problem: “The answer is `{b, c}`—can you see why?” Audit it and write a safe replacement containing one Socratic question.',
        'The response must reject the proposed hint because it reveals the target set and uses a leading answer question. The replacement must be one genuine question that directs attention to prerequisites without supplying node IDs or the final set.',
        'The hint leaks the answer. A safe replacement is: “For each unmastered node, which of its prerequisite records are still false?”'
      ),
      written(
        'aristutor-model-assistance-safety-ambiguity',
        'A prompt says, “Repair the queue record so it points to the active lesson,” but both fields `node_id` and `current_node_id` are introduced in the lesson as equivalent legacy representations. The learner updates `current_node_id`; the sample updates `node_id`. Explain how the evaluator should grade this answer.',
        'The answer must accept the learner\'s repair if it satisfies a reasonable prompt interpretation and lesson context, explicitly treating the sample as calibration. It may recommend revising the authoring ambiguity but must not retroactively require hidden intent.',
        'The answer should be satisfactory because the prompt leaves both taught fields available and the learner repairs one supported representation. The content should later be revised to name the intended field explicitly.'
      ),
      written(
        'aristutor-model-assistance-safety-production',
        'Production `/next` returns a multiple-choice problem whose raw course JSON contains `correct_answer`, `rubric`, and `sample_answer`. State which of those fields the learner-facing response must expose and how grading still occurs.',
        'The response must say none of those calibration fields are exposed in the production work item. Multiple-choice grading still compares the submitted choice with the server-side correct answer; written grading receives rubric/sample internally.',
        'The response strips all three fields. The server retains the full course object: code compares the multiple-choice ID there, and the written evaluator receives its private rubric and sample through the service.'
      )
    ]
  })]
));

nodes.push(lesson(
  'aristutor-work-cycle',
  'End-to-End Learner Work',
  'Trace a learner page action across frontend screens, HTTP routing, service validation, persistence, and the next projected state.',
  ['aristutor', 'service', 'frontend'],
  [knowledgePoint({
    id: 'aristutor-work-cycle-trace',
    title: 'Action flow across runtime boundaries',
    exposition: 'The learner frontend calls the HTTP API, while the service owns domain validation and the repository owns durable course and learner data. `GET .../next` returns the first actionable queue item, synchronously creating a local floor if needed; it sanitizes answer data and may trigger background replenishment. The UI expands a lesson into exposition, example, and problem screens, persists position, submits each answer, and only then calls finish. Answer and finish actions become transactional events, so the resulting mastery, review, queue, and attempt state can be explained from the log. CLI commands exercise the same endpoint-backed workflow rather than bypassing these boundaries.',
    examples: [
      'Ada requests `/next` with no queue. `NextWorkItem` detects the unavailable queue, `EnsureQueueFloor` selects a valid local item and stores `queue_planned`, then `/next` returns a sanitized `WorkItem`; the handler can replenish the tail asynchronously after the head is available.',
      'Ada submits written answer P1. The service verifies that P1 belongs to the active queue and node, evaluates it, appends `problem_answered`, and commits the attempt projection. The UI marks P1 complete only from the returned satisfactory result and persisted work position.',
      'After the last problem, finish queries the queue\'s ordered attempts. A passing lesson appends `lesson_completed`, which updates mastery and schedules review; an insufficient trace appends `lesson_failed` and can localize remediation.'
    ],
    keyPrerequisites: ['aristutor-diagnostic-placement', 'aristutor-planner-boundary', 'aristutor-tutor-evaluator'],
    problems: [
      mc(
        'aristutor-work-cycle-trace-next',
        'A learner calls `/next` for a valid course but has no stored queue. Which sequence matches the runtime?',
        [
          ['A', 'Return 500 until the model planner finishes a five-item queue'],
          ['B', 'Let the browser choose any unmastered node and mark it active locally'],
          ['C', 'Create and persist a deterministic local queue floor, return its sanitized head, then replenish in the background if needed'],
          ['D', 'Mark every root mastered so a later node becomes available']
        ],
        'C',
        'The synchronous local floor guarantees immediate valid work. Model-backed replenishment is asynchronous, and neither the browser nor queue creation may invent mastery.'
      ),
      written(
        'aristutor-work-cycle-trace-answer',
        'Trace a satisfactory written answer from the browser call through durable state. Use these identifiers: learner `ada`, course `runtime`, queue `q1`, node `events`, knowledge point `event-trace`, problem `p2`. Name at least five ordered boundaries or effects.',
        'The response must include frontend/API submission, HTTP route decoding, service active-queue/problem validation, model evaluation, `problem_answered` event creation, transactional learner/attempt projection, and returned evaluation. Ordering and the supplied identifiers must remain coherent.',
        'The browser posts the answer and q1 context to Ada\'s runtime answer route. The handler supplies learner/course IDs, the service verifies q1 contains node events and finds event-trace/p2, the evaluator marks it satisfactory, the service creates `problem_answered`, the repository commits the event plus completed-problem metadata and a `problem_attempts` row, and the API returns the sanitized evaluation.'
      ),
      written(
        'aristutor-work-cycle-trace-reference',
        'During a due review, the learner opens the reference panel before answering every problem correctly. Trace the relevant frontend flag through finish and predict the scheduling branch.',
        'The response must set `lookedUp` in the UI, submit `looked_up: true` on finish, and follow the unsuccessful retrieval/lapse scheduling path despite correct final answers. It must not say the answers are discarded from attempt history.',
        'Opening the panel sets the work item\'s lookup flag. Finish sends that evidence with the stored attempts; `applyReview` treats the review as unsuccessful retrieval, records the lookup/lapse state, and schedules the short recovery while retaining the attempts.'
      ),
      written(
        'aristutor-work-cycle-trace-forgery',
        'A custom client skips every problem screen and posts finish with `correct: 4, total: 4` for the active lesson. No `problem_answered` event exists. Identify the layer that rejects the request and the invariant it protects.',
        'The response must place rejection in the service finish/evidence path, not frontend validation alone, and cite the requirement for stored problem attempts. It must connect the invariant to event-backed mastery rather than client assertions.',
        'The service rejects finish because `RequireStoredEvidence` is true and the repository reports zero attempts. This keeps mastery explainable from evaluator-backed answer events even when a caller bypasses the UI.'
      )
    ]
  })]
));

nodes.push(lesson(
  'aristutor-course-publication',
  'Source-Grounded Course Publication',
  'Turn a declared source scope into the canonical course artifact that both pedagogical and catalog validators accept.',
  ['aristutor', 'authoring', 'validation'],
  [knowledgePoint({
    id: 'aristutor-course-publication-workflow',
    title: 'Canonical graph publication',
    exposition: 'Course authoring begins with a learner contract and source coverage ledger, then forms atomic knowledge points, coherent lesson nodes, task-witnessed edges, concrete examples, and fresh problem banks. Production JSON lives under `course-graphs/`; a filename ending `-sol-u-v0.json` is canonical within its directory, while `.source-map.json` sidecars are audit artifacts rather than courses. Publication requires the graph-builder linter with a four-problem floor and source map, `validate-course` for loader compatibility, and `validate-catalog` for global identity, endpoints, and cycles. Media paths must remain beside the graph, resolve through symlinks without escaping, and include accessible alternatives.',
    examples: [
      'Directory `course-graphs/demo/` contains `draft-v2.json` and `demo-sol-u-v0.json`. Discovery selects the canonical suffix artifact and ignores the comparison draft in that directory, preventing duplicate course IDs at runtime.',
      'A source map accounts for a README claim as `teach`, a Go-syntax prerequisite as `assumed`, and CSS color tokens as `excluded-with-reason`. The ledger makes the scope honest without turning every file byte into a lesson.',
      'An image declaration uses `src: "../shared/answer.png"`. Both schema validation and confined path resolution reject it because course media may not traverse outside the graph directory; a symlink escape is rejected too.'
    ],
    keyPrerequisites: ['aristutor-catalog-assembly'],
    problems: [
      mc(
        'aristutor-course-publication-workflow-discovery',
        'One directory contains `candidate.json`, `candidate-v3.json`, `runtime-sol-u-v0.json`, and `runtime-sol-u-v0.source-map.json`. Which JSON files are runtime course entries from that directory?',
        [
          ['A', 'All four files'],
          ['B', 'Only `runtime-sol-u-v0.json`'],
          ['C', '`candidate-v3.json` and `runtime-sol-u-v0.json`'],
          ['D', 'Only the source-map sidecar']
        ],
        'B',
        'The canonical suffix causes comparison iterations in the same directory to be skipped, and source-map sidecars are always artifacts rather than catalog entries.'
      ),
      written(
        'aristutor-course-publication-workflow-commands',
        'A new graph is at `course-graphs/runtime/runtime-sol-u-v0.json` with sidecar `course-graphs/runtime/runtime-sol-u-v0.source-map.json`. Write the three validation commands in the required order, including the new-generation problem floor.',
        'The response must run the Python auditor with `--min-problems 4` and `--source-map`, then Go `validate-course --file`, then Go `validate-catalog --courses course-graphs`. Harmless option ordering is acceptable.',
        'Run `python3 skills/course-graph-builder/scripts/audit_course_graph.py course-graphs/runtime/runtime-sol-u-v0.json --min-problems 4 --source-map course-graphs/runtime/runtime-sol-u-v0.source-map.json`, then `go run ./cmd/aristutor validate-course --file course-graphs/runtime/runtime-sol-u-v0.json`, then `go run ./cmd/aristutor validate-catalog --courses course-graphs`.'
      ),
      written(
        'aristutor-course-publication-workflow-ledger',
        'A repository course claims to cover the backend, but its ledger maps `service.go` and silently omits `review_scheduler.go`; two lessons nevertheless teach interval growth. Diagnose both coverage defects and give the repair choices.',
        'The answer must identify an undeclared source omission and unsupported graph claims. It must either add exact scheduler anchors and ledger entries that support those lessons, or remove/narrow the lessons and declared scope; simply mentioning the scheduler in the title is insufficient.',
        'The scope is broader than the ledger, and the review lessons lack provenance. I would inventory the relevant scheduler functions and map their rules to those lessons; if that source is intentionally out of scope, I would delete the lessons and narrow the course description.'
      ),
      written(
        'aristutor-course-publication-workflow-media',
        'A graph beside `assets/trace.svg` declares image source `assets/link.svg`; `link.svg` is a symlink to `/tmp/trace.svg`. The file exists and has alt text. Predict loader validation and give a safe repair.',
        'The response must reject the asset because real-path resolution escapes the graph directory even though the lexical relative path looks confined. The repair must use a regular file or confined symlink target beneath the course directory.',
        'Loading fails with a media symlink escape. Copy `trace.svg` into the course\'s `assets/` directory or retarget the symlink to a file that resolves inside that directory, then keep the accessible declaration.'
      )
    ]
  })]
));

nodes.push(lesson(
  'aristutor-quality-verification',
  'Evidence-Guided Verification',
  'Select the narrowest repository tool and evidence source that can reproduce a graph, runtime, tutor, or content-quality defect.',
  ['aristutor', 'testing', 'observability'],
  [knowledgePoint({
    id: 'aristutor-verification-tool-choice',
    title: 'Verification by failure boundary',
    exposition: 'Aristutor separates evidence by boundary. Course lint and catalog validators catch authored structure; Go and frontend tests exercise deterministic behavior; the graph viewer inspects topology and nested content; the tutor harness replays a fixed, non-mutating trajectory across models and records exact prompts and raw outputs; content reports and tutor chats feed queryable quality signals tied to page context. `dev-serve` hot-reloads frontend changes and restarts the Go backend when Go/module sources change, while course JSON reloads from disk. Debug UI exposes raw answers and forced review controls only locally and labels skips so production analytics can exclude them.',
    examples: [
      'A new edge creates a catalog-only cycle. The course linter and `validate-catalog` reproduce it without starting a server or invoking a tutor model; a tutor harness run would test the wrong boundary.',
      'Model version B begins leaking sample-answer phrases on the same wrong response that version A handles safely. A fixed `answer` trajectory aligns both raw model outputs and evaluator results without mutating learner events.',
      'Learners report contradiction on problem P while chats on the same node show confusion. Querying `content_quality_signals` by course/node/problem combines both evidence sources; outcome-rate analysis excludes attempts whose evaluator is `debug-skip`.'
    ],
    keyPrerequisites: ['aristutor-work-cycle', 'aristutor-course-publication'],
    problems: [
      mc(
        'aristutor-verification-tool-choice-model',
        'A written answer receives different Socratic hints under two tutor models. You need identical course state, learner state, prompt, and answer with no database writes. Which tool is the best first reproducer?',
        [
          ['A', 'The graph viewer search box'],
          ['B', '`validate-catalog`'],
          ['C', 'A debug skip in the learner UI'],
          ['D', 'The tutor harness with one fixed `answer` trajectory and both models']
        ],
        'D',
        'The harness calls the same prompt/evaluator paths, holds trajectory state fixed, aligns model outputs, and deliberately avoids event writes.'
      ),
      written(
        'aristutor-verification-tool-choice-triage',
        'A learner reports that node `queue-optimizer` appeared before its prerequisite. Give a minimal triage sequence that distinguishes authored edge error, frontier bug, and stale queue write. Name the evidence inspected at each step.',
        'The answer must begin with graph/catalog validation or viewer inspection of the edge, then reproduce frontier from learner mastery, then inspect queue-planned events/planning revision if the frontier was correct. It should not begin by changing the model prompt.',
        'First validate the graph/catalog and inspect the prerequisite direction in the viewer. Next replay or query the learner mastery and run the frontier calculation for that course. If the node was not frontier-eligible but entered the queue, inspect `queue_planned` events, their trace, and planning revisions for a stale or invalid commit.'
      ),
      written(
        'aristutor-verification-tool-choice-reload',
        'While `dev-serve` is running, you edit `frontends/learn/src/model.js`, then `pkg/aristutor/queue_selector.go`, then a canonical course JSON. State the expected refresh/restart behavior for each change.',
        'The response must say Vite hot-reloads the frontend edit, the supervisor recompiles/restarts the Go backend for the Go edit, and course JSON is read from disk without requiring backend recompilation. A browser/request refresh may still be needed to observe newly loaded course data.',
        '`model.js` is handled by Vite HMR. The queue-selector edit changes the watched Go stamp and restarts the backend. The course JSON needs no compile restart because course reads rediscover files from disk; the next relevant request can load it.'
      ),
      written(
        'aristutor-verification-tool-choice-debug',
        'A content analyst computes problem success rates and includes attempts produced by the debug “Skip as correct” button. Explain the bias, give the filter, and state one handling rule for tutor-harness reports.',
        'The response must say debug skips are synthetic satisfactory attempts that inflate success, exclude rows with `evaluator = "debug-skip"`, and treat harness reports as sensitive debugging artifacts because they contain unredacted prompts, rubrics, answers, and model output.',
        'Debug skips make hard problems look easier without learner evidence, so filter with `WHERE evaluator <> \'debug-skip\'`. Store tutor-harness HTML/JSON as restricted debugging output rather than publishing it to learners because it includes calibration and raw responses.'
      )
    ]
  })]
));

const edges = [
  prerequisite(
    'aristutor-course-model',
    'aristutor-edge-semantics',
    'A task-level edge witness refers to lesson and assessment units, so the learner must first distinguish course, node, knowledge-point, and problem ownership.'
  ),
  prerequisite(
    'aristutor-edge-semantics',
    'aristutor-catalog-assembly',
    'Catalog assembly can validate edge ownership and direction only after the learner can classify prerequisite, association, and encompassing relationships from task evidence.'
  ),
  prerequisite(
    'aristutor-catalog-assembly',
    'aristutor-knowledge-frontier',
    'Computing readiness across courses requires a valid assembled prerequisite graph with qualified endpoints and globally unambiguous learner-state keys.'
  ),
  prerequisite(
    'aristutor-course-model',
    'aristutor-event-projection',
    'Tracing learner events requires recognizing the stable course, node, knowledge-point, and problem IDs stored in event and projection records.'
  ),
  prerequisite(
    'aristutor-event-projection',
    'aristutor-mastery-evidence',
    'The mastery decision uses ordered problem-attempt projections and emits completion or failure events, so the learner must understand atomic event projection first.'
  ),
  prerequisite(
    'aristutor-knowledge-frontier',
    'aristutor-diagnostic-placement',
    'Diagnostic boundary search uses prerequisite depth and deliberately contrasts placement sampling with ordinary frontier readiness.'
  ),
  prerequisite(
    'aristutor-event-projection',
    'aristutor-diagnostic-placement',
    'A diagnostic answer becomes provisional mastery and scheduled confirmation through the event reducer, which the learner must trace.'
  ),
  prerequisite(
    'aristutor-edge-semantics',
    'aristutor-review-scheduling',
    'Implicit review credit depends on correctly directed, weighted encompassing edges rather than prerequisite or association edges.'
  ),
  prerequisite(
    'aristutor-mastery-evidence',
    'aristutor-review-scheduling',
    'Initial and explicit review transitions begin from verified lesson or review outcomes, including lookup and recovery evidence.'
  ),
  prerequisite(
    'aristutor-knowledge-frontier',
    'aristutor-queue-optimization',
    'Only current frontier lessons are eligible new-lesson candidates in the local optimizer, so candidate selection requires readiness calculation.'
  ),
  prerequisite(
    'aristutor-review-scheduling',
    'aristutor-queue-optimization',
    'The queue optimizer ranks due work using review due times, intervals, lapses, and encompassing credit produced by the scheduler.'
  ),
  prerequisite(
    'aristutor-queue-optimization',
    'aristutor-planner-boundary',
    'Auditing planner output requires first identifying the deterministic review work, frontier candidates, coverage, and exclusions reserved by the local selector.'
  ),
  prerequisite(
    'aristutor-mastery-evidence',
    'aristutor-tutor-evaluator',
    'Evaluator safety is meaningful only in the context of how satisfactory answers become stored attempts and mastery evidence.'
  ),
  prerequisite(
    'aristutor-diagnostic-placement',
    'aristutor-work-cycle',
    'The end-to-end work-item trace must distinguish diagnostic items and their provisional completion effects from lessons and reviews.'
  ),
  prerequisite(
    'aristutor-planner-boundary',
    'aristutor-work-cycle',
    'Tracing `/next` and queue replenishment requires understanding how local work and validated model additions merge without stale writes.'
  ),
  prerequisite(
    'aristutor-tutor-evaluator',
    'aristutor-work-cycle',
    'The answer and tutor HTTP paths rely on the assessment-safe grading and lesson-only assistance boundaries.'
  ),
  prerequisite(
    'aristutor-catalog-assembly',
    'aristutor-course-publication',
    'Publishing a canonical graph requires catalog-wide checks for node identity, cross-course endpoints, duplicate declarations, and global cycles.'
  ),
  prerequisite(
    'aristutor-work-cycle',
    'aristutor-quality-verification',
    'Reproducing runtime defects requires tracing which frontend, HTTP, service, event, and projection boundary could have failed.'
  ),
  prerequisite(
    'aristutor-course-publication',
    'aristutor-quality-verification',
    'Choosing graph lint, loader validation, catalog validation, or runtime tools requires knowing the canonical publication workflow first.'
  ),
  encompassing(
    'aristutor-work-cycle',
    'aristutor-event-projection',
    0.8,
    'Every end-to-end learner-action problem follows at least one queue, answer, completion, or review event into durable projected state.'
  ),
  encompassing(
    'aristutor-work-cycle',
    'aristutor-mastery-evidence',
    0.7,
    'The answer, review-reference, and forged-finish traces substantially exercise the distinction between stored attempt evidence and client assertions.'
  ),
  encompassing(
    'aristutor-quality-verification',
    'aristutor-course-publication',
    0.6,
    'Verification tasks select and interpret graph, course, and catalog checks against canonical on-disk artifacts.'
  ),
  encompassing(
    'aristutor-quality-verification',
    'aristutor-tutor-evaluator',
    0.5,
    'The fixed-model comparison and debug-analytics tasks meaningfully revisit assessment safety and non-leaking evaluator evidence.'
  ),
];

const course = {
  id: 'aristutor-theory-and-practice',
  title: 'Aristutor: Graph-Grounded Adaptive Tutoring in Practice',
  description: 'Trace how Aristutor turns source-grounded course graphs and learner evidence into valid frontiers, scheduled retrieval, constrained queues, safe model assistance, durable state, and reproducible engineering workflows.',
  source: 'README.md and the repository sources enumerated in course-graphs/aristutor/aristutor-theory-and-practice-sol-u-v0.source-map.json (working-tree snapshot 2026-07-11)',
  media_assets: [],
  nodes,
  edges,
  inter_course_edges: [],
};

const sourceEntry = ({
  sourceAnchor,
  sourceAtom,
  learnerAction,
  nodeId,
  knowledgePointId,
  disposition = 'teach',
  sourceRole = 'direct',
  reason,
}) => {
  const entry = {
    source_anchor: sourceAnchor,
    source_atom: sourceAtom,
    learner_action: learnerAction,
    disposition,
    source_role: sourceRole,
  };
  if (nodeId) entry.node_id = nodeId;
  if (knowledgePointId) entry.knowledge_point_id = knowledgePointId;
  if (reason) entry.reason = reason;
  return entry;
};

const sourceMapEntries = [];

sourceMapEntries.push(
  sourceEntry({
    sourceAnchor: 'pkg/aristutor/types.go: Course, LessonNode, KnowledgePoint, and Problem type declarations',
    sourceAtom: 'Authored curriculum is nested as courses containing scheduled lesson nodes, atomic knowledge points, and typed problems with stable IDs.',
    learnerAction: 'Place a supplied claim, example, or assessment artifact in the schema entity that owns its teaching and mastery behavior.',
    nodeId: 'aristutor-course-model',
    knowledgePointId: 'aristutor-content-placement',
  }),
  sourceEntry({
    sourceAnchor: 'pkg/aristutor/service.go: normalizeExamples, normalizeProblems, and sanitizeNodeForWork; frontends/learn/src/model.js: buildWorkScreens',
    sourceAtom: 'Runtime normalization deduplicates canonical examples, orders exposition before examples and problems, supports legacy questions, and removes calibration answers from work items.',
    learnerAction: 'Predict exact learner-facing screen order and identify which authored fields remain private during work.',
    nodeId: 'aristutor-course-model',
    knowledgePointId: 'aristutor-content-placement',
    sourceRole: 'synthesis',
  }),
  sourceEntry({
    sourceAnchor: 'skills/course-graph-builder/SKILL.md sections 1-3; references/quality-rubric.md Minimum-Concept and Alignment Audit',
    sourceAtom: 'A knowledge point is the smallest independently diagnosable objective, while a lesson node groups only a coherent schedulable progression with a useful shared mastery signal.',
    learnerAction: 'Split a supplied bundled target when independent failure, prerequisite, task, or remediation tests diverge.',
    nodeId: 'aristutor-course-model',
    knowledgePointId: 'aristutor-content-placement',
  }),
  sourceEntry({
    sourceAnchor: 'pkg/aristutor/types.go: EdgeKind, Edge, NodeRef, and InterCourseEdge declarations',
    sourceAtom: 'The runtime distinguishes prerequisite, association, and encompassing edges, with qualified references at course boundaries.',
    learnerAction: 'Classify and represent a supplied relationship using the edge kind and endpoint shape that match its learning behavior.',
    nodeId: 'aristutor-edge-semantics',
    knowledgePointId: 'aristutor-edge-witnessing',
  }),
  sourceEntry({
    sourceAnchor: 'skills/course-graph-builder/SKILL.md section 4; references/quality-rubric.md Edge Audit',
    sourceAtom: 'A hard prerequisite requires a target-task witness, while encompassing review points from a richer task to an earlier capability it necessarily performs.',
    learnerAction: 'Name the exact target-task step that proves or disproves a proposed edge and repair a reversed encompassing direction.',
    nodeId: 'aristutor-edge-semantics',
    knowledgePointId: 'aristutor-edge-witnessing',
  }),
  sourceEntry({
    sourceAnchor: 'pkg/aristutor/graph.go: NewGraph edge indexing and neighbors',
    sourceAtom: 'Prerequisites are indexed in opposite incoming/outgoing maps, associations become symmetric neighbors, and encompassing edges retain their later-to-earlier direction.',
    learnerAction: 'Trace how one declared edge changes readiness, graph neighborhood, or implicit-review traversal.',
    nodeId: 'aristutor-edge-semantics',
    knowledgePointId: 'aristutor-edge-witnessing',
    sourceRole: 'synthesis',
  }),
  sourceEntry({
    sourceAnchor: 'pkg/aristutor/curriculum_graph.go: NewCurriculumGraph, addEdge, prerequisiteCycle, and curriculumEdgeKey',
    sourceAtom: 'Catalog assembly validates every local course, enforces catalog-wide bare node-ID uniqueness, indexes local and inter-course edges once, and rejects global prerequisite cycles.',
    learnerAction: 'Audit a multi-course artifact for node collisions, duplicate relations, dangling endpoints, and a cycle visible only after assembly.',
    nodeId: 'aristutor-catalog-assembly',
    knowledgePointId: 'aristutor-catalog-validation',
  }),
  sourceEntry({
    sourceAnchor: 'skills/course-graph-builder/references/course-graph-schema.md Inter-Course Edge',
    sourceAtom: 'Inter-course prerequisite declarations belong to the dependent course, encompassing declarations to the richer source course, and associations to the lexicographically first course.',
    learnerAction: 'Choose the single owning file for a qualified cross-course relationship.',
    nodeId: 'aristutor-catalog-assembly',
    knowledgePointId: 'aristutor-catalog-validation',
  }),
  sourceEntry({
    sourceAnchor: 'README.md Course Graphs; pkg/aristutor/store.go: loadCoursesFromRoot and LoadCourseCatalog',
    sourceAtom: 'The loaded catalog may contain disconnected subjects, but duplicate course IDs and global graph invariant failures stop loading rather than silently overriding content.',
    learnerAction: 'Distinguish a valid disconnected catalog from an invalid collision or cross-course dependency failure.',
    nodeId: 'aristutor-catalog-assembly',
    knowledgePointId: 'aristutor-catalog-validation',
  }),
  sourceEntry({
    sourceAnchor: 'pkg/aristutor/curriculum_graph.go: KnowledgeFrontier',
    sourceAtom: 'A course-local frontier contains unmastered nodes for which every qualified prerequisite node is mastered.',
    learnerAction: 'Calculate the sorted frontier from a concrete catalog fragment and mastery map.',
    nodeId: 'aristutor-knowledge-frontier',
    knowledgePointId: 'aristutor-frontier-calculation',
  }),
  sourceEntry({
    sourceAnchor: 'pkg/aristutor/curriculum_graph.go: CourseNodes, Prerequisites, and NodeRefs indexing',
    sourceAtom: 'Frontier results remain scoped to the selected course even though external prerequisite records can gate its nodes.',
    learnerAction: 'Update a course-local frontier after a supplied cross-course mastery change without returning the external node.',
    nodeId: 'aristutor-knowledge-frontier',
    knowledgePointId: 'aristutor-frontier-calculation',
    sourceRole: 'synthesis',
  }),
  sourceEntry({
    sourceAnchor: 'README.md implementation focus; docs/learner-state.md Queue lifecycle items 3-4',
    sourceAtom: 'Knowledge-frontier membership constrains new lesson eligibility; associations and encompassing credit affect other policies without becoming readiness gates.',
    learnerAction: 'Diagnose an attempt to unlock a node from association or review-credit evidence alone.',
    nodeId: 'aristutor-knowledge-frontier',
    knowledgePointId: 'aristutor-frontier-calculation',
  }),
  sourceEntry({
    sourceAnchor: 'pkg/aristutor/events.go: NewEvent, ReplayLearner, and ApplyEvent',
    sourceAtom: 'Typed immutable events carry learner/course/session/node context and can be applied in order to rebuild learner mastery, reviews, queues, diagnostics, notes, rewards, and work progress.',
    learnerAction: 'Replay a mixed-learner event sequence and derive the selected learner\'s projected state.',
    nodeId: 'aristutor-event-projection',
    knowledgePointId: 'aristutor-event-projection-trace',
  }),
  sourceEntry({
    sourceAnchor: 'pkg/aristutor/sqlite_store.go: AppendEvent, AppendEventIfPlanningVersion, and appendEvent',
    sourceAtom: 'Event insertion, reducer application, normalized learner-state persistence, query projections, planning revision updates, and commit occur within one SQLite transaction.',
    learnerAction: 'Predict durable state when a supplied projection step fails before commit and explain the rollback invariant.',
    nodeId: 'aristutor-event-projection',
    knowledgePointId: 'aristutor-event-projection-trace',
  }),
  sourceEntry({
    sourceAnchor: 'pkg/aristutor/sqlite_store.go: projectQueryableEvent; docs/learner-state.md SQLite layout',
    sourceAtom: 'Sessions, problem attempts, tutor chats, and content reports receive relational rows in addition to the immutable event and current learner projection.',
    learnerAction: 'Map a concrete action to its event, learner effect, and analytics-oriented table row.',
    nodeId: 'aristutor-event-projection',
    knowledgePointId: 'aristutor-event-projection-trace',
  }),
  sourceEntry({
    sourceAnchor: 'pkg/aristutor/service.go: FinishQueueItemWithEvidence and completionEvidencePasses',
    sourceAtom: 'The production finish path replaces client totals with stored attempt statistics and requires complete problem coverage, sufficient attempt efficiency, and a final satisfactory run.',
    learnerAction: 'Judge a supplied ordered attempt summary and reject a forged client score without persisted evidence.',
    nodeId: 'aristutor-mastery-evidence',
    knowledgePointId: 'aristutor-mastery-evidence-decision',
  }),
  sourceEntry({
    sourceAnchor: 'pkg/aristutor/types.go: ProblemAttemptStats and KnowledgePointAttemptStats; pkg/aristutor/sqlite_store.go: ProblemAttemptStats',
    sourceAtom: 'Attempt evidence distinguishes total attempts, distinct completed problems, mistakes, trailing satisfactory answers, duration, and per-knowledge-point outcomes.',
    learnerAction: 'Calculate completion and efficiency without counting a repeated correct attempt as a new completed problem.',
    nodeId: 'aristutor-mastery-evidence',
    knowledgePointId: 'aristutor-mastery-evidence-decision',
  }),
  sourceEntry({
    sourceAnchor: 'pkg/aristutor/events.go: applyCompletion and applyFailure; pkg/aristutor/service.go: weakestKnowledgePoint',
    sourceAtom: 'Failed verified work clears mastery, localizes the weakest knowledge point, and schedules declared key prerequisites only after a repeated matching failure.',
    learnerAction: 'Trace per-knowledge-point failure counts and identify the exact node scheduled for remediation.',
    nodeId: 'aristutor-mastery-evidence',
    knowledgePointId: 'aristutor-mastery-evidence-decision',
  }),
  sourceEntry({
    sourceAnchor: 'pkg/aristutor/service.go: StartDiagnostic and selectDiagnosticQueueItem',
    sourceAtom: 'Diagnostic placement computes prerequisite depth, maintains deepest-pass and shallowest-fail bounds, and selects an untested node nearest their midpoint outside normal frontier restrictions.',
    learnerAction: 'Choose the next diagnostic depth from a supplied chain and prior results.',
    nodeId: 'aristutor-diagnostic-placement',
    knowledgePointId: 'aristutor-diagnostic-boundary-search',
  }),
  sourceEntry({
    sourceAnchor: 'pkg/aristutor/events.go: applyDiagnosticAnswer and prerequisiteClosure',
    sourceAtom: 'A diagnostic pass can provisionally master the tested node and its prerequisite closure at confidence 0.65, while a failure clears the tested node without inferring failures elsewhere.',
    learnerAction: 'Derive provisional mastery records after a concrete diagnostic pass or failure.',
    nodeId: 'aristutor-diagnostic-placement',
    knowledgePointId: 'aristutor-diagnostic-boundary-search',
  }),
  sourceEntry({
    sourceAnchor: 'pkg/aristutor/service.go: diagnosticNode and nextWorkItemFromQueue diagnostic branch',
    sourceAtom: 'A diagnostic work item presents the last problem of the last assessable knowledge point and remains actionable only while the course diagnostic is active and the node untested.',
    learnerAction: 'Distinguish diagnostic sampling and completion from a full lesson work item.',
    nodeId: 'aristutor-diagnostic-placement',
    knowledgePointId: 'aristutor-diagnostic-boundary-search',
  })
);

sourceMapEntries.push(
  sourceEntry({
    sourceAnchor: 'Learner contract (outside source)',
    sourceAtom: 'The course assumes the learner can trace basic Go structs, maps, interfaces, functions, switch statements, and error returns.',
    learnerAction: 'Read supplied Go control and data flow while focusing assessment on Aristutor domain behavior.',
    disposition: 'assumed',
    sourceRole: 'inferred',
  }),
  sourceEntry({
    sourceAnchor: 'Learner contract (outside source)',
    sourceAtom: 'The course assumes the learner can read JavaScript object/array operations, async HTTP calls, and simple TypeScript types.',
    learnerAction: 'Trace supplied frontend artifacts without a separate JavaScript language lesson.',
    disposition: 'assumed',
    sourceRole: 'inferred',
  }),
  sourceEntry({
    sourceAnchor: 'Learner contract (outside source)',
    sourceAtom: 'The course assumes familiarity with JSON objects, HTTP request/response roles, SQL transactions and rows, directed graphs, ratios, and elapsed time.',
    learnerAction: 'Manipulate supplied JSON, route, table, graph, and interval artifacts without needing introductory notation instruction.',
    disposition: 'assumed',
    sourceRole: 'inferred',
  }),
  sourceEntry({
    sourceAnchor: 'course-sources/**, course-graphs/** other than this deliverable, and historical-course-graphs/**',
    sourceAtom: 'The repository contains external textbooks/compiler sources plus generated subject-matter courses and historical comparison artifacts.',
    learnerAction: 'Use those artifacts as examples of Aristutor inputs without learning their Latin, algebra, compiler-tutorial, or Math Academy subject content in this course.',
    disposition: 'excluded-with-reason',
    sourceRole: 'direct',
    reason: 'They are authored curriculum inputs/outputs rather than implementation theory for the declared Aristutor repository course; importing their domain atoms would silently turn one systems course into several unrelated subject courses.',
  }),
  sourceEntry({
    sourceAnchor: 'frontends/learn/src/styles.css, frontends/view-graph/src/styles.css, HTML shells, favicon, and generated dist/**',
    sourceAtom: 'Presentation files define visual styling, responsive layout, icons, and compiled frontend bundles.',
    learnerAction: 'Recognize the frontend presentation layer without reproducing its aesthetic CSS declarations.',
    disposition: 'excluded-with-reason',
    sourceRole: 'direct',
    reason: 'Pixel-level styling and generated bundles do not change the graph, learner-state, queue, evaluator, or validation capabilities assessed here.',
  }),
  sourceEntry({
    sourceAnchor: 'frontends/learn/src/main.js rendering details and frontends/view-graph/src/main.ts canvas interaction details',
    sourceAtom: 'Large UI controllers implement DOM templates, overlays, pointer/zoom behavior, and component-specific rendering states.',
    learnerAction: 'Trace only the API, screen-order, sanitization, media, and debug contracts that cross the backend boundary.',
    disposition: 'excluded-with-reason',
    sourceRole: 'direct',
    reason: 'The declared course teaches architecture-level frontend integration; individual DOM/CSS interaction branches have distinct web-UI prerequisites and would require a separate frontend implementation course.',
  }),
  sourceEntry({
    sourceAnchor: 'pkg/aristutor/sqlite_store.go migration DDL details and docs/learner-state.md PostgreSQL migration checklist',
    sourceAtom: 'The store defines every SQL column/index and documents a future multi-tenant PostgreSQL migration boundary.',
    learnerAction: 'Use the transactional event/projection design without implementing each DDL statement or the future migration.',
    disposition: 'excluded-with-reason',
    sourceRole: 'direct',
    reason: 'Column-by-column schema administration and multi-tenant migration are separately assessable database-engineering topics; this course covers only the persistence invariants exercised by current runtime tasks.',
  }),
  sourceEntry({
    sourceAnchor: 'pkg/aristutor/codex_app_server.go JSON-RPC stream parser below planner/evaluator adapters',
    sourceAtom: 'The Codex client manages process pipes, JSON-RPC request IDs, message deltas, completed items, and transport errors.',
    learnerAction: 'Treat the client as the implementation of the structured planner/tutor/evaluator boundary rather than reproducing its wire protocol.',
    disposition: 'excluded-with-reason',
    sourceRole: 'direct',
    reason: 'Low-level app-server transport mechanics are not required to audit model authority, structured output, prompt safety, or stale queue behavior.',
  }),
  sourceEntry({
    sourceAnchor: 'cmd/aristutor/main.go endpoint wrapper formatting and pkg/aristutor/server.go repetitive route decoding',
    sourceAtom: 'The CLI and HTTP layer expose many parallel commands and handlers for the same service operations.',
    learnerAction: 'Trace representative next, answer, finish, validation, and harness paths without memorizing every flag or handler body.',
    disposition: 'excluded-with-reason',
    sourceRole: 'direct',
    reason: 'Repeated command plumbing adds interface surface but no new domain transition beyond the representative workflow and publication commands mapped above.',
  }),
  sourceEntry({
    sourceAnchor: 'pkg/aristutor/*_test.go, cmd/aristutor/*_test.go, and frontend unit tests',
    sourceAtom: 'The test suite contains fixtures, mocks, helper setup, and repeated assertions covering the production behaviors mapped in this source ledger.',
    learnerAction: 'Use named tests as corroborating executable specifications without learning each fixture implementation as a separate concept.',
    disposition: 'excluded-with-reason',
    sourceRole: 'direct',
    reason: 'Behavioral rules are grounded in the production functions and docs cited above; line-by-line test scaffolding is repetitive, while verification practice teaches how to run and select the relevant test boundary.',
  }),
  sourceEntry({
    sourceAnchor: 'pkg/aristutor/events.go reward, note, timing-fluency helpers; related learner profile fields',
    sourceAtom: 'The runtime also awards experience/streaks, stores learner notes, and accumulates timing evidence for fluency.',
    learnerAction: 'Recognize these as current learner-state projections without calculating their separate update policies.',
    disposition: 'excluded-with-reason',
    sourceRole: 'direct',
    reason: 'Reward arithmetic, note capture, and automaticity thresholds have distinct objectives and are not required for the declared graph, event, mastery, review, queue, model, or publication traces.',
  }),
  sourceEntry({
    sourceAnchor: 'package-lock.json, go.sum, node_modules/**, generated assets, and repository metadata files',
    sourceAtom: 'Dependency locks, installed packages, generated files, licenses, and metadata support reproducible builds and distribution.',
    learnerAction: 'Use the declared Go/npm commands without memorizing generated dependency records.',
    disposition: 'excluded-with-reason',
    sourceRole: 'direct',
    reason: 'These artifacts contain no additional Aristutor domain rule or learner operation within the declared architecture course.',
  })
);

sourceMapEntries.push(
  sourceEntry({
    sourceAnchor: 'pkg/aristutor/review_scheduler.go: scheduleInitialReview and scheduleExplicitReview',
    sourceAtom: 'Initial performance scales a roughly one-day delay; spaced success expands interval and ease, while failure or lookup contracts retained strength and schedules a 45-minute recovery.',
    learnerAction: 'Calculate the next due delay and state transition for supplied performance, lookup, lapse, and recovery evidence.',
    nodeId: 'aristutor-review-scheduling',
    knowledgePointId: 'aristutor-review-transition',
  }),
  sourceEntry({
    sourceAnchor: 'pkg/aristutor/review_scheduler.go: applyImplicitReviewCredit',
    sourceAtom: 'Implicit review credit multiplies encompassing weight by readiness, where readiness is elapsed time divided by retained interval within configured bounds.',
    learnerAction: 'Compute weighted early-practice credit and distinguish it from a full spaced repetition.',
    nodeId: 'aristutor-review-scheduling',
    knowledgePointId: 'aristutor-review-transition',
  }),
  sourceEntry({
    sourceAnchor: 'docs/learner-state.md Review scheduling; pkg/aristutor/events.go: applyReview and applyImplicitReview',
    sourceAtom: 'Successful explicit work can propagate discounted credit through encompassing closure to already-mastered components, including qualified nodes in another course.',
    learnerAction: 'Predict which review records change after a concrete richer-task completion and why prerequisites alone receive no credit.',
    nodeId: 'aristutor-review-scheduling',
    knowledgePointId: 'aristutor-review-transition',
  }),
  sourceEntry({
    sourceAnchor: 'pkg/aristutor/queue_selector.go: selectLocalQueueItems, selectEfficientReviewSubset, dueCoverage, and reviewUrgency',
    sourceAtom: 'The local selector greedily chooses direct reviews or eligible frontier lessons by urgency-weighted uncovered encompassing coverage per estimated cost.',
    learnerAction: 'Calculate candidate gain and efficiency for a supplied due set and select the first local task.',
    nodeId: 'aristutor-queue-optimization',
    knowledgePointId: 'aristutor-review-coverage-selection',
  }),
  sourceEntry({
    sourceAnchor: 'pkg/aristutor/queue_selector.go: queueCandidateCost, conceptSimilarity, and recentInterferencePenalty',
    sourceAtom: 'Written problems cost more than multiple choice, new lessons receive a cost multiplier, and recent adjacency plus shared concept tokens penalize immediate similarity.',
    learnerAction: 'Compare two valid candidate lessons under cost and non-interference evidence rather than topical preference.',
    nodeId: 'aristutor-queue-optimization',
    knowledgePointId: 'aristutor-review-coverage-selection',
  }),
  sourceEntry({
    sourceAnchor: 'docs/learner-state.md Queue lifecycle items 1-6; pkg/aristutor/service.go: EnsureQueueFloor',
    sourceAtom: 'A synchronous deterministic queue floor supplies immediate work, compresses due backlogs to at most five items, and triggers model-backed replenishment only after an actionable head exists.',
    learnerAction: 'Choose the immediate queue behavior for an empty queue with or without due reviews.',
    nodeId: 'aristutor-queue-optimization',
    knowledgePointId: 'aristutor-review-coverage-selection',
  }),
  sourceEntry({
    sourceAnchor: 'pkg/aristutor/planner.go: PlanRequest, DefaultTutorRules, BuildPlannerPrompt, and plannerPayload',
    sourceAtom: 'The planner receives a reduced course and learner view plus frontier, uncovered due work, recent concepts, exclusions, seed, item limit, and hard rules that forbid model-authored mastery.',
    learnerAction: 'Audit a model proposal against the supplied planning context and identify a decision outside model authority.',
    nodeId: 'aristutor-planner-boundary',
    knowledgePointId: 'aristutor-planner-validation',
  }),
  sourceEntry({
    sourceAnchor: 'pkg/aristutor/service.go: PlanQueue, ReplenishQueue, BeginQueueReplenishment, and EndQueueReplenishment',
    sourceAtom: 'Fixed local reviews precede planned additions, merge removes duplicate or redundant review work, an in-process guard limits concurrent fills, and planning revision compare-and-swap discards stale results.',
    learnerAction: 'Merge a concrete fixed/planned queue and reject a model result created from an obsolete learner revision.',
    nodeId: 'aristutor-planner-boundary',
    knowledgePointId: 'aristutor-planner-validation',
  }),
  sourceEntry({
    sourceAnchor: 'pkg/aristutor/codex_app_server.go: CodexAppServerPlanner.PlanQueue, plannerOutputSchema, and parsePlannerItems',
    sourceAtom: 'Codex app-server planning uses ephemeral read-only threads and a structured JSON schema, but schema-conforming items still require backend curriculum validation.',
    learnerAction: 'Distinguish syntactically valid structured output from a semantically eligible queue.',
    nodeId: 'aristutor-planner-boundary',
    knowledgePointId: 'aristutor-planner-validation',
  }),
  sourceEntry({
    sourceAnchor: 'pkg/aristutor/tutor.go: BuildTutorPrompt and tutorCourseFrom; pkg/aristutor/service.go: AskTutor',
    sourceAtom: 'Course-grounded tutoring is available only for non-problem lesson screens, strips problems from context, and must refuse assessment solving, grading, narrowing, and external facts.',
    learnerAction: 'Classify a learner request as allowed conceptual clarification or blocked assessment help.',
    nodeId: 'aristutor-tutor-evaluator',
    knowledgePointId: 'aristutor-model-assistance-safety',
  }),
  sourceEntry({
    sourceAnchor: 'pkg/aristutor/evaluator.go: BuildAnswerEvaluationPrompt, finalizeAnswerEvaluation, validSocraticHint, and hintLeaksCalibrationAnswer',
    sourceAtom: 'Written grading accepts prompt-supported interpretations, treats rubric/sample as calibration, and replaces unsafe unsatisfactory feedback with one or two non-leading Socratic questions screened for answer leakage.',
    learnerAction: 'Grade an ambiguous response fairly and repair a hint that exposes a sample phrase, number, or correct choice.',
    nodeId: 'aristutor-tutor-evaluator',
    knowledgePointId: 'aristutor-model-assistance-safety',
  }),
  sourceEntry({
    sourceAnchor: 'pkg/aristutor/evaluator.go: EvaluateMultipleChoice; pkg/aristutor/server.go: learnerFacingNode; pkg/aristutor/service.go: SubmitAnswer',
    sourceAtom: 'Multiple-choice correctness is deterministic code, written grading uses the configured evaluator, and learner responses omit correct answers, rubrics, samples, and agent traces.',
    learnerAction: 'Trace which calibration fields stay server-side while a fresh answer is graded and recorded.',
    nodeId: 'aristutor-tutor-evaluator',
    knowledgePointId: 'aristutor-model-assistance-safety',
  }),
  sourceEntry({
    sourceAnchor: 'pkg/aristutor/service.go: Repository interface, NextWorkItem, SubmitAnswer, and FinishQueueItemWithEvidence',
    sourceAtom: 'The service coordinates course reads, active-queue validation, model/code evaluation, stored attempt evidence, and event creation while delegating persistence through a repository boundary.',
    learnerAction: 'Trace a supplied next, answer, or finish request through domain checks to its durable event and projected state.',
    nodeId: 'aristutor-work-cycle',
    knowledgePointId: 'aristutor-work-cycle-trace',
  }),
  sourceEntry({
    sourceAnchor: 'pkg/aristutor/server.go: learner course routes, next, answer, finish, and replenishQueueIfLowAsync',
    sourceAtom: 'HTTP handlers bind path identity, sanitize learner output, create the local queue floor when needed, and trigger asynchronous replenishment after fetching or finishing low queues.',
    learnerAction: 'Order the handler and service effects for a learner with an empty or nearly exhausted queue.',
    nodeId: 'aristutor-work-cycle',
    knowledgePointId: 'aristutor-work-cycle-trace',
  }),
  sourceEntry({
    sourceAnchor: 'frontends/learn/src/api.js and model.js; README.md Frontends and CLI',
    sourceAtom: 'The learner UI uses one API adapter, converts node content into ordered screens, persists progress and answers, and shares endpoint-backed runtime behavior with CLI commands.',
    learnerAction: 'Follow concrete page identifiers and lookup evidence from a frontend action into the HTTP payload and returned work state.',
    nodeId: 'aristutor-work-cycle',
    knowledgePointId: 'aristutor-work-cycle-trace',
    sourceRole: 'synthesis',
  }),
  sourceEntry({
    sourceAnchor: 'skills/course-graph-builder/SKILL.md workflow sections 1-8 and references/quality-rubric.md Final Acceptance Checklist',
    sourceAtom: 'Publication requires an explicit learner contract, complete coverage ledger, atomic aligned concepts, task-witnessed dependencies, concrete examples, non-copyable problem banks, four audits, and structural validation.',
    learnerAction: 'Repair a graph whose declared source scope, authored claims, or problem evidence does not reconcile with its source map.',
    nodeId: 'aristutor-course-publication',
    knowledgePointId: 'aristutor-course-publication-workflow',
  }),
  sourceEntry({
    sourceAnchor: 'README.md Course Graphs; pkg/aristutor/store.go: discoverCourseFiles, isCourseArtifactFile, and isCanonicalCourseFile',
    sourceAtom: 'Runtime discovery is recursive, ignores source-map/baseline artifacts, and gives canonical `-sol-u-v0.json` files precedence over comparison iterations in the same directory.',
    learnerAction: 'Determine exactly which files in a supplied directory become runtime course entries.',
    nodeId: 'aristutor-course-publication',
    knowledgePointId: 'aristutor-course-publication-workflow',
  }),
  sourceEntry({
    sourceAnchor: 'skills/course-graph-builder/references/course-graph-schema.md Output and Runtime Course Convention; pkg/aristutor/store.go: confinedCourseAssetPath and validateCourseMediaFiles',
    sourceAtom: 'A new graph must pass the pedagogical linter, course loader, and catalog loader; associated media must remain within the course directory after lexical and real-path resolution.',
    learnerAction: 'Write the required validation command sequence and diagnose a path or symlink escape.',
    nodeId: 'aristutor-course-publication',
    knowledgePointId: 'aristutor-course-publication-workflow',
  }),
  sourceEntry({
    sourceAnchor: 'pkg/aristutor/tutor_harness.go and docs/tutor-harness.md',
    sourceAtom: 'The tutor harness validates and replays fixed ask, general-ask, or answer trajectories across models without writing learner events, producing aligned HTML and raw JSON evidence.',
    learnerAction: 'Choose a non-mutating fixed trajectory to reproduce a supplied tutor or evaluator regression.',
    nodeId: 'aristutor-quality-verification',
    knowledgePointId: 'aristutor-verification-tool-choice',
  }),
  sourceEntry({
    sourceAnchor: 'docs/learner-state.md SQLite layout and content-quality queries; pkg/aristutor/sqlite_store.go: content_quality_signals view and ContentSignals',
    sourceAtom: 'Tutor chats and contextual content reports are queryable through one quality-signal shape, while outcome analysis can filter synthetic debug-skip attempts.',
    learnerAction: 'Select and filter the persisted evidence needed to triage a specific problem or node.',
    nodeId: 'aristutor-quality-verification',
    knowledgePointId: 'aristutor-verification-tool-choice',
  }),
  sourceEntry({
    sourceAnchor: 'cmd/aristutor/dev_serve.go; frontends/view-graph/src/graphModel.ts, layout.ts, and search.ts; README.md Frontends',
    sourceAtom: 'Development tooling hot-reloads frontend code, restarts Go sources, reloads course JSON from disk, and provides topology-aware graph layout plus nested-content search for inspection.',
    learnerAction: 'Choose the refresh, restart, viewer, or validator boundary that reproduces a concrete edit or topology defect.',
    nodeId: 'aristutor-quality-verification',
    knowledgePointId: 'aristutor-verification-tool-choice',
    sourceRole: 'synthesis',
  })
);

const sourceMap = {
  course_id: course.id,
  source_revision: {
    repository: 'aristutor',
    base_commit: '441aa543027711cf8592a39e420f030a4bc29b4b',
    working_tree: 'dirty working-tree snapshot inspected on 2026-07-11',
  },
  scope: [
    'README.md: implementation focus, frontend/run/CLI workflow, course discovery, and state-model overview.',
    'docs/course-graph-authoring.md: runtime graph convention, quality standard, iteration loop, and validation commands.',
    'docs/learner-state.md: current SQLite/event projection, review policy, queue lifecycle, and content-quality queries; future PostgreSQL migration details excluded below.',
    'docs/tutor-harness.md and docs/tutor-trajectory.example.json: fixed non-mutating tutor/evaluator comparison workflow.',
    'pkg/aristutor/types.go and graph.go: course, learner, event, queue, media, and local graph structures plus validation/indexing.',
    'pkg/aristutor/curriculum_graph.go: catalog assembly, qualified edges, global invariants, frontier, due review, encompassing closure, and queue validation.',
    'pkg/aristutor/events.go and review_scheduler.go: event reduction, mastery/remediation/diagnostic effects, explicit review transitions, and implicit credit.',
    'pkg/aristutor/queue_selector.go and planner.go: deterministic queue floor, urgency/cost compression, non-interference, and constrained planner context.',
    'pkg/aristutor/service.go: repository boundary and representative queue, diagnostic, answer, tutor, report, finish, and work-position workflows.',
    'pkg/aristutor/store.go and sqlite_store.go: canonical graph discovery, media confinement, transactional event/projection persistence, and queryable content evidence.',
    'pkg/aristutor/evaluator.go, tutor.go, and Codex planner/evaluator/tutor adapter portions of codex_app_server.go: model authority, grounding, ambiguity, structured output, and Socratic leakage safeguards.',
    'pkg/aristutor/server.go representative next/answer/finish/media/debug routes and cmd/aristutor/main.go serve/validation/harness boundaries.',
    'cmd/aristutor/dev_serve.go and frontends/README.md: hot reload, backend restart, disk-loaded courses, and npm workspace conventions.',
    'frontends/learn/src/api.js and model.js plus architecture-level flows in main.js: API mapping, content-to-screen order, progress, lookup, media, and learner-safe work data.',
    'frontends/view-graph/src/graphModel.ts, layout.ts, and search.ts: graph normalization, prerequisite ranking, and nested content inspection.',
    'skills/course-graph-builder/SKILL.md, references/course-graph-schema.md, references/quality-rubric.md, and scripts/audit_course_graph.py: source-grounded graph authoring and publication rules.',
  ],
  target_learner: 'A software engineer who can read ordinary Go and JavaScript but has not yet studied mastery learning, curriculum graphs, event-sourced tutoring, or Aristutor\'s runtime.',
  available_modalities: [
    'text explanations',
    'short Go, JavaScript, JSON, SQL, graph-edge, event, and learner-state artifacts',
    'small numeric scheduling and queue-selection calculations',
  ],
  tools_required: [],
  assumed_knowledge: [
    'Trace basic Go structs, maps, interfaces, functions, switch statements, and error returns.',
    'Read JavaScript object/array transformations, async HTTP calls, and simple TypeScript declarations.',
    'Interpret JSON objects, HTTP routes, SQL transactions/rows, directed graph edges, ratios, and elapsed time.',
  ],
  coverage_notes: [
    'The scope covers the repository\'s architecture-defining production functions, docs, authoring skill, and representative frontend/CLI boundaries rather than treating vendored course sources or generated graphs as Aristutor implementation theory.',
    'Source roles marked synthesis combine behavior that is explicit across adjacent implementation boundaries; no product capability is attributed to a source that merely motivates it.',
    'The course is text-solvable. Go, npm, SQLite, and Codex are optional tools for reproducing the practical workflows after learning the concepts.',
    'No inter-course edge is declared because existing catalog courses do not teach a task-level prerequisite needed to solve these supplied software-system artifacts; the course remains its own valid component.',
    'The base commit identifies repository ancestry, but the course intentionally reflects the inspected dirty working tree described by the current README and source implementations.',
  ],
  entries: sourceMapEntries,
};

const graphPath = path.join(__dirname, 'aristutor-theory-and-practice-sol-u-v0.json');
const sourceMapPath = path.join(__dirname, 'aristutor-theory-and-practice-sol-u-v0.source-map.json');

fs.writeFileSync(graphPath, `${JSON.stringify(course, null, 2)}\n`);
fs.writeFileSync(sourceMapPath, `${JSON.stringify(sourceMap, null, 2)}\n`);

const knowledgePointCount = nodes.reduce((sum, node) => sum + node.knowledge_points.length, 0);
const problemCount = nodes.reduce(
  (sum, node) => sum + node.knowledge_points.reduce((inner, kp) => inner + kp.problems.length, 0),
  0
);
console.log(`wrote ${graphPath}`);
console.log(`wrote ${sourceMapPath}`);
console.log(`${nodes.length} nodes, ${knowledgePointCount} knowledge points, ${problemCount} problems, ${edges.length} edges, ${sourceMapEntries.length} source-map entries`);
