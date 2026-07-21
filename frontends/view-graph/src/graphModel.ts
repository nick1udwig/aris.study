import type {
  CapabilityReference,
  CourseCapability,
  CourseCapabilityEdge,
  CourseEdge,
  CourseGraph,
  CourseNode,
  GraphEdge,
  GraphModel,
  GraphNode,
} from "./types";

export function normalizeGraph(input: unknown): GraphModel {
  if (!isRecord(input)) {
    throw new Error("Graph JSON must be an object.");
  }

  const raw = input as unknown as CourseGraph;
  // A published course contains both learner-facing lesson nodes and the
  // capability graph that powers scheduling. Prefer the lesson projection so
  // selecting a node still exposes its exposition, examples, and problems.
  // Capability-only files continue to use the capability projection below.
  if (Array.isArray(input.nodes) && input.nodes.length > 0) {
    return normalizeLessonGraph(raw);
  }
  if (Array.isArray(input.capabilities) && Array.isArray(input.capability_edges)) {
    return normalizeCapabilityGraph(raw);
  }
  if (!Array.isArray(input.nodes) || !Array.isArray(input.edges)) {
    throw new Error("Graph JSON must contain capabilities and capability_edges arrays or nodes and edges arrays.");
  }

  return normalizeLessonGraph(raw);
}

function normalizeLessonGraph(raw: CourseGraph): GraphModel {
  const seen = new Set<string>();
  const nodes: GraphNode[] = (raw.nodes ?? []).map((node, index) => normalizeNode(node, index, seen));
  const nodeIDs = new Set(nodes.map((node) => node.id));
  const hasAuthoredLessonEdges = Array.isArray(raw.edges) && (
    raw.edges.length > 0 || !Array.isArray(raw.capability_edges)
  );
  let edges: GraphEdge[];
  if (hasAuthoredLessonEdges) {
    edges = (raw.edges ?? []).map((edge, index) => normalizeEdge(edge, index));
  } else {
    const projection = projectCapabilityEdgesToLessons(raw, nodeIDs);
    nodes.push(...projection.externalNodes);
    projection.externalNodes.forEach((node) => nodeIDs.add(node.id));
    edges = projection.edges;
  }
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
    nodeKind: "lesson",
    nodes,
    edges: validEdges,
    raw,
  };
}

function projectCapabilityEdgesToLessons(
  raw: CourseGraph,
  nodeIDs: Set<string>,
): { edges: GraphEdge[]; externalNodes: GraphNode[] } {
  if (!Array.isArray(raw.capabilities) || !Array.isArray(raw.capability_edges)) {
    return { edges: [], externalNodes: [] };
  }

  const graphCourseID = stringOr(raw.id, "");
  const graphReleaseID = stringOr(raw.release_id, "");
  const rollupNodeByReference = new Map<string, string>();
  for (const [index, value] of raw.capabilities.entries()) {
    if (!isRecord(value)) {
      throw new Error(`Capability ${index + 1} must be an object.`);
    }
    const capability = value as CourseCapability;
    const reference = normalizeCapabilityReference(capability.ref, `Capability ${index + 1}`);
    if (!isRecord(capability.rollup_node)) {
      throw new Error(`Capability ${index + 1} must include a rollup_node.`);
    }
    const rollupCourseID = stringOr(capability.rollup_node.course_id, graphCourseID);
    const rollupNodeID = stringOr(capability.rollup_node.node_id, "");
    if (rollupCourseID !== graphCourseID) {
      continue;
    }
    if (!rollupNodeID || !nodeIDs.has(rollupNodeID)) {
      throw new Error(`Capability ${index + 1} references missing rollup node "${rollupNodeID}".`);
    }
    rollupNodeByReference.set(capabilityReferenceKey(reference), rollupNodeID);
  }

  const externalNodes = new Map<string, GraphNode>();
  const resolveReference = (reference: NormalizedCapabilityReference, label: string): string => {
    const localNodeID = rollupNodeByReference.get(capabilityReferenceKey(reference));
    if (localNodeID) return localNodeID;
    if (reference.courseID === graphCourseID && reference.releaseID === graphReleaseID) {
      throw new Error(`${label} references an undeclared local capability.`);
    }
    const id = capabilityReferenceKey(reference);
    if (!externalNodes.has(id)) externalNodes.set(id, externalCapabilityNode(reference));
    return id;
  };

  const edges: GraphEdge[] = [];
  for (const [index, value] of raw.capability_edges.entries()) {
    if (!isRecord(value)) {
      throw new Error(`Capability edge ${index + 1} must be an object.`);
    }
    const edge = value as CourseCapabilityEdge;
    const fromReference = normalizeCapabilityReference(edge.from, `Capability edge ${index + 1} from`);
    const toReference = normalizeCapabilityReference(edge.to, `Capability edge ${index + 1} to`);
    const from = resolveReference(fromReference, `Capability edge ${index + 1} from`);
    const to = resolveReference(toReference, `Capability edge ${index + 1} to`);
    const kind = firstString(edge.kind, "edge");
    const metadataLabel = isRecord(edge.metadata) ? stringOr(edge.metadata.label, "") : "";
    const label = firstString(edge.label, metadataLabel, kind);
    edges.push({
      id: stringOr(edge.id, `${from}->${to}:${kind}:${index}`),
      from,
      to,
      label,
      kind,
      weight: typeof edge.weight === "number" ? edge.weight : undefined,
      raw: edge,
    });
  }
  return { edges, externalNodes: [...externalNodes.values()] };
}

function normalizeCapabilityGraph(raw: CourseGraph): GraphModel {
  const graphCourseID = stringOr(raw.id, "");
  const graphReleaseID = stringOr(raw.release_id, "");
  const seen = new Set<string>();
  const nodes: GraphNode[] = [];
  const nodeIDByReference = new Map<string, string>();

  for (const [index, value] of (raw.capabilities ?? []).entries()) {
    if (!isRecord(value)) {
      throw new Error(`Capability ${index + 1} must be an object.`);
    }
    const capability = value as CourseCapability;
    const reference = normalizeCapabilityReference(capability.ref, `Capability ${index + 1}`);
    const id = reference.capabilityID;
    if (seen.has(id)) {
      throw new Error(`Duplicate capability id "${id}".`);
    }
    seen.add(id);
    nodeIDByReference.set(capabilityReferenceKey(reference), id);

    const criteria = Array.isArray(capability.criteria) ? capability.criteria : [];
    nodes.push({
      id,
      displayID: id,
      label: firstString(capability.title, id),
      summary: stringOr(capability.description, ""),
      tags: typeof capability.type === "string" && capability.type.trim() ? [capability.type.trim()] : [],
      entityKind: "capability",
      knowledgePointCount: 0,
      problemCount: 0,
      criterionCount: criteria.length,
      rollupNodeID: isRecord(capability.rollup_node) ? stringOr(capability.rollup_node.node_id, "") : "",
      raw: capability,
    });
  }

  if (nodes.length === 0) {
    throw new Error("Graph JSON does not contain any capabilities.");
  }

  const externalNodes = new Map<string, GraphNode>();
  const resolveReference = (value: unknown, label: string): string => {
    const reference = normalizeCapabilityReference(value, label);
    const localID = nodeIDByReference.get(capabilityReferenceKey(reference));
    if (localID) {
      return localID;
    }
    if (reference.courseID === graphCourseID && reference.releaseID === graphReleaseID) {
      throw new Error(`${label} references undeclared capability "${reference.capabilityID}".`);
    }

    const id = capabilityReferenceKey(reference);
    if (!externalNodes.has(id)) {
      externalNodes.set(id, externalCapabilityNode(reference));
    }
    return id;
  };

  const edges = (raw.capability_edges ?? []).map((edge, index) =>
    normalizeCapabilityEdge(edge, index, resolveReference),
  );
  nodes.push(...externalNodes.values());

  return {
    id: stringOr(raw.id, "graph"),
    title: stringOr(raw.title, stringOr(raw.id, "Graph")),
    description: stringOr(raw.description, ""),
    source: stringOr(raw.source, ""),
    nodeKind: "capability",
    nodes,
    edges,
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
    displayID: id,
    label: firstString(raw.title, raw.label, raw.name, id),
    summary: stringOr(raw.summary, ""),
    tags: Array.isArray(raw.tags) ? raw.tags.filter((tag): tag is string => typeof tag === "string") : [],
    entityKind: "lesson" as const,
    knowledgePointCount: knowledgePoints.length,
    problemCount,
    criterionCount: 0,
    rollupNodeID: "",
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

function normalizeCapabilityEdge(
  edge: unknown,
  index: number,
  resolveReference: (value: unknown, label: string) => string,
): GraphEdge {
  if (!isRecord(edge)) {
    throw new Error(`Capability edge ${index + 1} must be an object.`);
  }
  const raw = edge as CourseCapabilityEdge;
  const from = resolveReference(raw.from, `Capability edge ${index + 1} from`);
  const to = resolveReference(raw.to, `Capability edge ${index + 1} to`);
  const kind = firstString(raw.kind, "edge");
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

interface NormalizedCapabilityReference {
  courseID: string;
  releaseID: string;
  capabilityID: string;
}

function externalCapabilityNode(reference: NormalizedCapabilityReference): GraphNode {
  const id = capabilityReferenceKey(reference);
  const rawCapability: CourseCapability = {
    ref: {
      course_id: reference.courseID,
      release_id: reference.releaseID,
      capability_id: reference.capabilityID,
    },
    type: "external",
    title: reference.capabilityID,
    description: `External capability from ${reference.courseID} (${reference.releaseID}).`,
    criteria: [],
  };
  return {
    id,
    displayID: reference.capabilityID,
    label: reference.capabilityID,
    summary: rawCapability.description ?? "",
    tags: ["external", reference.courseID],
    entityKind: "external-capability",
    knowledgePointCount: 0,
    problemCount: 0,
    criterionCount: 0,
    rollupNodeID: "",
    raw: rawCapability,
  };
}

function normalizeCapabilityReference(value: unknown, label: string): NormalizedCapabilityReference {
  if (!isRecord(value)) {
    throw new Error(`${label} must be a capability reference.`);
  }
  const reference = value as CapabilityReference;
  const courseID = stringOr(reference.course_id, "");
  const releaseID = stringOr(reference.release_id, "");
  const capabilityID = stringOr(reference.capability_id, "");
  if (!courseID || !releaseID || !capabilityID) {
    throw new Error(`${label} must include course_id, release_id, and capability_id.`);
  }
  return { courseID, releaseID, capabilityID };
}

function capabilityReferenceKey(reference: NormalizedCapabilityReference): string {
  return `${reference.courseID}::${reference.releaseID}::${reference.capabilityID}`;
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
