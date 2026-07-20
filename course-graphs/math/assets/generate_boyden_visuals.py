#!/usr/bin/env python3
"""Generate the precise, monochrome-first diagrams used by the Boyden course.

Run with:

    python3 generate_boyden_visuals.py

The diagrams deliberately use labels, hatching, line weight, and spatial
grouping instead of color so that they remain legible on grayscale and e-ink
displays.
"""

from __future__ import annotations

from pathlib import Path

import matplotlib as mpl
import matplotlib.pyplot as plt
from matplotlib.patches import FancyBboxPatch, Rectangle


OUTPUT_DIR = Path(__file__).resolve().parent
PAPER = "#f7f0df"
PAPER_LIGHT = "#fffdf6"
INK = "#1f1d19"
MID = "#706a60"
LIGHT = "#c9c0ae"

mpl.rcParams.update(
    {
        "font.family": "DejaVu Serif",
        "mathtext.fontset": "dejavuserif",
        "text.color": INK,
        "axes.labelcolor": INK,
        "axes.edgecolor": INK,
        "xtick.color": INK,
        "ytick.color": INK,
        "figure.dpi": 150,
    }
)


def canvas(width: float = 9.0, height: float = 5.0):
    fig, ax = plt.subplots(figsize=(width, height))
    fig.patch.set_facecolor(PAPER)
    ax.set_facecolor(PAPER)
    return fig, ax


def save(fig, filename: str) -> None:
    fig.savefig(
        OUTPUT_DIR / filename,
        dpi=180,
        facecolor=PAPER,
        bbox_inches="tight",
        pad_inches=0.28,
        metadata={"Software": "Matplotlib", "Title": filename},
    )
    plt.close(fig)


def add_card(ax, x: float, y: float, width: float, height: float, text: str, hatch: str = "") -> None:
    card = FancyBboxPatch(
        (x, y),
        width,
        height,
        boxstyle="round,pad=0.025,rounding_size=0.05",
        facecolor=PAPER_LIGHT,
        edgecolor=INK,
        linewidth=1.7,
        hatch=hatch,
    )
    ax.add_patch(card)
    ax.text(x + width / 2, y + height / 2, text, ha="center", va="center", fontsize=18)


def add_horizontal_bracket(ax, x0: float, x1: float, y: float, label: str, above: bool = False) -> None:
    tick = 0.16
    direction = 1 if above else -1
    ax.plot([x0, x1], [y, y], color=INK, lw=1.55)
    ax.plot([x0, x0], [y, y + direction * tick], color=INK, lw=1.55)
    ax.plot([x1, x1], [y, y + direction * tick], color=INK, lw=1.55)
    ax.text(
        (x0 + x1) / 2,
        y + direction * 0.42,
        label,
        ha="center",
        va="center",
        fontsize=17,
    )


def coefficient_copies() -> None:
    fig, ax = canvas(9.0, 3.7)
    ax.set_xlim(0, 10)
    ax.set_ylim(0, 4)
    ax.axis("off")
    ax.text(5, 3.55, "A coefficient counts additive copies", ha="center", fontsize=21, weight="bold")
    for index in range(5):
        x = 0.65 + index * 1.75
        add_card(ax, x, 1.75, 1.1, 0.9, r"$m$")
        if index < 4:
            ax.text(x + 1.42, 2.2, "+", ha="center", va="center", fontsize=20)
    add_horizontal_bracket(ax, 0.65, 8.75, 1.42, r"$5m$")
    save(fig, "coefficient-five-copies.png")


def power_factor_cards() -> None:
    fig, ax = canvas(9.0, 3.7)
    ax.set_xlim(0, 10)
    ax.set_ylim(0, 4)
    ax.axis("off")
    ax.text(5, 3.55, "An exponent counts equal factors", ha="center", fontsize=21, weight="bold")
    for index in range(5):
        x = 0.65 + index * 1.75
        add_card(ax, x, 1.75, 1.1, 0.9, r"$q$")
        if index < 4:
            ax.text(x + 1.42, 2.2, r"$\times$", ha="center", va="center", fontsize=20)
    add_horizontal_bracket(ax, 0.65, 8.75, 1.42, r"$q^5$")
    save(fig, "power-five-equal-factors.png")


def segmented_bar(ax, x: float, y: float, segments: int, segment_width: float, label: str) -> None:
    for index in range(segments):
        ax.add_patch(
            Rectangle(
                (x + index * segment_width, y),
                segment_width,
                0.72,
                facecolor=PAPER_LIGHT if index % 2 == 0 else "#e9e1d1",
                edgecolor=INK,
                linewidth=1.5,
            )
        )
        ax.text(x + (index + 0.5) * segment_width, y + 0.36, r"$x$", ha="center", va="center", fontsize=15)
    ax.text(x - 0.3, y + 0.36, label, ha="right", va="center", fontsize=14, weight="bold")


def multiplicative_total_bars() -> None:
    fig, ax = canvas(9.0, 4.4)
    ax.set_xlim(0, 10)
    ax.set_ylim(0, 5)
    ax.axis("off")
    ax.text(5, 4.55, "Two parts built from one ratio unit", ha="center", fontsize=21, weight="bold")
    segmented_bar(ax, 2.2, 2.75, 3, 1.55, "larger")
    segmented_bar(ax, 2.2, 1.55, 1, 1.55, "smaller")
    ax.plot([7.05, 7.05], [1.55, 3.47], color=INK, lw=1.55)
    ax.plot([6.87, 7.05], [1.55, 1.55], color=INK, lw=1.55)
    ax.plot([6.87, 7.05], [3.47, 3.47], color=INK, lw=1.55)
    ax.text(7.35, 1.05, r"$3x+x=68$", ha="center", fontsize=17)
    save(fig, "multiplicative-total-bar-model.png")


def chained_shelves_bars() -> None:
    fig, ax = canvas(9.4, 5.2)
    ax.set_xlim(0, 11)
    ax.set_ylim(0, 6)
    ax.axis("off")
    ax.text(5.5, 5.55, "Follow the chain before taking the total", ha="center", fontsize=21, weight="bold")
    segmented_bar(ax, 2.1, 3.95, 6, 1.15, "top")
    segmented_bar(ax, 2.1, 2.75, 2, 1.15, "middle")
    segmented_bar(ax, 2.1, 1.55, 1, 1.15, "bottom")
    ax.text(9.3, 4.31, r"$3(2x)=6x$", fontsize=16, va="center")
    ax.text(9.3, 3.11, r"$2x$", fontsize=16, va="center")
    ax.text(9.3, 1.91, r"$x$", fontsize=16, va="center")
    ax.plot([9.05, 9.05], [1.55, 4.67], color=INK, lw=1.55)
    ax.plot([8.87, 9.05], [1.55, 1.55], color=INK, lw=1.55)
    ax.plot([8.87, 9.05], [4.67, 4.67], color=INK, lw=1.55)
    ax.text(9.3, 1.0, r"$6x+2x+x=153$", ha="center", fontsize=16)
    save(fig, "chained-shelves-bar-model.png")


def offset_bins_bars() -> None:
    fig, ax = canvas(9.0, 4.4)
    ax.set_xlim(0, 10)
    ax.set_ylim(0, 5)
    ax.axis("off")
    ax.text(5, 4.55, "Separate the shared base from the offset", ha="center", fontsize=21, weight="bold")
    add_card(ax, 2.2, 2.7, 3.4, 0.75, r"$x$")
    add_card(ax, 5.6, 2.7, 1.55, 0.75, r"$18$", hatch="////")
    ax.text(1.9, 3.08, "larger", ha="right", va="center", fontsize=14, weight="bold")
    add_card(ax, 2.2, 1.5, 3.4, 0.75, r"$x$")
    ax.text(1.9, 1.88, "smaller", ha="right", va="center", fontsize=14, weight="bold")
    ax.plot([7.45, 7.45], [1.5, 3.45], color=INK, lw=1.55)
    ax.plot([7.27, 7.45], [1.5, 1.5], color=INK, lw=1.55)
    ax.plot([7.27, 7.45], [3.45, 3.45], color=INK, lw=1.55)
    ax.text(7.7, 1.0, r"$x+(x+18)=74$", ha="center", fontsize=17)
    save(fig, "offset-total-bin-model.png")


def weighted_meals_table() -> None:
    fig, ax = canvas(10.4, 4.6)
    ax.axis("off")
    ax.set_title("Count × unit price = category cost", fontsize=21, weight="bold", pad=18)
    data = [
        ["Adult meals", r"$x$", "$11", "complete this cell"],
        ["Child meals", r"$3x$", "$6", "complete this cell"],
        ["All meals", "", "", "$290 total"],
    ]
    table = ax.table(
        cellText=data,
        colLabels=["Category", "Count", "Price per meal", "Cost contribution"],
        cellLoc="center",
        colLoc="center",
        bbox=[0.02, 0.08, 0.96, 0.75],
        colWidths=[0.23, 0.16, 0.27, 0.28],
    )
    table.auto_set_font_size(False)
    table.set_fontsize(12.5)
    for (row, _column), cell in table.get_celld().items():
        cell.set_edgecolor(INK)
        cell.set_linewidth(1.3)
        cell.set_facecolor(PAPER_LIGHT if row else "#ded5c4")
        if row == 0:
            cell.set_text_props(weight="bold")
    save(fig, "weighted-meal-cost-table.png")


def signed_number_line() -> None:
    fig, ax = canvas(9.5, 3.8)
    ax.set_xlim(-5.8, 5.8)
    ax.set_ylim(-1.3, 2.3)
    ax.spines[["left", "right", "top", "bottom"]].set_visible(False)
    ax.set_yticks([])
    ax.set_xticks(range(-5, 6))
    ax.tick_params(axis="x", length=0, labelsize=12)
    ax.set_title("One reference point, two opposite directions", fontsize=21, weight="bold", pad=12)
    ax.annotate("", xy=(5.55, 0), xytext=(-5.55, 0), arrowprops={"arrowstyle": "<->", "lw": 2.0, "color": INK})
    for value in range(-5, 6):
        ax.plot([value, value], [-0.14, 0.14], color=INK, lw=1.3)
    ax.plot(-3, 0, marker="o", markersize=10, markerfacecolor=PAPER_LIGHT, markeredgecolor=INK, markeredgewidth=2)
    ax.plot(2, 0, marker="s", markersize=9, markerfacecolor=MID, markeredgecolor=INK, markeredgewidth=1.5)
    ax.text(-3, 0.52, "opposite the\npositive direction", ha="center", fontsize=13)
    ax.text(2, 0.52, "in the chosen\npositive direction", ha="center", fontsize=13)
    ax.text(0, -0.72, "reference: 0", ha="center", fontsize=13, weight="bold")
    save(fig, "signed-number-line.png")


def fractional_trail_strip() -> None:
    fig, ax = canvas(9.2, 3.8)
    ax.set_xlim(0, 9.2)
    ax.set_ylim(0, 4)
    ax.axis("off")
    ax.text(4.6, 3.55, "Three sevenths of one whole trail", ha="center", fontsize=21, weight="bold")
    start = 0.8
    width = 1.08
    for index in range(7):
        ax.add_patch(
            Rectangle(
                (start + index * width, 1.55),
                width,
                0.95,
                facecolor=PAPER_LIGHT,
                edgecolor=INK,
                linewidth=1.5,
                hatch="////" if index < 3 else "",
            )
        )
    add_horizontal_bracket(ax, start, start + 3 * width, 1.28, r"selected part: $\frac{3}{7}x$")
    add_horizontal_bracket(ax, start, start + 7 * width, 2.72, r"whole trail: $x$", above=True)
    save(fig, "fractional-trail-three-sevenths.png")


def fraction_part_vs_unit_count() -> None:
    fig, axes = plt.subplots(2, 1, figsize=(9.6, 6.1))
    fig.patch.set_facecolor(PAPER)
    fig.suptitle("A fractional part and a fractional-unit count ask different questions", fontsize=20, weight="bold", y=0.98)
    for ax in axes:
        ax.set_facecolor(PAPER)
        ax.axis("off")
        ax.set_xlim(0, 12)
        ax.set_ylim(0, 2)

    axes[0].text(0.1, 1.72, r"One fifth of 12 m: select one of five equal parts", fontsize=15, weight="bold")
    for index in range(5):
        axes[0].add_patch(
            Rectangle(
                (0.8 + index * 2.08, 0.45),
                2.08,
                0.72,
                facecolor=PAPER_LIGHT,
                edgecolor=INK,
                linewidth=1.4,
                hatch="////" if index == 0 else "",
            )
        )
    axes[0].text(5.98, 0.1, "the whole bar is 12 m", ha="center", fontsize=13)

    axes[1].text(0.1, 1.72, r"How many $\frac{1}{5}$-m units fit in 12 m: count small units", fontsize=15, weight="bold")
    for index in range(12):
        x = 0.8 + index * 0.86
        axes[1].add_patch(Rectangle((x, 0.45), 0.86, 0.72, facecolor=PAPER_LIGHT, edgecolor=INK, linewidth=1.2))
        for sub in range(1, 5):
            axes[1].plot([x + sub * 0.172, x + sub * 0.172], [0.45, 1.17], color=MID, lw=0.55)
    axes[1].text(5.96, 0.1, r"each 1-m block contains five $\frac{1}{5}$-m units", ha="center", fontsize=13)
    save(fig, "fractional-part-vs-unit-count.png")


def quotient_grouping_scope() -> None:
    fig, axes = plt.subplots(1, 2, figsize=(10.0, 4.6))
    fig.patch.set_facecolor(PAPER)
    fig.suptitle("The fraction bar shows the scope of division", fontsize=21, weight="bold", y=0.98)
    entries = [
        (axes[0], r"$\frac{a+b}{c}$", "the whole sum is divided"),
        (axes[1], r"$a+\frac{b}{c}$", "only b is divided"),
    ]
    for ax, expression, explanation in entries:
        ax.set_facecolor(PAPER)
        ax.axis("off")
        ax.set_xlim(0, 1)
        ax.set_ylim(0, 1)
        ax.add_patch(
            FancyBboxPatch(
                (0.08, 0.2),
                0.84,
                0.58,
                boxstyle="round,pad=0.03,rounding_size=0.04",
                facecolor=PAPER_LIGHT,
                edgecolor=INK,
                linewidth=1.6,
            )
        )
        ax.text(0.5, 0.53, expression, ha="center", va="center", fontsize=35)
        ax.text(0.5, 0.09, explanation, ha="center", fontsize=14, weight="bold")
    save(fig, "quotient-grouping-scope.png")


def signed_term_boundaries() -> None:
    fig, ax = canvas(10.0, 4.2)
    ax.set_xlim(0, 12)
    ax.set_ylim(0, 4.5)
    ax.axis("off")
    ax.text(6, 4.05, "Keep each top-level sign with its term", ha="center", fontsize=21, weight="bold")
    cards = [
        (0.8, 2.0, 2.6, r"$+\,2x$", "plus is understood", ""),
        (4.0, 2.0, 3.4, r"$+\,a^2z^3$", "plus is written", ""),
        (8.0, 2.0, 3.1, r"$-\,5d^4$", "minus belongs here", ""),
    ]
    for x, y, width, text, note, hatch in cards:
        add_card(ax, x, y, width, 1.0, text, hatch)
        ax.text(x + width / 2, y - 0.48, note, ha="center", fontsize=12)
    save(fig, "signed-term-boundaries.png")


def term_degree_factor_count() -> None:
    fig, ax = canvas(10.0, 4.6)
    ax.set_xlim(0, 13)
    ax.set_ylim(0, 5)
    ax.axis("off")
    ax.text(6.5, 4.55, "Count literal factors; leave the coefficient outside", ha="center", fontsize=21, weight="bold")
    add_card(ax, 0.55, 2.25, 1.45, 1.0, r"$\frac{3}{5}$")
    ax.text(1.27, 1.7, "coefficient", ha="center", fontsize=12)
    ax.annotate("", xy=(2.5, 3.55), xytext=(2.5, 1.7), arrowprops={"arrowstyle": "-", "lw": 1.4, "linestyle": "--", "color": MID})
    factors = ["$p$", "$p$", "$q$", "$q$", "$q$", "$q$", "$r$"]
    for index, factor in enumerate(factors):
        x = 3.0 + index * 1.25
        add_card(ax, x, 2.25, 0.92, 1.0, factor, "////" if factor == "$q$" else "")
        if index < len(factors) - 1:
            ax.text(x + 1.08, 2.75, r"$\times$", fontsize=15, ha="center", va="center")
    ax.text(7.45, 1.45, "literal factors", ha="center", fontsize=14, weight="bold")
    save(fig, "term-degree-literal-factors.png")


def polynomial_term_degrees() -> None:
    fig, ax = canvas(9.4, 5.2)
    terms = [r"$4x^2y^3$", r"$-7x^4$", r"$+2$"]
    degrees = [5, 4, 0]
    bars = ax.bar(range(3), degrees, width=0.58, color=[PAPER_LIGHT, "#ddd4c3", "#b9b0a0"], edgecolor=INK, linewidth=1.7, hatch=["////", "..", ""])
    ax.set_ylim(0, 6.2)
    ax.set_xticks(range(3), terms, fontsize=15)
    ax.set_ylabel("total literal degree", fontsize=14)
    ax.set_title("A polynomial's degree is the greatest term degree", fontsize=20, weight="bold", pad=14)
    ax.spines[["top", "right"]].set_visible(False)
    ax.grid(axis="y", color=LIGHT, linewidth=0.8, linestyle=":")
    for bar, degree in zip(bars, degrees):
        ax.text(bar.get_x() + bar.get_width() / 2, degree + 0.18, str(degree), ha="center", fontsize=15, weight="bold")
    ax.axhline(5, color=INK, linewidth=1.2, linestyle="--")
    ax.text(2.47, 5.12, "greatest", ha="right", va="bottom", fontsize=12)
    save(fig, "polynomial-term-degrees.png")


def term_ordering_selected_power() -> None:
    fig, ax = canvas(10.2, 5.2)
    labels = [r"$-7b^5$", r"$5ab^4$", r"$a^2b^2$", r"$2a^3b$"]
    powers = [0, 1, 2, 3]
    for x, label in zip(powers, labels):
        add_card(ax, x - 0.36, 0.74, 0.72, 0.58, label)
        ax.plot([x, x], [0.45, 0.74], color=INK, lw=1.1)
        ax.text(x, 0.3, f"a-power {x}", ha="center", fontsize=12)
    ax.annotate("descending order", xy=(-0.15, 1.85), xytext=(3.15, 1.85), ha="center", fontsize=14, weight="bold", arrowprops={"arrowstyle": "->", "lw": 1.8, "color": INK})
    ax.set_xlim(-0.6, 3.6)
    ax.set_ylim(0, 2.35)
    ax.axis("off")
    ax.set_title("Sort by the selected letter's exponent", fontsize=21, weight="bold", pad=12)
    save(fig, "term-ordering-selected-power.png")


def negative_substitution_grouping() -> None:
    fig, axes = plt.subplots(1, 2, figsize=(10.0, 4.4))
    fig.patch.set_facecolor(PAPER)
    fig.suptitle(r"Substitute $m=-3$ as one grouped value", fontsize=21, weight="bold", y=0.98)
    panels = [
        (axes[0], r"$m^2\;\longrightarrow\;(-3)^2$", "the square applies to the whole value"),
        (axes[1], r"$2m\;\longrightarrow\;2(-3)$", "the coefficient multiplies the whole value"),
    ]
    for ax, expression, note in panels:
        ax.set_facecolor(PAPER)
        ax.axis("off")
        ax.add_patch(
            FancyBboxPatch(
                (0.06, 0.25),
                0.88,
                0.5,
                boxstyle="round,pad=0.035,rounding_size=0.04",
                facecolor=PAPER_LIGHT,
                edgecolor=INK,
                linewidth=1.6,
            )
        )
        ax.text(0.5, 0.53, expression, ha="center", va="center", fontsize=25)
        ax.text(0.5, 0.13, note, ha="center", fontsize=12)
    save(fig, "negative-value-substitution.png")


def main() -> None:
    generators = [
        coefficient_copies,
        power_factor_cards,
        multiplicative_total_bars,
        chained_shelves_bars,
        offset_bins_bars,
        weighted_meals_table,
        signed_number_line,
        fractional_trail_strip,
        fraction_part_vs_unit_count,
        quotient_grouping_scope,
        signed_term_boundaries,
        term_degree_factor_count,
        polynomial_term_degrees,
        term_ordering_selected_power,
        negative_substitution_grouping,
    ]
    for generator in generators:
        generator()
    print(f"generated {len(generators)} Boyden visuals in {OUTPUT_DIR}")


if __name__ == "__main__":
    main()
