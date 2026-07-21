# Course Graph Schema

Use this reference when outputting an aris.study course graph.

## Course

```json
{
  "id": "course-id",
  "title": "Course Title",
  "description": "Short purpose statement",
  "source": "source file, URL, citation, or note",
  "media_assets": [],
  "nodes": [],
  "edges": [],
  "inter_course_edges": []
}
```

IDs must be stable, lowercase, hyphen-separated strings. Do not encode ordering numbers into IDs unless the source itself uses meaningful numbered units.

Node IDs must also be unique across the loaded course catalog. The runtime represents cross-course endpoints with qualified references, but learner mastery and review projections currently persist bare node IDs. Prefix a generic node ID with a stable subject or course qualifier when a catalog collision would otherwise occur; do not rename a published node without the revision workflow's migration treatment.

Make `source` a resolvable path or citation identifying the provided evidence corpus. It may name several materials in a concise note when the course synthesizes them. Do not imply exhaustive coverage merely because the whole material was available; describe the intended teaching scope honestly and put exact claim anchors in the companion source map.

## Course Media

Declare associated files once at course level, then reference them from the page where the learner uses them. Paths are relative to the course JSON file and may not be absolute, URLs, or traverse outside that directory.

```json
{
  "media_assets": [
    {
      "id": "slope-rise-run-diagram",
      "kind": "image",
      "src": "assets/slope-rise-run.svg",
      "mime_type": "image/svg+xml",
      "alt": "A line through two marked points with horizontal run 4 and vertical rise 120.",
      "caption": "Use the marked rise and run to calculate the rate of change."
    },
    {
      "id": "movable-slope-demo",
      "kind": "interactive",
      "src": "assets/movable-slope.html",
      "alt": "An interactive line whose marked point can be dragged along the x-axis.",
      "fallback_asset_id": "slope-rise-run-diagram",
      "metadata": {"interaction": "drag"}
    }
  ]
}
```

Supported `kind` values are `image`, `video`, `audio`, and `interactive`. `poster_asset_id` may name an image asset for video, and `fallback_asset_id` may name an accessible static image for richer media. `transcript` supplies a text alternative for audio or video. `metadata` is deliberately open-ended for later interactive runtimes; current interactive assets must be self-contained HTML and are displayed in a sandboxed, network-disabled frame.

Attach media using a reference:

```json
{"asset_id": "slope-rise-run-diagram", "role": "problem diagram", "caption": "Optional page-specific caption", "presentation": "wide"}
```

- `node.media` appears with the first lesson page in the node.
- `knowledge_point.media` appears with that knowledge point's lesson page.
- `knowledge_point.example_media` contains `{ "example_index": 0, "media": [...] }` entries; indices use the normalized example order beginning at zero.
- `problem.media` appears with that problem.

Every reference must name a declared asset. Give instructional images meaningful `alt` text, and give audio/video a transcript when speech or sound carries instructional meaning. The artifact must be required evidence for the exposition, example, or problem—not decoration, an answer reveal, or a substitute for an underspecified prompt. Keep an accessible static fallback for an interactive artifact whenever its evidence can be represented statically.

Use the visual-authoring representation ledger to assess every taught concept, not only concepts that already arrive as images. When an idea has a meaningful spatial, quantitative, temporal, structural, causal, or transformational representation, create and attach the clearest useful artifact or document why structured text is better.

## Companion Source Map

Keep grounding and provenance outside the course JSON because the current Go schema has no per-node source fields and rejects unknown fields. For every source-backed build, create a companion `<course-id>.source-map.json`. Populate it after freezing the learner-first blueprint by searching from each designed knowledge point into the user-provided materials:

```json
{
  "course_id": "course-id",
  "scope": ["Predict pressure-volume changes for a fixed amount of gas under the controls documented in the provided Chapter 1 sections 1-4"],
  "target_learner": "Introductory physical-science learner",
  "available_modalities": ["text", "small data tables"],
  "tools_required": [],
  "assumed_knowledge": ["whole-number arithmetic"],
  "entries": [
    {
      "source_anchor": "Chapter 1, section 2, rule 3",
      "source_atom": "A fixed amount of gas at constant temperature has an inverse pressure-volume relationship.",
      "learner_action": "Predict the pressure change after volume changes while controls stay fixed.",
      "disposition": "teach",
      "source_role": "direct",
      "node_id": "pressure-volume-inverse-relation",
      "knowledge_point_id": "pressure-volume-inverse-relation-core"
    }
  ]
}
```

Allow these dispositions: `teach`, `assumed`, `excluded-with-reason`, and `inferred-prerequisite`. Use source roles `direct`, `synthesis`, and `inferred`. Omit `node_id` and `knowledge_point_id` only when the disposition is not `teach` or `inferred-prerequisite`. Every final node and knowledge point needs at least one taught or cited inferred-prerequisite entry whose anchor resolves inside the declared user-provided corpus. An inferred prerequisite is not permission to teach an uncited claim.

Interpret `scope` as the intended learner capability plus the bounded evidence corpus, not as a promise to convert every source unit into a lesson. Only add `excluded-with-reason` units as part of a later reconciliation when the user explicitly requests source-complete coverage.

The linter checks entry shape and graph mappings, but it cannot determine whether the anchor resolves or entails the claim. Reopen every anchor and verify conditions, strength, scope, qualifiers, units, and exceptions manually. Use multiple entries when separate instructional claims require separate support. This sidecar is an audit artifact, not an input accepted by `LoadCourseFile`.

The source map may also carry audit-only blueprint-change notes, repository revision details, immutable code-line URLs, a `representation_ledger`, and a `terminology_ledger`. Keep these outside course JSON. Each representation-ledger entry should name its source anchor and knowledge point, the useful visual relationship, its asset/page and learner action, or the explicit reason structured text is clearer. Each terminology-ledger entry should name a technical term's first learner-visible use and classify it as locally defined, prerequisite-covered, explicitly assumed, or supplied for that task, with the exact definition or prerequisite anchor.

## Lesson Node

```json
{
  "id": "equality-relation",
  "title": "Equality as a Same-Value Relation",
  "summary": "Determine whether two arithmetic expressions have the same value regardless of which side looks like an answer.",
  "media": [],
  "knowledge_points": [],
  "tags": ["arithmetic", "notation"]
}
```

A node is normally the lesson-level unit of unlocking, scheduling, mastery, and review. Give each ordinary node one coherent capability and one or more ordered knowledge points that scaffold from basic to advanced. Group knowledge points only when they share essentially the same entry prerequisites and modality and are worth teaching as one short progression. Split the node when grouping would over-gate a knowledge point, hide an independently schedulable lesson, or make the node-level mastery signal ambiguous. The opening motivation node is the explicit non-assessable exception described below.

Use the reserved tag `course-orientation` on at least one brief motivation node. Put all such nodes contiguously at the start of `nodes`, normally using one, and leave them without prerequisite or encompassing edges. The local queue selector presents unmastered tagged nodes in array order before other frontier lessons, without inventing a learning dependency.

A motivation node contains one lightweight knowledge point whose `exposition` is no more than one or two short paragraphs. It should tell the learner why the subject matters, what useful destination the course reaches, how the subject connects to other domains or goals, and where it can be useful. It may omit `example`, `examples`, and `problems`; the runtime completes a zero-problem orientation after the learner reads it, excludes it from placement diagnostics, and does not schedule it for review or award practice credit. Do not fabricate examples or roadmap-recall questions to make motivation look assessable. If the opening teaches a genuine capability, make that capability a separate ordinary lesson with complete examples and acquisition/review partitions.

Default to one minimum knowledge point per lesson. Multiple knowledge points are valid only when they are inseparable steps or facets of one scheduled capability and share a mastery/remediation decision. A prerequisite lesson follows the same schema and quality bar as every other lesson; never use one knowledge point as a glossary for several independently usable terms.

## Knowledge Point

```json
{
  "id": "equality-relation-core",
  "title": "Both sides of an equation have the same value",
  "exposition": "The equality sign asserts that the expression on its left and the expression on its right have the same value; it does not mean that an answer must come next.",
  "example": "In 7 + 5 = 12, the left side evaluates to 12, matching the right side, so the equation is true.",
  "examples": [
    "In 7 + 5 = 12, the left side evaluates to 12, matching the right side, so the equation is true.",
    "The statement 7 + 5 = 13 has equation form but is false because its sides have values 12 and 13.",
    "The statement 18 = 6 * 3 is true even though the single numeral appears on the left; both sides have value 18."
  ],
  "problems": [],
  "media": [],
  "example_media": [],
  "key_prerequisites": ["addition-expressions"]
}
```

Use `example` for the first/canonical worked example and `examples` for additional concrete cases. Each example must include domain input or evidence, the relevant reasoning or transformation, and an outcome; labels such as “boundary example” are not substitutes for an instance. Use as many examples as needed for ordinary and important boundary/transfer cases, normally two or three. Keep `example` equal to the first entry of `examples` for older readers. A zero-problem `course-orientation` motivation node is the sole default exception and may leave both example fields empty.

The canonical example must be fresh relative to `exposition`. Use exposition for the general rule, model, syntax, or procedure; do not solve a concrete case there and repeat the same input, artifact, transformation, and result in the next example. If exposition already contains a complete worked case, move it into `example` and generalize the exposition, or author a materially different example. A narrative wrapper around identical code, numbers, data, and outcome is not a new example.

An ordinary knowledge point is the minimum independently assessable concept: one proposition, procedure, contrast, representation, or interpretive move with its own exposition, examples, problems, and failure signature. If a learner could master one advertised part while failing another, split the knowledge point even when both remain in the same lesson node. The lightweight point inside a non-assessable motivation node carries overview prose only and must not advertise a mastery target.

Use `key_prerequisites` for targeted remediation. Every ID must name an existing earlier node and lie on a prerequisite path to the containing node. Do not retain IDs from nodes removed during a split or rename.

## Problem

```json
{
  "id": "equality-relation-core-mc1",
  "type": "multiple_choice",
  "prompt": "A learner says that = means 'write the answer next.' Which true equation most directly disproves that rule?",
  "choices": [
    {"id": "A", "text": "4 + 5 = 9"},
    {"id": "B", "text": "9 = 4 + 5"},
    {"id": "C", "text": "4 + 5 = 10"}
  ],
  "correct_answer": "B",
  "rubric": "B places the single value before the operation while preserving equal values on both sides, directly challenging the learner's directional misconception.",
  "reserved_for_review": false,
  "media": []
}
```

```json
{
  "id": "equality-relation-core-written1",
  "type": "written",
  "prompt": "Write a true equation with an addition or subtraction expression on both sides, then justify it by evaluating both sides.",
  "rubric": "The response must contain an operation on each side of =, produce the same value on both sides, and state those matching values.",
  "sample_answer": "8 + 4 = 15 - 3 because both sides evaluate to 12.",
  "reserved_for_review": true,
  "media": []
}
```

Problem types:

- `multiple_choice`: graded by code against `correct_answer`.
- `written`: graded by the tutor/evaluator using `rubric` and optional `sample_answer`.

Every problem must explicitly set `reserved_for_review`: use `false` for acquisition and placement problems and `true` for fresh cases withheld until spaced review, remediation practice, or retest. Every assessable knowledge point must contain both values. Missing flags and one-sided banks are invalid course data; the runtime does not infer a partition or fall back to the full bank. Only a tagged, entirely zero-problem motivation node may omit the partitions.

The former `questions` field is not part of the course schema. Represent every assessment as a structured `problem` with an ID, type, prompt, rubric, and explicit partition.

Every problem ID must be unique within the course. A problem must assess the containing knowledge point on a concrete case; a generic prompt about whether someone is “using the idea” does not satisfy the schema's pedagogical intent even if its JSON shape is valid.

For newly generated or materially rebuilt content, author a bank of at least six nonredundant application problems per assessable knowledge point. Keep at least four unreserved for initial learning—normally diagnosis/discrimination, construction/production, transfer or representation change, and a boundary or misconception—and mark at least two additional fresh cases as reserved for delayed retrieval. Do not reuse reserved cases in exposition or examples. Run the linter with `--min-problems 6 --min-review-problems 2`.

To add explicit partitions to an older authored bank without changing its problem IDs or content, run:

```sh
python3 skills/agent-first-course-graph-builder/scripts/migrate_problem_partitions.py \
  course-graphs --include '*-sol-u*.json'
python3 skills/agent-first-course-graph-builder/scripts/migrate_problem_partitions.py \
  course-graphs --include '*-sol-u*.json' --check
```

The migration reserves up to two tail problems while leaving at least half the bank for acquisition. Its report identifies banks below the 4+2 authoring target; those require genuine additional authoring, not duplicated padding.

The prompt must be self-contained about both its setup and requested output. Assume placement or review can display it without the course, lesson, or knowledge-point title; exposition; examples; neighboring pages; prior conversation; rubric; or sample answer. It must explicitly name the learner action and requested quantity, variable, claim, representation, trace, diagnosis, or repair, and it must supply any non-assessed code, grammar, API, state, or artifact context required to interpret the task. A rubric may make grading criteria precise, but it must not reveal an intended action, quantity, referent, unit, or repair that is missing from the prompt. Cold-solve the isolated prompt without the rubric, enumerate alternate defensible interpretations, then rewrite ambiguity or make the rubric accept every variant that still demonstrates the target capability. Treat `sample_answer` as one calibration example, never the only acceptable wording, variable name, equivalent expression, or method.

## Edge

```json
{
  "from": "addition-expressions",
  "to": "equality-relation",
  "kind": "prerequisite",
  "weight": 1,
  "metadata": {"label": "Equality tasks compare the value of an addition expression with another side, so the learner must evaluate addition expressions first."}
}
```

Edge kinds:

- `prerequisite`: `from` must be learned before `to` is teachable.
- `association`: nodes are related but neither is required for the other.
- `encompassing`: successful practice on the later or richer `from` node gives review credit for the earlier skill in `to`.

When a formerly bundled lesson is split into sibling nodes, use `prerequisite` instead of `association` only if a representative problem on the later sibling has a step that cannot be performed without the earlier one. Keep the edge label specific enough to name that step. Source order or an inverse/confusable relationship alone is insufficient.

Require these graph invariants:

- every endpoint names an existing node;
- prerequisite edges form a directed acyclic graph;
- no duplicate or self edges exist;
- an encompassing edge does not point in the same direction as a prerequisite path;
- direct prerequisite edges do not merely duplicate an existing transitive path unless they intentionally affect remediation;
- edge metadata labels explain prerequisite and encompassing evidence when authoring new graphs.

Use conservative `encompassing` weights:

- `1.0`: the later task necessarily uses the earlier concept.
- `0.7-0.9`: the earlier concept is substantially exercised.
- `0.4-0.6`: the earlier concept is meaningfully touched but not central.
- Avoid lower weights unless there is a clear scheduling reason.

## Inter-Course Edge

Use `inter_course_edges` when the endpoints live in different course files. Keep ordinary `edges` for relationships whose endpoints are both in the containing course.

```json
{
  "inter_course_edges": [
    {
      "from": {
        "course_id": "whole-number-foundations",
        "node_id": "whole-number-addition"
      },
      "to": {
        "course_id": "introductory-algebra",
        "node_id": "linear-equation-balancing"
      },
      "kind": "prerequisite",
      "weight": 1,
      "metadata": {
        "label": "Balancing a linear equation requires evaluating the whole-number additions that occur on each side."
      }
    },
    {
      "from": {
        "course_id": "introductory-algebra",
        "node_id": "linear-equation-balancing"
      },
      "to": {
        "course_id": "whole-number-foundations",
        "node_id": "whole-number-addition"
      },
      "kind": "encompassing",
      "weight": 0.8,
      "metadata": {
        "label": "Every authored balancing problem includes and checks whole-number addition, although addition is not the main decision."
      }
    }
  ]
}
```

Each endpoint is a structured `NodeRef` with non-empty `course_id` and `node_id`. An inter-course edge must connect different courses, and the file declaring it must contain one endpoint. Declare each relationship exactly once:

- `prerequisite`: store it in the dependent `to.course_id` course;
- `encompassing`: store it in the richer `from.course_id` course;
- `association`: store it in the lexicographically first endpoint course ID.

The same edge semantics and evidence requirements apply across course boundaries. Cross-course prerequisite edges participate in one catalog-wide DAG, and encompassing paths may grant weighted implicit review credit across courses. It is valid—and expected for unrelated subjects—for the catalog to contain several disconnected components. Never add a weak association solely to make the catalog connected.

`validate-course` checks the declaration's shape and its local endpoint. Only catalog validation can prove the external endpoint exists, detect duplicate declarations, enforce catalog-wide node-ID uniqueness, and find prerequisite cycles that span files:

```sh
go run ./cmd/aris.study validate-catalog --courses course-graphs
```

## Runtime Course Convention

This repository has no built-in production course seed. Write production course JSON beneath `course-graphs/` and keep companion source maps beside the graph. The Go seed in `seed_test.go` is a test fixture only and must not become a runtime fallback.

For course JSON in this repository, run both the pedagogical/structural linter and the application loader:

```sh
python3 skills/agent-first-course-graph-builder/scripts/audit_course_graph.py path/to/course.json \
  --min-problems 6 --min-review-problems 2
go run ./cmd/aris.study validate-course --file path/to/course.json
go run ./cmd/aris.study validate-catalog --courses course-graphs
```

`NewGraph` validates node and edge endpoints but does not currently catch every dangling `key_prerequisites` ID, prerequisite cycle, generic placeholder, or reversed encompassing edge; the linter covers those additional checks.
