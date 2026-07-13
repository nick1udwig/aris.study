import assert from "node:assert/strict";
import test from "node:test";

import { searchGraph } from "./search.ts";

const graph = {
  id: "algebra",
  title: "Algebra",
  description: "",
  source: "",
  raw: { nodes: [], edges: [] },
  nodes: [{
    id: "variables",
    label: "Variable referents",
    summary: "Keep one meaning for each symbol.",
    tags: ["notation"],
    knowledgePointCount: 1,
    problemCount: 1,
    raw: {
      id: "variables",
      title: "Variable referents",
      knowledge_points: [{ problems: [{ prompt: "Let p be the poster price in dollars." }] }],
    },
  }],
  edges: [{
    id: "variables->expressions:prerequisite:0",
    from: "variables",
    to: "expressions",
    label: "referent before expression",
    kind: "prerequisite",
    raw: { from: "variables", to: "expressions", metadata: { label: "requires a stable variable referent" } },
  }],
};

test("searches nested node and edge fields with useful snippets", () => {
  const nodeHits = searchGraph(graph, "poster price");
  assert.equal(nodeHits[0]?.type, "node");
  assert.match(nodeHits[0]?.snippet || "", /poster price/);

  const edgeHits = searchGraph(graph, "stable variable referent");
  assert.equal(edgeHits[0]?.type, "edge");
  assert.match(edgeHits[0]?.snippet || "", /stable variable referent/);
});
