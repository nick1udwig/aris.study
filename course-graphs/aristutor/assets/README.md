# Aristutor course visuals

These fourteen accessible SVGs form the architecture, data-flow, state, and
decision spine of `../aristutor-theory-and-practice-sol-u-v0.json`. Every
lesson node has one page-scoped worked visual and an explicit learner action.

Regenerate and idempotently reattach them from the repository root with:

```sh
python3 skills/course-graph-builder/scripts/generate_acquisition_visuals.py
```

The diagrams are deterministic, network-independent, and carry meaning through
labels, position, shape, and line style rather than color alone.
