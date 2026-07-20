# D'Ooge Latin For Beginners Course Graphs

Source: `course-sources/dooge-latin-for-beginners.txt`

These files apply the course graph builder to an early coherent unit of Benjamin L. D'Ooge's *Latin for Beginners*:

- Part I pronunciation, especially alphabet, sounds, syllables, quantity, and accent (`§§1-13`).
- Part II Lessons I-VIII, covering sentence roles, inflection, number agreement, first-declension cases, dative and ablative relations, adjective agreement, and word order (`§§19-69`).

## Files

- `skill-generated-old.json`: generated as a pre-update course-graph-builder pass. It uses the same source scope and mostly the same topology, but its problems are simpler and less consistently artifact-based.
- `skill-generated-v2.json`: generated with the updated builder rubric. It adds more diagnosis, short Latin artifacts, plausible distractors, and confusable-concept checks such as nominative vs accusative word-order errors, dative vs ablative `-is`, and adjective form vs noun case.
- `skill-generated-v3.json`: generated after adding the rule-consequence rubric. It keeps the same source scope and topology, but examples now show varied consequences of explicit rules, such as when `-ae` is nominative plural versus genitive/dative singular, when `to` is dative versus motion, and when word order changes emphasis without changing case roles.

## Audit Notes

- This is not a full textbook graph. The rest of Dooge, from second declension onward, remains TODO.
- The v2 and v3 graphs intentionally preserve the old graph's concept topology so problem quality can be compared without graph-coverage noise.
- The strongest v2 improvement is problem design, not content scope: learners must classify forms, repair learner errors, or interpret short Latin snippets rather than repeat a sentence from the exposition.
- The strongest v3 improvement is rule exploration: learners see several consequences of a rule before answering questions about changed conditions, boundaries, and confusable neighboring rules.
- The graph currently treats pronunciation and grammar as parallel roots because early grammar work does not strictly require full pronunciation mastery. A future course-design pass may decide to gate oral reading workflows behind pronunciation.

## Current V2 vs V3 Summary

```text
baseline: dooge-latin-beginners-v2-skill "Latin for Beginners: V2 Skill Graph" nodes=12 knowledge_points=12 problems=24 edges=20 roots=latin-classical-sounds,latin-sentence-roles
  problem_types: multiple_choice=12 written=12 other=0
  edge_types: prerequisite=12 association=1 encompassing=7 other=0
candidate: dooge-latin-beginners-v3-skill "Latin for Beginners: V3 Skill Graph" nodes=12 knowledge_points=12 problems=36 edges=20 roots=latin-classical-sounds,latin-sentence-roles
  problem_types: multiple_choice=24 written=12 other=0
  edge_types: prerequisite=12 association=1 encompassing=7 other=0

nodes only in baseline: (none)
nodes only in candidate: (none)
edges only in baseline: (none)
edges only in candidate: (none)
```
