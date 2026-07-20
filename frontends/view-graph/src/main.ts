import "./styles.css";

import { clear, el, qs, svgEl } from "./dom";
import { normalizeGraph } from "./graphModel";
import { createLayoutNodes, getNodeSize } from "./layout";
import { courseAPIURL, viewerNavigation } from "./navigation";
import { searchGraph } from "./search";
import type { GraphSearchHit } from "./search";
import { samples } from "./sampleData";
import type { CourseCapability, CourseNode, GraphEdge, GraphModel, GraphNode, LayoutNode, Selection, ViewTransform } from "./types";

const app = qs<HTMLDivElement>("#app");

app.innerHTML = `
  <div class="app-shell">
    <main class="workspace">
      <section class="graph-shell">
        <div class="floating-toolbar" aria-label="Graph controls">
          <a class="back-to-course" id="back-to-course" href="/" hidden>
            <span aria-hidden="true">←</span><span>Back to course</span>
          </a>
          <button class="course-button" id="course-button" type="button">
            <span class="course-button-title" id="graph-title">Graph</span>
            <span class="graph-stats" id="graph-stats"></span>
          </button>
        <div class="graph-search" id="graph-search">
          <label class="sr-only" for="graph-search-input">Search nodes and edges</label>
          <input id="graph-search-input" type="search" placeholder="Search nodes and edges" autocomplete="off" spellcheck="false" />
          <button class="search-clear" id="search-clear" type="button" aria-label="Clear search" hidden>×</button>
          <div class="search-results" id="search-results" role="listbox" aria-label="Graph search results" hidden></div>
        </div>
        <button id="file-button" type="button">Open JSON</button>
        <button id="server-file-button" type="button">Open Server JSON</button>
        <button id="paste-button" type="button">Paste JSON</button>
        <button id="layout-button" type="button">Default Layout</button>
        <button id="fit-button" type="button">Fit</button>
        <input class="sr-only" id="file-input" type="file" accept=".json,application/json" />
        </div>
        <svg class="graph-view" id="graph-view" aria-label="Interactive graph viewer">
          <defs>
            <pattern id="grid-pattern" width="32" height="32" patternUnits="userSpaceOnUse">
              <path d="M 32 0 L 0 0 0 32" fill="none" stroke="var(--grid-line)" stroke-width="1" />
            </pattern>
            <marker id="arrow-prerequisite" markerWidth="10" markerHeight="10" refX="9" refY="3" orient="auto" markerUnits="strokeWidth">
              <path d="M0,0 L0,6 L9,3 z" fill="var(--edge-prerequisite)" />
            </marker>
            <marker id="arrow-encompassing" markerWidth="10" markerHeight="10" refX="9" refY="3" orient="auto" markerUnits="strokeWidth">
              <path d="M0,0 L0,6 L9,3 z" fill="var(--edge-encompassing)" />
            </marker>
            <marker id="arrow-edge" markerWidth="10" markerHeight="10" refX="9" refY="3" orient="auto" markerUnits="strokeWidth">
              <path d="M0,0 L0,6 L9,3 z" fill="var(--edge-default)" />
            </marker>
          </defs>
          <rect width="100%" height="100%" fill="url(#grid-pattern)"></rect>
          <g class="graph-world" id="graph-world">
            <g id="edge-layer"></g>
            <g id="node-layer"></g>
          </g>
        </svg>
        <div class="status" id="status" hidden></div>
        <div class="legend" id="legend"></div>
        <aside class="inspector" id="inspector" aria-live="polite"></aside>
      </section>
    </main>
    <dialog class="paste-dialog" id="paste-dialog">
      <form method="dialog" class="dialog-inner">
        <h2 class="dialog-title">Paste Graph JSON</h2>
        <textarea class="json-input" id="json-input" spellcheck="false"></textarea>
        <div class="dialog-actions">
          <button id="cancel-paste-button" type="button">Cancel</button>
          <button class="primary" id="load-paste-button" type="button">Load</button>
        </div>
      </form>
    </dialog>
    <dialog class="file-dialog" id="server-file-dialog">
      <form method="dialog" class="dialog-inner">
        <div class="dialog-header">
          <h2 class="dialog-title">Server JSON Files</h2>
          <button id="close-server-file-button" type="button">Close</button>
        </div>
        <input class="file-filter" id="server-file-filter" type="search" placeholder="Filter files" autocomplete="off" />
        <div class="file-list" id="server-file-list"></div>
      </form>
    </dialog>
  </div>
`;

const titleElement = qs<HTMLSpanElement>("#graph-title");
const statsElement = qs<HTMLSpanElement>("#graph-stats");
const backToCourse = qs<HTMLAnchorElement>("#back-to-course");
const courseButton = qs<HTMLButtonElement>("#course-button");
const graphSearch = qs<HTMLDivElement>("#graph-search");
const searchInput = qs<HTMLInputElement>("#graph-search-input");
const searchClear = qs<HTMLButtonElement>("#search-clear");
const searchResults = qs<HTMLDivElement>("#search-results");
const fileButton = qs<HTMLButtonElement>("#file-button");
const serverFileButton = qs<HTMLButtonElement>("#server-file-button");
const pasteButton = qs<HTMLButtonElement>("#paste-button");
const layoutButton = qs<HTMLButtonElement>("#layout-button");
const fitButton = qs<HTMLButtonElement>("#fit-button");
const fileInput = qs<HTMLInputElement>("#file-input");
const pasteDialog = qs<HTMLDialogElement>("#paste-dialog");
const jsonInput = qs<HTMLTextAreaElement>("#json-input");
const cancelPasteButton = qs<HTMLButtonElement>("#cancel-paste-button");
const loadPasteButton = qs<HTMLButtonElement>("#load-paste-button");
const serverFileDialog = qs<HTMLDialogElement>("#server-file-dialog");
const closeServerFileButton = qs<HTMLButtonElement>("#close-server-file-button");
const serverFileFilter = qs<HTMLInputElement>("#server-file-filter");
const serverFileList = qs<HTMLDivElement>("#server-file-list");
const svg = qs<SVGSVGElement>("#graph-view");
const world = qs<SVGGElement>("#graph-world");
const edgeLayer = qs<SVGGElement>("#edge-layer");
const nodeLayer = qs<SVGGElement>("#node-layer");
const inspector = qs<HTMLElement>("#inspector");
const statusElement = qs<HTMLDivElement>("#status");
const legend = qs<HTMLDivElement>("#legend");
const navigation = viewerNavigation(window.location.search);

if (navigation.returnURL) {
  backToCourse.href = navigation.returnURL;
  backToCourse.hidden = false;
}

let graph: GraphModel = normalizeGraph(samples[0].data);
let layoutNodes: LayoutNode[] = createLayoutNodes(graph);
let selected: Selection = null;
let expandedNodes = new Set<string>();
let transform: ViewTransform = { x: 0, y: 0, scale: 1 };
let dragState: DragState = null;
let pinchState: PinchState = null;
let inspectorResizeState: InspectorResizeState = null;
let inspectorOpen = false;
let inspectorWidth = 390;
let inspectorMobileHeight = Math.min(430, Math.round(window.innerHeight * 0.54));
let statusTimer = 0;
let resizeFrame = 0;
let serverFiles: ServerFile[] = [];
const activePointers = new Map<number, PointerPoint>();

interface ServerFile {
  path: string;
  name: string;
  size: number;
  mtimeMs: number;
}

interface ServerFilesResponse {
  root: string;
  files: ServerFile[];
}

interface PointerPoint {
  x: number;
  y: number;
  pointerType: string;
}

type PinchState =
  | {
      pointerIds: [number, number];
      startDistance: number;
      startScale: number;
      worldCenter: { x: number; y: number };
    }
  | null;

type DragState =
  | {
      type: "pan";
      pointerId: number;
      startX: number;
      startY: number;
      originX: number;
      originY: number;
      moved: boolean;
    }
  | {
      type: "node";
      pointerId: number;
      nodeID: string;
      startX: number;
      startY: number;
      startWorldX: number;
      startWorldY: number;
      nodeStartX: number;
      nodeStartY: number;
      moved: boolean;
    }
  | {
      type: "edge";
      pointerId: number;
      edgeID: string;
      startX: number;
      startY: number;
      moved: boolean;
  }
  | null;

type InspectorResizeState =
  | {
      pointerId: number;
      mode: "width" | "height";
      startX: number;
      startY: number;
      startWidth: number;
      startHeight: number;
    }
  | null;

courseButton.addEventListener("click", () => {
  selected = null;
  expandedNodes.clear();
  inspectorOpen = true;
  render();
});
searchInput.addEventListener("input", () => renderSearchResults());
searchInput.addEventListener("focus", () => renderSearchResults());
searchInput.addEventListener("keydown", (event) => {
  if (event.key === "Escape") {
    searchInput.value = "";
    renderSearchResults();
    searchInput.blur();
  } else if (event.key === "ArrowDown") {
    event.preventDefault();
    searchResults.querySelector<HTMLButtonElement>("button")?.focus();
  }
});
searchClear.addEventListener("click", () => {
  searchInput.value = "";
  renderSearchResults();
  searchInput.focus();
});
document.addEventListener("pointerdown", (event) => {
  if (event.target instanceof Node && !graphSearch.contains(event.target)) {
    searchResults.hidden = true;
  }
});
fileButton.addEventListener("click", () => fileInput.click());
serverFileButton.addEventListener("click", () => openServerFilePicker());
pasteButton.addEventListener("click", () => pasteDialog.showModal());
cancelPasteButton.addEventListener("click", () => pasteDialog.close());
loadPasteButton.addEventListener("click", () => {
  loadGraphFromText(jsonInput.value, "pasted JSON");
  pasteDialog.close();
});
closeServerFileButton.addEventListener("click", () => serverFileDialog.close());
serverFileFilter.addEventListener("input", () => renderServerFileList());
layoutButton.addEventListener("click", () => {
  layoutNodes = createLayoutNodes(graph);
  expandedNodes.clear();
  showStatus("Default layout restored.");
  render();
  fitToView();
});
fitButton.addEventListener("click", () => fitToView());
fileInput.addEventListener("change", async () => {
  const file = fileInput.files?.[0];
  if (!file) {
    return;
  }
  const text = await file.text();
  loadGraphFromText(text, file.name);
  fileInput.value = "";
});

svg.addEventListener("pointerdown", (event) => {
  if (event.button !== 0) {
    return;
  }
  event.preventDefault();
  rememberPointer(event);
  svg.setPointerCapture(event.pointerId);
  if (tryStartPinch()) {
    return;
  }
  dragState = {
    type: "pan",
    pointerId: event.pointerId,
    startX: event.clientX,
    startY: event.clientY,
    originX: transform.x,
    originY: transform.y,
    moved: false,
  };
  svg.classList.add("is-panning");
});

svg.addEventListener("pointermove", (event) => {
  updatePointer(event);
  if (pinchState) {
    updatePinch();
    return;
  }
  if (!dragState || dragState.pointerId !== event.pointerId) {
    return;
  }

  if (dragState.type === "pan") {
    const dx = event.clientX - dragState.startX;
    const dy = event.clientY - dragState.startY;
    dragState.moved ||= Math.abs(dx) + Math.abs(dy) > 4;
    transform = {
      ...transform,
      x: dragState.originX + dx,
      y: dragState.originY + dy,
    };
    render();
    return;
  }

  if (dragState.type === "edge") {
    const screenDelta = Math.abs(event.clientX - dragState.startX) + Math.abs(event.clientY - dragState.startY);
    dragState.moved ||= screenDelta > 4;
    return;
  }

  const node = nodeByID(dragState.nodeID);
  if (!node) {
    return;
  }
  const point = screenToWorld(event.clientX, event.clientY);
  const screenDelta = Math.abs(event.clientX - dragState.startX) + Math.abs(event.clientY - dragState.startY);
  dragState.moved ||= screenDelta > 4;
  node.x = dragState.nodeStartX + point.x - dragState.startWorldX;
  node.y = dragState.nodeStartY + point.y - dragState.startWorldY;
  render();
});

svg.addEventListener("pointerup", (event) => finishPointer(event));
svg.addEventListener("pointercancel", (event) => finishPointer(event));
window.addEventListener("pointerup", (event) => finishPointer(event));
window.addEventListener("pointercancel", (event) => finishPointer(event));
window.addEventListener("pointermove", (event) => updateInspectorResize(event));
window.addEventListener("pointerup", (event) => finishInspectorResize(event));
window.addEventListener("pointercancel", (event) => finishInspectorResize(event));

svg.addEventListener(
  "wheel",
  (event) => {
    event.preventDefault();
    const rect = svg.getBoundingClientRect();
    const mouseX = event.clientX - rect.left;
    const mouseY = event.clientY - rect.top;
    const worldBefore = screenToWorld(event.clientX, event.clientY);
    const nextScale = clamp(transform.scale * Math.exp(-event.deltaY * 0.001), 0.12, 3.5);
    transform = {
      scale: nextScale,
      x: mouseX - worldBefore.x * nextScale,
      y: mouseY - worldBefore.y * nextScale,
    };
    render();
  },
  { passive: false },
);

new ResizeObserver(() => {
  window.cancelAnimationFrame(resizeFrame);
  resizeFrame = window.requestAnimationFrame(() => fitToView());
}).observe(svg);

render();
if (navigation.courseID) {
  void loadCourseGraph(navigation.courseID);
} else {
  requestAnimationFrame(() => fitToView());
}

async function loadCourseGraph(courseID: string): Promise<void> {
  try {
    showStatus(`Loading course ${courseID}.`);
    const response = await fetch(courseAPIURL(courseID, window.location.href), {
      headers: { Accept: "application/json" },
    });
    if (!response.ok) {
      throw new Error(`Course request failed: ${response.status}`);
    }
    loadGraph(await response.json(), `course ${courseID}`);
  } catch (error) {
    showStatus(error instanceof Error ? error.message : "Unable to load course graph.", "error");
    requestAnimationFrame(() => fitToView());
  }
}

function loadGraphFromText(text: string, sourceName: string): void {
  try {
    loadGraph(JSON.parse(text), sourceName);
  } catch (error) {
    showStatus(error instanceof Error ? error.message : "Unable to load JSON.", "error");
  }
}

function loadGraph(input: unknown, sourceName: string): void {
  try {
    graph = normalizeGraph(input);
    layoutNodes = createLayoutNodes(graph);
    selected = null;
    expandedNodes = new Set<string>();
    searchInput.value = "";
    renderSearchResults();
    showStatus(`Loaded ${sourceName}.`);
    render();
    requestAnimationFrame(() => fitToView());
  } catch (error) {
    showStatus(error instanceof Error ? error.message : "Unable to load graph.", "error");
  }
}

function renderSearchResults(): void {
  const query = searchInput.value.trim();
  searchClear.hidden = query.length === 0;
  clear(searchResults);
  if (!query) {
    searchResults.hidden = true;
    return;
  }
  const hits = searchGraph(graph, query);
  searchResults.hidden = false;
  if (hits.length === 0) {
    searchResults.appendChild(el("p", "search-empty", "No matching nodes or edges"));
    return;
  }
  for (const hit of hits) {
    const button = el("button", "search-result");
    button.type = "button";
    button.setAttribute("role", "option");
    button.addEventListener("click", () => selectSearchHit(hit));
    const heading = el("span", "search-result-heading");
    heading.append(el("span", `search-kind search-kind-${hit.type}`, hit.type), el("strong", "", hit.title));
    button.append(heading, el("span", "search-snippet", hit.snippet));
    searchResults.appendChild(button);
  }
}

function selectSearchHit(hit: GraphSearchHit): void {
  searchResults.hidden = true;
  inspectorOpen = true;
  if (hit.type === "node") {
    selected = { type: "node", id: hit.id };
    expandedNodes = new Set([hit.id]);
    render();
    centerOnNode(hit.id);
    return;
  }
  selected = { type: "edge", id: hit.id };
  expandedNodes.clear();
  render();
  centerOnEdge(hit.id);
}

async function openServerFilePicker(): Promise<void> {
  try {
    showStatus("Loading server files.");
    const response = await fetch(serverFilesURL(), { headers: { Accept: "application/json" } });
    if (!response.ok) {
      throw new Error(`File list request failed: ${response.status}`);
    }
    const data = (await response.json()) as ServerFilesResponse;
    serverFiles = data.files
      .filter((file) => file.path.toLowerCase().endsWith(".json"))
      .sort((left, right) => left.path.localeCompare(right.path));
    serverFileFilter.value = "";
    renderServerFileList();
    serverFileDialog.showModal();
  } catch (error) {
    showStatus(error instanceof Error ? error.message : "Unable to load server files.", "error");
  }
}

function renderServerFileList(): void {
  clear(serverFileList);
  const query = serverFileFilter.value.trim().toLowerCase();
  const files = serverFiles.filter((file) => file.path.toLowerCase().includes(query));
  if (files.length === 0) {
    serverFileList.appendChild(el("div", "file-empty", "No JSON files found"));
    return;
  }

  for (const file of files) {
    const button = el("button", "file-row");
    button.type = "button";
    button.addEventListener("click", () => loadServerFile(file.path));
    button.append(el("span", "file-path", file.path), el("span", "file-meta", formatBytes(file.size)));
    serverFileList.appendChild(button);
  }
}

async function loadServerFile(filePath: string): Promise<void> {
  try {
    const response = await fetch(serverFileURL(filePath), { headers: { Accept: "application/json,text/plain" } });
    if (!response.ok) {
      throw new Error(`File request failed: ${response.status}`);
    }
    const text = await response.text();
    loadGraphFromText(text, filePath);
    serverFileDialog.close();
  } catch (error) {
    showStatus(error instanceof Error ? error.message : "Unable to load server file.", "error");
  }
}

function serverFilesURL(): string {
  return new URL("/files", window.location.href).toString();
}

function serverFileURL(filePath: string): string {
  const encodedPath = filePath.split("/").map(encodeURIComponent).join("/");
  return new URL(`/files/${encodedPath}`, window.location.href).toString();
}

function render(): void {
  world.setAttribute("transform", `translate(${transform.x} ${transform.y}) scale(${transform.scale})`);
  titleElement.textContent = graph.title;
  statsElement.textContent = `${graph.nodes.length} ${graph.nodeKind === "capability" ? "capabilities" : "nodes"} / ${graph.edges.length} edges`;
  renderLegend();
  renderEdges();
  renderNodes();
  renderInspector();
}

function renderLegend(): void {
  const kinds = new Set(graph.edges.map((edge) => edge.kind || "edge"));
  clear(legend);
  for (const kind of kinds) {
    const item = el("span", "legend-item");
    const swatch = el("span", `legend-swatch ${kindClass(kind)}`);
    item.append(swatch, document.createTextNode(kind));
    legend.appendChild(item);
  }
}

function renderEdges(): void {
  clear(edgeLayer);
  for (const edge of graph.edges) {
    const geometry = edgeGeometry(edge);
    if (!geometry) {
      continue;
    }

    const group = svgEl("g", `edge ${selected?.type === "edge" && selected.id === edge.id ? "edge-selected" : ""}`);
    const hit = svgEl("path", "edge-hit");
    hit.setAttribute("d", geometry.path);
    hit.addEventListener("pointerdown", (event) => startEdgeSelection(event, edge.id));

    const line = svgEl("path", `edge-line ${edgeKindClass(edge.kind)}`);
    line.setAttribute("d", geometry.path);
    if (edge.kind !== "association") {
      line.setAttribute("marker-end", `url(#arrow-${markerKind(edge.kind)})`);
    }

    const labelGroup = svgEl("g", "edge-label-shell");
    labelGroup.setAttribute("transform", `translate(${geometry.labelX} ${geometry.labelY})`);
    labelGroup.addEventListener("pointerdown", (event) => startEdgeSelection(event, edge.id));

    const labelWidth = Math.min(210, Math.max(42, edge.label.length * 6.4 + 18));
    const bg = svgEl("rect", "edge-label-bg");
    bg.setAttribute("x", String(-labelWidth / 2));
    bg.setAttribute("y", "-11");
    bg.setAttribute("width", String(labelWidth));
    bg.setAttribute("height", "22");
    bg.setAttribute("rx", "7");

    const text = svgEl("text", "edge-label");
    text.setAttribute("text-anchor", "middle");
    text.setAttribute("dominant-baseline", "middle");
    text.textContent = truncate(edge.label, 28);

    labelGroup.append(bg, text);
    group.append(hit, line, labelGroup);
    edgeLayer.appendChild(group);
  }
}

function renderNodes(): void {
  clear(nodeLayer);
  for (const node of layoutNodes) {
    const expanded = expandedNodes.has(node.id);
    const size = getNodeSize(expanded);
    const group = svgEl(
      "g",
      `node ${selected?.type === "node" && selected.id === node.id ? "node-selected" : ""}`,
    );
    group.setAttribute("transform", `translate(${node.x - size.width / 2} ${node.y - size.height / 2})`);
    group.addEventListener("pointerdown", (event) => startNodeDrag(event, node.id));

    const rect = svgEl("rect", "node-card");
    rect.setAttribute("width", String(size.width));
    rect.setAttribute("height", String(size.height));
    group.appendChild(rect);

    let y = addWrappedText(group, node.label, 14, 22, expanded ? 31 : 18, expanded ? 2 : 1, "node-title", 15);
    const idText = svgEl("text", "node-id");
    idText.setAttribute("x", "14");
    idText.setAttribute("y", String(y + 4));
    idText.textContent = node.displayID;
    group.appendChild(idText);
    y += 22;

    if (expanded) {
      y = addWrappedText(
        group,
        node.summary || "No summary",
        14,
        y,
        36,
        3,
        "node-summary",
        14,
      );
      const meta = svgEl("text", "node-meta");
      meta.setAttribute("x", "14");
      meta.setAttribute("y", String(size.height - 18));
      meta.textContent = node.entityKind === "lesson"
        ? `${node.knowledgePointCount} knowledge points / ${node.problemCount} problems`
        : `${node.criterionCount} criteria${node.rollupNodeID ? ` / ${node.rollupNodeID}` : ""}`;
      group.appendChild(meta);
    } else {
      const meta = svgEl("text", "node-meta");
      meta.setAttribute("x", "14");
      meta.setAttribute("y", String(size.height - 14));
      meta.textContent = node.entityKind === "lesson" ? `${node.knowledgePointCount} KP` : `${node.criterionCount} criteria`;
      group.appendChild(meta);
    }

    nodeLayer.appendChild(group);
  }
}

function renderInspector(): void {
  clear(inspector);
  inspector.classList.toggle("is-open", inspectorOpen);
  syncInspectorSize();
  if (!inspectorOpen) {
    return;
  }

  const resizeHandle = el("div", "inspector-resize-handle");
  resizeHandle.setAttribute("role", "separator");
  resizeHandle.setAttribute("aria-label", "Resize details pane");
  resizeHandle.addEventListener("pointerdown", (event) => startInspectorResize(event));

  const closeButton = el("button", "inspector-close", "Close");
  closeButton.type = "button";
  closeButton.addEventListener("click", () => {
    inspectorOpen = false;
    expandedNodes.clear();
    render();
  });
  const inner = el("div", "inspector-inner");
  inspector.append(resizeHandle, closeButton, inner);

  if (selected?.type === "node") {
    const node = graph.nodes.find((item) => item.id === selected?.id);
    if (node) {
      if (node.entityKind === "lesson") {
        renderNodeInspector(inner, node);
      } else {
        renderCapabilityInspector(inner, node);
      }
      return;
    }
  }

  if (selected?.type === "edge") {
    const edge = graph.edges.find((item) => item.id === selected?.id);
    if (edge) {
      renderEdgeInspector(inner, edge);
      return;
    }
  }

  renderCourseInspector(inner);
}

function renderCourseInspector(root: HTMLElement): void {
  const header = el("section");
  header.append(sectionTitle("Course"), heading(graph.title, graph.id));
  root.appendChild(header);

  const fields = fieldList([
    ["Description", graph.description || "None"],
    ["Source", graph.source || "None"],
    [graph.nodeKind === "capability" ? "Capabilities" : "Nodes", String(graph.nodes.length)],
    ["Edges", String(graph.edges.length)],
  ]);
  root.appendChild(fields);
}

function renderNodeInspector(root: HTMLElement, node: GraphNode): void {
  const raw = node.raw as CourseNode;
  const header = el("section");
  header.append(sectionTitle("Node"), heading(node.label, node.displayID));
  root.appendChild(header);

  root.append(
    fieldList([
      ["Summary", node.summary || "None"],
      ["KP", String(node.knowledgePointCount)],
      ["Problems", String(node.problemCount)],
    ]),
  );

  const points = Array.isArray(raw.knowledge_points) ? raw.knowledge_points : [];
  if (points.length > 0) {
    const section = el("section");
    section.appendChild(sectionTitle("Knowledge"));
    const list = el("div", "knowledge-list");
    points.forEach((point, index) => {
      const details = el("details");
      if (index === 0) {
        details.open = true;
      }
      const summary = el("summary", "", firstText(point.title, point.id, `Point ${index + 1}`));
      const body = el("div", "knowledge-body");
      appendParagraph(body, point.exposition);
      const examples = Array.isArray(point.examples) && point.examples.length > 0 ? point.examples : [point.example];
      const cleanExamples = examples.filter((example): example is string => typeof example === "string" && example.trim().length > 0);
      if (cleanExamples.length > 0) {
        const exampleList = el("ol", "example-list");
        for (const example of cleanExamples) {
          exampleList.appendChild(el("li", "", example));
        }
        body.appendChild(exampleList);
      }
      if (Array.isArray(point.questions) && point.questions.length > 0) {
        appendParagraph(body, point.questions.join("\n"));
      }
      if (Array.isArray(point.problems) && point.problems.length > 0) {
        const problemList = el("ol", "problem-list");
        for (const problem of point.problems) {
          const item = el("li");
          const title = firstText(problem.prompt, problem.id, "Problem");
          item.appendChild(el("strong", "", title));
          if (problem.type) {
            item.appendChild(el("span", "problem-type", problem.type));
          }
          appendChoices(item, problem);
          if (problem.rubric) {
            item.appendChild(el("p", "", problem.rubric));
          }
          if (problem.sample_answer) {
            item.appendChild(el("p", "", problem.sample_answer));
          }
          problemList.appendChild(item);
        }
        body.appendChild(problemList);
      }
      details.append(summary, body);
      list.appendChild(details);
    });
    section.appendChild(list);
    root.appendChild(section);
  }

  renderNodeEdges(root, node);

  if (node.tags.length > 0) {
    const section = el("section");
    section.appendChild(sectionTitle("Tags"));
    const chips = el("div", "chips");
    node.tags.forEach((tag) => chips.appendChild(el("span", "chip", tag)));
    section.appendChild(chips);
    root.appendChild(section);
  }
}

function renderCapabilityInspector(root: HTMLElement, node: GraphNode): void {
  const capability = node.raw as CourseCapability;
  const reference = isRecord(capability.ref) ? capability.ref : {};
  const header = el("section");
  header.append(
    sectionTitle(node.entityKind === "external-capability" ? "External capability" : "Capability"),
    heading(node.label, node.displayID),
  );
  root.appendChild(header);

  root.append(
    fieldList([
      ["Description", node.summary || "None"],
      ["Type", firstText(capability.type, node.entityKind === "external-capability" ? "external" : "None")],
      ["Course", firstText(reference.course_id, "None")],
      ["Release", firstText(reference.release_id, "None")],
      ["Rollup node", node.rollupNodeID || "None"],
      ["Criteria", String(node.criterionCount)],
    ]),
  );

  const criteria = Array.isArray(capability.criteria) ? capability.criteria : [];
  if (criteria.length > 0) {
    const section = el("section");
    section.appendChild(sectionTitle("Criteria"));
    const list = el("div", "knowledge-list");
    criteria.forEach((criterion, index) => {
      const details = el("details");
      if (index === 0) {
        details.open = true;
      }
      const summary = el("summary", "", firstText(criterion.title, criterion.id, `Criterion ${index + 1}`));
      const body = el("div", "knowledge-body");
      appendParagraph(body, criterion.description);
      if (typeof criterion.minimum_score === "number") {
        appendParagraph(body, `Minimum score: ${criterion.minimum_score}`);
      }
      details.append(summary, body);
      list.appendChild(details);
    });
    section.appendChild(list);
    root.appendChild(section);
  }

  if (isRecord(capability.evidence_policy)) {
    const section = el("section");
    section.append(sectionTitle("Evidence policy"), fieldList([["Policy", JSON.stringify(capability.evidence_policy, null, 2)]]));
    root.appendChild(section);
  }

  renderNodeEdges(root, node);
}

function renderNodeEdges(root: HTMLElement, node: GraphNode): void {
  const edges = el("section");
  edges.append(
    sectionTitle("Edges"),
    fieldList([
      ["Incoming", edgeList(graph.edges.filter((edge) => edge.to === node.id))],
      ["Outgoing", edgeList(graph.edges.filter((edge) => edge.from === node.id))],
    ]),
  );
  root.appendChild(edges);
}

function renderEdgeInspector(root: HTMLElement, edge: GraphEdge): void {
  const from = graph.nodes.find((node) => node.id === edge.from);
  const to = graph.nodes.find((node) => node.id === edge.to);
  const minimumLevel = isRecord(edge.raw) ? firstText(edge.raw.minimum_level) : "";
  const header = el("section");
  header.append(sectionTitle("Edge"), heading(edge.label, edge.id));
  root.appendChild(header);
  root.append(
    fieldList([
      ["From", from ? `${from.label} (${from.id})` : edge.from],
      ["To", to ? `${to.label} (${to.id})` : edge.to],
      ["Kind", edge.kind],
      ["Minimum level", minimumLevel || "None"],
      ["Weight", edge.weight === undefined ? "None" : String(edge.weight)],
      ["Metadata", edge.raw.metadata ? JSON.stringify(edge.raw.metadata, null, 2) : "None"],
    ]),
  );
}

function startNodeDrag(event: PointerEvent, nodeID: string): void {
  if (event.button !== 0) {
    return;
  }
  event.preventDefault();
  event.stopPropagation();
  rememberPointer(event);
  svg.setPointerCapture(event.pointerId);
  if (tryStartPinch()) {
    return;
  }
  const node = nodeByID(nodeID);
  if (!node) {
    return;
  }
  const point = screenToWorld(event.clientX, event.clientY);
  dragState = {
    type: "node",
    pointerId: event.pointerId,
    nodeID,
    startX: event.clientX,
    startY: event.clientY,
    startWorldX: point.x,
    startWorldY: point.y,
    nodeStartX: node.x,
    nodeStartY: node.y,
    moved: false,
  };
  render();
}

function startEdgeSelection(event: PointerEvent, edgeID: string): void {
  if (event.button !== 0) {
    return;
  }
  event.preventDefault();
  event.stopPropagation();
  rememberPointer(event);
  svg.setPointerCapture(event.pointerId);
  if (tryStartPinch()) {
    return;
  }
  dragState = {
    type: "edge",
    pointerId: event.pointerId,
    edgeID,
    startX: event.clientX,
    startY: event.clientY,
    moved: false,
  };
  render();
}

function finishPointer(event: PointerEvent): void {
  const wasPinching = Boolean(pinchState);
  activePointers.delete(event.pointerId);
  if (wasPinching) {
    pinchState = null;
    dragState = null;
    svg.classList.remove("is-panning");
    releasePointer(event.pointerId);
    render();
    return;
  }

  if (!dragState || dragState.pointerId !== event.pointerId) {
    releasePointer(event.pointerId);
    return;
  }
  if (dragState.type === "node" && !dragState.moved) {
    expandedNodes = new Set([dragState.nodeID]);
    selected = { type: "node", id: dragState.nodeID };
    inspectorOpen = true;
  } else if (dragState.type === "node") {
    selected = { type: "node", id: dragState.nodeID };
  } else if (dragState.type === "edge" && !dragState.moved) {
    expandedNodes.clear();
    selected = { type: "edge", id: dragState.edgeID };
    inspectorOpen = true;
  } else if (dragState.type === "pan" && !dragState.moved) {
    expandedNodes.clear();
    selected = null;
    inspectorOpen = false;
  }
  dragState = null;
  svg.classList.remove("is-panning");
  releasePointer(event.pointerId);
  render();
}

function startInspectorResize(event: PointerEvent): void {
  if (event.button !== 0) {
    return;
  }
  event.preventDefault();
  event.stopPropagation();
  const handle = event.currentTarget;
  if (handle instanceof HTMLElement) {
    handle.setPointerCapture(event.pointerId);
  }
  const rect = inspector.getBoundingClientRect();
  inspectorResizeState = {
    pointerId: event.pointerId,
    mode: isMobileInspector() ? "height" : "width",
    startX: event.clientX,
    startY: event.clientY,
    startWidth: rect.width,
    startHeight: rect.height,
  };
  inspector.classList.add("is-resizing");
}

function updateInspectorResize(event: PointerEvent): void {
  if (!inspectorResizeState || inspectorResizeState.pointerId !== event.pointerId) {
    return;
  }
  event.preventDefault();
  if (inspectorResizeState.mode === "width") {
    const maxWidth = Math.min(820, Math.max(300, window.innerWidth - 24));
    inspectorWidth = clamp(
      inspectorResizeState.startWidth + inspectorResizeState.startX - event.clientX,
      300,
      maxWidth,
    );
  } else {
    const maxHeight = Math.max(220, window.innerHeight - 16);
    inspectorMobileHeight = clamp(
      inspectorResizeState.startHeight + inspectorResizeState.startY - event.clientY,
      190,
      maxHeight,
    );
  }
  syncInspectorSize();
}

function finishInspectorResize(event: PointerEvent): void {
  if (!inspectorResizeState || inspectorResizeState.pointerId !== event.pointerId) {
    return;
  }
  const handle = event.target;
  if (handle instanceof HTMLElement && handle.hasPointerCapture(event.pointerId)) {
    handle.releasePointerCapture(event.pointerId);
  }
  inspectorResizeState = null;
  inspector.classList.remove("is-resizing");
}

function rememberPointer(event: PointerEvent): void {
  activePointers.set(event.pointerId, { x: event.clientX, y: event.clientY, pointerType: event.pointerType });
}

function updatePointer(event: PointerEvent): void {
  const pointer = activePointers.get(event.pointerId);
  if (pointer) {
    activePointers.set(event.pointerId, { ...pointer, x: event.clientX, y: event.clientY });
  }
}

function tryStartPinch(): boolean {
  const touchPointers = [...activePointers.entries()].filter(([, pointer]) => pointer.pointerType === "touch");
  if (touchPointers.length !== 2) {
    return false;
  }
  const first = touchPointers[0];
  const second = touchPointers[1];
  const center = pointerCenter(first[1], second[1]);
  pinchState = {
    pointerIds: [first[0], second[0]],
    startDistance: pointerDistance(first[1], second[1]),
    startScale: transform.scale,
    worldCenter: screenToWorld(center.x, center.y),
  };
  dragState = null;
  svg.classList.remove("is-panning");
  return true;
}

function updatePinch(): void {
  if (!pinchState) {
    return;
  }
  const first = activePointers.get(pinchState.pointerIds[0]);
  const second = activePointers.get(pinchState.pointerIds[1]);
  if (!first || !second) {
    return;
  }
  const distance = pointerDistance(first, second);
  const center = pointerCenter(first, second);
  const nextScale = clamp(
    pinchState.startScale * (distance / Math.max(1, pinchState.startDistance)),
    0.12,
    3.5,
  );
  const rect = svg.getBoundingClientRect();
  transform = {
    scale: nextScale,
    x: center.x - rect.left - pinchState.worldCenter.x * nextScale,
    y: center.y - rect.top - pinchState.worldCenter.y * nextScale,
  };
  render();
}

function pointerDistance(first: PointerPoint, second: PointerPoint): number {
  return Math.hypot(second.x - first.x, second.y - first.y);
}

function pointerCenter(first: PointerPoint, second: PointerPoint): { x: number; y: number } {
  return {
    x: (first.x + second.x) / 2,
    y: (first.y + second.y) / 2,
  };
}

function releasePointer(pointerId: number): void {
  if (svg.hasPointerCapture(pointerId)) {
    svg.releasePointerCapture(pointerId);
  }
}

function fitToView(): void {
  const rect = svg.getBoundingClientRect();
  if (rect.width < 1 || rect.height < 1 || layoutNodes.length === 0) {
    return;
  }
  const bounds = graphBounds();
  const padding = 96;
  const width = Math.max(1, bounds.maxX - bounds.minX);
  const height = Math.max(1, bounds.maxY - bounds.minY);
  const scale = clamp(Math.min((rect.width - 40) / (width + padding), (rect.height - 40) / (height + padding)), 0.16, 1.35);
  transform = {
    scale,
    x: rect.width / 2 - ((bounds.minX + bounds.maxX) / 2) * scale,
    y: rect.height / 2 - ((bounds.minY + bounds.maxY) / 2) * scale,
  };
  render();
}

function centerOnNode(nodeID: string): void {
  const node = nodeByID(nodeID);
  if (!node) {
    return;
  }
  centerOnWorldPoint(node.x, node.y);
}

function centerOnEdge(edgeID: string): void {
  const edge = graph.edges.find((candidate) => candidate.id === edgeID);
  const from = edge ? nodeByID(edge.from) : undefined;
  const to = edge ? nodeByID(edge.to) : undefined;
  if (!from || !to) {
    return;
  }
  centerOnWorldPoint((from.x + to.x) / 2, (from.y + to.y) / 2);
}

function centerOnWorldPoint(x: number, y: number): void {
  const rect = svg.getBoundingClientRect();
  const scale = clamp(Math.max(transform.scale, 0.72), 0.12, 1.35);
  transform = {
    scale,
    x: rect.width / 2 - x * scale,
    y: rect.height / 2 - y * scale,
  };
  render();
}

function graphBounds() {
  let minX = Number.POSITIVE_INFINITY;
  let minY = Number.POSITIVE_INFINITY;
  let maxX = Number.NEGATIVE_INFINITY;
  let maxY = Number.NEGATIVE_INFINITY;
  for (const node of layoutNodes) {
    const size = getNodeSize(expandedNodes.has(node.id));
    minX = Math.min(minX, node.x - size.width / 2);
    minY = Math.min(minY, node.y - size.height / 2);
    maxX = Math.max(maxX, node.x + size.width / 2);
    maxY = Math.max(maxY, node.y + size.height / 2);
  }
  return { minX, minY, maxX, maxY };
}

function edgeGeometry(edge: GraphEdge) {
  const from = nodeByID(edge.from);
  const to = nodeByID(edge.to);
  if (!from || !to) {
    return null;
  }
  if (from.id === to.id) {
    const size = getNodeSize(expandedNodes.has(from.id));
    const x = from.x + size.width / 2;
    const y = from.y - size.height / 4;
    return {
      path: `M ${x} ${y} C ${x + 80} ${y - 80}, ${x + 80} ${y + 80}, ${x} ${y + 42}`,
      labelX: x + 76,
      labelY: y,
    };
  }

  const fromPoint = rectIntersection(from, to, getNodeSize(expandedNodes.has(from.id)));
  const toPoint = rectIntersection(to, from, getNodeSize(expandedNodes.has(to.id)));
  const dx = toPoint.x - fromPoint.x;
  const dy = toPoint.y - fromPoint.y;
  const distance = Math.sqrt(dx * dx + dy * dy) || 1;
  const curve = edge.kind === "association" ? 0 : edgeCurve(edge.id) * Math.min(46, distance * 0.18);
  const normalX = -dy / distance;
  const normalY = dx / distance;
  const tangentX = dx / distance;
  const tangentY = dy / distance;
  const midX = (fromPoint.x + toPoint.x) / 2 + normalX * curve;
  const midY = (fromPoint.y + toPoint.y) / 2 + normalY * curve;
  const labelOffset = edgeLabelOffset(edge.id);

  return {
    path: `M ${fromPoint.x} ${fromPoint.y} Q ${midX} ${midY} ${toPoint.x} ${toPoint.y}`,
    labelX: midX + normalX * labelOffset.perpendicular + tangentX * labelOffset.along,
    labelY: midY + normalY * labelOffset.perpendicular + tangentY * labelOffset.along,
  };
}

function rectIntersection(from: LayoutNode, to: LayoutNode, size: { width: number; height: number }) {
  const dx = to.x - from.x;
  const dy = to.y - from.y;
  const halfWidth = size.width / 2;
  const halfHeight = size.height / 2;
  const scale = Math.min(
    Math.abs(dx) > 0.001 ? halfWidth / Math.abs(dx) : Number.POSITIVE_INFINITY,
    Math.abs(dy) > 0.001 ? halfHeight / Math.abs(dy) : Number.POSITIVE_INFINITY,
  );
  const safeScale = Number.isFinite(scale) ? scale : 0;
  return {
    x: from.x + dx * safeScale,
    y: from.y + dy * safeScale,
  };
}

function addWrappedText(
  parent: SVGElement,
  text: string,
  x: number,
  y: number,
  maxChars: number,
  maxLines: number,
  className: string,
  lineHeight: number,
): number {
  const element = svgEl("text", className);
  element.setAttribute("x", String(x));
  element.setAttribute("y", String(y));
  const lines = wrapText(text, maxChars, maxLines);
  lines.forEach((line, index) => {
    const tspan = svgEl("tspan");
    tspan.setAttribute("x", String(x));
    tspan.setAttribute("dy", index === 0 ? "0" : String(lineHeight));
    tspan.textContent = line;
    element.appendChild(tspan);
  });
  parent.appendChild(element);
  return y + lineHeight * lines.length;
}

function wrapText(text: string, maxChars: number, maxLines: number): string[] {
  const words = text.trim().split(/\s+/).filter(Boolean);
  if (words.length === 0) {
    return [""];
  }
  const lines: string[] = [];
  let current = "";
  for (const word of words) {
    const candidate = current ? `${current} ${word}` : word;
    if (candidate.length <= maxChars) {
      current = candidate;
      continue;
    }
    if (current) {
      lines.push(current);
    }
    current = word.length > maxChars ? `${word.slice(0, maxChars - 3)}...` : word;
    if (lines.length === maxLines) {
      break;
    }
  }
  if (current && lines.length < maxLines) {
    lines.push(current);
  }
  if (lines.length > maxLines) {
    lines.length = maxLines;
  }
  if (words.join(" ").length > lines.join(" ").length && lines.length > 0) {
    lines[lines.length - 1] = truncate(lines[lines.length - 1], maxChars);
  }
  return lines;
}

function sectionTitle(text: string): HTMLElement {
  return el("h3", "section-title", text);
}

function heading(title: string, subtitle: string): HTMLElement {
  const wrapper = el("div");
  wrapper.append(el("h2", "entity-title", title));
  wrapper.append(el("p", "entity-subtitle", subtitle));
  return wrapper;
}

function fieldList(items: Array<[string, string]>): HTMLElement {
  const list = el("dl", "field-list");
  for (const [name, value] of items) {
    const row = el("div", "field");
    row.append(el("dt", "", name), el("dd", "", value));
    list.appendChild(row);
  }
  return list;
}

function appendParagraph(root: HTMLElement, value: unknown): void {
  if (typeof value !== "string" || !value.trim()) {
    return;
  }
  const paragraph = el("p");
  paragraph.textContent = value;
  root.appendChild(paragraph);
}

function appendChoices(root: HTMLElement, problem: { choices?: unknown; correct_answer?: unknown }): void {
  if (!Array.isArray(problem.choices) || problem.choices.length === 0) {
    return;
  }
  const correctAnswer = typeof problem.correct_answer === "string" ? problem.correct_answer.trim() : "";
  const list = el("ol", "choice-list");
  for (const choice of problem.choices) {
    if (typeof choice !== "object" || choice === null) {
      continue;
    }
    const id = firstText((choice as { id?: unknown }).id);
    const text = firstText((choice as { text?: unknown }).text);
    const item = el("li", id && id === correctAnswer ? "choice is-correct" : "choice");
    if (id) {
      item.appendChild(el("span", "choice-id", id));
    }
    item.appendChild(el("span", "choice-text", text || "Untitled choice"));
    list.appendChild(item);
  }
  if (list.childElementCount === 0) {
    return;
  }
  root.appendChild(list);
  if (correctAnswer) {
    const answer = el("p", "answer-line");
    answer.textContent = `Answer: ${correctAnswer}`;
    root.appendChild(answer);
  }
}

function edgeList(edges: GraphEdge[]): string {
  if (edges.length === 0) {
    return "None";
  }
  return edges.map((edge) => `${edge.label}: ${edge.from} -> ${edge.to}`).join("\n");
}

function showStatus(message: string, kind: "info" | "error" = "info"): void {
  window.clearTimeout(statusTimer);
  statusElement.textContent = message;
  statusElement.hidden = false;
  statusElement.classList.toggle("error", kind === "error");
  statusTimer = window.setTimeout(() => {
    statusElement.hidden = true;
  }, kind === "error" ? 6500 : 2800);
}

function screenToWorld(clientX: number, clientY: number) {
  const rect = svg.getBoundingClientRect();
  return {
    x: (clientX - rect.left - transform.x) / transform.scale,
    y: (clientY - rect.top - transform.y) / transform.scale,
  };
}

function syncInspectorSize(): void {
  inspector.style.setProperty("--inspector-width", `${Math.round(inspectorWidth)}px`);
  inspector.style.setProperty("--inspector-mobile-height", `${Math.round(inspectorMobileHeight)}px`);
}

function isMobileInspector(): boolean {
  return window.matchMedia("(max-width: 720px)").matches;
}

function nodeByID(id: string): LayoutNode | undefined {
  return layoutNodes.find((node) => node.id === id);
}

function edgeCurve(id: string): number {
  let hash = 0;
  for (let i = 0; i < id.length; i += 1) {
    hash = (hash * 31 + id.charCodeAt(i)) | 0;
  }
  return hash % 2 === 0 ? 1 : -1;
}

function edgeLabelOffset(id: string): { perpendicular: number; along: number } {
  let hash = 0;
  for (let i = 0; i < id.length; i += 1) {
    hash = (hash * 33 + id.charCodeAt(i)) >>> 0;
  }
  return {
    perpendicular: ((hash % 5) - 2) * 12,
    along: (((Math.floor(hash / 5) % 5) - 2) * 16),
  };
}

function firstText(...values: unknown[]): string {
  for (const value of values) {
    if (typeof value === "string" && value.trim()) {
      return value.trim();
    }
  }
  return "";
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function truncate(text: string, maxLength: number): string {
  if (text.length <= maxLength) {
    return text;
  }
  return `${text.slice(0, Math.max(0, maxLength - 3))}...`;
}

function formatBytes(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes < 0) {
    return "";
  }
  if (bytes < 1024) {
    return `${bytes} B`;
  }
  const units = ["KB", "MB", "GB"];
  let value = bytes / 1024;
  for (const unit of units) {
    if (value < 1024) {
      return `${value.toFixed(value < 10 ? 1 : 0)} ${unit}`;
    }
    value /= 1024;
  }
  return `${value.toFixed(1)} TB`;
}

function clamp(value: number, min: number, max: number): number {
  return Math.max(min, Math.min(max, value));
}

function kindClass(kind: string): string {
  return ["prerequisite", "association", "encompassing"].includes(kind) ? kind : "edge";
}

function edgeKindClass(kind: string): string {
  return `edge-${kindClass(kind)}`;
}

function markerKind(kind: string): string {
  return kind === "prerequisite" || kind === "encompassing" ? kind : "edge";
}
