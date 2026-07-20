# The Super Tiny Compiler course visuals

These eighteen accessible SVGs give every lesson node in
`../the-super-tiny-compiler-sol-u-v0.json` an exact worked representation: the
pipeline, token cursors, source and target ASTs, recursive parsing, traversal
events, context routing, statement wrapping, generation, and stage-local test
contracts.

Regenerate and idempotently reattach them from the repository root with:

```sh
python3 skills/course-graph-builder/scripts/generate_acquisition_visuals.py
```

Each visual is anchored to the course's existing first worked example and is
not a screenshot of code.
