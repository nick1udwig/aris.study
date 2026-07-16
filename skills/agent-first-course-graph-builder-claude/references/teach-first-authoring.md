# Teach-First Authoring and Grounding

Use this reference for the two moves that define this skill: designing and drafting the course as its teacher before the materials are open, and then holding every taught claim accountable to those materials afterward.

## Contents

- [Why the barrier exists](#why-the-barrier-exists)
- [Chain backward from the destination](#chain-backward-from-the-destination)
- [Write the teaching draft](#write-the-teaching-draft)
- [Freeze and change log](#freeze-and-change-log)
- [Claim classes and citation obligations](#claim-classes-and-citation-obligations)
- [Search from claim to corpus](#search-from-claim-to-corpus)
- [Citation verdicts](#citation-verdicts)
- [Reject laundered citations](#reject-laundered-citations)
- [Escalate missing evidence precisely](#escalate-missing-evidence-precisely)
- [Source-complete contracts](#source-complete-contracts)
- [Source-shape audit](#source-shape-audit)
- [Tutor voice](#tutor-voice)

## Why the barrier exists

The damage from source-first authoring is not just copied chapter order. It is that the source becomes the course's first durable representation. Once a heading inventory or source-atom ledger exists, every later edit is an edit *of that structure*: motivation gets prepended, transitions get smoothed, but the syllabus underneath is still the book's index. The barrier ensures the first durable representation is instead a teaching plan derived from the learner's destination — so the course reads like a fluent tutor teaching what this learner needs next, not like a well-organized commentary.

Bibliographic metadata (title, author, edition, commit SHA, file listing) may be inspected to identify the subject and declare the corpus. Headings, summaries, abstracts, and body text may not — an abstract is already an outline.

## Chain backward from the destination

Backward chaining is the generative procedure for the node ladder. It produces capabilities and prerequisite witnesses in the same motion, so no edge ever needs a justification invented after the fact.

1. State the terminal performance as a concrete task with visible success criteria.
2. Imagine the declared target learner attempting that task today. Name the first thing they cannot do — not the first topic they have not heard of, but the first *action* that fails.
3. Each failing action is a candidate capability. For each one, record the exact step of the parent task that fails without it: that record is the dependency witness for the future edge.
4. Recurse on every candidate until each chain bottoms out in the declared assumed knowledge. If a chain refuses to bottom out, the assumed-knowledge list is wrong — fix the learner contract, do not silently teach an unbounded tower.
5. Walk the ladder forward as a staircase check: between each capability and the next, could the target learner climb the step with a minimum dose of explanation plus practice? Insert a step when the leap is too tall; merge steps only when the atomicity tests permit.

Worked micro-example. Terminal performance: *given a news headline claiming "X causes Y" and the abstract of the study it cites, decide whether the claim is supported and say why.* Handed to the target learner, the first failing actions might be: they cannot tell whether the study design can support a causal claim; they cannot read the reported effect size and judge whether it is meaningful; they cannot check whether the studied population matches the headline's audience. Each becomes a candidate node. Recursing on "judge the effect size": they cannot distinguish absolute from relative change — a new candidate, whose witness is the exact step "interpret '40% higher risk' in the abstract." The chain bottoms out at percentage arithmetic, which the contract assumes. No table of contents was consulted, and every edge already carries its witness.

Record each candidate compactly:

```yaml
- capability: Distinguish absolute from relative change in a reported result
  representative_task: Given baseline risk and a relative-increase claim, state the absolute change and judge its practical size.
  why_now: The learner keeps misreading "40% higher" as 40 percentage points.
  error_models:
    - treats relative change as absolute change
    - judges importance from the percentage alone without the baseline
  prerequisite_witnesses:
    - needs: percentage arithmetic (assumed)
      step: computing 1.4 x baseline
  unlocks: Judging whether a reported effect is practically meaningful.
```

## Write the teaching draft

The draft is teaching, not an outline of teaching. The stiltedness this skill exists to remove is a writing failure as much as a structural one, so the writing must be born before the source can shape it. For the orientation and every node, draft:

- the explanation a strong tutor would give, in the order a live session would take it, sized as a minimum effective dose before the learner acts;
- the worked examples the tutor would reach for — invented for this learner and this journey, with a concrete input, the reasoning, and a resolved outcome;
- the motivating thread: why the learner cares *now*, and what this unlocks next;
- sketches of the practice the tutor would assign, around the recorded error models.

Prefer a recurring motivating context when it clarifies why a technique matters; deliberately vary context where discrimination or transfer is the target. Do not write source paraphrase, do not cite, and do not hedge claims you are unsure of — state them plainly and let grounding catch them. A confidently wrong draft that grounding corrects beats a vague draft that grounding cannot test.

Store the draft as `<course-id>.teaching-draft.md` beside the intended course JSON:

```markdown
# <Course title> — teaching draft (frozen <date>)
## Learner contract
...
## Terminal performance and representative case
...
## Node ladder (backward-chained)
<candidate records>
## Orientation draft
<actual teaching text>
## Node: <candidate id>
<actual teaching text and worked examples>
## Change log
<empty at freeze>
```

## Freeze and change log

Freezing marks the moment source pressure becomes visible, not a ban on improvement. After the freeze, every structural change — node added, removed, merged, split, retargeted, reordered; edge added or dropped — gets a change-log line naming the evidence that forced it. A change log full of "restructured to match source section N" is the audit failing loudly; a change log of narrowed claims and repaired witnesses is the audit working.

## Claim classes and citation obligations

Every assertion the course teaches is a claim with an obligation to the corpus. Classify what the draft asserts:

| Class | Examples | Obligation |
| --- | --- | --- |
| Governing rule | a law, grammar rule, API contract, theorem, procedure's validity | Anchor entailing the rule at the taught generality, with its conditions |
| Fact | a date, constant, definition, historical event, system default | Anchor stating the fact |
| Procedure | ordered steps the learner executes | Anchor supporting the steps and their order, or the rule that makes the order derivable |
| Quantity | numbers, ranges, units, complexity bounds | Anchor with the value and its uncertainty or scope |
| Terminology | technical term meanings the course teaches | Anchor for the meaning as taught (usage alone does not define) |
| Code/system behavior | what a function, command, or configuration does | Anchor in the pinned revision's code or docs |
| Boundary/exception | when the rule does not fire | Its own anchor — a rule citation does not cover its exceptions |
| Constructed case | invented examples, problem scenarios, hypothetical data | No anchor for the case itself; cite the rule it exercises; any embedded real-world datum needs its own anchor or an explicit hypothetical marker |
| Pedagogical framing | motivation, transitions, analogies, encouragement | None, unless it embeds a factual claim — then that claim is extracted and classified |

One knowledge point typically carries several claims. Ground each separately: a knowledge point is grounded when all of its claims are, not when one citation sits nearby.

## Search from claim to corpus

Search the corpus for each claim's obligations — never browse the corpus for teachable content. For each claim, try the claim's own words, the domain's synonyms, the prerequisite-level formulation, and the corpus's likely notation. Read enough surrounding context to judge entailment: a sentence ripped from a paragraph that conditions it is not an anchor.

A passage that is interesting but serves no claim goes, at most, into a discovery note. It enters the course only through the narrow gate in the skill workflow: a real prerequisite gap, boundary, or misconception the design missed, logged as such.

## Citation verdicts

- **`cited`** — the anchor's content entails the claim: same strength, same scope, same conditions. Record anchor and claim in the grounding ledger and sidecar.
- **`revise-then-cite`** — the corpus supports something narrower or differently conditioned. Revise the claim to exactly what the anchor supports — "always" becomes the documented condition, an exact figure becomes the reported range, a causal claim becomes the demonstrated association — then propagate the revision through every example, problem, rubric, title, and edge that leaned on the stronger version.
- **`conflict`** — the corpus contradicts the draft. Correct the course; the declared corpus outranks prior belief for factual content. Teach the disagreement, with anchors for both positions, only when weighing it is itself an in-scope target.
- **`uncited`** — no support found after honest search. In order of preference: reroute the node through supportable material toward the same destination; narrow or merge it within the atomicity rules; remove it and repair downstream witnesses, edges, and `key_prerequisites`; or escalate. Silence is not an option, and citing an undeclared outside source is a corpus violation, not a fix.

## Reject laundered citations

A citation fails, regardless of topical closeness, when:

- it shares vocabulary with the claim but never asserts the taught relationship;
- it supports the specific example but not the general rule the course draws from it;
- it supports one conjunct of a multi-part claim and is presented as covering all of it;
- it omits a condition, version, population, or exception that would change the learner's decision;
- it anchors a whole chapter when a narrow stable locator exists;
- it dresses an invented datum in a citation for the surrounding discussion;
- it uses `source_role: inferred` to launder an uncited taught node.

Entailment is judged by reopening the passage, not by remembering it. The final pass reopens every cited anchor against its claim as finally worded.

## Escalate missing evidence precisely

When escalating an `uncited` claim to the user, name: the claim as worded, the node and knowledge point it lives in, why the course needs it (its why-now and what depends on it), what was searched, and what kind of material would settle it. "I need more sources" is not an escalation; "the course teaches the 3-day spacing condition, the provided notes state the effect but not the interval, a primary reference for the interval would ground it — otherwise I will narrow the claim to 'spacing helps'" is.

## Source-complete contracts

Only when the user explicitly requires comprehensive coverage of a declared source:

1. Build and ground the teach-first spine exactly as usual.
2. Afterward, inventory the remaining in-scope source units and give each a disposition in the sidecar vocabulary: it strengthens an existing capability, fills a real gap worth a new assessable target, is `assumed`, becomes an `excluded-with-reason` entry, or is incidental context supplied where needed.
3. Integrate additions by pedagogy — placed where the learner needs them, taught in the course's voice — never by source position.

Comprehensive means no silent omissions. It does not mean one lesson per source paragraph, and it does not transfer the syllabus back to the source.

## Source-shape audit

Run after grounding and again before shipping:

1. Hide the sidecar and change log. Does the course still read as one teacher's deliberate route to the destination?
2. Diff node titles and their order against the corpus's own organization. Every close match needs a pedagogical explanation that would survive without the source existing.
3. Search learner-facing text for attributional framing — "the source," "the author," "according to," "this chapter" — and remove it unless source interpretation is the taught capability.
4. For each example, ask who it serves: the learner's journey, or the source's exposition retold?
5. For each node, ask what breaks downstream if it is deleted. A node nothing depends on and no destination needs is a source artifact.
6. Check that grounding revisions did not quietly resequence nodes into source order or swap invented examples for the book's.

## Tutor voice

Learner-facing prose should sound like a specific teacher who knows where the learner is going:

- Explain in the direction of use: what the learner is about to do, then exactly what they need to do it.
- Name the payoff before the machinery, and say explicitly what the learner does not need yet.
- Use the learner's situation, not the literature's, as the default context for examples.
- Keep sentences load-bearing; delete throat-clearing ("it is important to note that", "in this section we will").
- Anticipate the recorded error models in prose — "the tempting mistake here is…" — instead of listing exceptions encyclopedically.
- Structure with Markdown when structure carries meaning (steps, tables, code blocks, KaTeX per the visual reference); keep narrative reasoning as prose.
- Never let citation activity leak into the voice. Grounding lives in the sidecar; the learner hears a teacher, not a bibliography.
