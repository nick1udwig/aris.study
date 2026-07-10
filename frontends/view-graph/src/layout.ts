import type { GraphEdge, GraphModel, LayoutNode } from "./types";

export interface NodeSize {
  width: number;
  height: number;
}

export function getNodeSize(expanded: boolean): NodeSize {
  return expanded ? { width: 280, height: 164 } : { width: 172, height: 70 };
}

export function createLayoutNodes(graph: GraphModel): LayoutNode[] {
  const prerequisiteEdges = graph.edges.filter((edge) => edge.kind === "prerequisite");
  if (prerequisiteEdges.length === 0) {
    const layout = createConnectednessLayout(graph);
    settleLayout(layout.nodes, graph.edges, layout.targets);
    return layout.nodes;
  }

  const ranks = rankNodes(graph, prerequisiteEdges);
  const groups = new Map<number, string[]>();
  const degrees = nodeDegrees(graph.edges);
  for (const node of graph.nodes) {
    const rank = ranks.get(node.id) ?? 0;
    const group = groups.get(rank) ?? [];
    group.push(node.id);
    groups.set(rank, group);
  }

  const rankList = [...groups.keys()].sort((a, b) => a - b);
  const byID = new Map(graph.nodes.map((node) => [node.id, node]));
  const layout: LayoutNode[] = [];
  const targets = new Map<string, LayoutTarget>();
  const maxRank = Math.max(0, ...rankList);

  for (const rank of rankList) {
    const ids = groups.get(rank) ?? [];
    const positions = centeredPositions(ids, degrees, 320);
    const y = (maxRank - rank) * 280;
    for (const { id, x } of positions) {
      const node = byID.get(id);
      if (!node) {
        continue;
      }
      layout.push({
        ...node,
        x,
        y,
        vx: 0,
        vy: 0,
      });
      targets.set(id, { x, y, strengthX: 0.012, strengthY: 0.05 });
    }
  }

  centerLayout(layout, targets);
  settleLayout(layout, graph.edges, targets);
  return layout;
}

interface LayoutTarget {
  x: number;
  y: number;
  strengthX: number;
  strengthY: number;
}

function rankNodes(graph: GraphModel, prerequisiteEdges: GraphEdge[]): Map<string, number> {
  const ranks = new Map(graph.nodes.map((node) => [node.id, 0]));
  const incoming = new Map(graph.nodes.map((node) => [node.id, 0]));
  const outgoing = new Map(graph.nodes.map((node) => [node.id, [] as string[]]));

  for (const edge of prerequisiteEdges) {
    incoming.set(edge.to, (incoming.get(edge.to) ?? 0) + 1);
    outgoing.get(edge.from)?.push(edge.to);
  }

  const queue = graph.nodes
    .filter((node) => (incoming.get(node.id) ?? 0) === 0)
    .map((node) => node.id)
    .sort();
  let processed = 0;

  while (queue.length > 0) {
    const id = queue.shift();
    if (!id) {
      continue;
    }
    processed += 1;
    const nextIDs = outgoing.get(id) ?? [];
    nextIDs.sort();
    for (const nextID of nextIDs) {
      ranks.set(nextID, Math.max(ranks.get(nextID) ?? 0, (ranks.get(id) ?? 0) + 1));
      const nextIncoming = (incoming.get(nextID) ?? 0) - 1;
      incoming.set(nextID, nextIncoming);
      if (nextIncoming === 0) {
        queue.push(nextID);
        queue.sort();
      }
    }
  }

  if (processed === graph.nodes.length) {
    return ranks;
  }

  // Cyclic prerequisite data is invalid for learning order, but keep the viewer usable.
  for (let pass = 0; pass < Math.max(1, graph.nodes.length - 1); pass += 1) {
    let changed = false;
    for (const edge of prerequisiteEdges) {
      const fromRank = ranks.get(edge.from) ?? 0;
      const toRank = ranks.get(edge.to) ?? 0;
      if (toRank <= fromRank) {
        ranks.set(edge.to, fromRank + 1);
        changed = true;
      }
    }
    if (!changed) {
      break;
    }
  }

  const maxAllowedRank = Math.max(1, graph.nodes.length - 1);
  for (const [id, rank] of ranks) {
    ranks.set(id, Math.min(rank, maxAllowedRank));
  }
  return ranks;
}

function createConnectednessLayout(graph: GraphModel): { nodes: LayoutNode[]; targets: Map<string, LayoutTarget> } {
  const degrees = nodeDegrees(graph.edges);
  const byID = new Map(graph.nodes.map((node) => [node.id, node]));
  const ids = graph.nodes
    .map((node) => node.id)
    .sort((left, right) => (degrees.get(right) ?? 0) - (degrees.get(left) ?? 0) || left.localeCompare(right));
  const nodes: LayoutNode[] = [];
  const targets = new Map<string, LayoutTarget>();
  const goldenAngle = Math.PI * (3 - Math.sqrt(5));

  ids.forEach((id, index) => {
    const node = byID.get(id);
    if (!node) {
      return;
    }
    const radius = index === 0 ? 0 : 150 + Math.sqrt(index) * 125;
    const angle = index * goldenAngle;
    const x = Math.cos(angle) * radius;
    const y = Math.sin(angle) * radius;
    nodes.push({ ...node, x, y, vx: 0, vy: 0 });
    targets.set(id, {
      x,
      y,
      strengthX: index === 0 ? 0.04 : 0.018,
      strengthY: index === 0 ? 0.04 : 0.018,
    });
  });

  return { nodes, targets };
}

function nodeDegrees(edges: GraphEdge[]): Map<string, number> {
  const degrees = new Map<string, number>();
  for (const edge of edges) {
    const weight = edge.kind === "association" ? 1 : 1.4;
    degrees.set(edge.from, (degrees.get(edge.from) ?? 0) + weight);
    degrees.set(edge.to, (degrees.get(edge.to) ?? 0) + weight);
  }
  return degrees;
}

function centeredPositions(
  ids: string[],
  degrees: Map<string, number>,
  gap: number,
): Array<{ id: string; x: number }> {
  const sortedIDs = [...ids].sort(
    (left, right) => (degrees.get(right) ?? 0) - (degrees.get(left) ?? 0) || left.localeCompare(right),
  );
  const slots = ids.map((_, index) => (index - (ids.length - 1) / 2) * gap);
  slots.sort((left, right) => Math.abs(left) - Math.abs(right) || left - right);
  return sortedIDs.map((id, index) => ({ id, x: slots[index] ?? 0 }));
}

function centerLayout(nodes: LayoutNode[], targets: Map<string, LayoutTarget>): void {
  if (nodes.length === 0) {
    return;
  }
  const minX = Math.min(...nodes.map((node) => node.x));
  const maxX = Math.max(...nodes.map((node) => node.x));
  const minY = Math.min(...nodes.map((node) => node.y));
  const maxY = Math.max(...nodes.map((node) => node.y));
  const offsetX = (minX + maxX) / 2;
  const offsetY = (minY + maxY) / 2;
  for (const node of nodes) {
    node.x -= offsetX;
    node.y -= offsetY;
    const target = targets.get(node.id);
    if (target) {
      target.x -= offsetX;
      target.y -= offsetY;
    }
  }
}

function settleLayout(nodes: LayoutNode[], edges: GraphEdge[], targets: Map<string, LayoutTarget>): void {
  const byID = new Map(nodes.map((node) => [node.id, node]));
  const iterations = nodes.length > 80 ? 220 : 360;

  for (let i = 0; i < iterations; i += 1) {
    for (let a = 0; a < nodes.length; a += 1) {
      for (let b = a + 1; b < nodes.length; b += 1) {
        const left = nodes[a];
        const right = nodes[b];
        const dx = right.x - left.x || 0.01;
        const dy = right.y - left.y || 0.01;
        const distanceSq = dx * dx + dy * dy;
        const distance = Math.sqrt(distanceSq);
        const force = Math.min(6.4, 18000 / distanceSq);
        const fx = (dx / distance) * force;
        const fy = (dy / distance) * force;
        left.vx -= fx;
        left.vy -= fy;
        right.vx += fx;
        right.vy += fy;
      }
    }

    for (const edge of edges) {
      const from = byID.get(edge.from);
      const to = byID.get(edge.to);
      if (!from || !to) {
        continue;
      }
      const dx = to.x - from.x;
      const dy = to.y - from.y;
      const distance = Math.sqrt(dx * dx + dy * dy) || 1;
      const targetLength = edge.kind === "association" ? 330 : 300;
      const force = (distance - targetLength) * 0.018;
      const fx = (dx / distance) * force;
      const fy = (dy / distance) * force;
      from.vx += fx;
      from.vy += fy;
      to.vx -= fx;
      to.vy -= fy;
    }

    for (const node of nodes) {
      const target = targets.get(node.id);
      if (target) {
        node.vx += (target.x - node.x) * target.strengthX;
        node.vy += (target.y - node.y) * target.strengthY;
      }
      node.vx *= 0.82;
      node.vy *= 0.82;
      node.x += node.vx;
      node.y += node.vy;
    }
  }
}
