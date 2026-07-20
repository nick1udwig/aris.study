# Math Course Graphs

These graphs were generated from the local `../math` source stack using the current `course-graph-builder` skill.

## Files

- `demorgan-elements-arithmetic-book1-sections1-2.json`: Augustus De Morgan, *Elements of Arithmetic*, Book I Sections I-II, articles 1-46. Scope covers numeration, place value, units, arithmetic signs, letters as general numbers, addition, compensation, brackets, subtraction, and regrouping.
- `boyden-first-book-algebra-notation.json`: Wallace C. Boyden, *A First Book in Algebra*, Algebraic Notation chapter, articles 1-8 and Exercises I-XIV. Scope covers letters as numbers, base-variable modeling, equations from relations, coefficients, plus/minus notation, negative relations, multiplication, powers, division, terms, similar terms, degree, and polynomial names.

## Audit Notes

- These are coherent first-unit graphs, not full-book graphs.
- Both graphs emphasize explicit rule consequences. Examples show normal cases, boundary/confusable cases, and invalid overgeneralizations where the source supports them.
- Problems are designed to require applying, diagnosing, constructing, or discriminating rules rather than repeating exposition.
- Later passes should ingest De Morgan multiplication, division, fractions, decimals, square roots, proportion, and applied arithmetic; and Boyden operations, factors/multiples, fractions, and equations.

## Current Stats

```text
course: demorgan-elements-arithmetic-book1-sections1-2 "Elements of Arithmetic: Numeration, Notation, Addition, and Subtraction" nodes=11 knowledge_points=11 problems=22 edges=20 roots=number-as-one-to-one-correspondence
  problem_types: multiple_choice=11 written=11 other=0
  edge_types: prerequisite=14 association=1 encompassing=5 other=0

course: boyden-first-book-algebra-notation "A First Book in Algebra: Algebraic Notation" nodes=13 knowledge_points=13 problems=26 edges=25 roots=letters-as-numbers
  problem_types: multiple_choice=13 written=13 other=0
  edge_types: prerequisite=17 association=2 encompassing=6 other=0
```
