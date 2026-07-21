import assert from "node:assert/strict";
import test from "node:test";

import { normalizeGraph } from "./graphModel.ts";

test("normalizes schema-v3 capabilities and capability edges", () => {
  const graph = normalizeGraph({
    schema_version: 3,
    id: "algebra",
    release_id: "algebra@1",
    title: "Algebra",
    capabilities: [
      {
        ref: { course_id: "algebra", release_id: "algebra@1", capability_id: "variables" },
        type: "knowledge_point",
        title: "Variable meanings",
        description: "Keep each symbol tied to one referent.",
        rollup_node: { course_id: "algebra", node_id: "variable-lesson" },
        criteria: [{ id: "referent", title: "Names the referent", minimum_score: 0.8 }],
      },
      {
        ref: { course_id: "algebra", release_id: "algebra@1", capability_id: "expressions" },
        type: "knowledge_point",
        title: "Expressions",
        rollup_node: { course_id: "algebra", node_id: "expression-lesson" },
        criteria: [],
      },
    ],
    capability_edges: [{
      from: { course_id: "algebra", release_id: "algebra@1", capability_id: "variables" },
      to: { course_id: "algebra", release_id: "algebra@1", capability_id: "expressions" },
      kind: "prerequisite",
      minimum_level: "ready_to_layer",
      metadata: { label: "Stable referents come before expression building." },
    }],
    nodes: [],
  });

  assert.equal(graph.nodeKind, "capability");
  assert.deepEqual(graph.nodes.map((node) => node.id), ["variables", "expressions"]);
  assert.equal(graph.nodes[0].criterionCount, 1);
  assert.equal(graph.nodes[0].rollupNodeID, "variable-lesson");
  assert.deepEqual(
    graph.edges.map(({ from, to, kind, label }) => ({ from, to, kind, label })),
    [{
      from: "variables",
      to: "expressions",
      kind: "prerequisite",
      label: "Stable referents come before expression building.",
    }],
  );
});

test("keeps cross-course capability edges by adding an external endpoint", () => {
  const graph = normalizeGraph({
    schema_version: 3,
    id: "advanced",
    release_id: "advanced@1",
    capabilities: [{
      ref: { course_id: "advanced", release_id: "advanced@1", capability_id: "local" },
      title: "Local capability",
      criteria: [],
    }],
    capability_edges: [{
      from: { course_id: "foundations", release_id: "foundations@2", capability_id: "external" },
      to: { course_id: "advanced", release_id: "advanced@1", capability_id: "local" },
      kind: "prerequisite",
    }],
  });

  assert.equal(graph.nodes.length, 2);
  assert.equal(graph.nodes[1].entityKind, "external-capability");
  assert.equal(graph.nodes[1].displayID, "external");
  assert.equal(graph.edges[0].from, "foundations::foundations@2::external");
  assert.equal(graph.edges[0].to, "local");
});

test("prefers complete lesson nodes and projects schema-v3 edges onto them", () => {
  const graph = normalizeGraph({
    schema_version: 3,
    id: "algebra",
    release_id: "algebra@1",
    title: "Algebra",
    edges: [],
    nodes: [
      {
        id: "variable-lesson",
        title: "Variable meanings",
        knowledge_points: [{
          id: "variables",
          title: "Variable referents",
          exposition: "A variable keeps one meaning within a problem.",
          examples: ["Let p be the poster price."],
          problems: [{ id: "variables-1", prompt: "What does p represent?" }],
        }],
      },
      {
        id: "expression-lesson",
        title: "Build expressions",
        knowledge_points: [{ id: "expressions", title: "Expressions", problems: [] }],
      },
    ],
    capabilities: [
      {
        ref: { course_id: "algebra", release_id: "algebra@1", capability_id: "variables" },
        rollup_node: { course_id: "algebra", node_id: "variable-lesson" },
      },
      {
        ref: { course_id: "algebra", release_id: "algebra@1", capability_id: "expressions" },
        rollup_node: { course_id: "algebra", node_id: "expression-lesson" },
      },
    ],
    capability_edges: [{
      from: { course_id: "algebra", release_id: "algebra@1", capability_id: "variables" },
      to: { course_id: "algebra", release_id: "algebra@1", capability_id: "expressions" },
      kind: "prerequisite",
      metadata: { label: "Stable referents come before expression building." },
    }],
  });

  assert.equal(graph.nodeKind, "lesson");
  assert.deepEqual(graph.nodes.map((node) => node.id), ["variable-lesson", "expression-lesson"]);
  assert.equal(graph.nodes[0].raw.knowledge_points[0].exposition, "A variable keeps one meaning within a problem.");
  assert.deepEqual(graph.nodes[0].raw.knowledge_points[0].examples, ["Let p be the poster price."]);
  assert.equal(graph.nodes[0].raw.knowledge_points[0].problems[0].prompt, "What does p represent?");
  assert.deepEqual(
    graph.edges.map(({ from, to, kind, label }) => ({ from, to, kind, label })),
    [{
      from: "variable-lesson",
      to: "expression-lesson",
      kind: "prerequisite",
      label: "Stable referents come before expression building.",
    }],
  );
});

test("complete lesson projection retains cross-course capability endpoints", () => {
  const graph = normalizeGraph({
    schema_version: 3,
    id: "advanced",
    release_id: "advanced@1",
    edges: [],
    nodes: [{ id: "local-lesson", title: "Local lesson", knowledge_points: [] }],
    capabilities: [{
      ref: { course_id: "advanced", release_id: "advanced@1", capability_id: "local" },
      title: "Local capability",
      rollup_node: { course_id: "advanced", node_id: "local-lesson" },
      criteria: [],
    }],
    capability_edges: [{
      from: { course_id: "foundations", release_id: "foundations@2", capability_id: "external" },
      to: { course_id: "advanced", release_id: "advanced@1", capability_id: "local" },
      kind: "prerequisite",
    }],
  });

  assert.equal(graph.nodeKind, "lesson");
  assert.deepEqual(graph.nodes.map((node) => node.id), [
    "local-lesson",
    "foundations::foundations@2::external",
  ]);
  assert.equal(graph.nodes[1].entityKind, "external-capability");
  assert.equal(graph.edges[0].from, "foundations::foundations@2::external");
  assert.equal(graph.edges[0].to, "local-lesson");
});

test("continues to normalize legacy node graphs", () => {
  const graph = normalizeGraph({
    id: "legacy",
    nodes: [{ id: "one", title: "One", knowledge_points: [] }],
    edges: [],
  });

  assert.equal(graph.nodeKind, "lesson");
  assert.equal(graph.nodes[0].entityKind, "lesson");
  assert.equal(graph.nodes[0].id, "one");
});
