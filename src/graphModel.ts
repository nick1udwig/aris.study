import type { CourseEdge, CourseGraph, CourseNode, GraphEdge, GraphModel } from "./types";

export function normalizeGraph(input: unknown): GraphModel {
  if (!isRecord(input)) {
    throw new Error("Graph JSON must be an object.");
  }
  if (!Array.isArray(input.nodes) || !Array.isArray(input.edges)) {
    throw new Error("Graph JSON must contain nodes and edges arrays.");
  }

  const raw = input as unknown as CourseGraph;
  const seen = new Set<string>();
  const nodes = raw.nodes.map((node, index) => normalizeNode(node, index, seen));
  const nodeIDs = new Set(nodes.map((node) => node.id));
  const edges = raw.edges.map((edge, index) => normalizeEdge(edge, index));
  const validEdges = edges.filter((edge) => nodeIDs.has(edge.from) && nodeIDs.has(edge.to));

  if (nodes.length === 0) {
    throw new Error("Graph JSON does not contain any nodes.");
  }
  if (validEdges.length !== edges.length) {
    const missing = edges.length - validEdges.length;
    throw new Error(`${missing} edge${missing === 1 ? "" : "s"} reference missing nodes.`);
  }

  return {
    id: stringOr(raw.id, "graph"),
    title: stringOr(raw.title, stringOr(raw.id, "Graph")),
    description: stringOr(raw.description, ""),
    source: stringOr(raw.source, ""),
    nodes,
    edges: validEdges,
    raw,
  };
}

function normalizeNode(node: unknown, index: number, seen: Set<string>) {
  if (!isRecord(node)) {
    throw new Error(`Node ${index + 1} must be an object.`);
  }
  const raw = node as CourseNode;
  const id = stringOr(raw.id, "").trim();
  if (!id) {
    throw new Error(`Node ${index + 1} is missing an id.`);
  }
  if (seen.has(id)) {
    throw new Error(`Duplicate node id "${id}".`);
  }
  seen.add(id);

  const knowledgePoints = Array.isArray(raw.knowledge_points) ? raw.knowledge_points : [];
  const problemCount = knowledgePoints.reduce((count, point) => {
    return count + (Array.isArray(point.problems) ? point.problems.length : 0);
  }, 0);

  return {
    id,
    label: firstString(raw.title, raw.label, raw.name, id),
    summary: stringOr(raw.summary, ""),
    tags: Array.isArray(raw.tags) ? raw.tags.filter((tag): tag is string => typeof tag === "string") : [],
    knowledgePointCount: knowledgePoints.length,
    problemCount,
    raw,
  };
}

function normalizeEdge(edge: unknown, index: number): GraphEdge {
  if (!isRecord(edge)) {
    throw new Error(`Edge ${index + 1} must be an object.`);
  }
  const raw = edge as CourseEdge;
  const from = firstString(raw.from, raw.source);
  const to = firstString(raw.to, raw.target);
  if (!from || !to) {
    throw new Error(`Edge ${index + 1} is missing from/to or source/target.`);
  }
  const kind = firstString(raw.kind, raw.relation, "edge");
  const metadataLabel = isRecord(raw.metadata) ? stringOr(raw.metadata.label, "") : "";
  const label = firstString(raw.label, metadataLabel, kind);
  const id = stringOr(raw.id, `${from}->${to}:${kind}:${index}`);

  return {
    id,
    from,
    to,
    label,
    kind,
    weight: typeof raw.weight === "number" ? raw.weight : undefined,
    raw,
  };
}

function firstString(...values: unknown[]): string {
  for (const value of values) {
    if (typeof value === "string" && value.trim()) {
      return value.trim();
    }
  }
  return "";
}

function stringOr(value: unknown, fallback: string): string {
  return typeof value === "string" && value.trim() ? value.trim() : fallback;
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}
