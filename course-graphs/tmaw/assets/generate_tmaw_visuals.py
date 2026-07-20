#!/usr/bin/env python3
"""Generate the accessible SVG evidence artifacts used by the TMAW course."""

from __future__ import annotations

from html import escape
from pathlib import Path


OUT = Path(__file__).resolve().parent
BG = "#f8fafc"
INK = "#0f172a"
MUTED = "#475569"
GRID = "#cbd5e1"
TEAL = "#0f766e"
TEAL_LIGHT = "#99f6e4"
BLUE = "#2563eb"
BLUE_LIGHT = "#bfdbfe"
GOLD = "#d97706"
GOLD_LIGHT = "#fde68a"
RED = "#b91c1c"
RED_LIGHT = "#fecaca"
SLATE = "#64748b"
SLATE_LIGHT = "#e2e8f0"


def doc(title: str, desc: str, body: str, *, width: int = 960, height: int = 560) -> str:
    return f'''<svg xmlns="http://www.w3.org/2000/svg" width="{width}" height="{height}" viewBox="0 0 {width} {height}" role="img" aria-labelledby="title desc">
  <title id="title">{escape(title)}</title>
  <desc id="desc">{escape(desc)}</desc>
  <rect width="100%" height="100%" fill="{BG}"/>
  <style>
    text {{ font-family: Inter, ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif; }}
    .title {{ font-size: 28px; font-weight: 750; }}
    .subtitle {{ font-size: 15px; fill: {MUTED}; }}
    .axis {{ font-size: 14px; fill: {MUTED}; }}
    .label {{ font-size: 16px; font-weight: 650; }}
    .value {{ font-size: 15px; font-weight: 750; }}
    .small {{ font-size: 13px; fill: {MUTED}; }}
  </style>
{body}
</svg>
'''


def heading(title: str, subtitle: str) -> str:
    return f'''  <text class="title" x="48" y="48">{escape(title)}</text>
  <text class="subtitle" x="48" y="76">{escape(subtitle)}</text>'''


def axes(*, left: int = 94, top: int = 118, right: int = 910, bottom: int = 475, y_ticks: tuple[int, ...] = (0, 20, 40, 60, 80, 100), y_label: str = "Percent") -> str:
    parts = [
        f'  <line x1="{left}" y1="{top}" x2="{left}" y2="{bottom}" stroke="{INK}" stroke-width="2"/>',
        f'  <line x1="{left}" y1="{bottom}" x2="{right}" y2="{bottom}" stroke="{INK}" stroke-width="2"/>',
    ]
    span = bottom - top
    max_tick = max(y_ticks)
    for tick in y_ticks:
        y = bottom - span * tick / max_tick
        parts.append(f'  <line x1="{left}" y1="{y:.1f}" x2="{right}" y2="{y:.1f}" stroke="{GRID}" stroke-width="1"/>')
        parts.append(f'  <text class="axis" x="{left - 12}" y="{y + 5:.1f}" text-anchor="end">{tick}</text>')
    parts.append(f'  <text class="axis" transform="translate(25 {(top + bottom) / 2}) rotate(-90)" text-anchor="middle">{escape(y_label)}</text>')
    return "\n".join(parts)


def grouped_bar_plot(
    *,
    title: str,
    subtitle: str,
    groups: list[str],
    first_label: str,
    first_values: list[int],
    second_label: str,
    second_values: list[int],
    first_color: str,
    second_color: str,
    desc: str,
) -> str:
    left, top, bottom = 94, 128, 460
    span = bottom - top
    centers = [300, 680]
    bar_w = 88
    pieces = [heading(title, subtitle), axes(left=left, top=top, bottom=bottom)]
    for index, center in enumerate(centers):
        for offset, value, color in (
            (-bar_w - 8, first_values[index], first_color),
            (8, second_values[index], second_color),
        ):
            x = center + offset
            h = span * value / 100
            y = bottom - h
            pieces.append(f'  <rect x="{x}" y="{y:.1f}" width="{bar_w}" height="{h:.1f}" rx="7" fill="{color}"/>')
            pieces.append(f'  <text class="value" x="{x + bar_w / 2:.1f}" y="{y - 9:.1f}" text-anchor="middle">{value}%</text>')
        pieces.append(f'  <text class="label" x="{center}" y="492" text-anchor="middle">{escape(groups[index])}</text>')
    pieces.extend(
        [
            f'  <rect x="270" y="518" width="18" height="18" rx="3" fill="{first_color}"/>',
            f'  <text class="axis" x="298" y="532">{escape(first_label)}</text>',
            f'  <rect x="545" y="518" width="18" height="18" rx="3" fill="{second_color}"/>',
            f'  <text class="axis" x="573" y="532">{escape(second_label)}</text>',
        ]
    )
    return doc(title, desc, "\n".join(pieces))


def strategy_adoption() -> str:
    return grouped_bar_plot(
        title="Immediate fluency and delayed retention",
        subtitle="Matched groups • same instructional time • independent tests",
        groups=["Immediately after practice", "30-day delayed test"],
        first_label="Passive review",
        first_values=[88, 46],
        second_label="Retrieval practice",
        second_values=[72, 78],
        first_color=SLATE,
        second_color=TEAL,
        desc="Passive review scores 88 percent immediately and 46 percent after 30 days. Retrieval practice scores 72 percent immediately and 78 percent after 30 days.",
    )


def fourfold_rate() -> str:
    body = [
        heading("Comparable retained mastery per study hour", "Constructed matched-cohort comparison"),
        '  <text class="axis" x="112" y="132">0</text>',
        '  <text class="axis" x="900" y="132" text-anchor="end">0.8 retained units/hour</text>',
        f'  <line x1="112" y1="145" x2="900" y2="145" stroke="{INK}" stroke-width="2"/>',
    ]
    for x, label in ((112, "0"), (309, "0.2"), (506, "0.4"), (703, "0.6"), (900, "0.8")):
        body.append(f'  <line x1="{x}" y1="138" x2="{x}" y2="455" stroke="{GRID}"/>')
        body.append(f'  <text class="axis" x="{x}" y="478" text-anchor="middle">{label}</text>')
    rows = [
        (210, "Classroom cohort", 0.2, SLATE, "24 retained units ÷ 120 hours"),
        (350, "Adaptive cohort", 0.8, TEAL, "84 retained units ÷ 105 hours"),
    ]
    for y, label, value, color, detail in rows:
        width = 788 * value / 0.8
        body.append(f'  <text class="label" x="112" y="{y - 18}">{label}</text>')
        body.append(f'  <rect x="112" y="{y}" width="{width:.1f}" height="58" rx="10" fill="{color}"/>')
        body.append(f'  <text x="{130 if width > 170 else 112 + width + 12:.1f}" y="{y + 36}" class="value" fill="white">{value:.1f} units/hour</text>')
        body.append(f'  <text class="small" x="112" y="{y + 84}">{detail}</text>')
    body.append('  <text class="small" x="112" y="530">Units are comparable and assessed after the same retention interval.</text>')
    return doc(
        "Comparable retained mastery per study hour",
        "The classroom cohort mastered 24 units in 120 hours, or 0.2 per hour. The adaptive cohort mastered 84 units in 105 hours, or 0.8 per hour.",
        "\n".join(body),
    )


def memory_flow() -> str:
    body = [heading("One learner's procedure trace", "Follow the evidence from exposure to a delayed test")]
    boxes = [
        (42, 172, 185, 160, BLUE_LIGHT, "1", "Symbols displayed", ["Procedure and worked", "steps are visible"]),
        (278, 172, 185, 160, GOLD_LIGHT, "2", "Attends and manipulates", ["Learner follows each", "transformation"]),
        (514, 172, 185, 160, TEAL_LIGHT, "3", "Immediate repetition", ["Correct while the", "steps remain visible"]),
        (750, 172, 168, 160, RED_LIGHT, "4", "48 hours later", ["Source removed; cannot", "reconstruct procedure"]),
    ]
    for i, (x, y, w, h, color, n, title, lines) in enumerate(boxes):
        body.append(f'  <rect x="{x}" y="{y}" width="{w}" height="{h}" rx="18" fill="{color}" stroke="{INK}" stroke-width="2"/>')
        body.append(f'  <circle cx="{x + 28}" cy="{y + 29}" r="17" fill="{INK}"/>')
        body.append(f'  <text x="{x + 28}" y="{y + 35}" text-anchor="middle" font-size="15" font-weight="750" fill="white">{n}</text>')
        body.append(f'  <text class="label" x="{x + 18}" y="{y + 70}">{escape(title)}</text>')
        for j, line in enumerate(lines):
            body.append(f'  <text class="axis" x="{x + 18}" y="{y + 102 + j * 24}">{escape(line)}</text>')
        if i < len(boxes) - 1:
            x1 = x + w + 8
            x2 = boxes[i + 1][0] - 8
            body.append(f'  <line x1="{x1}" y1="252" x2="{x2}" y2="252" stroke="{INK}" stroke-width="3"/>')
            body.append(f'  <polygon points="{x2},252 {x2 - 12},245 {x2 - 12},259" fill="{INK}"/>')
    body.extend(
        [
            f'  <rect x="42" y="390" width="876" height="98" rx="14" fill="white" stroke="{GRID}" stroke-width="2"/>',
            '  <text class="label" x="65" y="425">Observed evidence</text>',
            '  <text class="axis" x="65" y="455">Correct performance occurs only while the full procedure remains perceptually available.</text>',
            '  <text class="axis" x="65" y="479">The only delayed, source-free observation is an unsuccessful reconstruction.</text>',
        ]
    )
    return doc("One learner's procedure trace", "Symbols are displayed, the learner manipulates and repeats visible steps, and cannot reconstruct the procedure 48 hours later without the source.", "\n".join(body))


def arrow(x1: int, y1: int, x2: int, y2: int, *, color: str = INK, label: str | None = None) -> str:
    mx, my = (x1 + x2) / 2, (y1 + y2) / 2
    label_svg = f'<text class="small" x="{mx:.1f}" y="{my - 10:.1f}" text-anchor="middle">{escape(label)}</text>' if label else ""
    return f'''  <line x1="{x1}" y1="{y1}" x2="{x2}" y2="{y2}" stroke="{color}" stroke-width="3"/>
  <polygon points="{x2},{y2} {x2 - 12},{y2 - 7} {x2 - 12},{y2 + 7}" fill="{color}"/>
  {label_svg}'''


def node(x: int, y: int, label: str, *, mastered: bool = False, subtitle: str | None = None) -> str:
    fill = TEAL if mastered else "white"
    text_fill = "white" if mastered else INK
    extra = f'<text class="small" x="{x}" y="{y + 52}" text-anchor="middle">{escape(subtitle)}</text>' if subtitle else ""
    return f'''  <circle cx="{x}" cy="{y}" r="38" fill="{fill}" stroke="{INK}" stroke-width="3"/>
  <text x="{x}" y="{y + 7}" text-anchor="middle" font-size="21" font-weight="800" fill="{text_fill}">{escape(label)}</text>
  {extra}'''


def frontier_map() -> str:
    body = [heading("Learner-specific prerequisite graph", "Arrows point from prerequisite to dependent")]
    body.extend(
        [
            arrow(188, 185, 390, 230),
            arrow(188, 340, 390, 250),
            arrow(188, 340, 390, 385),
            arrow(188, 470, 390, 405),
            arrow(468, 240, 700, 240),
            node(150, 175, "P", mastered=True, subtitle="mastered"),
            node(150, 340, "Q", mastered=True, subtitle="mastered"),
            node(150, 475, "T", mastered=False, subtitle="unmastered"),
            node(430, 240, "R", mastered=False, subtitle="unmastered"),
            node(430, 395, "S", mastered=False, subtitle="unmastered"),
            node(738, 240, "U", mastered=False, subtitle="unmastered"),
            f'  <rect x="690" y="420" width="220" height="90" rx="12" fill="white" stroke="{GRID}"/>',
            f'  <circle cx="720" cy="450" r="13" fill="{TEAL}" stroke="{INK}"/><text class="axis" x="746" y="455">Mastered</text>',
            f'  <circle cx="720" cy="485" r="13" fill="white" stroke="{INK}"/><text class="axis" x="746" y="490">Unmastered</text>',
        ]
    )
    return doc("Learner-specific prerequisite graph", "Mastered P and Q point to unmastered R. Q and unmastered T point to S. R points to U.", "\n".join(body))


def variable_practice() -> str:
    left, right, top, bottom = 100, 900, 125, 470
    attempts = range(1, 7)
    series = {
        "Learner A": ([55, 72, 82, 88, 91, 93], TEAL),
        "Learner B": ([40, 55, 68, 76, 82, 86], BLUE),
        "Learner C": ([35, 50, 62, 74, 81, 76], GOLD),
    }
    body = [heading("Accuracy by practice attempt", "Mastery rule: at least 80% on two consecutive attempts"), axes(left=left, right=right, top=top, bottom=bottom)]
    threshold_y = bottom - (bottom - top) * 0.8
    body.append(f'  <line x1="{left}" y1="{threshold_y:.1f}" x2="{right}" y2="{threshold_y:.1f}" stroke="{RED}" stroke-width="3" stroke-dasharray="10 8"/>')
    body.append(f'  <text class="small" x="{right - 4}" y="{threshold_y - 10:.1f}" text-anchor="end">80% threshold</text>')
    for attempt in attempts:
        x = left + (attempt - 1) * (right - left) / 5
        body.append(f'  <text class="axis" x="{x:.1f}" y="498" text-anchor="middle">{attempt}</text>')
    body.append('  <text class="axis" x="500" y="526" text-anchor="middle">Practice attempt</text>')
    for label, (values, color) in series.items():
        points = []
        for i, value in enumerate(values):
            x = left + i * (right - left) / 5
            y = bottom - (bottom - top) * value / 100
            points.append(f"{x:.1f},{y:.1f}")
            body.append(f'  <circle cx="{x:.1f}" cy="{y:.1f}" r="6" fill="{color}" stroke="white" stroke-width="2"/>')
        body.append(f'  <polyline points="{" ".join(points)}" fill="none" stroke="{color}" stroke-width="4"/>')
    for x, label, color in ((300, "Learner A", TEAL), (470, "Learner B", BLUE), (640, "Learner C", GOLD)):
        body.append(f'  <line x1="{x}" y1="95" x2="{x + 28}" y2="95" stroke="{color}" stroke-width="5"/><text class="axis" x="{x + 38}" y="100">{label}</text>')
    return doc("Accuracy by practice attempt", "Line plot with learner A scores 55,72,82,88,91,93; learner B 40,55,68,76,82,86; learner C 35,50,62,74,81,76. Mastery is 80 percent twice consecutively.", "\n".join(body))


def spacing_strength() -> str:
    left, right, top, bottom = 105, 905, 125, 465
    body = [heading("Recall strength across 30 days", "Both schedules contain four successful reviews")]
    body.extend(
        [
            f'  <line x1="{left}" y1="{top}" x2="{left}" y2="{bottom}" stroke="{INK}" stroke-width="2"/>',
            f'  <line x1="{left}" y1="{bottom}" x2="{right}" y2="{bottom}" stroke="{INK}" stroke-width="2"/>',
            f'  <text class="axis" transform="translate(28 295) rotate(-90)" text-anchor="middle">Qualitative recall strength</text>',
            f'  <text class="axis" x="505" y="522" text-anchor="middle">Day</text>',
        ]
    )
    for day in (0, 5, 10, 15, 20, 25, 30):
        x = left + (right - left) * day / 30
        body.append(f'  <line x1="{x:.1f}" y1="{top}" x2="{x:.1f}" y2="{bottom}" stroke="{GRID}"/>')
        body.append(f'  <text class="axis" x="{x:.1f}" y="493" text-anchor="middle">{day}</text>')
    massed = [(0, 0.96), (1, 1.0), (5, 0.72), (10, 0.5), (15, 0.34), (20, 0.23), (25, 0.16), (30, 0.11)]
    distributed = [(0, 0.82), (1, 0.96), (4, 0.68), (4.1, 1.0), (12, 0.62), (12.1, 1.0), (24, 0.58), (24.1, 1.0), (30, 0.74)]
    for points_data, color in ((massed, SLATE), (distributed, TEAL)):
        points = []
        for day, strength in points_data:
            x = left + (right - left) * day / 30
            y = bottom - (bottom - top) * strength
            points.append(f"{x:.1f},{y:.1f}")
        body.append(f'  <polyline points="{" ".join(points)}" fill="none" stroke="{color}" stroke-width="5" stroke-linejoin="round"/>')
    for day in (1,):
        x = left + (right - left) * day / 30
        body.append(f'  <circle cx="{x:.1f}" cy="{top + 12}" r="10" fill="{SLATE}"/><text class="small" x="{x + 15:.1f}" y="{top + 17}">4 massed reviews</text>')
    for day in (1, 4, 12, 24):
        x = left + (right - left) * day / 30
        body.append(f'  <circle cx="{x:.1f}" cy="{bottom + 24}" r="7" fill="{TEAL}"/>')
    body.extend(
        [
            f'  <line x1="580" y1="95" x2="610" y2="95" stroke="{SLATE}" stroke-width="5"/><text class="axis" x="620" y="100">Massed on day 1</text>',
            f'  <line x1="760" y1="95" x2="790" y2="95" stroke="{TEAL}" stroke-width="5"/><text class="axis" x="800" y="100">Days 1, 4, 12, 24</text>',
        ]
    )
    return doc("Recall strength across 30 days", "Massed reviews all occur on day one and decay to low strength. Distributed reviews on days 1, 4, 12, and 24 restore strength and end higher on day 30.", "\n".join(body))


def interleaving_results() -> str:
    return grouped_bar_plot(
        title="Blocked and mixed practice",
        subtitle="Same total practice • methods acquired before the pilot",
        groups=["Practice accuracy", "Delayed method selection"],
        first_label="Blocked practice",
        first_values=[92, 58],
        second_label="Mixed practice",
        second_values=[76, 84],
        first_color=BLUE,
        second_color=GOLD,
        desc="Blocked practice scores 92 percent during practice and 58 percent on delayed method selection. Mixed practice scores 76 percent during practice and 84 percent on delayed method selection.",
    )


def fire_flow() -> str:
    body = [heading("FIRe positive-evidence path", "Arrows point from an advanced task toward exercised components")]
    xs = [150, 370, 590, 810]
    labels = ["D", "C", "B", "A"]
    weights = ["0.6", "0.5", "1.0"]
    colors = [BLUE, TEAL, GOLD, SLATE]
    for i in range(3):
        body.append(arrow(xs[i] + 46, 270, xs[i + 1] - 46, 270, color=INK, label=f"weight {weights[i]}"))
    for x, label, color in zip(xs, labels, colors):
        body.append(f'  <circle cx="{x}" cy="270" r="54" fill="{color}" stroke="{INK}" stroke-width="3"/>')
        body.append(f'  <text x="{x}" y="280" text-anchor="middle" font-size="30" font-weight="800" fill="white">{label}</text>')
    body.extend(
        [
            '  <text class="label" x="150" y="360" text-anchor="middle">Advanced task</text>',
            '  <text class="label" x="810" y="360" text-anchor="middle">Earlier component</text>',
            f'  <rect x="165" y="420" width="630" height="74" rx="14" fill="white" stroke="{GRID}"/>',
            '  <text class="axis" x="190" y="452">A successful D attempt can contribute positive evidence along D → C → B → A.</text>',
            '  <text class="axis" x="190" y="478">Partial encompassing weights discount the contribution before the full B → A link.</text>',
        ]
    )
    return doc("FIRe positive-evidence path", "D points to C with weight 0.6, C points to B with 0.5, and B points to A with 1.0.", "\n".join(body))


def speed_heatmap() -> str:
    body = [heading("Expected learner-topic speed", "Model: speed = learner ability ÷ topic difficulty")]
    col_labels = [("Easy", "0.7"), ("Medium", "1.0"), ("Hard", "1.4")]
    row_labels = [("High", "1.4"), ("Medium", "1.0"), ("Low", "0.6")]
    values = [[2.00, 1.40, 1.00], [1.43, 1.00, 0.71], [0.86, 0.60, 0.43]]
    colors = [["#115e59", "#0f766e", "#14b8a6"], ["#0f766e", "#14b8a6", "#99f6e4"], ["#5eead4", "#99f6e4", "#ccfbf1"]]
    start_x, start_y, cell_w, cell_h = 300, 160, 180, 105
    body.append('  <text class="label" x="570" y="115" text-anchor="middle">Topic difficulty</text>')
    body.append('  <text class="label" transform="translate(90 330) rotate(-90)" text-anchor="middle">Learner ability</text>')
    for j, (name, value) in enumerate(col_labels):
        x = start_x + j * cell_w + cell_w / 2
        body.append(f'  <text class="label" x="{x}" y="140" text-anchor="middle">{name} ({value})</text>')
    for i, (name, value) in enumerate(row_labels):
        y = start_y + i * cell_h + cell_h / 2
        body.append(f'  <text class="label" x="{start_x - 24}" y="{y + 6}" text-anchor="end">{name} ({value})</text>')
        for j in range(3):
            x = start_x + j * cell_w
            cell_y = start_y + i * cell_h
            body.append(f'  <rect x="{x}" y="{cell_y}" width="{cell_w}" height="{cell_h}" fill="{colors[i][j]}" stroke="white" stroke-width="4"/>')
            text_color = "white" if i + j < 2 else INK
            body.append(f'  <text x="{x + cell_w / 2}" y="{cell_y + 62}" text-anchor="middle" font-size="25" font-weight="800" fill="{text_color}">{values[i][j]:.2f}</text>')
    body.append('  <text class="small" x="570" y="510" text-anchor="middle">Higher values indicate faster expected learning/review under this simplified constructed model.</text>')
    return doc("Expected learner-topic speed", "A three by three heatmap of ability divided by difficulty, from 2.00 for high ability and easy topic to 0.43 for low ability and hard topic.", "\n".join(body))


def diagnostic_trace() -> str:
    body = [heading("Conflicting diagnostic evidence", "Prerequisite chain with response outcome and duration")]
    body.extend(
        [
            arrow(250, 270, 445, 270),
            arrow(515, 270, 710, 270),
            node(205, 270, "A"),
            node(480, 270, "B"),
            node(755, 270, "C"),
            f'  <rect x="105" y="360" width="250" height="105" rx="14" fill="{RED_LIGHT}" stroke="{RED}" stroke-width="2"/>',
            '  <text class="label" x="130" y="395">A • direct response</text>',
            '  <text class="axis" x="130" y="427">Incorrect • 0.6× expected time</text>',
            '  <text class="small" x="130" y="452">Fast negative evidence</text>',
            f'  <rect x="605" y="360" width="250" height="105" rx="14" fill="{TEAL_LIGHT}" stroke="{TEAL}" stroke-width="2"/>',
            '  <text class="label" x="630" y="395">C • direct response</text>',
            '  <text class="axis" x="630" y="427">Correct • 4.0× expected time</text>',
            '  <text class="small" x="630" y="452">Slow positive evidence</text>',
            f'  <rect x="405" y="125" width="150" height="60" rx="12" fill="white" stroke="{GRID}"/>',
            '  <text class="axis" x="480" y="150" text-anchor="middle">B untested</text>',
            '  <text class="small" x="480" y="174" text-anchor="middle">A → B → C</text>',
        ]
    )
    return doc("Conflicting diagnostic evidence", "In chain A to B to C, A is answered incorrectly in 0.6 expected time, C correctly in 4 expected time, and B is untested.", "\n".join(body))


def efficiency_curve() -> str:
    left, right, top, bottom = 115, 900, 125, 470
    body = [heading("Work rises reciprocally as efficiency falls", "Work multiplier = 1 ÷ learning efficiency")]
    body.extend(
        [
            f'  <line x1="{left}" y1="{top}" x2="{left}" y2="{bottom}" stroke="{INK}" stroke-width="2"/>',
            f'  <line x1="{left}" y1="{bottom}" x2="{right}" y2="{bottom}" stroke="{INK}" stroke-width="2"/>',
            f'  <text class="axis" transform="translate(30 300) rotate(-90)" text-anchor="middle">Work multiplier</text>',
            f'  <text class="axis" x="510" y="530" text-anchor="middle">Learning efficiency e</text>',
        ]
    )
    for mult in (1, 2, 3, 4):
        y = bottom - (mult - 1) * (bottom - top) / 3
        body.append(f'  <line x1="{left}" y1="{y:.1f}" x2="{right}" y2="{y:.1f}" stroke="{GRID}"/>')
        body.append(f'  <text class="axis" x="{left - 15}" y="{y + 5:.1f}" text-anchor="end">{mult}×</text>')
    for e in (0.25, 0.4, 0.5, 0.75, 1.0):
        x = left + (e - 0.25) / 0.75 * (right - left)
        body.append(f'  <text class="axis" x="{x:.1f}" y="500" text-anchor="middle">{e:g}</text>')
    curve_points = []
    for step in range(76):
        e = 0.25 + 0.01 * step
        mult = 1 / e
        x = left + (e - 0.25) / 0.75 * (right - left)
        y = bottom - (mult - 1) / 3 * (bottom - top)
        curve_points.append(f"{x:.1f},{y:.1f}")
    body.append(f'  <polyline points="{" ".join(curve_points)}" fill="none" stroke="{TEAL}" stroke-width="5"/>')
    for e in (0.25, 0.4, 0.5, 0.75, 1.0):
        mult = 1 / e
        x = left + (e - 0.25) / 0.75 * (right - left)
        y = bottom - (mult - 1) / 3 * (bottom - top)
        body.append(f'  <circle cx="{x:.1f}" cy="{y:.1f}" r="7" fill="{GOLD}" stroke="white" stroke-width="2"/>')
        body.append(f'  <text class="small" x="{x + 9:.1f}" y="{y - 10:.1f}">{mult:.2g}×</text>')
    return doc("Work rises reciprocally as efficiency falls", "Curve of work multiplier one divided by efficiency, marking 0.25 to 4, 0.4 to 2.5, 0.5 to 2, 0.75 to 1.33, and 1 to 1.", "\n".join(body))


def review_timelines() -> str:
    body = [heading("Equal scores, different evidence order", "Each timeline contains 4 correct and 2 incorrect responses")]
    timelines = [
        ("Timeline A", [False, False, True, True, True, True]),
        ("Timeline B", [True, True, True, True, False, False]),
        ("Timeline C", [True, False, True, False, True, True]),
    ]
    for row, (label, values) in enumerate(timelines):
        y = 165 + row * 120
        body.append(f'  <text class="label" x="65" y="{y + 43}">{label}</text>')
        for i, correct in enumerate(values):
            x = 240 + i * 102
            fill = TEAL if correct else RED
            symbol = "✓" if correct else "×"
            body.append(f'  <rect x="{x}" y="{y}" width="72" height="72" rx="14" fill="{fill}"/>')
            body.append(f'  <text x="{x + 36}" y="{y + 50}" text-anchor="middle" font-size="34" font-weight="800" fill="white">{symbol}</text>')
            body.append(f'  <text class="small" x="{x + 36}" y="{y + 94}" text-anchor="middle">Q{i + 1}</text>')
    body.extend(
        [
            f'  <rect x="300" y="520" width="16" height="16" rx="3" fill="{TEAL}"/><text class="axis" x="326" y="534">Correct</text>',
            f'  <rect x="475" y="520" width="16" height="16" rx="3" fill="{RED}"/><text class="axis" x="501" y="534">Incorrect</text>',
            '  <text class="small" x="665" y="534">All totals = 4/6</text>',
        ]
    )
    return doc("Equal scores, different evidence order", "Timeline A is incorrect, incorrect, then four correct. B is four correct, then two incorrect. C is correct, incorrect, correct, incorrect, then two correct.", "\n".join(body))


ASSETS = {
    "strategy-adoption-evidence-plot.svg": strategy_adoption,
    "fourfold-rate-plot.svg": fourfold_rate,
    "memory-flow-trace.svg": memory_flow,
    "knowledge-frontier-map.svg": frontier_map,
    "variable-practice-plot.svg": variable_practice,
    "spacing-strength-plot.svg": spacing_strength,
    "interleaving-results-plot.svg": interleaving_results,
    "fire-evidence-flow.svg": fire_flow,
    "learning-speed-heatmap.svg": speed_heatmap,
    "diagnostic-confidence-trace.svg": diagnostic_trace,
    "learning-efficiency-curve.svg": efficiency_curve,
    "review-sequence-timelines.svg": review_timelines,
}


def main() -> None:
    for filename, render in ASSETS.items():
        (OUT / filename).write_text(render(), encoding="utf-8")
        print(filename)


if __name__ == "__main__":
    main()
