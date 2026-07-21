# Journey draft — The Iliad, Book I: from refusal to reckoning

Frozen before any segment was carved. Post-freeze changes are logged at the
bottom with reasons.

## Reader contract

An adult reader making a first serious approach to Homer. No Greek, no
classics background, no assumed familiarity beyond "the Iliad is an ancient
epic about a war." Reads attentively in sittings of up to ~50 minutes, with
one return visit at least three days later. Assumed capable of close reading
in modern English and of writing a short argued paragraph.

**Promise:** guided close reading turns the most famous opening in Western
literature from a distant myth into a live study of how a leader's injured
pride becomes everyone's catastrophe — and what it costs to say so out loud.

## Interpretive destination

The finishing reader produces, citing at least three stable paragraph
locators, a traced causal chain — one refusal of ransom → a suppliant's
prayer → nine days of plague on the whole army → a public diagnosis that
risks the diagnostician — plus one specific, warranted claim about the
difference between holding power and deserving authority in this opening.

**Delayed transfer (closed book, 72+ hours):** reconstruct the chain from
memory, then apply its pattern to a fresh case: a situation in any
institution the reader knows where a leader's private grievance became a
shared cost, identifying who stands where Chryses, Apollo, and Calchas stood.

## Reading span and arc

Bryant's Book I, source paragraphs 1–13 (invocation through Calchas naming
the cause). The span deliberately stops *before* Agamemnon's reply: the
guided question is how catastrophe gets caused and named, and paragraph 13's
seated augur and rising king close that loop at its sharpest point. The
famous quarrel is a later guide's journey.

Reveals (during steps), each driven by a question the prior reveal creates:

1. **Invocation** (¶1, spoiler 0). The poem chooses wrath, not victory, as
   its announced subject — and prices it in deaths. Confronts the before
   step's prediction.
2. **The suppliant** (¶2–3, spoiler 1). The cause is small and civil: a
   father, a priest, a ransom, an approving army. Standing has three
   sources; the army responds to them.
3. **The refusal** (¶4–5, spoiler 2). One man overrides the whole camp's
   applause. Where a ruling becomes humiliation; what threat reveals about
   the king's model of his own power.
4. **Prayer, arrows, pyres** (¶6–8, spoiler 3). The dismissed man prays;
   Apollo descends like night; the pyres burn for nine days; on the tenth a
   different chief calls an assembly. Who pays for the king's choice.
5. **Naming the cause** (¶9–13, spoiler 4). A seer knows why — and demands
   protection before he will say it. The community's sickness is now also a
   truth-telling problem.

Estimated 52 minutes total: 3 before, 4+5+5+6+7 during, 12 after, 10
delayed.

## Anticipated weak readings → rubric anchors

- **Chronicle without cause.** Lists events ("then a plague came") without
  the chain that makes the refusal *produce* the plague. → low anchor of
  the causal-chain criterion.
- **"The gods did it."** Treats Apollo as an external accident, missing
  that the divine machinery amplifies a wronged man's prayer — human choice
  stays causally primary. → mid anchor: chain partly traced.
- **Imported reputation.** Moralizes about "the wrath of Achilles" or Greek
  hubris from cultural memory rather than from marked text. → low anchor of
  the warranted-claim criterion (claim without warrant from this text).

Rubric: two criteria, weights 0.5/0.5 — `causal-chain` (traces all four
links with precise support) and `warranted-claim` (specific claim about
power vs. authority argued from that evidence). Level descriptions must be
scorable against the open-book after artifact *and* the closed-book delayed
reconstruction, so "precise support" reads "locators or exactly recalled
details," never "citations" alone.

## Provenance

- Work: The Iliad; Homer, translated by William Cullen Bryant (1870, US
  public domain).
- Source: Standard Ebooks `homer_the-iliad_william-cullen-bryant`, pinned at
  commit `3d6eb94e1185a8719892da17e2e02321e51be32a` (short `3d6eb94`, the
  same revision the built-in example library pins).
- Snapshot: `sources/book-1.txt`, derived deterministically from
  `sources/book-1.xhtml` (fetched at the pinned commit): body paragraphs and
  blockquotes in document order after the header; verse `<span>` lines
  joined with newlines (`<br/>` → newline), tags stripped, HTML entities
  unescaped, paragraphs separated by one blank line. Typography (curly
  quotes, word-joiner + em dash) preserved byte-for-byte.
- Rights: `public_domain`; upstream text believed US public domain,
  Standard Ebooks contributions CC0 1.0.
- Locator scheme: Standard Ebooks Book I paragraph locator (`book-1.p-N`),
  identical to the built-in example's scheme.

## Post-freeze changes

- (none yet)
