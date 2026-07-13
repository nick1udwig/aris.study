import type { GraphModel } from "./types";

export interface GraphSearchHit {
  type: "node" | "edge";
  id: string;
  title: string;
  snippet: string;
  score: number;
}

export function searchGraph(graph: GraphModel, rawQuery: string, limit = 60): GraphSearchHit[] {
  const query = normalize(rawQuery);
  if (!query) {
    return [];
  }
  const terms = [...new Set(query.split(" ").filter(Boolean))];
  const hits: GraphSearchHit[] = [];

  for (const node of graph.nodes) {
    const title = `${node.label} (${node.id})`;
    const content = readableText({
      id: node.id,
      title: node.label,
      summary: node.summary,
      tags: node.tags,
      node: node.raw,
    });
    const match = matchText(content, title, query, terms);
    if (match) {
      hits.push({ type: "node", id: node.id, title, ...match });
    }
  }

  for (const edge of graph.edges) {
    const title = `${edge.label}: ${edge.from} → ${edge.to}`;
    const content = readableText({
      id: edge.id,
      from: edge.from,
      to: edge.to,
      kind: edge.kind,
      label: edge.label,
      edge: edge.raw,
    });
    const match = matchText(content, title, query, terms);
    if (match) {
      hits.push({ type: "edge", id: edge.id, title, ...match });
    }
  }

  return hits
    .sort((left, right) => right.score - left.score || left.title.localeCompare(right.title))
    .slice(0, Math.max(1, limit));
}

function matchText(
  content: string,
  title: string,
  query: string,
  terms: string[],
): Pick<GraphSearchHit, "snippet" | "score"> | null {
  const normalizedContent = normalize(content);
  const phraseIndex = normalizedContent.indexOf(query);
  if (phraseIndex < 0 && !terms.every((term) => normalizedContent.includes(term))) {
    return null;
  }
  const firstIndex = phraseIndex >= 0
    ? phraseIndex
    : Math.min(...terms.map((term) => normalizedContent.indexOf(term)).filter((index) => index >= 0));
  const normalizedTitle = normalize(title);
  let score = phraseIndex >= 0 ? 1000 : 500;
  if (normalizedTitle.includes(query)) {
    score += 600;
  } else {
    score += terms.filter((term) => normalizedTitle.includes(term)).length * 90;
  }
  score -= Math.min(300, firstIndex / 10);
  return { snippet: snippetAround(normalizedContent, firstIndex, query, terms), score };
}

function snippetAround(content: string, index: number, query: string, terms: string[]): string {
  const needleLength = content.slice(index).startsWith(query)
    ? query.length
    : (terms.find((term) => content.slice(index).startsWith(term))?.length || 1);
  const radius = 76;
  let start = Math.max(0, index - radius);
  let end = Math.min(content.length, index + needleLength + radius);
  if (start > 0) {
    const nextSpace = content.indexOf(" ", start);
    if (nextSpace >= 0 && nextSpace < index) {
      start = nextSpace + 1;
    }
  }
  if (end < content.length) {
    const previousSpace = content.lastIndexOf(" ", end);
    if (previousSpace > index + needleLength) {
      end = previousSpace;
    }
  }
  return `${start > 0 ? "…" : ""}${content.slice(start, end)}${end < content.length ? "…" : ""}`;
}

function readableText(value: unknown): string {
  const parts: string[] = [];
  visit(value, parts, new Set<object>());
  return parts.join(" · ");
}

function visit(value: unknown, output: string[], seen: Set<object>): void {
  if (typeof value === "string" || typeof value === "number" || typeof value === "boolean") {
    output.push(String(value));
    return;
  }
  if (value === null || value === undefined || typeof value !== "object" || seen.has(value)) {
    return;
  }
  seen.add(value);
  if (Array.isArray(value)) {
    value.forEach((item) => visit(item, output, seen));
    return;
  }
  for (const [key, item] of Object.entries(value)) {
    output.push(key.replaceAll("_", " "));
    visit(item, output, seen);
  }
}

function normalize(value: string): string {
  return value.toLocaleLowerCase().replace(/\s+/g, " ").trim();
}
