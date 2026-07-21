#!/usr/bin/env python3
"""Generate and attach high-priority acquisition visuals for canonical courses.

The script is deliberately deterministic and dependency-free.  Each visual is
specified as a concrete instructional relationship, rendered as accessible SVG,
declared in the matching course graph, attached to the first worked example of
the target knowledge point, and named in that example's learner action.

Run from the repository root:

    python3 skills/course-graph-builder/scripts/generate_acquisition_visuals.py

Use ``--assets-only`` to regenerate SVG files without rewriting course JSON.
"""

from __future__ import annotations

import argparse
import json
import math
import textwrap
from dataclasses import dataclass, field
from html import escape
from pathlib import Path
from typing import Any, Iterable


REPO = Path(__file__).resolve().parents[3]

COURSES = {
    "aris-study": REPO / "course-graphs/aris-study/aris-study-theory-and-practice-sol-u-v0.json",
    "latin": REPO / "course-graphs/dooge-latin-for-beginners/skill-generated-sol-u-v0.json",
    "llvm": REPO / "course-graphs/llvm-kaleidoscope/llvm-kaleidoscope-sol-u-v0.json",
    "algebra": REPO / "course-graphs/math/boyden-first-book-algebra-notation-sol-u-v0.json",
    "tiny": REPO / "course-graphs/the-super-tiny-compiler/the-super-tiny-compiler-sol-u-v0.json",
    "tmaw": REPO / "course-graphs/tmaw/skill-generated-sol-u-v0.json",
    "postgresql": REPO / "course-graphs/postgresql-tutorial/postgresql-tutorial-sol-u-v0.json",
}

PAPER = "#f8f6ef"
PANEL = "#ffffff"
INK = "#15211f"
MUTED = "#50615d"
RULE = "#aab8b3"
TEAL = "#0f766e"
TEAL_LIGHT = "#ccfbf1"
BLUE = "#2563eb"
BLUE_LIGHT = "#dbeafe"
GOLD = "#b45309"
GOLD_LIGHT = "#fef3c7"
RED = "#b91c1c"
RED_LIGHT = "#fee2e2"
SLATE_LIGHT = "#e2e8f0"


@dataclass(frozen=True)
class Visual:
    course: str
    node: str
    asset_id: str
    title: str
    subtitle: str
    caption: str
    alt: str
    lead: str
    kind: str
    data: dict[str, Any]
    kp_index: int = 0
    role: str = "worked visual"
    filename: str | None = None

    @property
    def output_name(self) -> str:
        return self.filename or f"{self.asset_id}.svg"


def V(
    course: str,
    node: str,
    asset_id: str,
    title: str,
    subtitle: str,
    caption: str,
    alt: str,
    lead: str,
    kind: str,
    **data: Any,
) -> Visual:
    return Visual(course, node, asset_id, title, subtitle, caption, alt, lead, kind, data)


def wrap_lines(text: str, width: int) -> list[str]:
    return textwrap.wrap(text, width=width, break_long_words=False, break_on_hyphens=False) or [""]


@dataclass(frozen=True)
class Bounds:
    left: float
    top: float
    right: float
    bottom: float

    def padded(self, amount: float) -> "Bounds":
        return Bounds(self.left - amount, self.top - amount, self.right + amount, self.bottom + amount)

    def intersects(self, other: "Bounds", padding: float = 0) -> bool:
        left = self.padded(padding)
        return not (
            left.right <= other.left
            or left.left >= other.right
            or left.bottom <= other.top
            or left.top >= other.bottom
        )


TEXT_METRICS = {
    "label": (9.8, 18),
    "small": (8.2, 15),
    "tiny": (7.1, 13),
    "code": (9.7, 16),
    "value": (9.8, 18),
}


def text_bounds(
    x: float,
    y: float,
    lines: list[str],
    *,
    css: str,
    anchor: str = "middle",
    line_height: int = 22,
    padding_x: float = 0,
    padding_y: float = 0,
) -> Bounds:
    char_width, font_size = TEXT_METRICS[css]
    rendered_width = max((len(line) for line in lines), default=0) * char_width
    if anchor == "middle":
        left = x - rendered_width / 2
    elif anchor == "end":
        left = x - rendered_width
    else:
        left = x
    top = y - font_size
    bottom = y + max(0, len(lines) - 1) * line_height + 4
    return Bounds(left - padding_x, top - padding_y, left + rendered_width + padding_x, bottom + padding_y)


def text_block(
    x: float,
    y: float,
    text: str,
    *,
    width: int = 24,
    css: str = "label",
    anchor: str = "middle",
    line_height: int = 22,
) -> str:
    lines = wrap_lines(text, width)
    spans = []
    for index, line in enumerate(lines):
        dy = 0 if index == 0 else line_height
        spans.append(f'<tspan x="{x:.1f}" dy="{dy}">{escape(line)}</tspan>')
    return f'<text class="{css}" x="{x:.1f}" y="{y:.1f}" text-anchor="{anchor}">{"".join(spans)}</text>'


def label_block(x: float, y: float, text: str, *, width: int = 18) -> tuple[str, Bounds]:
    lines = wrap_lines(text, width)
    bounds = text_bounds(x, y, lines, css="tiny", line_height=17, padding_x=6, padding_y=4)
    background = (
        f'<rect x="{bounds.left:.1f}" y="{bounds.top:.1f}" width="{bounds.right - bounds.left:.1f}" '
        f'height="{bounds.bottom - bounds.top:.1f}" rx="4" fill="{PAPER}"/>'
    )
    return background + text_block(x, y, text, width=width, css="tiny", line_height=17), bounds


def document(visual: Visual, body: str, *, width: int = 1200, height: int = 700) -> str:
    footer_y = height - 50
    caption_y = height - 23
    return f'''<svg xmlns="http://www.w3.org/2000/svg" width="{width}" height="{height}" viewBox="0 0 {width} {height}" role="img" aria-labelledby="title desc">
  <title id="title">{escape(visual.title)}</title>
  <desc id="desc">{escape(visual.alt)}</desc>
  <defs>
    <marker id="arrow" markerWidth="12" markerHeight="12" refX="10" refY="6" orient="auto" markerUnits="strokeWidth"><path d="M0,0 L12,6 L0,12 z" fill="{INK}"/></marker>
    <pattern id="hatch" width="10" height="10" patternUnits="userSpaceOnUse" patternTransform="rotate(45)"><line x1="0" y1="0" x2="0" y2="10" stroke="{RULE}" stroke-width="3"/></pattern>
  </defs>
  <rect width="{width}" height="{height}" fill="{PAPER}"/>
  <style>
    text {{ font-family: "DejaVu Sans", Arial, sans-serif; fill: {INK}; }}
    .title {{ font-size: 31px; font-weight: 700; }}
    .subtitle {{ font-size: 17px; fill: {MUTED}; }}
    .label {{ font-size: 18px; font-weight: 650; }}
    .small {{ font-size: 15px; fill: {MUTED}; }}
    .tiny {{ font-size: 13px; fill: {MUTED}; }}
    .code {{ font-family: "DejaVu Sans Mono", monospace; font-size: 16px; }}
    .value {{ font-size: 18px; font-weight: 750; }}
  </style>
  <text class="title" x="52" y="52">{escape(visual.title)}</text>
  <text class="subtitle" x="52" y="82">{escape(visual.subtitle)}</text>
  {body}
  <line x1="52" y1="{footer_y}" x2="{width - 52}" y2="{footer_y}" stroke="{RULE}"/>
  <text class="tiny" x="52" y="{caption_y}">{escape(visual.caption)}</text>
</svg>
'''


def arrow(x1: float, y1: float, x2: float, y2: float, label: str = "") -> str:
    label_svg = ""
    if label:
        label_svg = text_block((x1 + x2) / 2, (y1 + y2) / 2 - 10, label, width=18, css="tiny")
    return f'<line x1="{x1:.1f}" y1="{y1:.1f}" x2="{x2:.1f}" y2="{y2:.1f}" stroke="{INK}" stroke-width="3" marker-end="url(#arrow)"/>{label_svg}'


def card(x: float, y: float, width: float, height: float, label: str, *, state: str = "plain", note: str = "", mono: bool = False) -> str:
    palette = {
        "plain": (PANEL, INK),
        "mastered": (TEAL_LIGHT, TEAL),
        "frontier": (GOLD_LIGHT, GOLD),
        "blocked": (SLATE_LIGHT, MUTED),
        "danger": (RED_LIGHT, RED),
        "blue": (BLUE_LIGHT, BLUE),
    }
    fill, stroke = palette.get(state, palette["plain"])
    label_width = max(12, int(width / 12))
    note_width = max(15, int(width / 10))
    label_lines = wrap_lines(label, label_width)
    note_lines = wrap_lines(note, note_width) if note else []
    label_line_height = 22
    note_line_height = 17
    label_height = len(label_lines) * label_line_height
    note_height = len(note_lines) * note_line_height
    content_height = label_height + (9 + note_height if note_lines else 0)
    if content_height > height - 20:
        raise ValueError(f"card text does not fit {width:.0f}x{height:.0f}: {label!r} / {note!r}")
    content_top = y + (height - content_height) / 2
    start_y = content_top + 17
    body = [f'<rect x="{x:.1f}" y="{y:.1f}" width="{width:.1f}" height="{height:.1f}" rx="14" fill="{fill}" stroke="{stroke}" stroke-width="2"/>']
    css = "code" if mono else "label"
    body.append(text_block(x + width / 2, start_y, label, width=label_width, css=css, line_height=label_line_height))
    if note_lines:
        note_y = start_y + (len(label_lines) - 1) * label_line_height + 9 + 13
        body.append(text_block(x + width / 2, note_y, note, width=note_width, css="tiny", line_height=note_line_height))
    return "".join(body)


def render_flow(visual: Visual) -> str:
    items: list[Any] = visual.data["items"]
    rows = 1 if len(items) <= 5 else 2
    per_row = math.ceil(len(items) / rows)
    gap = 34
    left, right = 56, 1144
    box_w = (right - left - gap * (per_row - 1)) / per_row
    box_h = 150 if rows == 1 else 132
    ys = [245] if rows == 1 else [178, 414]
    parts: list[str] = []
    coords: list[tuple[float, float, float, float]] = []
    card_bounds: list[Bounds] = []
    for index, raw in enumerate(items):
        item = raw if isinstance(raw, dict) else {"label": str(raw)}
        row, column = divmod(index, per_row)
        x = left + column * (box_w + gap)
        y = ys[row]
        coords.append((x, y, box_w, box_h))
        card_bounds.append(Bounds(x, y, x + box_w, y + box_h))
        parts.append(card(x, y, box_w, box_h, item["label"], state=item.get("state", "plain"), note=item.get("note", ""), mono=item.get("mono", False)))
    label_bounds: list[Bounds] = []
    for index in range(len(coords) - 1):
        x, y, w, h = coords[index]
        nx, ny, nw, nh = coords[index + 1]
        label = visual.data.get("edge_labels", [""] * len(coords))[index] if index < len(visual.data.get("edge_labels", [])) else ""
        if abs(y - ny) < 5:
            parts.append(arrow(x + w + 5, y + h / 2, nx - 8, ny + nh / 2))
            if label:
                label_svg, bounds = label_block((x + w + nx) / 2, y - 23, label)
                if any(bounds.intersects(candidate, 3) for candidate in card_bounds + label_bounds):
                    raise ValueError(f"{visual.asset_id}: flow edge label {label!r} has no reserved lane")
                parts.append(label_svg)
                label_bounds.append(bounds)
        else:
            x1, y1, x2, y2 = x + w / 2, y + h + 5, nx + nw / 2, ny - 8
            parts.append(arrow(x1, y1, x2, y2))
            if label:
                dx, dy = x2 - x1, y2 - y1
                length = math.hypot(dx, dy) or 1
                normal = (-dy / length, dx / length)
                midpoint = ((x1 + x2) / 2, (y1 + y2) / 2)
                placed = None
                for offset in (0, 22, -22, 40, -40):
                    label_svg, bounds = label_block(midpoint[0] + normal[0] * offset, midpoint[1] + normal[1] * offset, label)
                    if not any(bounds.intersects(candidate, 3) for candidate in card_bounds + label_bounds):
                        placed = (label_svg, bounds)
                        break
                if placed is None:
                    raise ValueError(f"{visual.asset_id}: flow transition label {label!r} collides with content")
                parts.append(placed[0])
                label_bounds.append(placed[1])
    if visual.data.get("callout"):
        parts.append(text_block(600, 592, visual.data["callout"], width=95, css="small"))
    return document(visual, "\n  ".join(parts))


def render_panels(visual: Visual) -> str:
    panels: list[dict[str, Any]] = visual.data["panels"]
    gap = 24
    left, right = 52, 1148
    width = (right - left - gap * (len(panels) - 1)) / len(panels)
    parts = []
    for index, panel in enumerate(panels):
        x = left + index * (width + gap)
        state = panel.get("state", "plain")
        fill, stroke = {
            "plain": (PANEL, RULE), "good": (TEAL_LIGHT, TEAL), "warn": (GOLD_LIGHT, GOLD),
            "bad": (RED_LIGHT, RED), "blue": (BLUE_LIGHT, BLUE),
        }.get(state, (PANEL, RULE))
        parts.append(f'<rect x="{x:.1f}" y="145" width="{width:.1f}" height="440" rx="16" fill="{fill}" stroke="{stroke}" stroke-width="2"/>')
        parts.append(text_block(x + width / 2, 190, panel["title"], width=max(14, int(width / 12)), css="label"))
        y = 248
        for line in panel.get("lines", []):
            wrapped = wrap_lines(line, max(18, int(width / 11)))
            parts.append(f'<circle cx="{x + 28:.1f}" cy="{y - 5:.1f}" r="5" fill="{stroke}"/>')
            for line_index, wrapped_line in enumerate(wrapped):
                parts.append(f'<text class="small" x="{x + 44:.1f}" y="{y + line_index * 21:.1f}">{escape(wrapped_line)}</text>')
            y += max(48, len(wrapped) * 21 + 18)
    return document(visual, "\n  ".join(parts))


def _graph_node_geometry(node: dict[str, Any]) -> dict[str, Any]:
    # A note is part of its owning node. Rendering it below a circle made notes
    # collide with connectors and neighboring callouts in dense diagrams.
    shape = node.get("shape", "box" if node.get("note") else "circle")
    x, y = float(node["x"]), float(node["y"])
    if shape == "box":
        width = float(node.get("w", 190))
        label_width = max(12, int(width / 12))
        note_width = max(15, int(width / 10))
        label_lines = wrap_lines(node["label"], label_width)
        note_lines = wrap_lines(node.get("note", ""), note_width) if node.get("note") else []
        content_height = len(label_lines) * 22 + (9 + len(note_lines) * 17 if note_lines else 0)
        height = max(float(node.get("h", 82)), content_height + 24)
        bounds = Bounds(x - width / 2, y - height / 2, x + width / 2, y + height / 2)
        return {**node, "shape": shape, "x": x, "y": y, "w": width, "h": height, "bounds": bounds}
    radius = float(node.get("r", 48))
    return {**node, "shape": shape, "x": x, "y": y, "r": radius, "bounds": Bounds(x - radius, y - radius, x + radius, y + radius)}


def _boundary_point(node: dict[str, Any], toward: dict[str, Any]) -> tuple[float, float]:
    dx, dy = toward["x"] - node["x"], toward["y"] - node["y"]
    length = math.hypot(dx, dy) or 1
    if node["shape"] == "circle":
        scale = node["r"] / length
    else:
        candidates = []
        if dx:
            candidates.append((node["w"] / 2) / abs(dx))
        if dy:
            candidates.append((node["h"] / 2) / abs(dy))
        scale = min(candidates) if candidates else 0
    return node["x"] + dx * scale, node["y"] + dy * scale


def _segment_intersects_bounds(start: tuple[float, float], end: tuple[float, float], bounds: Bounds) -> bool:
    # Liang-Barsky clipping: any surviving interval means the segment enters
    # this unrelated node's padded rectangle.
    x1, y1 = start
    x2, y2 = end
    dx, dy = x2 - x1, y2 - y1
    p = (-dx, dx, -dy, dy)
    q = (x1 - bounds.left, bounds.right - x1, y1 - bounds.top, bounds.bottom - y1)
    lower, upper = 0.0, 1.0
    for denominator, numerator in zip(p, q):
        if denominator == 0:
            if numerator < 0:
                return False
            continue
        ratio = numerator / denominator
        if denominator < 0:
            lower = max(lower, ratio)
        else:
            upper = min(upper, ratio)
        if lower > upper:
            return False
    return True


def _poly_arrow(points: list[tuple[float, float]]) -> str:
    path = " ".join(
        ("M" if index == 0 else "L") + f" {x:.1f} {y:.1f}"
        for index, (x, y) in enumerate(points)
    )
    return f'<path d="{path}" fill="none" stroke="{INK}" stroke-width="3" stroke-linejoin="round" marker-end="url(#arrow)"/>'


def _route_graph_edge(
    source: dict[str, Any],
    target: dict[str, Any],
    nodes: list[dict[str, Any]],
) -> list[tuple[float, float]]:
    unrelated = [node for node in nodes if node["id"] not in {source["id"], target["id"]}]

    def finish(waypoints: list[tuple[float, float]]) -> list[tuple[float, float]]:
        if waypoints:
            first = {"x": waypoints[0][0], "y": waypoints[0][1]}
            last = {"x": waypoints[-1][0], "y": waypoints[-1][1]}
        else:
            first = target
            last = source
        start = _boundary_point(source, first)
        end = _boundary_point(target, last)
        points = [start, *waypoints, end]
        first_length = math.hypot(points[1][0] - points[0][0], points[1][1] - points[0][1]) or 1
        last_length = math.hypot(points[-1][0] - points[-2][0], points[-1][1] - points[-2][1]) or 1
        points[0] = (
            points[0][0] + (points[1][0] - points[0][0]) / first_length * 4,
            points[0][1] + (points[1][1] - points[0][1]) / first_length * 4,
        )
        points[-1] = (
            points[-1][0] - (points[-1][0] - points[-2][0]) / last_length * 10,
            points[-1][1] - (points[-1][1] - points[-2][1]) / last_length * 10,
        )
        return points

    def clear(points: list[tuple[float, float]]) -> bool:
        return all(
            not _segment_intersects_bounds(start, end, node["bounds"].padded(6))
            for start, end in zip(points, points[1:])
            for node in unrelated
        )

    direct = finish([])
    if clear(direct):
        return direct

    all_bounds = [node["bounds"] for node in nodes]
    x_corridors = [min(bound.left for bound in all_bounds) - 30, max(bound.right for bound in all_bounds) + 30]
    y_corridors = [min(bound.top for bound in all_bounds) - 30, max(bound.bottom for bound in all_bounds) + 30]
    candidates: list[list[tuple[float, float]]] = []
    for corridor in x_corridors:
        if 28 <= corridor <= 1172:
            candidates.append(finish([(corridor, source["y"]), (corridor, target["y"])]))
    for corridor in y_corridors:
        if 108 <= corridor:
            candidates.append(finish([(source["x"], corridor), (target["x"], corridor)]))
    candidates = [points for points in candidates if clear(points)]
    if not candidates:
        raise ValueError(f"cannot route edge {source['id']} → {target['id']} without crossing a node")
    return min(
        candidates,
        key=lambda points: sum(math.hypot(b[0] - a[0], b[1] - a[1]) for a, b in zip(points, points[1:])),
    )


def _graph_node_svg(node: dict[str, Any]) -> str:
    state = node.get("state", "plain")
    fill, stroke = {
        "plain": (PANEL, INK), "mastered": (TEAL_LIGHT, TEAL), "frontier": (GOLD_LIGHT, GOLD),
        "blocked": (SLATE_LIGHT, MUTED), "danger": (RED_LIGHT, RED), "blue": (BLUE_LIGHT, BLUE),
    }.get(state, (PANEL, INK))
    css = "code" if node.get("mono") else "label"
    if node["shape"] == "circle":
        radius = node["r"]
        lines = wrap_lines(node["label"], max(8, int(radius / 5)))
        label_y = node["y"] - (len(lines) - 1) * 11
        return (
            f'<circle cx="{node["x"]}" cy="{node["y"]}" r="{radius}" fill="{fill}" stroke="{stroke}" stroke-width="3"/>'
            + text_block(node["x"], label_y, node["label"], width=max(8, int(radius / 5)), css=css)
        )
    width, height = node["w"], node["h"]
    label_width = max(12, int(width / 12))
    note_width = max(15, int(width / 10))
    label_lines = wrap_lines(node["label"], label_width)
    note_lines = wrap_lines(node.get("note", ""), note_width) if node.get("note") else []
    content_height = len(label_lines) * 22 + (9 + len(note_lines) * 17 if note_lines else 0)
    content_top = node["y"] - content_height / 2
    label_y = content_top + 17
    parts = [
        f'<rect x="{node["x"] - width / 2:.1f}" y="{node["y"] - height / 2:.1f}" width="{width:.1f}" height="{height:.1f}" rx="14" fill="{fill}" stroke="{stroke}" stroke-width="3"/>',
        text_block(node["x"], label_y, node["label"], width=label_width, css=css),
    ]
    if note_lines:
        note_y = label_y + (len(label_lines) - 1) * 22 + 9 + 13
        parts.append(text_block(node["x"], note_y, node["note"], width=note_width, css="tiny", line_height=17))
    return "".join(parts)


def render_graph(visual: Visual) -> str:
    nodes = [_graph_node_geometry(node) for node in visual.data["nodes"]]
    node_map = {node["id"]: node for node in nodes}
    for index, node in enumerate(nodes):
        for other in nodes[index + 1:]:
            if node["bounds"].intersects(other["bounds"], 8):
                raise ValueError(f"{visual.asset_id}: nodes {node['id']!r} and {other['id']!r} overlap")

    edge_parts: list[str] = []
    label_parts: list[str] = []
    placed_labels: list[Bounds] = []
    routed_points: list[tuple[float, float]] = []
    for edge in visual.data.get("edges", []):
        source, target = node_map[edge[0]], node_map[edge[1]]
        try:
            points = _route_graph_edge(source, target, nodes)
        except ValueError as exc:
            raise ValueError(f"{visual.asset_id}: {exc}") from exc
        routed_points.extend(points)
        edge_parts.append(_poly_arrow(points))

        label = edge[2] if len(edge) > 2 else ""
        if label:
            placed = None
            segments = sorted(
                zip(points, points[1:]),
                key=lambda segment: math.hypot(segment[1][0] - segment[0][0], segment[1][1] - segment[0][1]),
                reverse=True,
            )
            for start, end in segments:
                dx, dy = end[0] - start[0], end[1] - start[1]
                length = math.hypot(dx, dy) or 1
                unit = (dx / length, dy / length)
                normal = (-unit[1], unit[0])
                midpoint = ((start[0] + end[0]) / 2, (start[1] + end[1]) / 2)
                for offset in (0, 18, -18, 34, -34, 52, -52, 70, -70, 88, -88):
                    label_svg, bounds = label_block(midpoint[0] + normal[0] * offset, midpoint[1] + normal[1] * offset + 5, label)
                    if bounds.left < 36 or bounds.right > 1164 or bounds.top < 96:
                        continue
                    if any(bounds.intersects(node["bounds"], 4) for node in nodes):
                        continue
                    if any(bounds.intersects(existing, 4) for existing in placed_labels):
                        continue
                    placed = (label_svg, bounds)
                    break
                if placed is not None:
                    break
            if placed is None:
                raise ValueError(f"{visual.asset_id}: edge label {label!r} collides with graph content")
            label_parts.append(placed[0])
            placed_labels.append(placed[1])

    parts = [*edge_parts, *label_parts, *(_graph_node_svg(node) for node in nodes)]
    max_bottom = max(
        [*(node["bounds"].bottom for node in nodes), *(point[1] for point in routed_points), *(bounds.bottom for bounds in placed_labels)],
        default=520,
    )
    height = 700
    if visual.data.get("callout"):
        callout = visual.data["callout"]
        callout_y = max(608, max_bottom + 42)
        callout_lines = wrap_lines(callout, 100)
        callout_bounds = text_bounds(600, callout_y, callout_lines, css="small", line_height=22)
        height = max(height, math.ceil(callout_bounds.bottom + 90))
        parts.append(text_block(600, callout_y, callout, width=100, css="small"))
    return document(visual, "\n  ".join(parts), height=height)


def render_matrix(visual: Visual) -> str:
    headers: list[str] = visual.data["headers"]
    rows: list[list[str]] = visual.data["rows"]
    x0, y0, table_w = 58, 145, 1084
    col_w = table_w / len(headers)
    row_h = min(88, 410 / max(1, len(rows)))
    parts = []
    for col, header in enumerate(headers):
        x = x0 + col * col_w
        parts.append(f'<rect x="{x}" y="{y0}" width="{col_w}" height="66" fill="{SLATE_LIGHT}" stroke="{RULE}"/>')
        parts.append(text_block(x + col_w / 2, y0 + 36, header, width=max(12, int(col_w / 11)), css="label"))
    for row_index, row in enumerate(rows):
        y = y0 + 66 + row_index * row_h
        for col, value in enumerate(row):
            x = x0 + col * col_w
            fill = PANEL if row_index % 2 == 0 else PAPER
            parts.append(f'<rect x="{x}" y="{y}" width="{col_w}" height="{row_h}" fill="{fill}" stroke="{RULE}"/>')
            parts.append(text_block(x + col_w / 2, y + row_h / 2, value, width=max(12, int(col_w / 11)), css="small"))
    if visual.data.get("callout"):
        parts.append(text_block(600, 615, visual.data["callout"], width=100, css="small"))
    return document(visual, "\n  ".join(parts))


def render_plot(visual: Visual) -> str:
    series: list[dict[str, Any]] = visual.data["series"]
    x_min, x_max = visual.data.get("x_range", (0, 10))
    y_min, y_max = visual.data.get("y_range", (0, 100))
    left, right, top, bottom = 120, 1110, 140, 555
    parts = [
        f'<line x1="{left}" y1="{top}" x2="{left}" y2="{bottom}" stroke="{INK}" stroke-width="2"/>',
        f'<line x1="{left}" y1="{bottom}" x2="{right}" y2="{bottom}" stroke="{INK}" stroke-width="2"/>',
    ]
    for i in range(6):
        value = y_min + (y_max - y_min) * i / 5
        y = bottom - (bottom - top) * i / 5
        parts.append(f'<line x1="{left}" y1="{y:.1f}" x2="{right}" y2="{y:.1f}" stroke="{RULE}" opacity=".55"/>')
        parts.append(f'<text class="tiny" x="{left - 16}" y="{y + 5:.1f}" text-anchor="end">{value:g}</text>')
    for i in range(6):
        value = x_min + (x_max - x_min) * i / 5
        x = left + (right - left) * i / 5
        parts.append(f'<text class="tiny" x="{x:.1f}" y="{bottom + 28}" text-anchor="middle">{value:g}</text>')
    colors = [TEAL, BLUE, GOLD, RED]
    for index, item in enumerate(series):
        color = item.get("color", colors[index % len(colors)])
        points = []
        for x_value, y_value in item["points"]:
            x = left + (right - left) * (x_value - x_min) / (x_max - x_min)
            y = bottom - (bottom - top) * (y_value - y_min) / (y_max - y_min)
            points.append(f"{x:.1f},{y:.1f}")
            parts.append(f'<circle cx="{x:.1f}" cy="{y:.1f}" r="5" fill="{color}" stroke="{PANEL}" stroke-width="2"/>')
        parts.append(f'<polyline points="{" ".join(points)}" fill="none" stroke="{color}" stroke-width="4"/>')
        legend_x = 735 + (index % 2) * 205
        legend_y = 112 + (index // 2) * 24
        parts.append(f'<line x1="{legend_x}" y1="{legend_y}" x2="{legend_x + 25}" y2="{legend_y}" stroke="{color}" stroke-width="5"/>')
        parts.append(f'<text class="tiny" x="{legend_x + 34}" y="{legend_y + 5}">{escape(item["label"])}</text>')
    parts.append(f'<text class="small" x="{(left + right) / 2}" y="620" text-anchor="middle">{escape(visual.data.get("x_label", ""))}</text>')
    parts.append(f'<text class="small" transform="translate(34 {(top + bottom) / 2}) rotate(-90)" text-anchor="middle">{escape(visual.data.get("y_label", ""))}</text>')
    return document(visual, "\n  ".join(parts))


def render_bars(visual: Visual) -> str:
    rows: list[dict[str, Any]] = visual.data["rows"]
    max_segments = max(len(row["segments"]) for row in rows)
    x0, total_w = 260, 820
    seg_w = total_w / max_segments
    y_start = 180
    row_gap = min(112, 350 / max(1, len(rows)))
    parts = []
    for row_index, row in enumerate(rows):
        y = y_start + row_index * row_gap
        parts.append(f'<text class="label" x="225" y="{y + 35}" text-anchor="end">{escape(row["label"])}</text>')
        for segment_index, label in enumerate(row["segments"]):
            x = x0 + segment_index * seg_w
            fill = GOLD_LIGHT if segment_index in row.get("accent", []) else PANEL
            hatch = 'url(#hatch)' if segment_index in row.get("hatched", []) else fill
            parts.append(f'<rect x="{x}" y="{y}" width="{seg_w}" height="70" fill="{hatch}" stroke="{INK}" stroke-width="2"/>')
            parts.append(text_block(x + seg_w / 2, y + 42, str(label), width=max(5, int(seg_w / 10)), css="label"))
        if row.get("note"):
            parts.append(f'<text class="small" x="{x0}" y="{y + 94}">{escape(row["note"])}</text>')
    if visual.data.get("equation"):
        parts.append(text_block(600, 595, visual.data["equation"], width=90, css="code"))
    return document(visual, "\n  ".join(parts))


RENDERERS = {
    "flow": render_flow,
    "panels": render_panels,
    "graph": render_graph,
    "matrix": render_matrix,
    "plot": render_plot,
    "bars": render_bars,
}


VISUALS: list[Visual] = []


# aris.study repository tour: one exact architecture, state, or decision view per node.
VISUALS += [
    V(
        "aris-study", "aris-study-system-orientation", "aris-study-system-contract-map",
        "An Aristotle-level tutor is a system, not a transcript",
        "Model judgment, authored learning contracts, and deterministic state each own a different job",
        "Classify each product decision by the layer that is allowed to make it.",
        "Three panels separate flexible model contributions, immutable authored learning contracts, and deterministic evidence and scheduling authority.",
        "Use the attached contract map to decide whether the worked learner action may change knowledge state.",
        "panels",
        panels=[
            {"title": "Model judgment", "state": "blue", "lines": ["Explain with a fresh analogy", "Judge authored criteria or abstain", "Rank candidates inside constraints"]},
            {"title": "Authored contract", "state": "warn", "lines": ["Capabilities + criteria", "Prerequisite levels + evidence routes", "Activities + problem banks"]},
            {"title": "Deterministic core", "state": "good", "lines": ["Validate and append learner facts", "Project evidence and placement separately", "Enforce frontier + review clocks"]},
        ],
    ),
    V(
        "aris-study", "aris-study-course-model", "aris-study-course-ownership-map",
        "Place content where its learning behavior lives",
        "Capability, activity, and presentation are separate authored contracts",
        "Trace each content fragment to the narrowest entity that owns its instructional behavior.",
        "A course release declares capabilities with criteria, activities that target them, and lesson nodes that present those activities. Problems create criterion evidence; completion remains an activity rollup.",
        "Use the attached ownership map to place each fragment before reading the worked placement.",
        "graph",
        nodes=[
            {"id": "course", "label": "Course release", "x": 600, "y": 115, "shape": "box", "w": 240, "state": "blue", "note": "immutable authored contract"},
            {"id": "cap", "label": "Capability", "x": 260, "y": 300, "shape": "box", "w": 220, "state": "frontier", "note": "knowledge + review identity"},
            {"id": "activity", "label": "Activity definition", "x": 600, "y": 300, "shape": "box", "w": 250, "state": "frontier", "note": "workflow + completion rollup"},
            {"id": "node", "label": "Lesson node", "x": 940, "y": 300, "shape": "box", "w": 220, "note": "presentation only"},
            {"id": "criteria", "label": "Criteria + evidence policy", "x": 260, "y": 525, "shape": "box", "w": 280},
            {"id": "assess", "label": "Problems + rubric mappings", "x": 600, "y": 525, "shape": "box", "w": 280},
            {"id": "teach", "label": "Exposition + media", "x": 940, "y": 525, "shape": "box", "w": 245},
        ],
        edges=[("course", "cap", "declares"), ("course", "activity", "declares"), ("course", "node", "contains"), ("activity", "cap", "targets"), ("cap", "criteria", "owns"), ("activity", "assess", "uses"), ("node", "teach", "presents")],
        callout="Knowledge comes from criterion evidence; finishing or viewing a presentation changes only activity state.",
    ),
    V(
        "aris-study", "aris-study-edge-semantics", "aris-study-edge-semantics-map",
        "Three edges, three scheduling meanings",
        "Direction follows the task witness—not chapter order or topical similarity",
        "Compare prerequisite, encompassing, and association edges by the learner behavior each one changes.",
        "Three panels show prerequisite A to B because B cannot be performed without A; encompassing B to A because successful B practices A; and association A with B because the contrast is useful but does not gate.",
        "Use the attached three-edge map to classify and direct the worked task relationship.",
        "panels",
        panels=[
            {"title": "Prerequisite  A → B", "state": "warn", "lines": ["B requires A at an authored level", "Witness: a required step in a minimal B task", "Never infer from source order alone"]},
            {"title": "Encompassing  B → A", "state": "good", "lines": ["B may derive mapped criterion evidence for A", "Requires task witness + complete mappings", "Direction is richer task toward component"]},
            {"title": "Association  A ↔ B", "state": "blue", "lines": ["Useful comparison without a hard gate", "No evidence or review transfer follows", "Use when the relation aids contrast only"]},
        ],
    ),
    V(
        "aris-study", "aris-study-catalog-assembly", "aris-study-catalog-assembly-map",
        "A catalog is one graph assembled from many files",
        "Release-qualified capabilities and single edge ownership keep the union coherent",
        "Follow a cross-course capability prerequisite and verify that local presentation IDs remain local.",
        "Two course-file boxes contain release-qualified capabilities and may reuse a local presentation node ID. A cross-course capability prerequisite is stored once in the dependent course.",
        "Use the attached catalog map to identify the edge owner and explain why the repeated local node ID is valid.",
        "graph",
        nodes=[
            {"id": "ca", "label": "Course A file", "x": 210, "y": 155, "shape": "box", "w": 250, "state": "blue"},
            {"id": "a1", "label": "A@1:fractions", "x": 210, "y": 330, "shape": "box", "w": 230, "mono": True, "note": "node ID: intro"},
            {"id": "cb", "label": "Course B file", "x": 720, "y": 155, "shape": "box", "w": 250, "state": "frontier", "note": "owns prerequisite edge"},
            {"id": "b1", "label": "B@2:rational-expressions", "x": 720, "y": 330, "shape": "box", "w": 320, "mono": True},
            {"id": "dup", "label": "node ID: intro", "x": 995, "y": 500, "shape": "box", "w": 230, "state": "mastered", "note": "valid local reuse"},
        ],
        edges=[("ca", "a1", "contains"), ("cb", "b1", "contains"), ("a1", "b1", "capability prerequisite"), ("b1", "dup", "local presentation")],
        callout="Store one release-qualified capability edge in the dependent course and validate the global DAG.",
    ),
    V(
        "aris-study", "aris-study-knowledge-frontier", "aris-study-knowledge-frontier-map",
        "The frontier is the eligible boundary",
        "An activity is eligible only when every capability requirement meets its authored level",
        "Inspect capability evidence and separate placement—not screen position—to identify the frontier.",
        "Ready capabilities P and Q satisfy activity R. Capability T is below its required level, blocking S; U depends on the capability taught by R. The frontier contains R only.",
        "Use the attached prerequisite graph to predict the frontier before checking the worked answer.",
        "graph",
        nodes=[
            {"id": "p", "label": "Capability P", "x": 150, "y": 230, "state": "mastered", "note": "required level met"},
            {"id": "q", "label": "Capability Q", "x": 150, "y": 410, "state": "mastered", "note": "required level met"},
            {"id": "t", "label": "Capability T", "x": 420, "y": 535, "state": "blocked", "note": "below required level"},
            {"id": "r", "label": "Activity R", "x": 510, "y": 300, "state": "frontier", "note": "eligible frontier activity"},
            {"id": "s", "label": "S", "x": 760, "y": 465, "state": "blocked", "note": "blocked by T"},
            {"id": "u", "label": "U", "x": 965, "y": 245, "state": "blocked", "note": "blocked by R"},
        ],
        edges=[("p", "r", "prerequisite"), ("q", "r", "prerequisite"), ("q", "s", "prerequisite"), ("t", "s", "unmet"), ("r", "u", "unmet")],
        callout="Frontier = not-yet-ready activities whose complete capability requirement set is satisfied. Here: {R}.",
    ),
    V(
        "aris-study", "aris-study-event-projection", "aris-study-event-projection-sequence",
        "One learner action, one atomic projection transaction",
        "The immutable event and all queryable views must agree before the response leaves the service",
        "Trace a submitted answer through the event append and each projection updated in the same transaction.",
        "A flow runs from learner action through HTTP and service validation into one database transaction that appends an answer event, criterion observations, capability state, attempt rows, queue state, and work position before commit.",
        "Use the attached sequence to locate the atomicity boundary in the worked learner action.",
        "flow",
        items=[
            {"label": "Learner submits answer", "state": "blue"},
            {"label": "HTTP route parses request"},
            {"label": "Service validates state"},
            {"label": "One DB transaction", "state": "frontier", "note": "append event + update projections"},
            {"label": "Commit, then return next state", "state": "mastered"},
        ],
        edge_labels=["request", "command", "begin", "atomic result"],
        callout="If the event append commits without its projections—or vice versa—replay and query state diverge.",
    ),
    V(
        "aris-study", "aris-study-mastery-evidence", "aris-study-mastery-evidence-flow",
        "Capability levels follow criterion evidence—not lesson completion",
        "Activity progress and knowledge state answer different questions",
        "Read the answer observations in order, then separate the capability projection from the activity rollup.",
        "Ordered observations move from initial failure to fresh independent successes for every criterion. Finish then records activity completion without manufacturing another knowledge observation.",
        "Use the attached evidence flow to interpret the worked attempt sequence and remediation target.",
        "flow",
        items=[
            {"label": "Attempt 1: incorrect", "state": "danger", "note": "specific sign error"},
            {"label": "Targeted feedback + retry", "state": "frontier"},
            {"label": "Criterion observation: satisfactory", "state": "mastered"},
            {"label": "Fresh independent confirmation", "state": "mastered"},
            {"label": "Capability level projected", "state": "mastered", "note": "exact authored policy"},
        ],
        edge_labels=["localize", "new evidence", "confirm", "project"],
        callout="Finish updates ActivityProgress only. A later localized failure may open remediation without erasing unrelated capability evidence.",
    ),
    V(
        "aris-study", "aris-study-diagnostic-placement", "aris-study-diagnostic-boundary-map",
        "Probe near the estimated knowledge boundary",
        "A diagnostic updates navigation hypotheses, never synthetic knowledge evidence",
        "Choose the next depth-bounded probe near the provisional placement boundary.",
        "A prerequisite chain A to B to C to D has a placement hypothesis for A and D unknown. B is selected near the boundary; correct shifts placement upward, while incorrect removes the B hypothesis without inventing failures elsewhere.",
        "Use the attached diagnostic map to choose the next probe and predict both possible updates.",
        "graph",
        nodes=[
            {"id": "a", "label": "A", "x": 150, "y": 330, "state": "mastered", "note": "placement hypothesis"},
            {"id": "b", "label": "B", "x": 430, "y": 330, "state": "frontier", "note": "next probe"},
            {"id": "c", "label": "C", "x": 710, "y": 330, "state": "blocked", "note": "conditional"},
            {"id": "d", "label": "D", "x": 990, "y": 330, "state": "blocked", "note": "unprobed"},
        ],
        edges=[("a", "b", "prerequisite"), ("b", "c", "prerequisite"), ("c", "d", "prerequisite")],
        callout="A pass grants time-bounded placement only at ready level; ordinary criterion evidence must confirm it.",
    ),
    V(
        "aris-study", "aris-study-review-scheduling", "aris-study-review-state-transitions",
        "Review evidence changes the next interval",
        "Full retrieval, mapped partial practice, and a lapse do not carry equal evidence",
        "Follow each evidence event to the resulting review-strength and due-state transition.",
        "A state flow starts at ready-to-layer acquisition, lengthens after successful independent retrieval, receives a smaller extension from mapped partial practice, and shortens after a lapse before recovery.",
        "Use the attached state transitions to predict the next review state in the worked schedule.",
        "flow",
        items=[
            {"label": "Ready-to-layer evidence", "state": "mastered", "note": "short first interval"},
            {"label": "Independent retrieval success", "state": "mastered", "note": "full mapped evidence"},
            {"label": "Mapped partial practice", "state": "frontier", "note": "clock extension only"},
            {"label": "Lapse", "state": "danger", "note": "interval contracts"},
            {"label": "Recovery success", "state": "mastered", "note": "rebuild gradually"},
        ],
        edge_labels=["schedule", "lengthen", "update", "remediate"],
        callout="The scheduler remains explainable because every due-date change names the evidence type that caused it.",
    ),
    V(
        "aris-study", "aris-study-queue-optimization", "aris-study-queue-set-cover",
        "Choose tasks that cover urgent review without redundant work",
        "Candidate activities must be frontier-eligible; complete mapped evidence routes determine due coverage",
        "Compare capability coverage and select the smallest high-urgency subset that leaves no critical due capability unsupported.",
        "Due capabilities A, B, and C are covered by frontier tasks X and Y through complete criterion mappings. X covers urgent A and B; Y covers B and C. A third task duplicates only B.",
        "Use the attached coverage graph to select the efficient queue subset in the worked example.",
        "graph",
        nodes=[
            {"id": "a", "label": "Due capability A", "x": 160, "y": 180, "state": "danger", "note": "urgency 0.95"},
            {"id": "b", "label": "Due capability B", "x": 160, "y": 350, "state": "frontier", "note": "urgency 0.70"},
            {"id": "c", "label": "Due capability C", "x": 160, "y": 520, "state": "frontier", "note": "urgency 0.65"},
            {"id": "x", "label": "Task X", "x": 630, "y": 245, "shape": "box", "w": 190, "state": "mastered", "note": "select"},
            {"id": "y", "label": "Task Y", "x": 630, "y": 455, "shape": "box", "w": 190, "state": "mastered", "note": "select"},
            {"id": "z", "label": "Task Z", "x": 995, "y": 350, "shape": "box", "w": 190, "state": "blocked", "note": "redundant B only"},
        ],
        edges=[("x", "a", "covers"), ("x", "b", "covers"), ("y", "b", "covers"), ("y", "c", "covers"), ("z", "b", "duplicates")],
        callout="Selected subset {X, Y}: all due capabilities have complete mapped coverage; Z adds no new evidence route.",
    ),
    V(
        "aris-study", "aris-study-planner-boundary", "aris-study-planner-validation-gates",
        "The model proposes; deterministic code admits",
        "Eligibility, duplication, and stale-state checks remain backend-owned constraints",
        "Push a proposed queue item through the validation gates and stop at the first failed invariant.",
        "A model suggestion passes through schema, current frontier, due-state, deduplication, and stale-version gates before deterministic queue insertion.",
        "Use the attached gate sequence to audit the worked model proposal.",
        "flow",
        items=[
            {"label": "Model proposal", "state": "blue"},
            {"label": "Valid schema + IDs"},
            {"label": "Frontier / review eligible"},
            {"label": "Not already queued"},
            {"label": "State version current"},
            {"label": "Deterministic insert", "state": "mastered"},
        ],
        edge_labels=["parse", "gate 1", "gate 2", "gate 3", "commit"],
        callout="A fluent explanation cannot override a failed invariant; the backend returns the rejection reason.",
    ),
    V(
        "aris-study", "aris-study-tutor-evaluator", "aris-study-tutor-evaluator-boundaries",
        "Tutor help and evaluator judgment have different evidence boundaries",
        "Both must stay grounded; neither may leak hidden answer intent into the learner interaction",
        "Compare the allowed inputs and outputs of the tutor and evaluator lanes.",
        "The tutor receives learner-visible lesson context and attempts and returns hints without answers. The evaluator receives the exact prompt, rubric, and answer and returns a fair judgment that accepts defensible interpretations.",
        "Use the attached two-lane boundary map to diagnose the worked assistance or grading behavior.",
        "panels",
        panels=[
            {"title": "Tutor lane", "state": "blue", "lines": ["Inputs: visible lesson + learner attempt", "Output: grounded hint or explanation", "Forbidden: answer/rubric leakage"]},
            {"title": "Evaluator lane", "state": "good", "lines": ["Inputs: exact prompt + rubric + answer", "Output: evidence-based judgment + feedback", "Accepts every defensible reading"]},
            {"title": "Shared guardrails", "state": "warn", "lines": ["No invented facts or hidden context", "Ambiguous prompt is a content defect", "Backend owns state-changing decisions"]},
        ],
    ),
    V(
        "aris-study", "aris-study-work-cycle", "aris-study-learner-work-cycle",
        "A learner click crosses five ownership boundaries",
        "The next screen is a projection of validated state, not a frontend guess",
        "Trace one page action from the browser through persistence and back to the next projected page.",
        "A six-step flow shows frontend page action, HTTP command, service invariant checks, transactional persistence and event projection, queue selection, and the next frontend state.",
        "Use the attached end-to-end cycle to locate the owner of each transition in the worked action.",
        "flow",
        items=[
            {"label": "Frontend page action", "state": "blue"},
            {"label": "HTTP command"},
            {"label": "Service validates invariants"},
            {"label": "Persist event + projections", "state": "frontier"},
            {"label": "Select next work"},
            {"label": "Render projected state", "state": "mastered"},
        ],
        edge_labels=["request", "route", "transaction", "schedule", "response"],
        callout="On failure, the response carries the service error; the frontend does not synthesize a successful state transition.",
    ),
    V(
        "aris-study", "aris-study-course-publication", "aris-study-course-publication-pipeline",
        "Publication turns source evidence into one canonical graph",
        "Coverage, representations, active problems, and catalog invariants each have a verification gate",
        "Follow a source atom through the ledgers, learner content, validators, and canonical catalog artifact.",
        "A pipeline moves from declared source scope to coverage and representation ledgers, graph JSON and assets, content linter, application loader, catalog validator, and canonical publication.",
        "Use the attached publication pipeline to identify the earliest missing artifact in the worked defect.",
        "flow",
        items=[
            {"label": "Declared source scope", "state": "blue"},
            {"label": "Coverage + representation ledgers"},
            {"label": "Graph JSON + media"},
            {"label": "Course linter + loader"},
            {"label": "Catalog validation"},
            {"label": "Canonical course", "state": "mastered"},
        ],
        edge_labels=["inventory", "author", "verify", "assemble", "publish"],
        callout="A source map proves coverage; successful JSON parsing alone does not prove instructional quality.",
    ),
    V(
        "aris-study", "aris-study-quality-verification", "aris-study-verification-boundaries",
        "Start verification at the narrowest failure boundary",
        "Evidence should reproduce the defect before broader suites are asked to explain it",
        "Map each symptom to the first repository tool that can prove or falsify it.",
        "A matrix maps schema/content defects to the graph linter, load/ID defects to validate-course, cross-course defects to validate-catalog, runtime projections to focused Go tests, and UI flows to browser trajectories.",
        "Use the attached verification matrix to choose the narrowest first check for the worked failure.",
        "matrix",
        headers=["Observed failure", "First evidence boundary", "Broader confirmation"],
        rows=[
            ["Prompt / media / bank defect", "audit_course_graph.py", "validate-course"],
            ["Local IDs or media loading", "validate-course", "focused Go test"],
            ["Cross-course edge / collision", "validate-catalog", "catalog tests"],
            ["Event / projection behavior", "focused Go test", "trajectory"],
            ["Frontend action or rendering", "CLI parity + browser", "pre-release suite"],
        ],
        callout="Select the smallest tool that observes the failing invariant; expand only after the defect is reproduced.",
    ),
]


# PostgreSQL Part I tutorial: diagrams are reserved for relationships whose
# spatial or staged structure is harder to infer from SQL text alone.
VISUALS += [
    V(
        "postgresql", "postgresql-tutorial-destination", "postgresql-course-destination-map",
        "Turn stored records into the answer actually requested",
        "Each stage preserves the question while narrowing the source rows and output fields",
        "Trace the shelf question through row selection and result construction.",
        "A four-stage flow starts with three book records, keeps shelf A records, keeps records with available copies above zero, and returns only the titles River Map and Seed Atlas.",
        "Use the attached destination map to trace the shelf question before reading the worked result.",
        "flow",
        items=[
            {"label": "Three stored book records", "state": "blue", "note": "title, available, shelf"},
            {"label": "Keep shelf A", "state": "frontier", "note": "River Map + Seed Atlas"},
            {"label": "Keep available > 0", "state": "frontier", "note": "both remaining rows qualify"},
            {"label": "Return requested titles", "state": "mastered", "note": "River Map; Seed Atlas"},
        ],
        edge_labels=["shelf filter", "available > 0", "title only"],
        callout="A trustworthy result keeps the rows and fields required by the question—no fewer and no extras.",
    ),
    V(
        "postgresql", "postgresql-client-server-session", "postgresql-client-server-map",
        "A database request crosses a client–server boundary",
        "The client starts the conversation; the server process reads server-owned storage and returns rows",
        "Follow Nia's query from laptop-a to db-host and back, keeping each file on its actual host.",
        "A five-stage flow shows a desktop client on laptop-a sending a query over the network to a connection process on db-host, that process reading server-side database files, and result rows returning to the client.",
        "Use the attached client–server map to locate every process and file in the worked request.",
        "flow",
        items=[
            {"label": "Client on laptop-a", "state": "blue", "note": "starts the session"},
            {"label": "Query crosses network", "state": "frontier"},
            {"label": "Connection process on db-host", "state": "mastered", "note": "executes the query"},
            {"label": "Database files on db-host", "state": "mastered", "note": "server-owned storage"},
            {"label": "Rows return to client", "state": "blue"},
        ],
        edge_labels=["request", "accepted", "reads", "response"],
        callout="Client and server roles remain distinct even when both programs happen to run on the same host.",
    ),
    V(
        "postgresql", "postgresql-storage-hierarchy", "postgresql-storage-hierarchy-map",
        "PostgreSQL storage forms a containment hierarchy",
        "One server-managed cluster contains databases, tables, rows, and typed field values",
        "Follow the lab-postgres path down to the course_id value BIO.",
        "A five-stage containment flow runs from server instance lab-postgres to database courses, table enrollments, row 17 BIO, and the course_id cell BIO.",
        "Use the attached containment map to locate the worked row and its individual values.",
        "flow",
        items=[
            {"label": "Server instance lab-postgres", "state": "blue", "note": "manages one cluster"},
            {"label": "Database courses", "state": "frontier"},
            {"label": "Table enrollments", "state": "frontier", "note": "student_id, course_id"},
            {"label": "Row (17, BIO)", "state": "mastered"},
            {"label": "course_id value BIO", "state": "mastered"},
        ],
        edge_labels=["contains", "contains", "contains", "field value"],
        callout="Sibling database billing is in the same cluster but outside this row's containment path.",
    ),
    V(
        "postgresql", "postgresql-inner-join", "postgresql-inner-join-pairing-map",
        "An inner join keeps only connected row pairs",
        "Equal customer IDs connect orders to customers; an unconnected order produces no output row",
        "Trace the two equality connectors and identify why O3 is absent from the result.",
        "Three order cards appear on the left and two customer cards on the right. O1 customer C2 connects to Bea C2, O2 customer C1 connects to Ivo C1, and O3 customer C9 is unconnected and marked unmatched.",
        "Use the attached pairing map to enumerate the worked inner-join result.",
        "graph",
        nodes=[
            {"id": "o1", "label": "Order O1", "x": 225, "y": 210, "shape": "box", "w": 190, "state": "blue", "note": "customer C2"},
            {"id": "o2", "label": "Order O2", "x": 225, "y": 390, "shape": "box", "w": 190, "state": "blue", "note": "customer C1"},
            {"id": "o3", "label": "Order O3", "x": 225, "y": 570, "shape": "box", "w": 190, "state": "danger", "note": "customer C9; unmatched"},
            {"id": "c2", "label": "Customer Bea", "x": 940, "y": 210, "shape": "box", "w": 220, "state": "mastered", "note": "ID C2"},
            {"id": "c1", "label": "Customer Ivo", "x": 940, "y": 390, "shape": "box", "w": 220, "state": "mastered", "note": "ID C1"},
        ],
        edges=[("o1", "c2", "C2 = C2"), ("o2", "c1", "C1 = C1")],
        callout="Output pairs: (O1, Bea) and (O2, Ivo). O3 has no equality connector, so the inner join omits it.",
    ),
    V(
        "postgresql", "postgresql-outer-join", "postgresql-outer-join-preservation-map",
        "Outer joins choose which unmatched rows to preserve",
        "Matches always survive; LEFT, RIGHT, and FULL add different null-extended rows",
        "Compare the four join guarantees before predicting the worked request/response output.",
        "A matrix compares inner, left, right, and full joins. It shows that every join keeps matched pairs, left keeps unmatched left rows with null right fields, right keeps unmatched right rows with null left fields, and full keeps both unmatched sides.",
        "Use the attached preservation matrix to determine which unmatched row appears in the worked left join.",
        "matrix",
        headers=["Join form", "Unmatched left row", "Unmatched right row", "Matched pair"],
        rows=[
            ["INNER", "omit", "omit", "keep"],
            ["LEFT", "keep + null right", "omit", "keep"],
            ["RIGHT", "omit", "keep + null left", "keep"],
            ["FULL", "keep + null right", "keep + null left", "keep"],
        ],
        callout="For requests LEFT JOIN responses, unmatched request R2 survives with null response fields.",
    ),
    V(
        "postgresql", "postgresql-aggregate-filter-stages", "postgresql-aggregate-stage-map",
        "Row filtering and group filtering occur at different stages",
        "WHERE changes the rows that form groups; HAVING tests completed aggregate results",
        "Track the four pass/fail rows through WHERE, grouping, counting, and HAVING.",
        "A five-stage flow starts with four rows, removes the failed A row in WHERE, forms groups A and B, computes counts A equals 2 and B equals 1, then retains only A under HAVING count at least 2.",
        "Use the attached stage map to reproduce every intermediate set in the worked aggregate.",
        "flow",
        items=[
            {"label": "Four source rows", "state": "blue", "note": "A yes; A no; A yes; B yes"},
            {"label": "WHERE passed = yes", "state": "frontier", "note": "remove A no"},
            {"label": "GROUP BY label", "note": "A rows together; B row alone"},
            {"label": "Compute count(*)", "state": "frontier", "note": "A = 2; B = 1"},
            {"label": "HAVING count >= 2", "state": "mastered", "note": "keep A only"},
        ],
        edge_labels=["row filter", "form groups", "reduce", "group filter"],
        callout="Moving the pass/fail condition to HAVING would be too late: it belongs to individual rows before grouping.",
    ),
    V(
        "postgresql", "postgresql-foreign-key", "postgresql-foreign-key-map",
        "A foreign key must land on an existing parent key",
        "Connected child references are valid; an unconnected value is an orphan and is rejected",
        "Trace C2 to the parent set, then locate the missing endpoint for C9.",
        "Parent category keys C1 and C2 appear above two child items. Item I7 with category C2 connects to parent C2 and is accepted. Item I8 with category C9 points to a missing parent and is rejected as an orphan.",
        "Use the attached reference map to audit both inserts in the worked example.",
        "graph",
        nodes=[
            {"id": "c1", "label": "Parent key C1", "x": 825, "y": 185, "shape": "box", "w": 220, "state": "mastered"},
            {"id": "c2", "label": "Parent key C2", "x": 825, "y": 360, "shape": "box", "w": 220, "state": "mastered"},
            {"id": "i7", "label": "Child item I7", "x": 260, "y": 360, "shape": "box", "w": 220, "state": "blue", "note": "category C2"},
            {"id": "i8", "label": "Child item I8", "x": 260, "y": 545, "shape": "box", "w": 220, "state": "danger", "note": "category C9"},
            {"id": "missing", "label": "No parent C9", "x": 825, "y": 545, "shape": "box", "w": 220, "state": "danger"},
        ],
        edges=[("i7", "c2", "valid reference"), ("i8", "missing", "rejected orphan")],
        callout="The constraint checks the referenced value, not merely whether both tables exist.",
    ),
    V(
        "postgresql", "postgresql-transaction-atomicity", "postgresql-transaction-atomicity-map",
        "One transaction admits only complete final states",
        "A two-write inventory move either changes both warehouses or leaves both unchanged",
        "Compare the allowed commit and rollback states with the forbidden partial outcomes.",
        "Three panels show a committed inventory transfer with both writes, a rollback with neither write, and forbidden partial states where only one warehouse changes.",
        "Use the attached atomicity lanes to classify every possible final state in the worked transfer.",
        "panels",
        panels=[
            {"title": "Allowed: COMMIT", "state": "good", "lines": ["A decreases by 6", "B increases by 6", "total stock preserved"]},
            {"title": "Allowed: ROLLBACK", "state": "blue", "lines": ["A remains unchanged", "B remains unchanged", "earlier complete state preserved"]},
            {"title": "Forbidden: partial", "state": "bad", "lines": ["A changes but B does not", "or B changes but A does not", "transaction boundary prevents both"]},
        ],
    ),
    V(
        "postgresql", "postgresql-transaction-visibility", "postgresql-transaction-visibility-map",
        "Readers switch between complete transaction states",
        "Another session cannot observe the transfer halfway between its debit and credit",
        "Read Session A and Session B across the open-transaction and completion boundaries.",
        "Three timeline panels show the old committed inventory pair, Session A's private in-progress debit and credit, and the new committed pair. Session B sees the old pair while A is open and the new pair only after completion.",
        "Use the attached visibility timeline to determine what Session B can observe in the worked transfer.",
        "panels",
        panels=[
            {"title": "Before BEGIN", "state": "blue", "lines": ["old X and Y values committed", "Session B reads the old complete pair"]},
            {"title": "Session A is open", "state": "warn", "lines": ["subtract 30 from X", "add 30 to Y", "Session B still reads the old pair"]},
            {"title": "After completion", "state": "good", "lines": ["both changes become visible", "Session B reads the new complete pair", "no debit-only observation"]},
        ],
    ),
    V(
        "postgresql", "postgresql-savepoints", "postgresql-savepoint-rollback-map",
        "A savepoint rollback preserves earlier work",
        "Work before the marker survives; the mistaken branch disappears; a corrected branch continues to commit",
        "Trace account values through the savepoint, partial rollback, corrected credit, and final commit.",
        "A seven-stage transaction flow begins at A100 B50 C30, debits A to 75, marks a savepoint, mistakenly credits B to 75, rolls back to restore B50 while retaining A75, credits C to 55, and commits A75 B50 C55.",
        "Use the attached rollback map to trace the worked account values at every stage.",
        "flow",
        items=[
            {"label": "BEGIN", "state": "blue", "note": "A100 B50 C30"},
            {"label": "Debit A", "note": "A75 B50 C30"},
            {"label": "SAVEPOINT s", "state": "frontier", "note": "marker after debit"},
            {"label": "Wrong credit B", "state": "danger", "note": "A75 B75 C30"},
            {"label": "ROLLBACK TO s", "state": "frontier", "note": "A75 B50 C30"},
            {"label": "Correct credit C", "note": "A75 B50 C55"},
            {"label": "COMMIT", "state": "mastered", "note": "retain corrected path"},
        ],
        edge_labels=["debit", "mark", "mistake", "erase later work", "continue", "finish"],
        callout="ROLLBACK TO s does not undo the debit to A because that write occurred before the savepoint.",
    ),
    V(
        "postgresql", "postgresql-window-partitions", "postgresql-window-partition-map",
        "Window partitions share a value without collapsing rows",
        "Each employee row remains visible while reading the average computed over its department peers",
        "Group the three rows into department lanes and attach the appropriate average to each row.",
        "Two panels show department A with Lia 10 and Mo 20 sharing average 15, and department B with Nia 9 receiving average 9. All three employee rows remain distinct.",
        "Use the attached partition lanes to calculate and attach the averages in the worked query.",
        "panels",
        panels=[
            {"title": "Partition A", "state": "good", "lines": ["Lia salary 10 → avg 15", "Mo salary 20 → avg 15", "two rows remain separate"]},
            {"title": "Partition B", "state": "blue", "lines": ["Nia salary 9 → avg 9", "one-row partition", "one output row remains"]},
        ],
    ),
    V(
        "postgresql", "postgresql-window-frame", "postgresql-window-frame-map",
        "A default running frame advances by peer groups",
        "Tied ORDER BY values share one endpoint, so both 5 rows receive the same cumulative sum",
        "Move the frame endpoint across 2, the tied 5 peers, and 9.",
        "A matrix lists ordered values 2, 5, 5, and 9. Their default frames are 2; 2 plus both 5 peers; the same peer frame; and all rows, producing running sums 2, 12, 12, and 21.",
        "Use the attached peer-frame matrix to reproduce the worked running sums.",
        "matrix",
        headers=["Current row", "Rows inside default frame", "Running sum", "Reason"],
        rows=[
            ["2", "2", "2", "first ORDER BY value"],
            ["first 5", "2, 5, 5", "12", "both 5 peers included"],
            ["second 5", "2, 5, 5", "12", "same peer endpoint"],
            ["9", "2, 5, 5, 9", "21", "endpoint advances to 9"],
        ],
        callout="The frame endpoint follows ORDER BY peers, not the physical position of one tied row.",
    ),
    V(
        "postgresql", "postgresql-window-phase", "postgresql-window-phase-map",
        "Window calculations follow source filtering",
        "WHERE removes source rows first; an outer query can filter the completed window results later",
        "Trace values 5, 9, and 12 through the inner WHERE and window total.",
        "A five-stage flow starts with rows A5 B9 C12, applies WHERE value at least 9 to keep B9 and C12, computes window sum 21 across those rows, attaches 21 to both rows, and optionally filters that output in an outer query.",
        "Use the attached phase map to reproduce the worked virtual table and window result.",
        "flow",
        items=[
            {"label": "Source rows A5 B9 C12", "state": "blue"},
            {"label": "Inner WHERE value >= 9", "state": "frontier", "note": "keep B9 and C12"},
            {"label": "Window sum(value)", "note": "sees only 9 and 12"},
            {"label": "Attach total 21", "state": "mastered", "note": "B21 and C21 remain rows"},
            {"label": "Optional outer WHERE", "state": "frontier", "note": "can test completed window output"},
        ],
        edge_labels=["row filter", "virtual table", "calculate", "later stage"],
        callout="A same-level WHERE cannot test a window result because that WHERE stage has already happened.",
    ),
    V(
        "postgresql", "postgresql-inheritance", "postgresql-inheritance-structure-map",
        "A child table extends the complete parent row shape",
        "vehicles inherits both assets columns, then adds its own plate column",
        "Follow each parent field into the child shape and append the child-specific field.",
        "A four-stage flow shows parent assets with asset_id and value, the INHERITS relationship, inherited child fields asset_id and value, and the added vehicles field plate, yielding a three-field child row.",
        "Use the attached inheritance map to construct the complete vehicles row shape in the worked example.",
        "flow",
        items=[
            {"label": "Parent assets", "state": "blue", "note": "asset_id int; value real"},
            {"label": "vehicles INHERITS assets", "state": "frontier"},
            {"label": "Inherited child fields", "note": "asset_id; value"},
            {"label": "Add plate text", "state": "mastered", "note": "vehicles row: asset_id, value, plate"},
        ],
        edge_labels=["declare", "copy parent shape", "extend"],
        callout="The child declaration names only plate because the two shared fields arrive through inheritance.",
    ),
]


# Boyden algebra: extend the established bar/balance visual language into the
# highest-value modeling gaps.  Finite notation mappings remain structured text.
VISUALS += [
    V(
        "algebra", "variables-as-numbers", "boyden-variable-referent-map",
        "One letter keeps one declared referent",
        "Every occurrence of b denotes the same unknown bead count",
        "Trace the definition of `b` into each later statement and reject any occurrence that silently changes meaning.",
        "A central card b equals number of beads in this jar points to three later occurrences of b in expressions and statements; a red crossed card b equals jar weight is marked as an illegal referent change.",
        "Use the attached referent map to verify the meaning of every `b` in the worked jar example.",
        "graph",
        nodes=[
            {"id": "def", "label": "b = number of beads in this jar", "x": 585, "y": 155, "shape": "box", "w": 330, "state": "blue"},
            {"id": "one", "label": "b + 5 beads", "x": 220, "y": 380, "shape": "box", "w": 220, "state": "mastered"},
            {"id": "two", "label": "2b beads", "x": 585, "y": 380, "shape": "box", "w": 200, "state": "mastered"},
            {"id": "three", "label": "b − 3 beads", "x": 940, "y": 380, "shape": "box", "w": 220, "state": "mastered"},
            {"id": "bad", "label": "b = jar weight", "x": 585, "y": 565, "shape": "box", "w": 230, "state": "danger", "note": "illegal meaning switch"},
        ],
        edges=[("def", "one", "same count"), ("def", "two", "same count"), ("def", "three", "same count"), ("def", "bad", "contradicts definition")],
        callout="A new quantity needs a new variable; algebraic operations may change a value without changing what the symbol denotes.",
    ),
    V(
        "algebra", "like-addend-collection", "boyden-like-addend-collection",
        "Collect additive copies of the same quantity",
        "One x plus four x copies becomes five x copies",
        "Count the identical x units across both addends before replacing them with one coefficient.",
        "A first row shows one x tile plus four x tiles. A second row shows the same five x tiles grouped under the label 5x.",
        "Use the attached copy model to justify the collection in the worked expression.",
        "bars",
        rows=[
            {"label": "x + 4x", "segments": ["x", "x", "x", "x", "x"], "accent": [0], "note": "one copy plus four copies of the same x"},
            {"label": "5x", "segments": ["x", "x", "x", "x", "x"], "accent": [0, 1, 2, 3, 4], "note": "five additive copies represented by coefficient 5"},
        ],
        equation="x + 4x = (1 + 4)x = 5x",
    ),
    V(
        "algebra", "scaled-equation-solving", "boyden-scaled-equation-bar",
        "Divide the total into equal unknown copies",
        "Seven equal x parts total 84, so each part is 12",
        "Partition the total by the coefficient and recombine the parts to check the result.",
        "A bar totaling 84 is divided into seven equal segments labeled x. A second row labels each segment 12, and the equation confirms seven times 12 equals 84.",
        "Use the attached equal-parts bar to solve and check the worked equation.",
        "bars",
        rows=[
            {"label": "7x = 84", "segments": ["x", "x", "x", "x", "x", "x", "x"], "note": "the coefficient says there are seven equal copies"},
            {"label": "x = 12", "segments": ["12", "12", "12", "12", "12", "12", "12"], "accent": list(range(7)), "note": "84 ÷ 7 assigns the same value to every copy"},
        ],
        equation="7 × 12 = 84  ✓",
    ),
    V(
        "algebra", "multiplicative-difference-modeling", "boyden-multiplicative-difference-bars",
        "The difference is the unmatched part of aligned multiples",
        "A six-x cable exceeds a one-x cable by five x units, totaling 85 meters",
        "Align the shared x unit, count the unmatched segments, and solve from the stated gap.",
        "Two aligned bars show the longer cable as six x segments and the shorter cable as one x segment. Five unmatched segments are highlighted and labeled 85 meters, leading to x equals 17.",
        "Use the attached aligned bars to derive the worked difference equation.",
        "bars",
        rows=[
            {"label": "longer", "segments": ["x", "x", "x", "x", "x", "x"], "accent": [1, 2, 3, 4, 5], "note": "6x"},
            {"label": "shorter", "segments": ["x"], "note": "x; the five unmatched x segments make the 85 m gap"},
        ],
        equation="6x − x = 5x = 85;  x = 17;  lengths 102 m and 17 m",
    ),
    V(
        "algebra", "additive-offset-notation", "boyden-additive-offset-bars",
        "An additive offset changes one base quantity by a fixed amount",
        "Red tiles are the blue-tile count x plus seven additional tiles",
        "Separate the shared x portion from the fixed offset before writing the expression.",
        "Two aligned bars show blue tiles as one x segment and red tiles as the same x segment followed by a hatched segment labeled 7 more.",
        "Use the attached offset bars to construct the worked expression for red tiles.",
        "bars",
        rows=[
            {"label": "blue tiles", "segments": ["x"], "note": "chosen base quantity"},
            {"label": "red tiles", "segments": ["x", "+7"], "accent": [1], "hatched": [1], "note": "same base plus a fixed offset"},
        ],
        equation="red tiles = x + 7",
    ),
    V(
        "algebra", "affine-equation-solving", "boyden-affine-solving-flow",
        "Undo the offset before undoing the scale",
        "For 4x + 11 = 71, subtract 11, then divide by 4",
        "Match each inverse operation to the outermost operation still applied to x and check the original equation.",
        "A five-step flow shows 4x plus 11 equals 71, subtract 11 from both sides, 4x equals 60, divide both sides by 4, and x equals 15 followed by the substitution check.",
        "Use the attached inverse-operation flow to order the worked solution steps.",
        "flow",
        items=[
            {"label": "4x + 11 = 71", "mono": True, "state": "blue"},
            {"label": "subtract 11 from both sides", "state": "frontier"},
            {"label": "4x = 60", "mono": True},
            {"label": "divide both sides by 4", "state": "frontier"},
            {"label": "x = 15", "mono": True, "state": "mastered"},
        ],
        edge_labels=["undo offset", "simplify", "undo scale", "solve"],
        callout="Check in the original relation: 4(15) + 11 = 71.",
    ),
    V(
        "algebra", "affine-relation-modeling", "boyden-affine-relation-bars",
        "A scaled base and a fixed offset are separate components",
        "The second shipment has twice x boxes, then six more",
        "Build the two equal x groups before appending the fixed six-box offset.",
        "A first row shows the first shipment as x. A second row shows two x segments followed by a hatched plus 6 segment, representing 2x plus 6.",
        "Use the attached component bars to model the worked second shipment.",
        "bars",
        rows=[
            {"label": "first shipment", "segments": ["x"], "note": "base count"},
            {"label": "second shipment", "segments": ["x", "x", "+6"], "accent": [2], "hatched": [2], "note": "twice the base, then six additional boxes"},
        ],
        equation="second shipment = 2x + 6",
    ),
    V(
        "algebra", "partitioned-weighted-total-modeling", "boyden-partitioned-weighted-total",
        "Derive the remaining fraction before applying two unit rates",
        "Two fifths at $7/kg and three fifths at $4/kg contribute separately to revenue",
        "Partition one whole x, attach the correct price to each part, then add the two revenue contributions.",
        "A five-part bar for x highlights two parts priced at seven dollars per kilogram and three parts priced at four dollars per kilogram. A contribution row shows seven times two-fifths x plus four times three-fifths x.",
        "Use the attached partitioned bar to derive the worked revenue equation.",
        "bars",
        rows=[
            {"label": "x kilograms", "segments": ["1/5", "1/5", "1/5", "1/5", "1/5"], "accent": [0, 1], "note": "first 2/5 at $7/kg; remaining 3/5 at $4/kg"},
            {"label": "rate by part", "segments": ["$7", "$7", "$4", "$4", "$4"], "accent": [0, 1], "note": "each rate multiplies only its own fraction of x"},
        ],
        equation="$7(2/5)x + $4(3/5)x = (26/5)x = $260;  x = 50 kg",
    ),
    V(
        "algebra", "fractional-difference-modeling", "boyden-fractional-remainder-bar",
        "A removed fractional part leaves the complementary fraction",
        "Removing two sevenths of x leaves five sevenths of x",
        "Count the unremoved equal parts and use the stated remainder to recover the whole.",
        "A seven-part reservoir bar has two hatched removed segments and five remaining segments. The five remaining sevenths are labeled 45 liters, so each seventh is 9 and the whole is 63 liters.",
        "Use the attached remainder bar to derive and solve the worked reservoir model.",
        "bars",
        rows=[
            {"label": "original x", "segments": ["1/7", "1/7", "1/7", "1/7", "1/7", "1/7", "1/7"], "hatched": [0, 1], "note": "two sevenths removed; five sevenths remain"},
            {"label": "remaining 45 L", "segments": ["9", "9", "9", "9", "9"], "accent": [0, 1, 2, 3, 4], "note": "five equal remaining parts total 45 liters"},
        ],
        equation="x − (2/7)x = (5/7)x = 45;  x = 63 liters",
    ),
    V(
        "algebra", "fractional-total-modeling", "boyden-fractional-total-bar",
        "Fractional addends must refer to the same whole",
        "One half plus one sixth of x equals four sixths, or two thirds, of x",
        "Translate both fractions to one partition before matching their total to $2,400.",
        "A six-part fund bar highlights three sixths for one half and a separate one sixth, totaling four of six parts. Those four parts are labeled 2400 dollars, so all six parts total 3600 dollars.",
        "Use the attached common-partition bar to solve the worked fund total.",
        "bars",
        rows=[
            {"label": "whole fund x", "segments": ["1/6", "1/6", "1/6", "1/6", "1/6", "1/6"], "accent": [0, 1, 2, 3], "note": "1/2 = 3/6; plus 1/6 gives 4/6 = 2/3"},
            {"label": "$2,400", "segments": ["$600", "$600", "$600", "$600"], "accent": [0, 1, 2, 3], "note": "four sixth-parts total $2,400, so each sixth is $600"},
        ],
        equation="(1/2)x + (1/6)x = (2/3)x = 2400;  x = $3,600",
    ),
    V(
        "algebra", "state-change-modeling", "boyden-state-change-timeline",
        "A change amount and a resulting amount are different quantities",
        "Rae earns x/2 + 12; the final score also includes the starting x",
        "Track state before, change during, and state after instead of substituting the change for the result.",
        "A timeline starts with x points, adds an earned amount x over 2 plus 12, and ends at x plus x over 2 plus 12. Separate labels distinguish change from final state.",
        "Use the attached before-change-after timeline to distinguish the two worked expressions.",
        "flow",
        items=[
            {"label": "initial state: x points", "mono": True, "state": "blue"},
            {"label": "change earned: x/2 + 12", "mono": True, "state": "frontier"},
            {"label": "add change to initial state"},
            {"label": "final state: x + x/2 + 12", "mono": True, "state": "mastered"},
        ],
        edge_labels=["earn", "update", "result"],
        callout="The earned amount is not the final score because the original x points remain present.",
    ),
    V(
        "algebra", "fractional-balance-modeling", "boyden-fractional-balance-bars",
        "Both sides are built from the same whole x",
        "x plus one third x plus 16 balances two x",
        "Compare like x-parts on both sides, isolate the unmatched two-thirds x, and solve from the fixed 16.",
        "Aligned bars divide each x into thirds. The left side contains four thirds x plus a 16 offset; the right side contains six thirds x. The unmatched two thirds equals 16, leading to x equals 24.",
        "Use the attached fractional balance bars to explain each step in the worked equation.",
        "bars",
        rows=[
            {"label": "left side", "segments": ["x/3", "x/3", "x/3", "x/3", "+16"], "accent": [4], "hatched": [4], "note": "x + (1/3)x + 16 = (4/3)x + 16"},
            {"label": "right side", "segments": ["x/3", "x/3", "x/3", "x/3", "x/3", "x/3"], "accent": [4, 5], "note": "2x = (6/3)x; two unmatched thirds balance 16"},
        ],
        equation="16 = (2/3)x;  x = 24",
    ),
]


# The Math Academy Way: fresh acquisition visuals.  Existing SVG evidence in
# this course remains attached only to reserved-review problems.
VISUALS += [
    V(
        "tmaw", "tutoring-challenge", "tmaw-tutoring-challenge-acquisition",
        "The tutoring result creates two simultaneous design constraints",
        "Large individualized gains must be reproduced without one paid tutor per learner",
        "Read the performance opportunity and cost/scalability constraint together before proposing a system response.",
        "Two panels show individualized tutoring shifted about two standard deviations above a regular class and a one-tutor-per-pupil model costing about thirteen thousand dollars yearly, leading to a scalable-design challenge.",
        "Use the attached two-constraint view to interpret both claims in the worked district example.",
        "panels",
        panels=[
            {"title": "Learning opportunity", "state": "good", "lines": ["individually tutored group", "about +2 standard deviations", "large attainable performance gain"]},
            {"title": "Scaling constraint", "state": "bad", "lines": ["one tutor per pupil", "about $13,000 yearly", "cost grows with each learner"]},
            {"title": "Engineering challenge", "state": "blue", "lines": ["preserve individual decisions", "automate coordination where valid", "measure retained learning at scale"]},
        ],
    ),
    V(
        "tmaw", "strategy-adoption-barriers", "tmaw-adoption-evidence-acquisition",
        "Immediate fluency and delayed selection answer different questions",
        "A blocked worksheet can feel successful on Friday while failing mixed transfer later",
        "Compare the evidence time and task before deciding which practice should be retained.",
        "Three panels show blocked Friday practice with fast confident repetitions, a delayed mixed test requiring method selection, and the adoption decision based on delayed independent performance rather than practice comfort.",
        "Use the attached evidence contrast to diagnose the adoption error in the worked worksheet example.",
        "panels",
        panels=[
            {"title": "Friday: blocked practice", "state": "warn", "lines": ["same method repeats", "answers become fast", "confidence is high"]},
            {"title": "Later: mixed test", "state": "bad", "lines": ["method is not signaled", "selection errors appear", "independent transfer is weak"]},
            {"title": "Adoption evidence", "state": "good", "lines": ["weight delayed performance", "separate comfort from learning", "do not infer universal effects"]},
        ],
    ),
    V(
        "tmaw", "memory-flow", "tmaw-memory-flow-acquisition",
        "Visible processing is not yet durable memory",
        "Kai can repeat displayed steps now but cannot reconstruct them the next day",
        "Follow each observation to the strongest memory claim it supports.",
        "A five-stage flow shows displayed steps entering sensory registration, active manipulation in working memory, immediate repetition with the source visible, a one-day delay with the source absent, and failed reconstruction indicating little durable retrievable learning.",
        "Use the attached memory flow to classify the evidence in the worked Kai example.",
        "flow",
        items=[
            {"label": "steps displayed", "state": "blue", "note": "sensory input"},
            {"label": "attend + manipulate", "state": "frontier", "note": "working memory"},
            {"label": "repeat while visible", "state": "warn", "note": "immediate performance"},
            {"label": "next day; source absent", "state": "blocked"},
            {"label": "cannot reconstruct", "state": "danger", "note": "weak durable evidence"},
        ],
        edge_labels=["register", "process", "delay", "retrieve"],
        callout="Only a later source-free retrieval attempt directly tests whether the procedure became retrievable long-term knowledge.",
    ),
    V(
        "tmaw", "working-memory-bottleneck", "tmaw-working-memory-load-map",
        "Simultaneous novel demands can overload an otherwise capable learner",
        "Nested exponents require facts, signs, exponent rules, and intermediate states at once",
        "Separate component absence from coordination overload and identify what can be externalized or automated.",
        "Three panels show four simultaneous demands filling working memory, written intermediate values externalizing state, and automatic multiplication facts compressing one demand while leaving the target exponent reasoning intact.",
        "Use the attached load map to explain why the two scaffolds help in the worked nested-exponent case.",
        "panels",
        panels=[
            {"title": "Simultaneous load", "state": "bad", "lines": ["count multiplication facts", "track positive/negative signs", "remember exponent rules", "hold intermediate results"]},
            {"title": "Externalize state", "state": "blue", "lines": ["write intermediate values", "reduce active-state demand", "still perform exponent reasoning"]},
            {"title": "Automate components", "state": "good", "lines": ["retrieve multiplication facts", "compress familiar operations", "free capacity for coordination"]},
        ],
    ),
    V(
        "tmaw", "prerequisite-knowledge-graphs", "tmaw-prerequisite-task-witness",
        "A prerequisite edge needs a step-level witness",
        "Two-digit-by-one-digit multiplication requires facts and adding partial products",
        "Trace the target algorithm and name the exact step that fails without each proposed prerequisite.",
        "A graph has one-digit multiplication and adding partial products pointing to two-digit-by-one-digit multiplication. Edge labels identify generating each partial product and combining partial products as the required target steps.",
        "Use the attached task-witness graph to justify both edges in the worked algorithm.",
        "graph",
        nodes=[
            {"id": "facts", "label": "One-digit multiplication", "x": 250, "y": 235, "shape": "box", "w": 260, "state": "mastered"},
            {"id": "add", "label": "Add partial products", "x": 250, "y": 475, "shape": "box", "w": 260, "state": "mastered"},
            {"id": "target", "label": "Two-digit × one-digit multiplication", "x": 820, "y": 355, "shape": "box", "w": 360, "state": "frontier"},
        ],
        edges=[("facts", "target", "generate each partial product"), ("add", "target", "combine partial products")],
        callout="The edge is justified by an indispensable operation in a minimal target task—not by chapter sequence or topical similarity.",
    ),
    V(
        "tmaw", "graph-based-personalization", "tmaw-personalization-acquisition",
        "One graph supports new work, targeted remediation, and implicit review",
        "Ana's mastered integer branch remains usable while the fraction branch blocks only fraction-dependent work",
        "Separate frontier eligibility from remediation localization in the learner-specific graph.",
        "A graph shows mastered integer multiplication opening an algebra node independent of fractions, unmastered fraction multiplication blocking rational expressions, and a failed rational-expression step pointing remediation specifically to fractions.",
        "Use the attached learner graph to choose Ana's eligible work and remediation target in the worked example.",
        "graph",
        nodes=[
            {"id": "int", "label": "Integer multiplication", "x": 175, "y": 200, "shape": "box", "w": 250, "state": "mastered", "note": "mastered"},
            {"id": "frac", "label": "Fraction multiplication", "x": 175, "y": 500, "shape": "box", "w": 250, "state": "danger", "note": "unmastered"},
            {"id": "alg", "label": "Integer-only algebra", "x": 610, "y": 200, "shape": "box", "w": 250, "state": "frontier", "note": "eligible"},
            {"id": "rat", "label": "Rational expressions", "x": 610, "y": 500, "shape": "box", "w": 250, "state": "blocked", "note": "failed fraction step"},
            {"id": "rem", "label": "Targeted fraction practice", "x": 1010, "y": 500, "shape": "box", "w": 250, "state": "frontier"},
        ],
        edges=[("int", "alg", "prerequisite complete"), ("frac", "rat", "unmet prerequisite"), ("rat", "rem", "localize failure")],
        callout="The graph need not freeze all progress: independent frontier work can continue while the failed prerequisite is remediated.",
    ),
    V(
        "tmaw", "knowledge-frontier", "tmaw-frontier-acquisition",
        "The frontier contains reachable next steps, not every nearby topic",
        "Fractional equations are ready; rational functions remain locked by factoring",
        "Check every prerequisite of each candidate and keep step size manageable.",
        "A prerequisite graph shows mastered fraction addition and variable isolation pointing to frontier fractional equations. Unmastered factoring points to blocked rational functions.",
        "Use the attached frontier map to distinguish the worked reachable and locked targets.",
        "graph",
        nodes=[
            {"id": "fa", "label": "Fraction addition", "x": 180, "y": 210, "shape": "box", "w": 230, "state": "mastered"},
            {"id": "vi", "label": "Variable isolation", "x": 180, "y": 410, "shape": "box", "w": 230, "state": "mastered"},
            {"id": "fe", "label": "Fractional equations", "x": 575, "y": 305, "shape": "box", "w": 260, "state": "frontier", "note": "on frontier"},
            {"id": "fact", "label": "Factoring", "x": 575, "y": 535, "shape": "box", "w": 210, "state": "danger", "note": "unmastered"},
            {"id": "rf", "label": "Rational functions", "x": 965, "y": 430, "shape": "box", "w": 250, "state": "blocked", "note": "locked"},
        ],
        edges=[("fa", "fe", "complete"), ("vi", "fe", "complete"), ("fe", "rf", "required"), ("fact", "rf", "unmet")],
        callout="Only fractional equations has a complete mastered prerequisite set. Rational functions is not frontier work yet.",
    ),
    V(
        "tmaw", "expertise-reversal", "tmaw-expertise-reversal-acquisition",
        "The same support changes value as expertise grows",
        "Full proof models reduce novice search but can become redundant for advanced learners",
        "Match support to the learner's existing schema rather than labeling one format universally best.",
        "A qualitative line plot shows guidance value falling as expertise rises and independent problem solving value rising. Novice zone recommends full model and completion problems; advanced zone recommends theorem with alternative-proof construction.",
        "Use the attached qualitative plot to choose the worked novice and advanced proof tasks.",
        "plot",
        series=[
            {"label": "Explicit guidance value", "points": [(0, 92), (2, 82), (4, 62), (6, 38), (8, 18), (10, 8)], "color": BLUE},
            {"label": "Independent construction value", "points": [(0, 12), (2, 22), (4, 40), (6, 65), (8, 82), (10, 92)], "color": TEAL},
        ],
        x_range=(0, 10), y_range=(0, 100), x_label="Learner expertise (qualitative)", y_label="Instructional value (qualitative)",
    ),
    V(
        "tmaw", "spacing-effect", "tmaw-spacing-acquisition-timeline",
        "Equal review counts can create unequal retrieval events",
        "Reviews on days 1, 4, 12, and 30 require reactivation; back-to-back repetitions reuse an active trace",
        "Compare the delay before each attempt and identify when retrieval—not mere repetition—must occur.",
        "Two panels compare distributed reviews on days 1, 4, 12, and 30 with four reviews in one session. Distributed gaps grow; massed repetitions occur while the trace is still active.",
        "Use the attached schedule contrast to explain the retention difference in the worked example.",
        "panels",
        panels=[
            {"title": "Distributed: 1 → 4 → 12 → 30 days", "state": "good", "lines": ["memory becomes less active", "each success reactivates it", "later interval can lengthen"]},
            {"title": "Massed: 1 → 1 → 1 → 1", "state": "warn", "lines": ["same active working-memory trace", "fast repetition feels fluent", "little evidence after forgetting"]},
            {"title": "What to inspect", "state": "blue", "lines": ["same count: four reviews", "different delay and retrieval effort", "judge later independent recall"]},
        ],
    ),
    V(
        "tmaw", "adaptive-spaced-repetition", "tmaw-adaptive-topic-schedules",
        "One learner can have different review speeds by topic",
        "Maya's integer intervals expand after success; fraction intervals stay short after errors",
        "Update each learner-topic schedule from its own recent retrieval evidence.",
        "Two parallel timelines show integer operations with successful reviews and expanding intervals, and fractions with errors and short recovery intervals for the same learner Maya.",
        "Use the attached topic-specific timelines to predict which worked review becomes due first.",
        "panels",
        panels=[
            {"title": "Maya × integer operations", "state": "good", "lines": ["success → longer interval", "success → longer again", "next review later"]},
            {"title": "Maya × fractions", "state": "bad", "lines": ["error → short interval", "recovery still cautious", "next review sooner"]},
            {"title": "Adaptive state key", "state": "blue", "lines": ["state belongs to learner-topic pair", "not one learner-wide speed", "not fixed curriculum spiraling"]},
        ],
    ),
    V(
        "tmaw", "repetition-compression", "tmaw-repetition-compression-acquisition",
        "One richer task can cover several due memories",
        "A multi-digit multiplication task necessarily retrieves facts and combines partial products",
        "Verify actual component work before replacing separate due reviews with one advanced task.",
        "A set-cover graph shows one multi-digit multiplication task pointing backward through encompassing edges to due one-digit facts and due addition of partial products, allowing one task to cover both.",
        "Use the attached coverage graph to justify the compressed review in the worked example.",
        "graph",
        nodes=[
            {"id": "task", "label": "Multi-digit multiplication task", "x": 280, "y": 340, "shape": "box", "w": 330, "state": "frontier"},
            {"id": "facts", "label": "Due fact retrieval", "x": 820, "y": 225, "shape": "box", "w": 260, "state": "danger"},
            {"id": "add", "label": "Due partial-product addition", "x": 820, "y": 470, "shape": "box", "w": 300, "state": "danger"},
        ],
        edges=[("task", "facts", "necessarily exercises"), ("task", "add", "necessarily exercises")],
        callout="Compression is valid only when the advanced task supplies enough evidence for each due component; mention is not practice.",
    ),
    V(
        "tmaw", "targeted-remediation", "tmaw-targeted-remediation-loop",
        "Repair the failing component, then return to the original standard",
        "Negative-base exponent failure localizes to signed multiplication—not exponent rules",
        "Follow component evidence to the narrow remediation target and a fresh independent reattempt.",
        "A five-stage loop shows failed negative-base exponent case, diagnosis that exponent understanding is sound but signed multiplication is weak, targeted signed-multiplication practice, fresh exponent reattempt, and restored original mastery bar.",
        "Use the attached remediation loop to justify the worked intervention and retest.",
        "flow",
        items=[
            {"label": "fail negative-base exponent", "state": "danger"},
            {"label": "localize: sign multiplication weak", "state": "frontier"},
            {"label": "targeted signed practice", "state": "blue"},
            {"label": "fresh exponent case", "state": "frontier"},
            {"label": "same original standard", "state": "mastered"},
        ],
        edge_labels=["diagnose", "remediate", "reattempt", "verify"],
        callout="Do not lower the exponent standard or reteach unrelated components that already have valid evidence.",
    ),
    V(
        "tmaw", "xp-performance-incentives", "tmaw-xp-incentive-paths",
        "XP rules define the lowest-effort strategy learners will discover",
        "If guessing out preserves points, easy-task farming can dominate legitimate hard-task effort",
        "Compare the total XP path for focused attempts and blown-off failures before accepting the incentive design.",
        "Three panels contrast an exploitable policy with points for easy completion and no cost for guessed hard failures, a constrained policy that subtracts XP for blown-off failures, and the intended equilibrium where legitimate effort is the lower-work path.",
        "Use the attached incentive paths to explain how the worked penalty changes learner strategy.",
        "panels",
        panels=[
            {"title": "Exploit path", "state": "bad", "lines": ["repeat easy tasks for points", "guess out of hard tasks", "keep gains with little learning"]},
            {"title": "Quality-constrained XP", "state": "warn", "lines": ["focused work earns equivalence", "blown-off failure subtracts XP", "honest 'I don't know' stays distinct"]},
            {"title": "Desired equilibrium", "state": "good", "lines": ["legitimate effort is efficient", "quality gates quantity", "XP remains visible and explainable"]},
        ],
    ),
    V(
        "tmaw", "fire-repetition-flow", "tmaw-fire-acquisition-flow",
        "Repetition evidence flows through component links in both directions",
        "Success on two-digit multiplication supports components; fact failure pushes negative evidence toward the advanced topic",
        "Trace positive and negative evidence separately and respect partial encompassing weights.",
        "A graph places two-digit multiplication above one-digit products and addition. Positive success arrows flow from advanced to components; a negative fact-failure arrow flows from the component toward the advanced topic.",
        "Use the attached FIRe flow to assign evidence directions in the worked example.",
        "graph",
        nodes=[
            {"id": "advanced", "label": "Two-digit multiplication", "x": 580, "y": 170, "shape": "box", "w": 300, "state": "frontier"},
            {"id": "facts", "label": "One-digit products", "x": 300, "y": 470, "shape": "box", "w": 260, "state": "mastered"},
            {"id": "add", "label": "Addition", "x": 860, "y": 470, "shape": "box", "w": 220, "state": "mastered"},
        ],
        edges=[("advanced", "facts", "positive evidence × weight"), ("advanced", "add", "positive evidence × weight"), ("facts", "advanced", "negative evidence")],
        callout="Positive component credit requires successful advanced performance; negative prerequisite evidence can undermine confidence in dependent work.",
    ),
    V(
        "tmaw", "encompassing-weight-model", "tmaw-encompassing-weight-acquisition",
        "An encompassing weight estimates sampled task coverage",
        "Eight of ten representative integration-by-parts problems require polynomial antiderivatives",
        "Count actual component use across representative tasks before assigning partial review weight.",
        "Two horizontal bars show eight of ten representative tasks requiring polynomial antiderivatives and two not requiring them, supporting a substantial but not automatic full encompassing weight.",
        "Use the attached ten-task coverage bar to justify the worked partial weight.",
        "bars",
        rows=[
            {"label": "Representative tasks", "segments": ["1", "2", "3", "4", "5", "6", "7", "8", "9", "10"], "accent": list(range(8)), "note": "8 shaded tasks necessarily use polynomial antiderivatives; 2 do not."},
            {"label": "Weight claim", "segments": ["substantial", "partial", "not full"], "accent": [0, 1], "note": "Evidence supports partial encompassing credit rather than automatic 1.0."},
        ],
        equation="representative coverage = 8 / 10 = 0.8 (before calibration)",
    ),
    V(
        "tmaw", "adaptive-diagnostics", "tmaw-adaptive-diagnostic-compression",
        "A representative advanced probe can compress a diagnostic",
        "Success supplies evidence for prerequisites the task necessarily exercises",
        "Trace which simpler skills receive evidence and which still require direct probes.",
        "A prerequisite graph shows fraction facts and operations feeding an advanced fraction task. A successful advanced probe sends weighted evidence backward to exercised prerequisites, while an unrelated comparison skill remains untested.",
        "Use the attached diagnostic graph to decide which simpler worked checks can be omitted.",
        "graph",
        nodes=[
            {"id": "facts", "label": "Fraction facts", "x": 185, "y": 220, "shape": "box", "w": 220, "state": "mastered"},
            {"id": "ops", "label": "Fraction operations", "x": 185, "y": 455, "shape": "box", "w": 240, "state": "mastered"},
            {"id": "advanced", "label": "Advanced representative fraction task", "x": 635, "y": 335, "shape": "box", "w": 360, "state": "frontier"},
            {"id": "other", "label": "Unrelated comparison skill", "x": 1010, "y": 535, "shape": "box", "w": 260, "state": "blocked", "note": "still untested"},
        ],
        edges=[("facts", "advanced", "prerequisite"), ("ops", "advanced", "prerequisite")],
        callout="A correct advanced response compresses only the prerequisite region it genuinely exercises; unrelated nodes need separate evidence.",
    ),
    V(
        "tmaw", "diagnostic-confidence", "tmaw-diagnostic-confidence-acquisition",
        "Breadth and confidence are separate placement dimensions",
        "Many extremely slow correct answers can support broad but low-confidence placement",
        "Compare correctness, response time, and coverage before deciding how much mastery is secure.",
        "Three panels compare Student A with many correct but extremely slow answers, Student B with fewer fast correct answers, and the resulting broad low-confidence versus narrow high-confidence mastery zones.",
        "Use the attached confidence profiles to compare the two worked students.",
        "panels",
        panels=[
            {"title": "Student A evidence", "state": "warn", "lines": ["many items correct", "responses extremely slow", "broad coverage signal"]},
            {"title": "Student B evidence", "state": "good", "lines": ["fewer items sampled", "responses fast and stable", "stronger local confidence"]},
            {"title": "Placement consequence", "state": "blue", "lines": ["A: broad, conditional zone", "B: narrow, high-confidence zone", "target follow-ups differently"]},
        ],
    ),
    V(
        "tmaw", "dashboard-selection-policy", "tmaw-dashboard-update-flow",
        "The dashboard recomputes after new evidence while active choices remain bounded",
        "A lesson can satisfy a due component, causing the separate review to disappear",
        "Follow the evidence update before interpreting a changed dashboard as lost work.",
        "A flow shows a dashboard with lesson plus due component review, lesson attempt exercising the component, review evidence update, due status cleared, optimizer recomputation, and dashboard with the redundant separate review removed.",
        "Use the attached recomputation flow to explain the disappearing review in the worked example.",
        "flow",
        items=[
            {"label": "dashboard: lesson + due review", "state": "blue"},
            {"label": "complete lesson", "state": "frontier"},
            {"label": "lesson exercises due component", "state": "mastered"},
            {"label": "update review evidence", "state": "frontier"},
            {"label": "recompute bounded choices"},
            {"label": "separate review disappears", "state": "mastered"},
        ],
        edge_labels=["choose", "encompass", "project", "optimize", "render"],
        callout="The task menu can update between actions; it should remain stable while the learner is actively working a selected item.",
    ),
]


# The Super Tiny Compiler: an owner-quality tour of the complete artifact flow.
VISUALS += [
    V(
        "tiny", "tiny-compiler-source-target-syntax", "tiny-source-target-syntax-map",
        "Preserve argument order while changing call syntax",
        "`(multiply 3 7)` becomes `multiply(3, 7)`",
        "Match the source function and arguments to their target positions before reading the printed result.",
        "Source prefix call multiply 3 7 maps to target callee multiply followed by arguments 3 and 7 inside parentheses separated by a comma. Connector arrows preserve the order 3 then 7.",
        "Use the attached source-to-target map to verify every token movement in the worked translation.",
        "panels",
        panels=[
            {"title": "Source", "state": "blue", "lines": ["( multiply  3  7 )", "name follows opening paren", "arguments follow by spaces"]},
            {"title": "Invariant data", "state": "warn", "lines": ["callee = multiply", "argument 1 = 3", "argument 2 = 7"]},
            {"title": "Target", "state": "good", "lines": ["multiply(3, 7)", "callee moves before parens", "comma separates arguments"]},
        ],
    ),
    V(
        "tiny", "tiny-compiler-pipeline-artifacts", "tiny-compiler-pipeline-map",
        "Every compiler stage owns one artifact contract",
        "Trace `(square 5)` from source through tokens, source AST, target AST, and generated code",
        "Compare each stage's output with the next stage's expected input to localize a defect.",
        "A five-stage pipeline shows source square 5, paren/name/number/paren tokens, a Program containing source CallExpression, a target Program containing call with callee and arguments, and output square(5);.",
        "Use the attached artifact pipeline to locate each representation in the worked compiler trace.",
        "flow",
        items=[
            {"label": "source: (square 5)", "mono": True, "state": "blue"},
            {"label": "tokens: paren name number paren", "mono": True},
            {"label": "source AST: Program → Call(name, params)", "mono": True, "state": "frontier"},
            {"label": "target AST: Program → Call(callee, arguments)", "mono": True},
            {"label": "output: square(5);", "mono": True, "state": "mastered"},
        ],
        edge_labels=["tokenizer", "parser", "transformer", "generator"],
        callout="The first mismatched handoff identifies the broken stage; later output symptoms are downstream consequences.",
    ),
    V(
        "tiny", "tiny-compiler-token-classes", "tiny-fixed-token-cursor",
        "Single-character branches advance exactly once",
        "In `(ping)`, each parenthesis emits one token and increments `current`",
        "Track cursor indices at both parentheses and stop when current equals input length.",
        "A timeline shows index 0 opening parenthesis emitted then current 1, letters handled as a name run, index 5 closing parenthesis emitted then current 6 equal to input length.",
        "Use the attached cursor trace to verify the stopping index in the worked scan.",
        "flow",
        items=[
            {"label": "index 0: (", "mono": True, "state": "frontier"},
            {"label": "emit paren:(", "mono": True},
            {"label": "current = 1", "mono": True},
            {"label": "letters ping handled by name branch", "mono": True, "state": "blue"},
            {"label": "index 5: emit paren:)", "mono": True},
            {"label": "current = 6 = length; stop", "mono": True, "state": "mastered"},
        ],
        edge_labels=["branch", "increment", "other branch", "return", "increment"],
        callout="A fixed-width branch must not consume the first character owned by the next token class.",
    ),
    V(
        "tiny", "tiny-compiler-run-tokens", "tiny-maximal-run-trace",
        "Each run scanner stops on the first character of the next class",
        "`sum42` yields name:sum followed by number:42",
        "Mark the maximal letter run, leave the cursor on `4`, then let the digit branch consume the remaining run.",
        "A five-step trace scans sum as a letter run, stops at index 3 on character 4, emits name sum, scans 42 as a digit run, and emits number 42.",
        "Use the attached run trace to place the cursor between the two worked tokens.",
        "flow",
        items=[
            {"label": "s u m 4 2", "mono": True, "state": "blue"},
            {"label": "letter loop consumes sum", "mono": True},
            {"label": "stop at index 3 on '4'", "mono": True, "state": "frontier"},
            {"label": "emit name:sum", "mono": True},
            {"label": "digit loop consumes 42 → number:42", "mono": True, "state": "mastered"},
        ],
        edge_labels=["classify", "boundary", "emit", "outer loop"],
        callout="The inner loop does not advance past the first nonmatching character; the outer loop owns the next branch decision.",
    ),
    V(
        "tiny", "tiny-compiler-string-tokens", "tiny-string-scanner-trace",
        "Inside quotes, spaces are data rather than whitespace",
        "`\"red fox\"` becomes one string token with value `red fox`",
        "Follow the quote-delimited branch and keep the embedded space inside the captured value.",
        "A state flow consumes the opening quote, captures characters red space fox while inside-string state is active, consumes the closing quote, and emits one string token whose value is red fox.",
        "Use the attached string-state trace to explain why the worked space is not discarded.",
        "flow",
        items=[
            {"label": "opening quote", "mono": True, "state": "blue"},
            {"label": "inside string state", "state": "frontier"},
            {"label": "capture: red␠fox", "mono": True},
            {"label": "closing quote", "mono": True},
            {"label": "emit string:'red fox'", "mono": True, "state": "mastered"},
        ],
        edge_labels=["enter", "consume all chars", "terminate", "tokenize"],
        callout="The outer whitespace branch never sees the embedded space because the string loop consumes it first.",
    ),
    V(
        "tiny", "tiny-compiler-lexical-rejection", "tiny-lexical-rejection-path",
        "The first unmatched character aborts tokenization",
        "In `(sum 2 @)`, `@` reaches the final throw after valid earlier branches",
        "Trace supported characters in order and stop at the exact first unsupported branch.",
        "A flow consumes opening parenthesis, name sum, number 2, then reaches at-sign. It matches no parenthesis, whitespace, number, string, or name branch and throws TypeError; no partial token array is returned.",
        "Use the attached rejection path to identify the exact failure point in the worked source.",
        "flow",
        items=[
            {"label": "( → paren token", "mono": True, "state": "mastered"},
            {"label": "sum → name token", "mono": True, "state": "mastered"},
            {"label": "2 → number token", "mono": True, "state": "mastered"},
            {"label": "@ → no branch matches", "mono": True, "state": "danger"},
            {"label": "throw TypeError", "mono": True, "state": "danger"},
            {"label": "caller gets no token array", "state": "blocked"},
        ],
        edge_labels=["continue", "continue", "next char", "reject", "abort"],
        callout="Lexical failure is immediate and whole-call: accumulated local tokens are not a successful partial result.",
    ),
    V(
        "tiny", "tiny-compiler-source-ast", "tiny-source-ast-tree",
        "Tree containment records call nesting and top-level order",
        "`(avg 2 (neg 5))` has a nested call as avg's second parameter",
        "Follow each source region to its typed AST parent and ordered child slot.",
        "A Program root points to CallExpression avg. Avg has NumberLiteral 2 as first param and CallExpression neg as second param. Neg has NumberLiteral 5 as its only param.",
        "Use the attached source AST to reconstruct the nesting in the worked call.",
        "graph",
        nodes=[
            {"id": "program", "label": "Program", "x": 580, "y": 140, "state": "blue"},
            {"id": "avg", "label": "CallExpression avg", "x": 580, "y": 295, "shape": "box", "w": 250, "state": "frontier"},
            {"id": "two", "label": "NumberLiteral '2'", "x": 340, "y": 485, "shape": "box", "w": 235, "state": "mastered"},
            {"id": "neg", "label": "CallExpression neg", "x": 790, "y": 465, "shape": "box", "w": 250, "state": "frontier"},
            {"id": "five", "label": "NumberLiteral '5'", "x": 930, "y": 585, "shape": "box", "w": 235, "state": "mastered"},
        ],
        edges=[("program", "avg", "body[0]"), ("avg", "two", "params[0]"), ("avg", "neg", "params[1]"), ("neg", "five", "params[0]")],
        callout="The tree preserves containment and order without storing the original parentheses as nodes.",
    ),
    V(
        "tiny", "tiny-compiler-literal-parser", "tiny-literal-parser-cursor",
        "A literal walk builds one leaf and advances once",
        "At current 2, number token `007` becomes NumberLiteral `007`; current becomes 3",
        "Keep the token's lexical value while tracking the exact shared-cursor update.",
        "A before-and-after flow shows current equals 2 at number token value 007, constructs NumberLiteral value 007, increments current once, returns the leaf, and leaves current equal 3.",
        "Use the attached cursor transition to verify both the AST value and ending index in the worked call.",
        "flow",
        items=[
            {"label": "current = 2", "mono": True, "state": "blue"},
            {"label": "token {number, '007'}", "mono": True, "state": "frontier"},
            {"label": "build NumberLiteral('007')", "mono": True},
            {"label": "current++", "mono": True},
            {"label": "return leaf; current = 3", "mono": True, "state": "mastered"},
        ],
        edge_labels=["read", "convert", "advance once", "postcondition"],
        callout="Preserving '007' as lexical data is distinct from converting it to numeric 7.",
    ),
    V(
        "tiny", "tiny-compiler-call-parser", "tiny-recursive-call-parse",
        "Recursive walk consumes a nested call as one outer parameter",
        "In `(pow 2 (neg 3))`, the outer closing parenthesis is seen only after the inner call returns",
        "Follow the shared cursor and call stack through both delimiter scopes.",
        "A six-stage trace enters pow, recursive walk returns NumberLiteral 2, recursive walk enters neg, consumes NumberLiteral 3 and the inner closing parenthesis, returns CallExpression neg, then pow sees its own closing parenthesis.",
        "Use the attached recursive trace to assign each parenthesis to the correct call frame.",
        "flow",
        items=[
            {"label": "enter call pow", "mono": True, "state": "blue"},
            {"label": "walk → NumberLiteral 2", "mono": True},
            {"label": "walk → enter call neg", "mono": True, "state": "frontier"},
            {"label": "neg consumes 3 and inner )", "mono": True},
            {"label": "return CallExpression neg", "mono": True, "state": "mastered"},
            {"label": "pow now consumes outer )", "mono": True, "state": "mastered"},
        ],
        edge_labels=["param 0", "param 1", "inner frame", "return", "outer frame"],
        callout="One shared cursor is safe because each recursive production returns after consuming exactly its own delimited region.",
    ),
    V(
        "tiny", "tiny-compiler-program-parser", "tiny-program-body-accumulation",
        "Complete top-level forms become ordered Program.body siblings",
        "`(up 1) (down 2)` yields two call nodes in source order",
        "Mark each complete walk range and append its returned node before parsing the next form.",
        "A timeline shows first walk consuming up through its closing parenthesis and appending body index 0, then second walk consuming down and appending body index 1, producing two ordered siblings.",
        "Use the attached accumulation trace to verify body order in the worked two-form source.",
        "flow",
        items=[
            {"label": "tokens for (up 1)", "mono": True, "state": "blue"},
            {"label": "walk returns Call up", "mono": True},
            {"label": "append body[0]", "mono": True, "state": "mastered"},
            {"label": "tokens for (down 2)", "mono": True, "state": "blue"},
            {"label": "walk returns Call down", "mono": True},
            {"label": "append body[1]", "mono": True, "state": "mastered"},
        ],
        edge_labels=["consume", "store", "continue", "consume", "store"],
        callout="The parser repeats until token exhaustion; Program.body preserves top-level source order.",
    ),
    V(
        "tiny", "tiny-compiler-depth-first-traversal", "tiny-depth-first-event-order",
        "Enter is preorder; exit is postorder",
        "For Program → f → [1,2], each child completes before its parent exits",
        "Read the synchronized event sequence around the tree and predict the next callback.",
        "An eight-step event timeline lists enter Program, enter call f, enter number 1, exit 1, enter number 2, exit 2, exit f, and exit Program.",
        "Use the attached traversal timeline to reproduce the exact worked callback order.",
        "flow",
        items=[
            {"label": "enter Program", "state": "blue"},
            {"label": "enter call f", "state": "frontier"},
            {"label": "enter 1 → exit 1", "state": "mastered"},
            {"label": "enter 2 → exit 2", "state": "mastered"},
            {"label": "exit call f", "state": "frontier"},
            {"label": "exit Program", "state": "blue"},
        ],
        edge_labels=["child", "child 0", "sibling", "children done", "root done"],
        callout="Every node's enter precedes all descendant events; its exit follows all descendant events.",
    ),
    V(
        "tiny", "tiny-compiler-visitor-dispatch", "tiny-visitor-dispatch-map",
        "Visitor methods are optional and type-indexed",
        "Only NumberLiteral.enter exists, so Program and CallExpression produce no log entries",
        "Match each visited node type against the supplied visitor hooks before predicting callbacks.",
        "A three-row matrix shows Program with no hook and no callback, CallExpression with no hook and no callback, and NumberLiteral with enter hook logging the number node and parent CallExpression.",
        "Use the attached dispatch matrix to predict exactly what the worked visitor logs.",
        "matrix",
        headers=["Visited node", "Supplied hook", "Observed callback"],
        rows=[
            ["Program", "none", "no callback"],
            ["CallExpression add", "none", "no callback"],
            ["NumberLiteral 6", "enter", "log node 6 + parent CallExpression"],
        ],
        callout="Traversal still reaches every node; dispatch simply skips visitor methods that were not supplied.",
    ),
    V(
        "tiny", "tiny-compiler-target-ast", "tiny-literal-target-preservation",
        "Transformation creates a distinct target node while preserving lexical value",
        "NumberLiteral value `08` remains the string `08`",
        "Compare source and target identities separately from their preserved type/value fields.",
        "Two panels show separate source and target NumberLiteral objects. Both have type NumberLiteral and value string 08; an arrow labeled fresh node separates their identities.",
        "Use the attached structural comparison to justify what changes and what remains in the worked literal transform.",
        "panels",
        panels=[
            {"title": "Source node", "state": "blue", "lines": ["identity: source object", "type: NumberLiteral", "value: '08'"]},
            {"title": "Transformation", "state": "warn", "lines": ["allocate a distinct node", "copy type/value fields", "do not parse away lexical zero"]},
            {"title": "Target node", "state": "good", "lines": ["identity: target object", "type: NumberLiteral", "value: '08'"]},
        ],
    ),
    V(
        "tiny", "tiny-compiler-context-transform", "tiny-context-insertion-flow",
        "Context references route transformed children into target arrays",
        "Program context targets body; source call context targets the new call's arguments",
        "Follow each transformed node through the context owned by its source parent.",
        "A graph maps source Program context to target Program body, source CallExpression sum to target CallExpression callee sum, and source literals 1 and 2 through the call context into target arguments.",
        "Use the attached context-routing graph to place each worked transformed node in the target AST.",
        "graph",
        nodes=[
            {"id": "sp", "label": "source Program._context", "x": 230, "y": 180, "shape": "box", "w": 280, "mono": True, "state": "blue"},
            {"id": "tb", "label": "target Program.body", "x": 760, "y": 180, "shape": "box", "w": 260, "mono": True, "state": "mastered"},
            {"id": "sc", "label": "source sum._context", "x": 230, "y": 390, "shape": "box", "w": 260, "mono": True, "state": "frontier"},
            {"id": "ta", "label": "target sum.arguments", "x": 760, "y": 390, "shape": "box", "w": 270, "mono": True, "state": "mastered"},
            {"id": "lit", "label": "transformed literals 1, 2", "x": 500, "y": 555, "shape": "box", "w": 280, "mono": True},
        ],
        edges=[("sp", "tb", "push target call"), ("sc", "ta", "points to"), ("lit", "ta", "push in order")],
        callout="Insertion destinations are target arrays referenced from source parents; this decouples traversal from target-tree ownership.",
    ),
    V(
        "tiny", "tiny-compiler-statement-wrapping", "tiny-statement-wrapping-map",
        "Only top-level calls become expression statements",
        "Source parent Program wraps target `run(1)`; a call parent would keep it as a nested expression",
        "Inspect the source parent type before deciding whether to wrap the transformed target call.",
        "Three panels compare source parent Program, target call run with argument 1, and final ExpressionStatement in newAst body. A note contrasts nested calls whose source parent is CallExpression and are not wrapped.",
        "Use the attached parent-sensitive map to justify the wrapping in the worked top-level call.",
        "panels",
        panels=[
            {"title": "Source context", "state": "blue", "lines": ["node: CallExpression run", "parent: Program", "therefore top-level form"]},
            {"title": "Transform call", "state": "warn", "lines": ["target callee: run", "target arguments: [1]", "call is still an expression"]},
            {"title": "Wrap for target body", "state": "good", "lines": ["ExpressionStatement", "expression = run(1)", "push into newAst.body"]},
        ],
    ),
    V(
        "tiny", "tiny-compiler-code-generation", "tiny-code-generation-delimiters",
        "AST values omit syntax that generation must supply",
        "Identifier prints bare; StringLiteral gains quotes",
        "Choose output delimiters from node type rather than assuming the stored value already contains them.",
        "A matrix shows Identifier with stored name total producing total, StringLiteral with stored value two words producing quoted two words, and the delimiter rule for each target node type.",
        "Use the attached delimiter matrix to generate both worked target nodes.",
        "matrix",
        headers=["Target node", "Stored field", "Generated text"],
        rows=[
            ["Identifier", "name = total", "total"],
            ["StringLiteral", "value = two words", "\"two words\""],
            ["CallExpression", "callee + arguments", "callee(arg, …)"],
            ["ExpressionStatement", "expression", "expression;"],
        ],
        callout="Generation owns target-language punctuation; AST data stores semantic fields without redundant delimiters.",
    ),
    V(
        "tiny", "tiny-compiler-stage-composition", "tiny-echo-artifact-trace",
        "One source string should remain traceable through every intermediate artifact",
        "`(echo \"ok\")` becomes four tokens, two ASTs, then `echo(\"ok\");`",
        "Compare the same call and string value across all five representations.",
        "A five-stage pipeline lists source echo ok, four tokens, source Program CallExpression StringLiteral, target Program ExpressionStatement CallExpression StringLiteral, and generated echo quoted ok semicolon.",
        "Use the attached full trace to verify every handoff in the worked compilation.",
        "flow",
        items=[
            {"label": "(echo \"ok\")", "mono": True, "state": "blue"},
            {"label": "4 tokens: (, echo, ok, )", "mono": True},
            {"label": "source AST: Program → Call → String", "mono": True, "state": "frontier"},
            {"label": "target AST: Program → Statement → Call → String", "mono": True},
            {"label": "echo(\"ok\");", "mono": True, "state": "mastered"},
        ],
        edge_labels=["tokenize", "parse", "transform", "generate"],
        callout="The literal value ok persists; syntax and containment change at explicit stage boundaries.",
    ),
    V(
        "tiny", "tiny-compiler-contract-tests", "tiny-contract-test-localization",
        "Stage-local assertions isolate the first broken contract",
        "Tokens failing stops the diagnosis at tokenizer; matching tokens/AST with wrong newAst isolates transformer",
        "Read test outcomes left to right and stop at the first mismatching artifact.",
        "A matrix maps tokenizer token mismatch to tokenizer, matching tokens but source AST mismatch to parser, matching source AST but target AST mismatch to transformer, and matching artifacts but output mismatch to generator.",
        "Use the attached test matrix to localize both worked failure patterns.",
        "matrix",
        headers=["First mismatch", "Earlier evidence", "Likely broken contract"],
        rows=[
            ["tokens", "source only", "tokenizer"],
            ["source AST", "tokens match", "parser"],
            ["target AST", "tokens + source AST match", "transformer / traversal"],
            ["output", "all intermediate artifacts match", "code generator"],
            ["integrated output only", "stage assertions absent", "add intermediate assertions"],
        ],
        callout="Do not interpret downstream artifacts after an upstream contract already failed; repair the first broken handoff.",
    ),
]


VISUALS += [
    V(
        "llvm", "llvm-kaleidoscope-if-cfg-phi", "llvm-if-cfg-phi-map",
        "A PHI chooses by predecessor block",
        "Then and else values meet at merge; each incoming value is paired with its actual predecessor",
        "Follow the taken branch to the merge and select the incoming PHI value keyed by that block.",
        "A diamond control-flow graph branches from entry to then and else blocks, both terminate at merge, and a PHI in merge lists tv from then and ev from else.",
        "Use the attached CFG to choose the PHI result in the worked then-branch execution.",
        "graph",
        nodes=[
            {"id": "entry", "label": "entry: condition", "x": 580, "y": 150, "shape": "box", "w": 230, "state": "blue"},
            {"id": "then", "label": "then: %tv", "x": 310, "y": 350, "shape": "box", "w": 200, "state": "mastered"},
            {"id": "else", "label": "else: %ev", "x": 850, "y": 350, "shape": "box", "w": 200, "state": "frontier"},
            {"id": "merge", "label": "merge: phi [%tv,%then], [%ev,%else]", "x": 580, "y": 555, "shape": "box", "w": 430, "mono": True, "state": "frontier"},
        ],
        edges=[("entry", "then", "true"), ("entry", "else", "false"), ("then", "merge", "predecessor then"), ("else", "merge", "predecessor else")],
        callout="If control arrives from then, the PHI yields %tv. Labels must use the final blocks after nested codegen, not stale nominal names.",
    ),
    V(
        "llvm", "llvm-kaleidoscope-if-codegen-blocks", "llvm-if-block-emission-sequence",
        "Block emission must track the builder's actual insertion point",
        "Nested codegen may change ThenBB before its terminator and PHI input are recorded",
        "Update the current block after branch codegen, terminate it, and use that same block as the PHI predecessor.",
        "A flow shows create forward blocks, emit then expression, query builder current block, append branch to merge, record current block as PHI predecessor, and repeat for else before merge.",
        "Use the attached emission sequence to identify which block supplies the worked `%tv` predecessor.",
        "flow",
        items=[
            {"label": "create ThenBB / ElseBB / MergeBB", "mono": True, "state": "blue"},
            {"label": "set insert point: ThenBB", "mono": True},
            {"label": "emit then expression", "mono": True, "state": "frontier"},
            {"label": "refresh current block", "mono": True, "state": "frontier"},
            {"label": "br MergeBB", "mono": True},
            {"label": "PHI input = value + current block", "mono": True, "state": "mastered"},
        ],
        edge_labels=["position", "nested codegen", "may move", "terminate", "record"],
        callout="A basic block needs an explicit terminator; the PHI predecessor must be the exact block that owns that terminator.",
    ),
    V(
        "llvm", "llvm-kaleidoscope-loop-phi", "llvm-loop-phi-map",
        "A loop induction PHI has a start edge and a backedge",
        "Start 2 enters from entry; next = current + 3 returns from loopend",
        "Pair each incoming induction value with the block from which control reaches the loop header.",
        "A loop CFG shows entry providing 2 to the header PHI, the loop body using current, loopend computing next equal current plus 3, and a backedge providing next to the same PHI before an exit branch.",
        "Use the attached loop CFG to generate the worked induction values 2, 5, 8 and label both PHI inputs.",
        "graph",
        nodes=[
            {"id": "entry", "label": "entry: start = 2", "x": 190, "y": 190, "shape": "box", "w": 225, "state": "blue"},
            {"id": "header", "label": "loop header PHI: current", "x": 550, "y": 190, "shape": "box", "w": 280, "state": "frontier"},
            {"id": "body", "label": "loop body uses current", "x": 820, "y": 355, "shape": "box", "w": 260},
            {"id": "end", "label": "loopend: next = current + 3", "x": 550, "y": 535, "shape": "box", "w": 310, "mono": True, "state": "mastered"},
            {"id": "exit", "label": "afterloop", "x": 1020, "y": 535, "shape": "box", "w": 180, "state": "blocked"},
        ],
        edges=[("entry", "header", "[2, %entry]"), ("header", "body", "current"), ("body", "end", "body complete"), ("end", "header", "[%next, %loopend]"), ("end", "exit", "condition false")],
        callout="Dynamic induction values follow the recurrence 2, 5, 8, … while the post-body continuation condition remains true.",
    ),
    V(
        "llvm", "llvm-kaleidoscope-dynamic-operators", "llvm-dynamic-operator-grammar",
        "A successful operator definition mutates the live grammar",
        "`binary> 10` installs precedence 10 and behavior as an ordinary two-argument function",
        "Separate the grammar-table update from the function body that implements the operator.",
        "A flow parses the binary greater-than prototype, validates two arguments and precedence 10, compiles a function comparing rhs less than lhs, then installs greater-than at precedence 10 for later parses.",
        "Use the attached grammar mutation flow to explain both effects of the worked operator definition.",
        "flow",
        items=[
            {"label": "def binary> 10 (lhs rhs)", "mono": True, "state": "blue"},
            {"label": "validate arity = 2", "mono": True},
            {"label": "validate precedence = 10", "mono": True},
            {"label": "compile body: rhs < lhs", "mono": True, "state": "frontier"},
            {"label": "install '>' → 10", "mono": True, "state": "mastered"},
            {"label": "later parser groups with '>'", "state": "mastered"},
        ],
        edge_labels=["parse", "check", "codegen", "on success", "grammar effect"],
        callout="Do not install precedence after a failed definition: parser grammar and executable operator library must remain consistent.",
    ),
    V(
        "llvm", "llvm-kaleidoscope-composed-programs", "llvm-composed-program-flow",
        "A composed program nests value flow inside control flow",
        "Each x-loop point computes convergence, maps it to one character, and the y-loop emits a newline after the row",
        "Trace the inner point pipeline and distinguish its output from the outer row sequencing step.",
        "A two-row flow shows outer y loop entering inner x loop, mandelconverge x y producing an iteration count, printdensity selecting a character, host output printing it, repeating x, then printing newline before the next y row.",
        "Use the attached composed flow to order the worked inner- and outer-loop effects.",
        "flow",
        items=[
            {"label": "outer y iteration", "state": "blue"},
            {"label": "inner x iteration", "state": "frontier"},
            {"label": "mandelconverge(x,y) → count", "mono": True},
            {"label": "printdensity(count) → character", "mono": True},
            {"label": "host prints character", "state": "mastered"},
            {"label": "after whole row: newline", "state": "mastered"},
        ],
        edge_labels=["nest", "compute", "map", "emit", "x loop complete"],
        callout="The newline is sequenced by the enclosing y-loop after all x-loop characters for that row.",
    ),
    V(
        "llvm", "llvm-kaleidoscope-mutable-ssa", "llvm-mutable-ssa-merge",
        "Path-dependent assignments require a merge value",
        "Then loads G; else loads H; the merge read cannot mutate one SSA register in place",
        "Follow each definition to the join and construct a PHI keyed by the predecessor blocks.",
        "A branch graph shows then defining X_then from load G and else defining X_else from load H. Both flow to merge where a PHI selects X_then from then or X_else from else.",
        "Use the attached merge graph to construct the PHI required by the worked assignments.",
        "graph",
        nodes=[
            {"id": "branch", "label": "condition", "x": 590, "y": 150, "shape": "box", "w": 180, "state": "blue"},
            {"id": "then", "label": "%X.then = load G", "x": 300, "y": 350, "shape": "box", "w": 280, "mono": True, "state": "mastered"},
            {"id": "else", "label": "%X.else = load H", "x": 870, "y": 350, "shape": "box", "w": 280, "mono": True, "state": "frontier"},
            {"id": "phi", "label": "%X.merge = phi [%X.then,%then], [%X.else,%else]", "x": 590, "y": 555, "shape": "box", "w": 560, "mono": True, "state": "frontier"},
        ],
        edges=[("branch", "then", "true"), ("branch", "else", "false"), ("then", "phi", "then predecessor"), ("else", "phi", "else predecessor")],
        callout="SSA result names remain immutable; the PHI creates a new merge definition instead of updating either path definition.",
    ),
    V(
        "llvm", "llvm-kaleidoscope-memory-lowering", "llvm-memory-lowering-trace",
        "Mutable source variables lower to address, store, and load operations",
        "One alloca persists while assignments change the value stored at that address",
        "Trace `var x = 4`, the later read in `x+1`, and `x = 9` through the same stack slot.",
        "A flow creates x.addr with alloca, stores 4, loads x.current for fadd with 1, stores 9 to the same address, and loads the later current value.",
        "Use the attached memory trace to distinguish the stable address from each loaded SSA value in the worked example.",
        "flow",
        items=[
            {"label": "%x.addr = alloca double", "mono": True, "state": "blue"},
            {"label": "store 4.0 → %x.addr", "mono": True},
            {"label": "%x.current = load %x.addr", "mono": True, "state": "frontier"},
            {"label": "fadd %x.current, 1.0", "mono": True},
            {"label": "store 9.0 → %x.addr", "mono": True, "state": "danger"},
            {"label": "later load sees 9.0", "mono": True, "state": "mastered"},
        ],
        edge_labels=["initialize", "read", "use", "assign", "read"],
        callout="The alloca is the mutable location; each load produces a new immutable SSA result.",
    ),
    V(
        "llvm", "llvm-kaleidoscope-var-in-scope", "llvm-var-in-scope-timeline",
        "A var initializer sees earlier scope before its new binding is installed",
        "Outer a=7 computes inner initializer a+1=8; body sees 8; exit restores 7",
        "Follow the visible binding at initializer, body, and restoration boundaries.",
        "A five-stage timeline starts with outer a equal 7, evaluates a plus 1 using outer a, allocates and installs inner a equal 8, evaluates the body with inner a, then restores outer a equal 7.",
        "Use the attached scope timeline to identify which `a` each occurrence denotes in the worked expression.",
        "flow",
        items=[
            {"label": "outer scope: a = 7", "mono": True, "state": "blue"},
            {"label": "evaluate initializer a+1", "mono": True, "note": "reads outer 7"},
            {"label": "install inner a = 8", "mono": True, "state": "frontier"},
            {"label": "body reads inner 8", "mono": True, "state": "mastered"},
            {"label": "restore outer a = 7", "mono": True, "state": "blue"},
        ],
        edge_labels=["before binding", "declare", "in scope", "exit"],
        callout="Bindings are installed in declaration order; restoring the saved mapping preserves lexical shadowing.",
    ),
    V(
        "llvm", "llvm-kaleidoscope-debugging-contract", "llvm-debug-metadata-mapping",
        "Source debugging is a chain of mappings",
        "A function name alone cannot recover the expression line, column, scope, variable, and type",
        "Trace one source expression through metadata-tagged IR to debugger-visible machine state.",
        "A six-stage chain maps source file line and column to AST locations, lexical scopes and variable/type metadata, instruction debug locations, machine address ranges, and the debugger source view.",
        "Use the attached mapping chain to identify the metadata missing from the worked breakpoint scenario.",
        "flow",
        items=[
            {"label": "source file: line + column", "state": "blue"},
            {"label": "AST node location"},
            {"label": "lexical scope + variable/type metadata", "state": "frontier"},
            {"label": "IR instruction debug location"},
            {"label": "machine address range"},
            {"label": "debugger source frame", "state": "mastered"},
        ],
        edge_labels=["capture", "describe", "attach", "lower", "recover"],
        callout="A breakpoint on an expression requires location and scope metadata attached to the generated instructions.",
    ),
    V(
        "llvm", "llvm-kaleidoscope-safety-layering", "llvm-safety-layering-map",
        "Safety guarantees belong above raw LLVM IR",
        "A safe array frontend emits bounds checks; LLVM optimizes checked IR but does not invent source-language safety",
        "Assign each guarantee to the layer that specifies and enforces it.",
        "Four stacked panels show source-language rules, frontend and runtime checks, LLVM IR transformations, and machine execution. Bounds checks originate in the frontend/runtime layer before LLVM optimization.",
        "Use the attached layer map to place the bounds guarantee in the worked safe-array language.",
        "panels",
        panels=[
            {"title": "Language contract", "state": "blue", "lines": ["array access must be in bounds", "unchecked pointer escape forbidden", "defines observable safety"]},
            {"title": "Frontend + runtime", "state": "good", "lines": ["insert/check bounds", "manage allocation and failure", "enforce the contract"]},
            {"title": "LLVM IR + optimizer", "state": "warn", "lines": ["receives checked operations", "may prove checks redundant", "does not invent source rules"]},
            {"title": "Machine execution", "state": "plain", "lines": ["runs lowered instructions", "hardware alone lacks language semantics", "bugs above remain bugs"]},
        ],
    ),
    V(
        "llvm", "llvm-kaleidoscope-extension-architecture", "llvm-extension-architecture-matrix",
        "Place each feature where its operational needs live",
        "A hash table spans frontend typing/lowering and runtime allocation, hashing, growth, and cleanup",
        "Separate compile-time semantic checks from runtime mechanisms before naming touched components.",
        "A matrix places syntax and type rules in the frontend, abstract operations in frontend IR lowering, storage and hashing in the runtime, ABI details at the target boundary, and nonlocal rewrites in control transformation.",
        "Use the attached architecture matrix to split the worked hash-table feature across frontend and runtime.",
        "matrix",
        headers=["Feature need", "Owning layer", "Hash-table example"],
        rows=[
            ["Syntax + static validity", "Frontend parser/type rules", "key/value operation checks"],
            ["Abstract operation lowering", "Frontend IR", "calls to table API"],
            ["Dynamic storage behavior", "Runtime", "allocate, hash, grow, clean up"],
            ["ABI / machine detail", "Target-aware lowering", "calling convention + layout"],
            ["Nonlocal control rewrite", "Control transformation", "only if feature changes CFG"],
        ],
        callout="A feature can span layers; the correct split follows the evidence and lifetime each layer owns.",
    ),
]


# LLVM Kaleidoscope: the P0 structural and temporal spine of the repository tour.
VISUALS += [
    V(
        "llvm", "llvm-kaleidoscope-token-contract", "llvm-token-contract-trace",
        "A token is a code plus transient payload",
        "Trace `def area` before the next token overwrites shared lexer metadata",
        "Read each token code together with the payload that must be copied before scanning continues.",
        "The source def area flows to tok_def with no identifier payload, then tok_identifier with IdentifierStr equal to area, then into a parser copy of the name before the lexer advances.",
        "Use the attached token trace to identify when the parser must copy `IdentifierStr` in the worked source.",
        "flow",
        items=[
            {"label": "source: def area", "mono": True, "state": "blue"},
            {"label": "tok_def", "mono": True, "note": "reserved keyword"},
            {"label": "tok_identifier", "mono": True, "note": "IdentifierStr = area"},
            {"label": "parser copies area", "mono": True, "state": "frontier"},
            {"label": "scan next token", "state": "mastered", "note": "shared payload may change"},
        ],
        edge_labels=["scan", "scan", "consume payload", "safe to advance"],
        callout="Token code alone is insufficient: identifier and numeric tokens carry metadata in shared lexer state.",
    ),
    V(
        "llvm", "llvm-kaleidoscope-expression-ast", "llvm-expression-ast-tree",
        "The operator node owns both operand subtrees",
        "`rate*2` becomes a BinaryExprAST with variable and number children",
        "Follow the source expression into the construct-specific AST nodes that preserve its behavior.",
        "A source box rate times 2 points to a BinaryExprAST star root. The root has a VariableExprAST rate left child and NumberExprAST 2.0 right child.",
        "Use the attached AST tree to reconstruct the worked `rate*2` expression.",
        "graph",
        nodes=[
            {"id": "source", "label": "rate * 2", "x": 210, "y": 180, "shape": "box", "w": 200, "mono": True, "state": "blue"},
            {"id": "binary", "label": "BinaryExprAST('*')", "x": 600, "y": 285, "shape": "box", "w": 270, "mono": True, "state": "frontier"},
            {"id": "left", "label": "VariableExprAST('rate')", "x": 390, "y": 500, "shape": "box", "w": 300, "mono": True, "state": "mastered"},
            {"id": "right", "label": "NumberExprAST(2.0)", "x": 810, "y": 500, "shape": "box", "w": 280, "mono": True, "state": "mastered"},
        ],
        edges=[("source", "binary", "abstract"), ("binary", "left", "LHS"), ("binary", "right", "RHS")],
        callout="Punctuation is gone; construct kind, operator, operand order, and literal/name values remain.",
    ),
    V(
        "llvm", "llvm-kaleidoscope-function-ast", "llvm-function-ast-composition",
        "A prototype is the callable interface; a function adds a body",
        "`extern hypot(x y);` creates a prototype without a FunctionAST implementation",
        "Separate signature data from body behavior when classifying the worked declaration.",
        "Three panels compare PrototypeAST fields, an extern declaration containing only the prototype, and a definition that combines the same prototype with an expression body in FunctionAST.",
        "Use the attached composition map to explain why the worked extern has no function body.",
        "panels",
        panels=[
            {"title": "PrototypeAST", "state": "blue", "lines": ["name: hypot", "arguments: x, y", "callable interface only"]},
            {"title": "extern hypot(x y);", "state": "good", "lines": ["creates/registers prototype", "no expression body", "no FunctionAST definition"]},
            {"title": "def hypot(x y) body", "state": "warn", "lines": ["same prototype shape", "body is an ExprAST", "FunctionAST = prototype + body"]},
        ],
    ),
    V(
        "llvm", "llvm-kaleidoscope-production-consumption", "llvm-production-consumption-tape",
        "A production stops before the first token owned by its caller",
        "ParseNumberExpr consumes number(6) and leaves `*` current",
        "Track the current-token cursor before and after the number production; do not consume the caller's operator.",
        "A token tape shows number 6 highlighted as consumed, star marked current and owned by binary parsing, and identifier x untouched to the right.",
        "Use the attached token tape to place the parser cursor after the worked number production.",
        "flow",
        items=[
            {"label": "current: number(6)", "mono": True, "state": "frontier"},
            {"label": "build NumberExprAST(6)", "mono": True, "state": "mastered"},
            {"label": "advance once", "state": "blue"},
            {"label": "current: *", "mono": True, "state": "frontier", "note": "owned by higher rule"},
            {"label": "identifier(x) untouched", "mono": True, "state": "blocked"},
        ],
        edge_labels=["consume", "return AST", "lookahead", "leave outside"],
        callout="Exact consumption is the recursive-descent contract: one production returns with its first outside token current.",
    ),
    V(
        "llvm", "llvm-kaleidoscope-identifier-expression-parsing", "llvm-identifier-lookahead-branch",
        "One lookahead distinguishes a variable from a call",
        "After copying `scale`, `+` means VariableExprAST; `(` would begin a call",
        "Follow the lookahead branch and leave the first outside token current.",
        "A branching graph starts after copying the name scale. Lookahead plus goes to VariableExprAST scale and leaves plus current. Lookahead left parenthesis goes to argument-list call parsing.",
        "Use the attached lookahead branch to classify the worked `scale+1` identifier expression.",
        "graph",
        nodes=[
            {"id": "copy", "label": "copy name: scale", "x": 265, "y": 330, "shape": "box", "w": 230, "mono": True, "state": "blue"},
            {"id": "plus", "label": "lookahead: +", "x": 575, "y": 205, "shape": "box", "w": 190, "mono": True, "state": "frontier"},
            {"id": "lparen", "label": "lookahead: (", "x": 575, "y": 455, "shape": "box", "w": 190, "mono": True, "state": "frontier"},
            {"id": "var", "label": "VariableExprAST('scale')", "x": 950, "y": 205, "shape": "box", "w": 300, "mono": True, "state": "mastered", "note": "+ remains current"},
            {"id": "call", "label": "parse argument list → CallExprAST", "x": 950, "y": 455, "shape": "box", "w": 330, "mono": True, "state": "mastered"},
        ],
        edges=[("copy", "plus", "not '('") , ("copy", "lparen", "is '('") , ("plus", "var", "variable"), ("lparen", "call", "call")],
        callout="Copy the identifier spelling before advancing; the shared lexer payload can be overwritten by the lookahead token.",
    ),
    V(
        "llvm", "llvm-kaleidoscope-precedence-climbing", "llvm-precedence-climbing-tree",
        "Tighter pending operators recurse into the right-hand side",
        "In `a+b*c`, `*` at 40 binds inside `+` at 20",
        "Compare the pending precedences and build the multiplication subtree before the addition root.",
        "A token row lists a plus b star c with precedences 20 and 40. The final tree has plus at the root, a as left child, and multiplication of b and c as the right subtree.",
        "Use the attached precedence tree to reproduce the grouping in the worked expression.",
        "graph",
        nodes=[
            {"id": "tokens", "label": "a  +20  b  *40  c", "x": 260, "y": 165, "shape": "box", "w": 320, "mono": True, "state": "blue"},
            {"id": "plus", "label": "+", "x": 650, "y": 260, "state": "frontier", "note": "root: precedence 20"},
            {"id": "a", "label": "a", "x": 470, "y": 465, "state": "mastered"},
            {"id": "mul", "label": "*", "x": 835, "y": 410, "state": "frontier", "note": "recursive RHS: 40 > 20"},
            {"id": "b", "label": "b", "x": 740, "y": 560, "state": "mastered"},
            {"id": "c", "label": "c", "x": 945, "y": 560, "state": "mastered"},
        ],
        edges=[("tokens", "plus", "parse"), ("plus", "a", "LHS"), ("plus", "mul", "RHS"), ("mul", "b", "LHS"), ("mul", "c", "RHS")],
        callout="Result: +(a, *(b, c)). Equal/lower pending precedence would return to the caller instead of recursing.",
    ),
    V(
        "llvm", "llvm-kaleidoscope-codegen-state", "llvm-codegen-state-ownership",
        "LLVM codegen state objects own different decisions",
        "An instruction's module ownership does not choose the IRBuilder insertion point",
        "Assign each codegen responsibility to context, module, builder, or named-value environment.",
        "Four panels list LLVMContext as type/constant uniquing context, Module as function and global owner, IRBuilder as current insertion point and instruction constructor, and NamedValues as source-name lookup.",
        "Use the attached ownership map to diagnose the misplaced fadd in the worked example.",
        "panels",
        panels=[
            {"title": "LLVMContext", "state": "blue", "lines": ["owns uniqued LLVM objects", "supplies type/constant context", "not a source symbol table"]},
            {"title": "Module", "state": "good", "lines": ["owns functions and globals", "registers declarations", "does not choose insertion block"]},
            {"title": "IRBuilder", "state": "warn", "lines": ["holds current insertion point", "creates instructions", "wrong block → inspect here"]},
            {"title": "NamedValues", "state": "plain", "lines": ["maps source names to values/addresses", "changes with lexical scope", "reports undeclared references"]},
        ],
    ),
    V(
        "llvm", "llvm-kaleidoscope-function-codegen", "llvm-function-codegen-pipeline",
        "A function is valid only after the whole assembly pipeline succeeds",
        "`def inc(x) x+1;` creates entry, scope, body IR, return, and verifier evidence",
        "Trace each invariant from prototype lookup through verified return emission.",
        "A six-stage pipeline shows create or find @inc, insert entry block, bind x, emit fadd x and 1, append ret, and verify the completed function.",
        "Use the attached function pipeline to order the steps in the worked definition.",
        "flow",
        items=[
            {"label": "create/find @inc", "mono": True, "state": "blue"},
            {"label": "insert entry block", "mono": True},
            {"label": "bind parameter x", "mono": True},
            {"label": "emit %sum = fadd x, 1", "mono": True, "state": "frontier"},
            {"label": "emit ret %sum", "mono": True},
            {"label": "verifyFunction(@inc)", "mono": True, "state": "mastered"},
        ],
        edge_labels=["signature", "scope", "body", "terminate", "check"],
        callout="Any body failure must trigger cleanup before a later definition can safely reuse the name.",
    ),
    V(
        "llvm", "llvm-kaleidoscope-jit-expression-lifecycle", "llvm-jit-expression-lifecycle",
        "A top-level expression has an ephemeral JIT lifetime",
        "`4+5;` is wrapped, compiled, invoked as 9.0, then removed",
        "Follow the anonymous module and resource tracker through add, lookup, call, and cleanup.",
        "A six-stage lifecycle shows source 4 plus 5, anonymous nullary function, add module with resource tracker, symbol lookup, call returning 9.0, and tracker removal.",
        "Use the attached lifecycle to explain when the worked anonymous expression ceases to exist.",
        "flow",
        items=[
            {"label": "source: 4+5;", "mono": True, "state": "blue"},
            {"label": "anonymous () → 9.0", "mono": True},
            {"label": "add module + tracker", "mono": True, "state": "frontier"},
            {"label": "lookup __anon_expr", "mono": True},
            {"label": "invoke → 9.0", "mono": True, "state": "mastered"},
            {"label": "tracker.remove()", "mono": True, "state": "danger"},
        ],
        edge_labels=["wrap", "compile", "publish", "call", "dispose"],
        callout="The submitted module is not mutated after handoff; the resource tracker owns the disposable allocation unit.",
    ),
    V(
        "llvm", "llvm-kaleidoscope-jit-module-lifetime", "llvm-jit-module-lifetime-lanes",
        "Persistent definitions and disposable expressions need separate allocation units",
        "Removing a shared tracker deletes both `testfunc` and `__anon_expr`",
        "Compare the unsafe shared module with isolated persistent and ephemeral modules.",
        "Three panels show unsafe shared tracker containing testfunc and anon expression, a persistent definition module with its own tracker, and a disposable expression module removed independently.",
        "Use the attached lifetime lanes to diagnose why `testfunc` disappears in the worked case.",
        "panels",
        panels=[
            {"title": "Unsafe shared tracker", "state": "bad", "lines": ["testfunc + __anon_expr together", "remove expression tracker", "both symbols disappear"]},
            {"title": "Persistent definition unit", "state": "good", "lines": ["testfunc in its own module", "kept for later calls", "duplicate-symbol policy still applies"]},
            {"title": "Disposable expression unit", "state": "blue", "lines": ["__anon_expr isolated", "lookup and invoke once", "remove without touching definitions"]},
        ],
    ),
    V(
        "llvm", "llvm-kaleidoscope-host-symbol-resolution", "llvm-host-symbol-resolution",
        "An extern declaration needs a resolver path to executable code",
        "`extern sin(x);` declares the signature; process lookup supplies the native address",
        "Trace the call from module declaration through the JIT resolver to the host implementation.",
        "A flow starts with extern sin prototype, continues to an unresolved declaration in the call module, then the JIT resolver searches the exported process symbols, finds native sin, patches the call, and executes it.",
        "Use the attached resolver path to explain how the worked declaration reaches the host `sin` implementation.",
        "flow",
        items=[
            {"label": "extern sin(x)", "mono": True, "state": "blue"},
            {"label": "module declaration @sin", "mono": True},
            {"label": "JIT unresolved lookup", "mono": True, "state": "frontier"},
            {"label": "exported process symbols"},
            {"label": "native sin address", "mono": True, "state": "mastered"},
            {"label": "patched call executes", "state": "mastered"},
        ],
        edge_labels=["declare", "reference", "search", "resolve", "invoke"],
        callout="A correct prototype is necessary but not sufficient: resolver policy and symbol export determine whether an address is found.",
    ),
    V(
        "llvm", "llvm-kaleidoscope-extension-slice", "llvm-extension-vertical-slice",
        "A language feature is an end-to-end vertical slice",
        "Adding `tok_if` alone stops at the parser boundary",
        "Trace one conditional feature through every layer and identify the first omitted contract.",
        "A six-stage vertical slice shows keyword token, IfExprAST, ParsePrimary dispatch and grammar, CFG and PHI codegen, runtime behavior, and stage/integration tests. The parser stage is highlighted as missing in the worked partial change.",
        "Use the attached extension slice to locate the first missing change in the worked `tok_if` patch.",
        "flow",
        items=[
            {"label": "lexer: tok_if", "mono": True, "state": "mastered"},
            {"label": "AST: IfExprAST", "mono": True},
            {"label": "parser: ParsePrimary case", "mono": True, "state": "danger", "note": "missing in worked patch"},
            {"label": "codegen: CFG + PHI", "mono": True},
            {"label": "runtime semantics"},
            {"label": "stage + integration tests", "state": "frontier"},
        ],
        edge_labels=["represent", "recognize", "lower", "execute", "verify"],
        callout="The first omitted stage predicts the symptom: lexing succeeds, but `if` is rejected as an expression start.",
    ),
]


# Latin: exact morphology, syllable, case-role, and word-order views.  Sound
# values remain audio-first and are intentionally not faked with static images.
VISUALS += [
    V(
        "latin", "latin-syllable-count", "latin-poenae-nuclei",
        "Count nuclei, not printed vowel letters",
        "In poenae, oe and ae each form one diphthong nucleus",
        "Group the vowel letters into nuclei before counting the two syllables poe-nae.",
        "The word poenae is split into two large groups, poe and nae. Within them, oe and ae are bracketed as one nucleus each, producing a total of two syllables.",
        "Use the attached nucleus grouping to count the syllables in the worked word before reading its division.",
        "panels",
        panels=[
            {"title": "poe", "state": "good", "lines": ["p = onset", "oe = one diphthong nucleus", "one nucleus → one syllable"]},
            {"title": "nae", "state": "good", "lines": ["n = onset", "ae = one diphthong nucleus", "one nucleus → one syllable"]},
            {"title": "Result", "state": "blue", "lines": ["2 vowel nuclei", "therefore 2 syllables", "poe-nae"]},
        ],
    ),
    V(
        "latin", "latin-syllable-division", "latin-amabilis-division",
        "A single intervocalic consonant begins the next syllable",
        "Apply the boundary rule repeatedly in amābilis",
        "Place each syllable boundary immediately before a single consonant between vowel nuclei.",
        "Amābilis appears as four syllable cards a, mā, bi, and lis. Boundary markers fall before m, b, and l because each is a single consonant between vowel nuclei.",
        "Use the attached boundary trace to justify every split in the worked word.",
        "flow",
        items=[
            {"label": "a", "state": "mastered", "note": "first nucleus"},
            {"label": "mā", "state": "mastered", "note": "m begins next syllable"},
            {"label": "bi", "state": "mastered", "note": "b begins next syllable"},
            {"label": "lis", "state": "mastered", "note": "l begins next syllable"},
        ],
        edge_labels=["boundary", "boundary", "boundary"],
        callout="Division: a-mā-bi-lis. Each displayed boundary is licensed by the single-intervocalic-consonant rule.",
    ),
    V(
        "latin", "case-role-order", "latin-case-role-order-map",
        "Endings preserve roles when word order changes",
        "Domina remains subject; fīliam remains object in both orders",
        "Track the -a and -am endings across the reordered clauses instead of assigning roles by position.",
        "Two panels show Domina fīliam amat and Fīliam domina amat. In both, domina ending a is linked to subject and fīliam ending am is linked to direct object.",
        "Use the attached reordered clauses to recover subject and object from endings in the worked example.",
        "panels",
        panels=[
            {"title": "Domina fīliam amat", "state": "good", "lines": ["domin-a → nominative subject", "fīli-am → accusative object", "amat → loves"]},
            {"title": "Fīliam domina amat", "state": "blue", "lines": ["fīli-am is still object", "domin-a is still subject", "fronting changes emphasis, not role"]},
            {"title": "Invariant meaning", "state": "warn", "lines": ["The lady loves the daughter", "Roles come from case endings", "Position is not the primary decoder"]},
        ],
    ),
    V(
        "latin", "first-declension-core-forms", "latin-first-declension-core-matrix",
        "Early first-declension case and number grid",
        "The same -ae spelling can name different case-number cells",
        "Locate each ending in the matrix, then use clause evidence to resolve an ambiguous -ae form.",
        "A three-column matrix lists nominative, genitive, and accusative forms for singular and plural: a, ae, am and ae, ārum, ās. Both nominative plural and genitive singular contain ae.",
        "Use the attached case-number matrix to analyze domina and dominae in the worked sentences.",
        "matrix",
        headers=["Number", "Nominative", "Genitive", "Accusative"],
        rows=[
            ["Singular", "-a  subject", "-ae  possessor", "-am  object"],
            ["Plural", "-ae  subject", "-ārum  possessor", "-ās  object"],
            ["Context test", "verb number", "ownership relation", "action receiver"],
        ],
        callout="dominae is ambiguous in isolation: context distinguishes nominative plural from genitive singular.",
    ),
    V(
        "latin", "core-case-translation", "latin-three-case-parse",
        "Parse case roles before reordering into English",
        "Fīlia agricolae nautam amat coordinates subject, possessor, and object",
        "Follow each ending to its role, then assemble the English dependency structure.",
        "Fīlia is marked nominative subject, agricolae genitive possessor of fīlia, nautam accusative direct object, and amat the verb. Arrows show agricolae owns fīlia and fīlia acts on nautam.",
        "Use the attached dependency parse to construct the worked translation from roles rather than Latin word order.",
        "graph",
        nodes=[
            {"id": "farmer", "label": "agricol-ae", "x": 230, "y": 205, "shape": "box", "w": 210, "state": "frontier", "note": "genitive possessor"},
            {"id": "daughter", "label": "fīli-a", "x": 430, "y": 390, "shape": "box", "w": 180, "state": "mastered", "note": "nominative subject"},
            {"id": "verb", "label": "amat", "x": 700, "y": 390, "shape": "box", "w": 160, "state": "blue", "note": "loves"},
            {"id": "sailor", "label": "naut-am", "x": 970, "y": 390, "shape": "box", "w": 190, "state": "danger", "note": "accusative object"},
        ],
        edges=[("farmer", "daughter", "possesses"), ("daughter", "verb", "subject"), ("verb", "sailor", "direct object")],
        callout="English dependency: [the farmer’s daughter] — loves → [the sailor].",
    ),
    V(
        "latin", "first-declension-adjectives", "latin-adjective-agreement-map",
        "Adjective endings copy three noun features",
        "In silva magna, both words are feminine nominative singular",
        "Match case, number, and gender across the noun-adjective link; do not match only the final letters.",
        "Silva and magna are connected through three feature badges: feminine, nominative, and singular. The adjective describes silva because all three agreement features match.",
        "Use the attached feature match to justify the adjective form in the worked phrase.",
        "graph",
        nodes=[
            {"id": "noun", "label": "silv-a", "x": 220, "y": 340, "shape": "box", "w": 190, "state": "mastered", "note": "noun: forest"},
            {"id": "gender", "label": "feminine", "x": 500, "y": 205, "shape": "box", "w": 175, "state": "frontier"},
            {"id": "case", "label": "nominative", "x": 500, "y": 340, "shape": "box", "w": 175, "state": "frontier"},
            {"id": "number", "label": "singular", "x": 500, "y": 475, "shape": "box", "w": 175, "state": "frontier"},
            {"id": "adj", "label": "magn-a", "x": 830, "y": 340, "shape": "box", "w": 190, "state": "blue", "note": "adjective: large"},
        ],
        edges=[("noun", "gender", "has"), ("noun", "case", "has"), ("noun", "number", "has"), ("gender", "adj", "matches"), ("case", "adj", "matches"), ("number", "adj", "matches")],
        callout="Agreement is a three-feature constraint. A matching final letter alone is not sufficient evidence.",
    ),
    V(
        "latin", "latin-clause-order", "latin-clause-order-template",
        "A neutral clause template makes departures visible",
        "Subject → modifier → indirect object → direct object → adverb → verb",
        "Assign each word in the worked clause to its template slot while preserving its case-coded role.",
        "Six ordered cards show fīlia as subject, mea as modifier, agricolīs as indirect object, cēnam as direct object, nōn as adverb, and parat as verb.",
        "Use the attached clause template to parse the worked sentence before interpreting its neutral information structure.",
        "flow",
        items=[
            {"label": "fīlia", "state": "mastered", "note": "subject"},
            {"label": "mea", "state": "blue", "note": "modifier"},
            {"label": "agricolīs", "state": "frontier", "note": "indirect object"},
            {"label": "cēnam", "state": "danger", "note": "direct object"},
            {"label": "nōn", "note": "adverb"},
            {"label": "parat", "state": "mastered", "note": "verb"},
        ],
        edge_labels=["", "", "", "", ""],
        callout="Changing the order may change emphasis, but the endings continue to carry grammatical roles.",
    ),
]


def write_assets(visuals: Iterable[Visual]) -> None:
    for visual in visuals:
        course_path = COURSES[visual.course]
        asset_dir = course_path.parent / "assets"
        asset_dir.mkdir(parents=True, exist_ok=True)
        renderer = RENDERERS[visual.kind]
        (asset_dir / visual.output_name).write_text(renderer(visual), encoding="utf-8")


def update_graphs(visuals: Iterable[Visual]) -> dict[str, int]:
    grouped: dict[str, list[Visual]] = {}
    for visual in visuals:
        grouped.setdefault(visual.course, []).append(visual)

    counts: dict[str, int] = {}
    for course_key, course_visuals in grouped.items():
        course_path = COURSES[course_key]
        course = json.loads(course_path.read_text(encoding="utf-8"))
        nodes = {node["id"]: node for node in course["nodes"]}
        assets = {asset["id"]: asset for asset in course.setdefault("media_assets", [])}
        for visual in course_visuals:
            if visual.node not in nodes:
                raise ValueError(f"{course_path}: missing node {visual.node}")
            node = nodes[visual.node]
            knowledge_points = node.get("knowledge_points", [])
            if visual.kp_index >= len(knowledge_points):
                raise ValueError(f"{course_path}: {visual.node} missing KP index {visual.kp_index}")
            kp = knowledge_points[visual.kp_index]
            examples = kp.get("examples") or ([kp["example"]] if kp.get("example") else [])
            if not examples:
                raise ValueError(f"{course_path}: {visual.node} has no worked example")
            if not examples[0].startswith(visual.lead):
                examples[0] = f"{visual.lead} {examples[0]}"
            kp["examples"] = examples
            kp["example"] = examples[0]

            example_media = kp.setdefault("example_media", [])
            binding = next((entry for entry in example_media if entry.get("example_index") == 0), None)
            if binding is None:
                binding = {"example_index": 0, "media": []}
                example_media.append(binding)
            if not any(ref.get("asset_id") == visual.asset_id for ref in binding["media"]):
                binding["media"].append({"asset_id": visual.asset_id, "role": visual.role, "presentation": "wide"})

            asset = {
                "id": visual.asset_id,
                "kind": "image",
                "src": f"assets/{visual.output_name}",
                "mime_type": "image/svg+xml",
                "alt": visual.alt,
                "caption": visual.caption,
                "metadata": {
                    "generator": "skills/course-graph-builder/scripts/generate_acquisition_visuals.py",
                    "generation_method": "deterministic accessible SVG",
                    "source_node": visual.node,
                    "license": "original project asset; repository policy applies",
                    "color_dependency": "none; labels, position, shape, and line style carry meaning",
                    "instructional_use": "first worked example during acquisition",
                },
            }
            if visual.asset_id in assets:
                assets[visual.asset_id].clear()
                assets[visual.asset_id].update(asset)
            else:
                course["media_assets"].append(asset)
                assets[visual.asset_id] = asset

        course_path.write_text(json.dumps(course, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")
        counts[course_key] = len(course_visuals)
    return counts


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--assets-only", action="store_true", help="regenerate SVG files without modifying course JSON")
    parser.add_argument("--course", choices=sorted(COURSES), help="generate only one registered course")
    return parser.parse_args()


def main() -> int:
    args = parse_args()
    visuals = [visual for visual in VISUALS if not args.course or visual.course == args.course]
    if not visuals:
        raise SystemExit("No acquisition visual specifications were registered")
    keys = [(visual.course, visual.asset_id) for visual in visuals]
    if len(keys) != len(set(keys)):
        raise SystemExit("Duplicate course/asset ID in visual specifications")
    write_assets(visuals)
    counts = {} if args.assets_only else update_graphs(visuals)
    print(json.dumps({"visuals": len(visuals), "courses": counts, "assets_only": args.assets_only}, indent=2))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
