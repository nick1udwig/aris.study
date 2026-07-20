export type JSONValue =
  | string
  | number
  | boolean
  | null
  | JSONValue[]
  | { [key: string]: JSONValue };

export interface CourseGraph {
  schema_version?: number;
  id?: string;
  release_id?: string;
  title?: string;
  description?: string;
  source?: string;
  nodes?: CourseNode[];
  edges?: CourseEdge[];
  capabilities?: CourseCapability[];
  capability_edges?: CourseCapabilityEdge[];
}

export interface CourseNode {
  id: string;
  title?: string;
  label?: string;
  name?: string;
  summary?: string;
  knowledge_points?: KnowledgePoint[];
  tags?: string[];
  [key: string]: unknown;
}

export interface KnowledgePoint {
  id?: string;
  title?: string;
  exposition?: string;
  example?: string;
  examples?: string[];
  questions?: string[];
  problems?: Problem[];
  key_prerequisites?: string[];
  [key: string]: unknown;
}

export interface Problem {
  id?: string;
  type?: string;
  prompt?: string;
  choices?: Choice[];
  correct_answer?: string;
  rubric?: string;
  sample_answer?: string;
  [key: string]: unknown;
}

export interface Choice {
  id?: string;
  text?: string;
}

export interface CourseEdge {
  id?: string;
  from?: string;
  to?: string;
  source?: string;
  target?: string;
  kind?: string;
  label?: string;
  relation?: string;
  weight?: number;
  metadata?: Record<string, unknown>;
  [key: string]: unknown;
}

export interface CapabilityReference {
  course_id?: string;
  release_id?: string;
  capability_id?: string;
}

export interface CourseCapability {
  ref?: CapabilityReference;
  type?: string;
  title?: string;
  description?: string;
  rollup_node?: {
    course_id?: string;
    node_id?: string;
  };
  criteria?: Array<{
    id?: string;
    title?: string;
    description?: string;
    minimum_score?: number;
  }>;
  evidence_policy?: Record<string, unknown>;
  [key: string]: unknown;
}

export interface CourseCapabilityEdge {
  id?: string;
  from?: CapabilityReference;
  to?: CapabilityReference;
  kind?: string;
  label?: string;
  minimum_level?: string;
  weight?: number;
  metadata?: Record<string, unknown>;
  [key: string]: unknown;
}

export interface GraphNode {
  id: string;
  displayID: string;
  label: string;
  summary: string;
  tags: string[];
  entityKind: "lesson" | "capability" | "external-capability";
  knowledgePointCount: number;
  problemCount: number;
  criterionCount: number;
  rollupNodeID: string;
  raw: CourseNode | CourseCapability;
}

export interface GraphEdge {
  id: string;
  from: string;
  to: string;
  label: string;
  kind: string;
  weight?: number;
  raw: CourseEdge | CourseCapabilityEdge;
}

export interface GraphModel {
  id: string;
  title: string;
  description: string;
  source: string;
  nodeKind: "lesson" | "capability";
  nodes: GraphNode[];
  edges: GraphEdge[];
  raw: CourseGraph;
}

export interface LayoutNode extends GraphNode {
  x: number;
  y: number;
  vx: number;
  vy: number;
}

export interface ViewTransform {
  x: number;
  y: number;
  scale: number;
}

export type Selection =
  | { type: "node"; id: string }
  | { type: "edge"; id: string }
  | null;
