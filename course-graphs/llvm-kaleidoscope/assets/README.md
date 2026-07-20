# LLVM Kaleidoscope course visuals

These twenty-three accessible SVGs cover the structural spine of
`../llvm-kaleidoscope-sol-u-v0.json`: token contracts, ASTs, parser boundaries,
precedence, codegen ownership, function assembly, JIT lifetimes, CFG/PHI
construction, mutable lowering, debug metadata, safety layering, and feature
architecture.

Regenerate and idempotently reattach them from the repository root with:

```sh
python3 skills/course-graph-builder/scripts/generate_acquisition_visuals.py
```

Literal code remains text in the graph; these assets visualize relationships
that would otherwise require the learner to simulate trees, control flow, and
state transitions entirely in working memory.
