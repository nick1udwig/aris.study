# Visual and Structured Authoring

Use this reference for every new or materially revised course. Choose the representation that makes the idea easiest to inspect, reason about, use, and remember. Do not treat prose as the default merely because the source used prose. The governing question is always which form gives the learner the most meaning for the least unnecessary cognitive work.

## Keep a representation ledger

For every planned knowledge point or independently taught relationship, record before source inspection:

- the relationship the learner must understand;
- whether it has a meaningful visual representation;
- the planned representation and the page that uses it;
- what the learner will inspect, manipulate, or infer from it;
- its text alternative or static fallback;
- a short reason when no visual is created.

Create a useful image, diagram, plot, animation, or interaction whenever the concept has a meaningful spatial, quantitative, temporal, structural, causal, or transformational representation. Omit it only when it would be redundant, misleading, inaccessible, or harder to read than the structured text; record that decision instead of silently defaulting to prose.

## Choose the smallest clear representation

| Relationship | Preferred representation |
| --- | --- |
| Ordered actions, lifecycle, or state change | Numbered steps plus a flow or state diagram when three or more states matter |
| Exact mappings or repeated fields | Markdown table |
| Hierarchy, ownership, modules, or architecture | Labeled tree or component diagram |
| Data moving through several components | Data-flow or sequence diagram |
| Quantity changing with another quantity | Labeled plot; add an interactive control when manipulation teaches the relationship |
| Geometry, position, anatomy, or physical arrangement | Diagram or annotated image |
| Timeline or historical sequence | Timeline with the relevant evidence attached |
| Algorithm, syntax, API, or literal data | Language-tagged fenced code block, optionally paired with a trace diagram |
| Mathematical relation or derivation | KaTeX, aligned steps, table, graph, or geometric diagram as appropriate |
| A small set of parallel points | Bulleted list |
| A short causal or interpretive narrative | Prose paragraphs |

Use more than one representation when translation between them is itself a learning objective. Do not add both when one merely repeats the other.

## Structure learner-facing text

Write to the learner, not about the learner and not to the course author. Direct declarative explanation is often clearest, so do not force “you” into every sentence; instead, remove authoring commentary such as what the course requires, what a reviewer can audit, or why a lesson was scoped a certain way. Translate any legitimate constraint into a learner action plus its payoff. Close each block on the distinction, check, or compact cue worth retrieving later, not on course housekeeping.

Rewrite dense prose when its internal structure carries meaning:

- Turn a sequence into numbered steps.
- Turn parallel alternatives into bullets.
- Turn repeated input/transformation/output fields into a table.
- Put literal source, commands, logs, payloads, and output in fenced code blocks with a language tag.
- Put inline identifiers in backticks.
- Use `$...$` for inline mathematics and `$$...$$` for display mathematics. Escape TeX backslashes once for JSON.
- Use headings only when they divide a page into useful conceptual units.
- Keep prose for explanation, motivation, causal reasoning, and transitions that read better as sentences.

Do not add structure mechanically. A heading, list, table, code block, equation, or visual is useful only when it externalizes a relationship the learner would otherwise have to reconstruct mentally. Preserve short narrative prose when converting it would fragment the idea. Remove decorative formatting, repeated restatements, and organizational layers that make scanning slower without improving understanding or later retrieval.

For example, do not hide a compiler pipeline in a comma-separated sentence:

| Stage | Representation of `square(5)` |
| --- | --- |
| Lexical analysis | `paren`, `name`, `number`, `paren` tokens |
| Syntactic analysis | A `Program` containing a call node |
| Transformation | Rename `name`/`params` to `callee`/`arguments` |
| Generation | Print `square(5);` |

Pair this table with a pipeline diagram when the transition between stages is instructional. The learner should be able to compare the representations without mentally unpacking a long sentence.

## Create the artifact in the right medium

- Use SVG or another code-native exact format for architecture, labeled diagrams, state machines, and plots whose text, values, axes, or geometry must be correct.
- Use a self-contained HTML asset for an interactive plot or manipulable model. Network access is unavailable inside the sandboxed frame, so include all code and data in the file.
- Use image generation for illustrative raster material, realistic scenes, textures, or other visuals whose value is not exact text or geometry. Inspect the result and reject inaccurate labels, symbols, or answer-revealing details.
- Give every interactive asset a usable static image fallback. Ensure the lesson still teaches and the problem remains answerable when interaction is unavailable.
- Prefer a diagram over a screenshot for architecture or data flow. Prefer a short code block over a screenshot of code.
- Keep asset files beside the graph, declare them in `media_assets`, and attach them at the narrowest page scope that uses them.

## Reserve space before drawing

Treat every label, note, connector, arrowhead, node, and callout as a rectangle or routed segment with padding.

- Clip connectors to node boundaries; never begin or end them at a node center and rely on fill paint to hide the line.
- Measure or conservatively estimate wrapped text before choosing node size. Keep a node's annotation inside the node, or move it to a dedicated annotation lane with a leader.
- Reserve a label lane beside a connector. If the available gap is narrower than the label plus padding, reroute the connector, move the label to a clear lane, enlarge the spacing, or expand the canvas.
- Place callouts after the lowest/rightmost content bound, then expand the canvas and move the footer rather than overlaying content.
- Use opaque label backgrounds only to separate a label from its own connector; do not use them to conceal a collision with a node or unrelated edge.
- In deterministic generators, calculate node/text bounds and connector corridors, fail on intersections or out-of-bounds content, and add regression tests for dense labels and multiline notes. Rendering is still mandatory because font metrics and browser layout can differ.

## Make visuals active evidence

State what the learner should do with the artifact: trace a value, compare curves, identify a transition, infer a relationship, manipulate a control, annotate a boundary, or diagnose a mismatch. At least one example or problem should actively use every instructional artifact.

Do not accept:

- decorative hero art with no instructional role;
- an unlabeled plot or diagram whose intended reading is implicit;
- a visual that reveals the assessed answer before the learner reasons;
- an interactive widget that adds motion but no useful decision;
- prose that repeats every label without explaining the relationship;
- inaccessible color-only distinctions;
- a generated image whose labels, quantities, chronology, or geometry were not checked.

## Verify before finalizing

1. Compare every label, value, axis, unit, arrow, code identifier, and relationship with its verified evidence-corpus citation and the learner-facing text.
2. Run the generator's overlap and bounds checks when available; treat a collision or clipped label as a correctness failure.
3. Render and inspect the artifact itself, then test it in the learner frontend at desktop and narrow widths.
4. Test keyboard access and the static or text alternative.
5. Cold-read the page without the visual, then cold-read the visual without the prose. Repair contradictions and missing context.
6. Confirm the artifact is attached to the exact page that refers to it and that no declared asset is orphaned.
7. Reconcile the representation ledger. Every meaningful visual opportunity must have an artifact or an explicit reason for using structured text instead.
