#!/usr/bin/env node

import { createHash } from "node:crypto";
import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { dirname, join, relative } from "node:path";
import { fileURLToPath } from "node:url";

const COURSE_ID = "function-prediction-lab-claude-2-experiment";
const RELEASE_ID = `${COURSE_ID}@0`;
const NODE_ID = "function-prediction-lab-input-output-point";
const CAPABILITY_ID = "function-prediction-lab-coordinate";
const NODE_TITLE = "The Predicted Function Point";
const CAPABILITY_TITLE = "Verify the predicted function point";
const HERE = dirname(fileURLToPath(import.meta.url));
const ASSETS = join(HERE, "assets");
const GRAPH_NAME = "function-prediction-lab-claude-2-experiment-sol-u-v0.json";
const SOURCE_MAP_NAME = "function-prediction-lab-claude-2-experiment-sol-u-v0.source-map.json";

const palette = {
  ink: "#172b35",
  muted: "#52646d",
  paper: "#fbf8f1",
  panel: "#ffffff",
  grid: "#d8e0de",
  axis: "#344d58",
  guide: "#8a9aa0",
};

const labConfigs = [
  {
    id: "function-prediction-lab-identity",
    file: "function-prediction-lab-identity",
    functionName: "f",
    ruleLabel: "x",
    formulaLabel: "f(x) = x",
    evaluate: (x) => x,
    formatEvaluation: function (x, y) {
      return "f(" + x + ") = " + y;
    },
    xMin: -5,
    xMax: 5,
    yMin: -6,
    yMax: 6,
    xStep: 1,
    xTick: 1,
    yTick: 2,
    initialX: 2,
    curveColor: "#116b75",
    pointColor: "#c1492e",
    prompt: "Choose an input, predict the output, then reveal the point and compare it with your reasoning.",
    accessibleLabel: "Prediction lab for f of x equals x. Choose an integer input from negative five through five, predict its output, and reveal the labeled point.",
  },
  {
    id: "function-prediction-lab-double",
    file: "function-prediction-lab-double",
    functionName: "f",
    ruleLabel: "2x",
    formulaLabel: "f(x) = 2x",
    evaluate: (x) => 2 * x,
    formatEvaluation: function (x, y) {
      return "f(" + x + ") = 2(" + x + ") = " + y;
    },
    xMin: -5,
    xMax: 5,
    yMin: -10,
    yMax: 10,
    xStep: 1,
    xTick: 1,
    yTick: 5,
    initialX: -2,
    curveColor: "#5b4b9a",
    pointColor: "#c1492e",
    prompt: "Keep the chosen input fixed while you predict how doubling x changes the point's height.",
    accessibleLabel: "Prediction lab for f of x equals two x. Choose an integer input from negative five through five, predict its output, and reveal the labeled point.",
  },
  {
    id: "function-prediction-lab-square",
    file: "function-prediction-lab-square",
    functionName: "f",
    ruleLabel: "x²",
    formulaLabel: "f(x) = x²",
    evaluate: (x) => x * x,
    formatEvaluation: function (x, y) {
      return "f(" + x + ") = (" + x + ")² = " + y;
    },
    xMin: -5,
    xMax: 5,
    yMin: -2,
    yMax: 26,
    xStep: 1,
    xTick: 1,
    yTick: 5,
    initialX: -3,
    curveColor: "#9b5b16",
    pointColor: "#9d2742",
    prompt: "Predict at opposite inputs such as −3 and 3. Check whether their revealed outputs must differ.",
    accessibleLabel: "Prediction lab for f of x equals x squared. Choose an integer input from negative five through five, predict its output, and reveal the labeled point.",
  },
];

function assertLabConfig(config) {
  const requiredStrings = [
    "id",
    "file",
    "functionName",
    "ruleLabel",
    "formulaLabel",
    "curveColor",
    "pointColor",
    "prompt",
    "accessibleLabel",
  ];
  for (const key of requiredStrings) {
    if (typeof config[key] !== "string" || !config[key].trim()) {
      throw new Error(`${config.id || "prediction lab"}: ${key} must be a non-empty string`);
    }
  }
  if (typeof config.evaluate !== "function" || typeof config.formatEvaluation !== "function") {
    throw new Error(`${config.id}: evaluate and formatEvaluation must be functions`);
  }
  for (const key of ["xMin", "xMax", "yMin", "yMax", "xStep", "xTick", "yTick", "initialX"]) {
    if (!Number.isFinite(config[key])) {
      throw new Error(`${config.id}: ${key} must be finite`);
    }
  }
  if (
    config.xMin >= config.xMax ||
    config.yMin >= config.yMax ||
    config.xStep <= 0 ||
    config.xTick <= 0 ||
    config.yTick <= 0 ||
    config.initialX < config.xMin ||
    config.initialX > config.xMax
  ) {
    throw new Error(`${config.id}: invalid plotting bounds, step, or initial input`);
  }
  for (let x = config.xMin; x <= config.xMax + 1e-9; x += config.xStep) {
    const y = config.evaluate(x);
    if (!Number.isFinite(y)) {
      throw new Error(`${config.id}: evaluator is not finite at x=${x}`);
    }
  }
}

function serializableConfig(config) {
  const { evaluate, formatEvaluation, ...data } = config;
  return data;
}

function escapeHTML(value) {
  return String(value)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

function numberLabel(value) {
  if (Math.abs(value) < 1e-9) {
    return "0";
  }
  return Number.isInteger(value)
    ? String(value).replace("-", "−")
    : String(Number(value.toFixed(4))).replace("-", "−");
}

function pointLabel(x, y) {
  return `(${numberLabel(x)}, ${numberLabel(y)})`;
}

function functionPredictionLabHTML(config) {
  const data = JSON.stringify(serializableConfig(config));
  const evaluator = config.evaluate.toString();
  const evaluationFormatter = config.formatEvaluation.toString();

  return `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>${escapeHTML(config.formulaLabel)} function prediction lab</title>
  <style>
    :root {
      color-scheme: light;
      font-family: Inter, ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
      color: ${palette.ink};
      background: ${palette.paper};
    }
    * { box-sizing: border-box; }
    html, body { overflow-x: hidden; }
    body { margin: 0; min-width: 0; background: ${palette.paper}; }
    .explorer { display: grid; gap: 0.65rem; padding: 0.75rem; }
    .heading { display: flex; align-items: start; justify-content: space-between; gap: 1rem; }
    .eyebrow { margin: 0 0 0.1rem; color: ${palette.muted}; font-size: 0.67rem; font-weight: 800; letter-spacing: 0.1em; text-transform: uppercase; }
    h1 { margin: 0; font-family: ui-serif, Georgia, serif; font-size: clamp(1.15rem, 4vw, 1.65rem); line-height: 1.05; }
    .prompt { max-width: 42rem; margin: 0.3rem 0 0; color: ${palette.muted}; font-size: 0.78rem; line-height: 1.35; }
    .badge { flex: 0 0 auto; padding: 0.3rem 0.48rem; border: 1px solid ${config.curveColor}; border-radius: 999px; color: ${config.curveColor}; font-size: 0.68rem; font-weight: 800; }
    .readout { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); overflow: hidden; border: 1px solid #c8d3d1; border-radius: 0.7rem; background: ${palette.panel}; box-shadow: 0 0.18rem 0.8rem rgb(23 43 53 / 0.06); }
    .readout > div { min-width: 0; padding: 0.48rem 0.62rem; }
    .readout > div + div { border-left: 1px solid #dce4e2; }
    .readout span { display: block; color: ${palette.muted}; font-size: 0.63rem; font-weight: 800; letter-spacing: 0.07em; text-transform: uppercase; }
    .readout strong { display: block; overflow-wrap: anywhere; font-size: clamp(0.92rem, 3.6vw, 1.18rem); font-variant-numeric: tabular-nums; }
    .calculation { grid-column: 1 / -1; padding: 0.42rem 0.62rem !important; border-top: 1px solid #dce4e2; border-left: 0 !important; color: ${palette.ink}; font-family: ui-monospace, SFMono-Regular, Consolas, monospace; font-size: 0.76rem; }
    .plot-wrap { position: relative; overflow: hidden; border: 1px solid #c8d3d1; border-radius: 0.7rem; background: ${palette.panel}; }
    svg { display: block; width: 100%; min-height: 205px; max-height: 270px; touch-action: none; cursor: crosshair; outline: none; }
    svg:focus-visible { box-shadow: inset 0 0 0 3px ${config.pointColor}; }
    .control { display: grid; grid-template-columns: auto minmax(8rem, 1fr) auto; align-items: center; gap: 0.6rem; }
    .control label { font-size: 0.75rem; font-weight: 800; }
    input[type="range"] { width: 100%; min-height: 2.75rem; accent-color: ${config.pointColor}; cursor: ew-resize; }
    .range-value { min-width: 2.5rem; padding: 0.2rem 0.4rem; border-radius: 0.35rem; background: ${config.pointColor}; color: white; text-align: center; font-weight: 850; font-variant-numeric: tabular-nums; }
    .prediction { display: grid; grid-template-columns: minmax(0, 1fr) auto; gap: 0.45rem 0.6rem; padding: 0.6rem; border: 1px solid #c8d3d1; border-radius: 0.7rem; background: ${palette.panel}; }
    .prediction label { grid-column: 1 / -1; font-size: 0.75rem; font-weight: 800; }
    .prediction input, .prediction button { min-height: 2.75rem; border: 1px solid #9aabae; border-radius: 0.55rem; font: inherit; }
    .prediction input { min-width: 0; padding: 0.55rem 0.7rem; font-size: 1rem; font-variant-numeric: tabular-nums; }
    .prediction button { padding: 0.55rem 0.85rem; border-color: ${config.pointColor}; background: ${config.pointColor}; color: #ffffff; font-size: 0.78rem; font-weight: 850; cursor: pointer; }
    .prediction input:focus-visible, .prediction button:focus-visible { outline: 3px solid color-mix(in srgb, ${config.pointColor} 42%, transparent); outline-offset: 2px; }
    .feedback { grid-column: 1 / -1; min-height: 1.25rem; margin: 0; color: ${palette.muted}; font-size: 0.72rem; line-height: 1.35; }
    .feedback.is-correct { color: #17643b; font-weight: 800; }
    .feedback.is-incorrect { color: #8a341f; font-weight: 800; }
    .hint { margin: 0; color: ${palette.muted}; font-size: 0.67rem; line-height: 1.3; }
    @media (max-width: 430px) {
      .explorer { gap: 0.5rem; padding: 0.55rem; }
      .heading { display: block; }
      .badge { display: inline-block; margin-top: 0.35rem; }
      .readout > div { padding: 0.4rem; }
      .readout span { font-size: 0.56rem; }
      svg { min-height: 190px; }
      .control { grid-template-columns: 1fr auto; }
      .control label { grid-column: 1 / -1; }
      .prediction { grid-template-columns: 1fr; }
      .prediction label, .prediction .feedback { grid-column: 1; }
      .prediction button { width: 100%; }
    }
    @media (prefers-reduced-motion: no-preference) {
      #point, #vertical-guide, #horizontal-guide { transition: cx 90ms ease-out, cy 90ms ease-out, x1 90ms ease-out, x2 90ms ease-out, y1 90ms ease-out, y2 90ms ease-out; }
    }
  </style>
</head>
<body>
  <main class="explorer">
    <header class="heading">
      <div>
        <p class="eyebrow">Function prediction lab</p>
        <h1>${escapeHTML(config.formulaLabel)}</h1>
        <p class="prompt">${escapeHTML(config.prompt)}</p>
      </div>
      <span class="badge">predict → reveal</span>
    </header>

    <output class="readout" id="coordinate-output" aria-live="polite">
      <div><span>Input</span><strong id="input-value"></strong></div>
      <div><span>Output</span><strong id="output-value"></strong></div>
      <div><span>Point</span><strong id="point-value"></strong></div>
      <div class="calculation" id="calculation"></div>
    </output>

    <div class="plot-wrap">
      <svg id="plot" viewBox="0 0 720 300" role="application" tabindex="0" aria-label="${escapeHTML(config.accessibleLabel)}"></svg>
    </div>

    <div class="control">
      <label for="x-control">Choose input x</label>
      <input id="x-control" type="range" min="${config.xMin}" max="${config.xMax}" step="${config.xStep}" value="${config.initialX}">
      <output class="range-value" id="range-value" for="x-control"></output>
    </div>
    <div class="prediction">
      <label for="prediction-input">Predict the output ${escapeHTML(config.functionName)}(x)</label>
      <input id="prediction-input" name="prediction" type="number" step="any" inputmode="decimal" autocomplete="off" required aria-describedby="prediction-feedback">
      <button id="check-prediction" type="button">Check prediction</button>
      <output class="feedback" id="prediction-feedback" aria-live="polite">Choose an input, make a prediction, then reveal the point.</output>
    </div>
    <p class="hint">Touch or click the plot, drag the slider, or focus the plot and use ←/→. Home and End jump to the limits. A new input clears the old result.</p>
  </main>

  <script>
    "use strict";
    const config = Object.assign(${data}, {
      evaluate: (${evaluator}),
      formatEvaluation: (${evaluationFormatter})
    });
    const NS = "http://www.w3.org/2000/svg";
    const WIDTH = 720;
    const HEIGHT = 300;
    const margin = { left: 58, right: 24, top: 20, bottom: 42 };
    const chart = {
      left: margin.left,
      right: WIDTH - margin.right,
      top: margin.top,
      bottom: HEIGHT - margin.bottom
    };
    const svg = document.getElementById("plot");
    const slider = document.getElementById("x-control");
    const inputValue = document.getElementById("input-value");
    const outputValue = document.getElementById("output-value");
    const pointValue = document.getElementById("point-value");
    const calculation = document.getElementById("calculation");
    const rangeValue = document.getElementById("range-value");
    const predictionInput = document.getElementById("prediction-input");
    const checkPredictionButton = document.getElementById("check-prediction");
    const predictionFeedback = document.getElementById("prediction-feedback");
    let selectedX = config.initialX;
    let dragging = false;

    function create(tag, attributes, text) {
      const element = document.createElementNS(NS, tag);
      for (const [name, value] of Object.entries(attributes || {})) {
        element.setAttribute(name, String(value));
      }
      if (text !== undefined) {
        element.textContent = text;
      }
      return element;
    }

    function label(value) {
      if (Math.abs(value) < 1e-9) return "0";
      const normalized = Number.isInteger(value) ? String(value) : String(Number(value.toFixed(4)));
      return normalized.replace("-", "−");
    }

    function xPixel(x) {
      return chart.left + ((x - config.xMin) / (config.xMax - config.xMin)) * (chart.right - chart.left);
    }

    function yPixel(y) {
      return chart.bottom - ((y - config.yMin) / (config.yMax - config.yMin)) * (chart.bottom - chart.top);
    }

    function appendGrid() {
      const defs = create("defs");
      const clip = create("clipPath", { id: "plot-clip" });
      clip.append(create("rect", {
        x: chart.left,
        y: chart.top,
        width: chart.right - chart.left,
        height: chart.bottom - chart.top
      }));
      defs.append(clip);
      svg.append(defs);

      svg.append(create("rect", {
        x: chart.left,
        y: chart.top,
        width: chart.right - chart.left,
        height: chart.bottom - chart.top,
        fill: "#ffffff"
      }));

      const grid = create("g", { "aria-hidden": "true" });
      const firstX = Math.ceil(config.xMin / config.xTick) * config.xTick;
      for (let x = firstX; x <= config.xMax + 1e-9; x += config.xTick) {
        const px = xPixel(x);
        grid.append(create("line", {
          x1: px, y1: chart.top, x2: px, y2: chart.bottom,
          stroke: "${palette.grid}", "stroke-width": 1
        }));
        grid.append(create("text", {
          x: px, y: chart.bottom + 24, "text-anchor": "middle",
          fill: "${palette.muted}", "font-size": 12, "font-family": "system-ui, sans-serif"
        }, label(x)));
      }
      const firstY = Math.ceil(config.yMin / config.yTick) * config.yTick;
      for (let y = firstY; y <= config.yMax + 1e-9; y += config.yTick) {
        const py = yPixel(y);
        grid.append(create("line", {
          x1: chart.left, y1: py, x2: chart.right, y2: py,
          stroke: "${palette.grid}", "stroke-width": 1
        }));
        grid.append(create("text", {
          x: chart.left - 10, y: py + 4, "text-anchor": "end",
          fill: "${palette.muted}", "font-size": 12, "font-family": "system-ui, sans-serif"
        }, label(y)));
      }
      svg.append(grid);

      const zeroY = yPixel(Math.min(config.yMax, Math.max(config.yMin, 0)));
      const zeroX = xPixel(Math.min(config.xMax, Math.max(config.xMin, 0)));
      svg.append(create("line", {
        x1: chart.left, y1: zeroY, x2: chart.right, y2: zeroY,
        stroke: "${palette.axis}", "stroke-width": 2
      }));
      svg.append(create("line", {
        x1: zeroX, y1: chart.top, x2: zeroX, y2: chart.bottom,
        stroke: "${palette.axis}", "stroke-width": 2
      }));
      svg.append(create("text", {
        x: chart.right, y: chart.bottom + 38, "text-anchor": "end",
        fill: "${palette.axis}", "font-size": 13, "font-weight": 800,
        "font-family": "system-ui, sans-serif"
      }, "input x"));
      svg.append(create("text", {
        x: chart.left + 6, y: chart.top + 15,
        fill: "${palette.axis}", "font-size": 13, "font-weight": 800,
        "font-family": "system-ui, sans-serif"
      }, "output " + config.functionName + "(x)"));
    }

    function appendCurve() {
      const segments = 320;
      let path = "";
      for (let index = 0; index <= segments; index += 1) {
        const x = config.xMin + (index / segments) * (config.xMax - config.xMin);
        const y = config.evaluate(x);
        if (!Number.isFinite(y)) {
          path = "";
          continue;
        }
        path += (path ? " L " : "M ") + xPixel(x).toFixed(2) + " " + yPixel(y).toFixed(2);
      }
      svg.append(create("path", {
        d: path,
        fill: "none",
        stroke: config.curveColor,
        "stroke-width": 4,
        "stroke-linecap": "round",
        "stroke-linejoin": "round",
        "clip-path": "url(#plot-clip)",
        "aria-hidden": "true"
      }));
    }

    appendGrid();
    appendCurve();

    const verticalGuide = create("line", {
      id: "vertical-guide",
      stroke: "${palette.guide}",
      "stroke-width": 2,
      "stroke-dasharray": "6 5",
      "aria-hidden": "true"
    });
    const horizontalGuide = create("line", {
      id: "horizontal-guide",
      stroke: "${palette.guide}",
      "stroke-width": 2,
      "stroke-dasharray": "6 5",
      "aria-hidden": "true"
    });
    const point = create("circle", {
      id: "point",
      r: 9,
      fill: config.pointColor,
      stroke: "#ffffff",
      "stroke-width": 4,
      "aria-hidden": "true"
    });
    const pointText = create("text", {
      id: "point-text",
      fill: "${palette.ink}",
      "font-size": 14,
      "font-weight": 850,
      "font-family": "system-ui, sans-serif",
      "paint-order": "stroke",
      stroke: "#ffffff",
      "stroke-width": 5,
      "stroke-linejoin": "round",
      "aria-hidden": "true"
    });
    svg.append(verticalGuide, horizontalGuide, point, pointText);

    function normalize(value) {
      const stepped = config.xMin + Math.round((value - config.xMin) / config.xStep) * config.xStep;
      return Math.min(config.xMax, Math.max(config.xMin, Number(stepped.toFixed(8))));
    }

    function concealResult() {
      const y = config.evaluate(selectedX);
      outputValue.textContent = config.functionName + "(x) = ?";
      pointValue.textContent = "(" + label(selectedX) + ", ?)";
      calculation.textContent = "Predict the output, then check your thinking.";
      predictionInput.value = "";
      predictionFeedback.className = "feedback";
      predictionFeedback.textContent = "The output and point are hidden until you check a prediction.";
      for (const element of [verticalGuide, horizontalGuide, point, pointText]) {
        element.setAttribute("visibility", "hidden");
      }
      svg.setAttribute(
        "aria-label",
        config.accessibleLabel + " Selected input " + label(selectedX) +
        ". The output and marked point are hidden until a prediction is checked."
      );
      return y;
    }

    function setInput(value) {
      selectedX = normalize(value);
      const y = config.evaluate(selectedX);
      const px = xPixel(selectedX);
      const py = yPixel(y);
      const zeroY = yPixel(Math.min(config.yMax, Math.max(config.yMin, 0)));
      const zeroX = xPixel(Math.min(config.xMax, Math.max(config.xMin, 0)));
      slider.value = String(selectedX);
      inputValue.textContent = "x = " + label(selectedX);
      rangeValue.textContent = label(selectedX);
      verticalGuide.setAttribute("x1", px);
      verticalGuide.setAttribute("x2", px);
      verticalGuide.setAttribute("y1", zeroY);
      verticalGuide.setAttribute("y2", py);
      horizontalGuide.setAttribute("x1", zeroX);
      horizontalGuide.setAttribute("x2", px);
      horizontalGuide.setAttribute("y1", py);
      horizontalGuide.setAttribute("y2", py);
      point.setAttribute("cx", px);
      point.setAttribute("cy", py);
      const textOnLeft = px > chart.right - 115;
      const textAbove = py > chart.bottom - 34;
      pointText.setAttribute("x", textOnLeft ? px - 14 : px + 14);
      pointText.setAttribute("y", textAbove ? py - 13 : py + 23);
      pointText.setAttribute("text-anchor", textOnLeft ? "end" : "start");
      pointText.textContent = "(" + label(selectedX) + ", " + label(y) + ")";
      concealResult();
      reportFrameHeight();
    }

    function revealResult() {
      if (!predictionInput.value.trim()) {
        predictionInput.focus();
        return;
      }
      const prediction = Number(predictionInput.value);
      if (!Number.isFinite(prediction)) {
        predictionInput.setCustomValidity("Enter a finite number.");
        predictionInput.reportValidity();
        return;
      }
      predictionInput.setCustomValidity("");
      const y = config.evaluate(selectedX);
      outputValue.textContent = config.functionName + "(x) = " + label(y);
      pointValue.textContent = "(" + label(selectedX) + ", " + label(y) + ")";
      calculation.textContent = config.formatEvaluation(label(selectedX), label(y));
      for (const element of [verticalGuide, horizontalGuide, point, pointText]) {
        element.removeAttribute("visibility");
      }
      const matches = Math.abs(prediction - y) < 1e-9;
      predictionFeedback.className = "feedback " + (matches ? "is-correct" : "is-incorrect");
      predictionFeedback.textContent = matches
        ? "Yes — your prediction matches. The revealed point is (" + label(selectedX) + ", " + label(y) + ")."
        : "Compare: you predicted " + label(prediction) + ", but the rule gives " + label(y) +
          ". Keep x = " + label(selectedX) + " fixed and reevaluate the rule.";
      svg.setAttribute(
        "aria-label",
        config.accessibleLabel + " Selected input " + label(selectedX) +
        " gives output " + label(y) + " and point (" + label(selectedX) + ", " + label(y) + ")."
      );
      reportFrameHeight();
    }

    function inputFromPointer(event) {
      const bounds = svg.getBoundingClientRect();
      const viewX = ((event.clientX - bounds.left) / bounds.width) * WIDTH;
      const proportion = (viewX - chart.left) / (chart.right - chart.left);
      setInput(config.xMin + proportion * (config.xMax - config.xMin));
    }

    slider.addEventListener("input", () => setInput(Number(slider.value)));
    predictionInput.addEventListener("input", () => predictionInput.setCustomValidity(""));
    predictionInput.addEventListener("keydown", (event) => {
      if (event.key === "Enter") {
        revealResult();
        event.preventDefault();
      }
    });
    checkPredictionButton.addEventListener("click", revealResult);
    svg.addEventListener("pointerdown", (event) => {
      dragging = true;
      svg.setPointerCapture(event.pointerId);
      inputFromPointer(event);
      event.preventDefault();
    });
    svg.addEventListener("pointermove", (event) => {
      if (dragging) inputFromPointer(event);
    });
    svg.addEventListener("pointerup", (event) => {
      dragging = false;
      if (svg.hasPointerCapture(event.pointerId)) svg.releasePointerCapture(event.pointerId);
    });
    svg.addEventListener("pointercancel", () => { dragging = false; });
    svg.addEventListener("keydown", (event) => {
      let next = selectedX;
      if (event.key === "ArrowLeft" || event.key === "ArrowDown") next -= config.xStep;
      else if (event.key === "ArrowRight" || event.key === "ArrowUp") next += config.xStep;
      else if (event.key === "Home") next = config.xMin;
      else if (event.key === "End") next = config.xMax;
      else return;
      setInput(next);
      event.preventDefault();
    });

    let resizeFrame = 0;
    let resizeTimer = 0;
    function sendFrameHeight() {
      cancelAnimationFrame(resizeFrame);
      clearTimeout(resizeTimer);
      resizeFrame = 0;
      resizeTimer = 0;
      const height = Math.ceil(Math.max(
        document.documentElement.scrollHeight,
        document.body.scrollHeight
      ));
      window.parent.postMessage({
        type: "aris-study:interactive-resize",
        version: 1,
        height
      }, "*");
    }
    function reportFrameHeight() {
      cancelAnimationFrame(resizeFrame);
      resizeFrame = requestAnimationFrame(sendFrameHeight);
      if (!resizeTimer) {
        resizeTimer = setTimeout(sendFrameHeight, 80);
      }
    }
    if ("ResizeObserver" in window) {
      const observer = new ResizeObserver(reportFrameHeight);
      observer.observe(document.documentElement);
      observer.observe(document.body);
    }
    window.addEventListener("resize", reportFrameHeight);

    setInput(config.initialX);
    document.documentElement.dataset.functionPredictionLabReady = "true";
    document.documentElement.dataset.resizeProtocol = "aris-study-v1";
    reportFrameHeight();
  </script>
</body>
</html>
`;
}

function plotGeometry(config, width, height, margins) {
  const chart = {
    left: margins.left,
    right: width - margins.right,
    top: margins.top,
    bottom: height - margins.bottom,
  };
  const xPixel = (x) =>
    chart.left + ((x - config.xMin) / (config.xMax - config.xMin)) * (chart.right - chart.left);
  const yPixel = (y) =>
    chart.bottom - ((y - config.yMin) / (config.yMax - config.yMin)) * (chart.bottom - chart.top);
  return { chart, xPixel, yPixel };
}

function curvePath(config, xPixel, yPixel) {
  const segments = 320;
  const commands = [];
  for (let index = 0; index <= segments; index += 1) {
    const x = config.xMin + (index / segments) * (config.xMax - config.xMin);
    const y = config.evaluate(x);
    if (!Number.isFinite(y)) {
      continue;
    }
    commands.push(`${commands.length ? "L" : "M"} ${xPixel(x).toFixed(2)} ${yPixel(y).toFixed(2)}`);
  }
  return commands.join(" ");
}

function functionPredictionLabFallbackSVG(config) {
  const width = 760;
  const height = 430;
  const margins = { left: 72, right: 34, top: 88, bottom: 58 };
  const { chart, xPixel, yPixel } = plotGeometry(config, width, height, margins);
  const initialY = config.evaluate(config.initialX);
  const zeroX = xPixel(Math.min(config.xMax, Math.max(config.xMin, 0)));
  const zeroY = yPixel(Math.min(config.yMax, Math.max(config.yMin, 0)));
  const grid = [];
  for (
    let x = Math.ceil(config.xMin / config.xTick) * config.xTick;
    x <= config.xMax + 1e-9;
    x += config.xTick
  ) {
    const px = xPixel(x);
    grid.push(`<line x1="${px}" y1="${chart.top}" x2="${px}" y2="${chart.bottom}"/>`);
    grid.push(`<text x="${px}" y="${chart.bottom + 24}" text-anchor="middle">${numberLabel(x)}</text>`);
  }
  for (
    let y = Math.ceil(config.yMin / config.yTick) * config.yTick;
    y <= config.yMax + 1e-9;
    y += config.yTick
  ) {
    const py = yPixel(y);
    grid.push(`<line x1="${chart.left}" y1="${py}" x2="${chart.right}" y2="${py}"/>`);
    grid.push(`<text x="${chart.left - 12}" y="${py + 4}" text-anchor="end">${numberLabel(y)}</text>`);
  }
  const px = xPixel(config.initialX);
  const py = yPixel(initialY);
  const labelX = px > chart.right - 120 ? px - 15 : px + 15;
  const anchor = px > chart.right - 120 ? "end" : "start";
  const labelY = py > chart.bottom - 36 ? py - 14 : py + 25;

  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${width} ${height}" role="img" aria-labelledby="${config.id}-title ${config.id}-desc">
  <title id="${config.id}-title">${escapeHTML(config.formulaLabel)} function plot</title>
  <desc id="${config.id}-desc">${escapeHTML(config.accessibleLabel)} The static view marks input ${numberLabel(config.initialX)}, output ${numberLabel(initialY)}, and point ${pointLabel(config.initialX, initialY)}.</desc>
  <defs>
    <clipPath id="${config.id}-clip"><rect x="${chart.left}" y="${chart.top}" width="${chart.right - chart.left}" height="${chart.bottom - chart.top}"/></clipPath>
  </defs>
  <rect width="${width}" height="${height}" rx="16" fill="${palette.paper}"/>
  <text x="32" y="37" fill="${palette.muted}" font-family="system-ui, sans-serif" font-size="13" font-weight="800" letter-spacing="1.5">FUNCTION PREDICTION LAB · COMPLETED STATIC ALTERNATIVE</text>
  <text x="32" y="66" fill="${palette.ink}" font-family="Georgia, serif" font-size="27" font-weight="700">${escapeHTML(config.formulaLabel)}</text>
  <rect x="${chart.left}" y="${chart.top}" width="${chart.right - chart.left}" height="${chart.bottom - chart.top}" rx="8" fill="#ffffff" stroke="#c8d3d1"/>
  <g fill="${palette.muted}" stroke="${palette.grid}" stroke-width="1" font-family="system-ui, sans-serif" font-size="12">${grid.join("")}</g>
  <line x1="${chart.left}" y1="${zeroY}" x2="${chart.right}" y2="${zeroY}" stroke="${palette.axis}" stroke-width="2"/>
  <line x1="${zeroX}" y1="${chart.top}" x2="${zeroX}" y2="${chart.bottom}" stroke="${palette.axis}" stroke-width="2"/>
  <path d="${curvePath(config, xPixel, yPixel)}" fill="none" stroke="${config.curveColor}" stroke-width="4" stroke-linecap="round" stroke-linejoin="round" clip-path="url(#${config.id}-clip)"/>
  <line x1="${px}" y1="${zeroY}" x2="${px}" y2="${py}" stroke="${palette.guide}" stroke-width="2" stroke-dasharray="7 6"/>
  <line x1="${zeroX}" y1="${py}" x2="${px}" y2="${py}" stroke="${palette.guide}" stroke-width="2" stroke-dasharray="7 6"/>
  <circle cx="${px}" cy="${py}" r="10" fill="${config.pointColor}" stroke="#ffffff" stroke-width="4"/>
  <text x="${labelX}" y="${labelY}" text-anchor="${anchor}" fill="${palette.ink}" stroke="#ffffff" stroke-width="6" paint-order="stroke" stroke-linejoin="round" font-family="system-ui, sans-serif" font-size="15" font-weight="850">${pointLabel(config.initialX, initialY)}</text>
  <text x="${chart.right}" y="${chart.bottom + 42}" text-anchor="end" fill="${palette.axis}" font-family="system-ui, sans-serif" font-size="13" font-weight="800">input x</text>
  <text x="${chart.left + 8}" y="${chart.top + 18}" fill="${palette.axis}" font-family="system-ui, sans-serif" font-size="13" font-weight="800">output ${escapeHTML(config.functionName)}(x)</text>
  <rect x="480" y="23" width="246" height="50" rx="9" fill="#ffffff" stroke="#c8d3d1"/>
  <text x="496" y="44" fill="${palette.muted}" font-family="system-ui, sans-serif" font-size="11" font-weight="800">PREDICTION CHECKED → OUTPUT → POINT</text>
  <text x="496" y="64" fill="${palette.ink}" font-family="ui-monospace, monospace" font-size="14" font-weight="700">x = ${numberLabel(config.initialX)}  ·  ${escapeHTML(config.functionName)}(x) = ${numberLabel(initialY)}  ·  ${pointLabel(config.initialX, initialY)}</text>
</svg>
`;
}

function mediaAsset(config) {
  const argumentsMetadata = {
    function_name: config.functionName,
    rule_label: config.ruleLabel,
    x_domain: [config.xMin, config.xMax],
    y_range: [config.yMin, config.yMax],
    x_step: config.xStep,
    initial_x: config.initialX,
    curve_color: config.curveColor,
    point_color: config.pointColor,
  };
  return [
    {
      id: `${config.id}-fallback`,
      kind: "image",
      src: `assets/${config.file}.svg`,
      mime_type: "image/svg+xml",
      alt: `${config.formulaLabel} on labeled input and output axes with the initial point ${pointLabel(config.initialX, config.evaluate(config.initialX))} marked.`,
      caption: `Completed static alternative for the ${config.formulaLabel} function prediction lab.`,
      metadata: {
        generator: "course-graphs/function-prediction-lab-claude-2-experiment/build-course-graph.mjs",
        renderer: "functionPredictionLabFallbackSVG",
        renderer_version: 2,
        authoring_skill: "agent-first-course-graph-builder-claude-2",
        arguments: argumentsMetadata,
        color_dependency: "none; axes, guides, point label, and readout carry meaning",
      },
    },
    {
      id: config.id,
      kind: "interactive",
      src: `assets/${config.file}.html`,
      mime_type: "text/html",
      alt: config.accessibleLabel,
      fallback_asset_id: `${config.id}-fallback`,
      metadata: {
        interaction: [
          "touch-plot",
          "pointer-drag",
          "range-slider",
          "keyboard-arrows",
          "prediction-input",
          "check-reveal",
        ],
        generator: "course-graphs/function-prediction-lab-claude-2-experiment/build-course-graph.mjs",
        renderer: "functionPredictionLabHTML",
        renderer_version: 1,
        authoring_skill: "agent-first-course-graph-builder-claude-2",
        interaction_model: "predict-then-reveal",
        evaluator_source: config.evaluate.toString(),
        arguments: argumentsMetadata,
        network_required: false,
        preferred_height: 680,
        resize_protocol: "aris-study:interactive-resize@1",
        mobile_ready: true,
        expandable: true,
      },
    },
  ];
}

const exampleDouble =
  "For $f(x)=2x$, choose $x=-2$ in the attached lab and predict $-4$ before checking. The reveal confirms $f(-2)=2(-2)=-4$ and the point $(-2,-4)$. If you predicted $2$, keep $x=-2$ fixed and apply the entire rule again; changing the input would answer a different question.";
const exampleSquare =
  "For $f(x)=x^2$, predict and check at $x=-3$, then at $x=3$. The calculations $f(-3)=(-3)^2=9$ and $f(3)=3^2=9$ reveal $(-3,9)$ and $(3,9)$. Two inputs may share an output; each individual input still has exactly one output.";

const capabilityRef = {
  course_id: COURSE_ID,
  release_id: RELEASE_ID,
  capability_id: CAPABILITY_ID,
};

const course = {
  schema_version: 3,
  id: COURSE_ID,
  release_id: RELEASE_ID,
  title: "Function Prediction Lab — Claude 2",
  description:
    "A one-lesson synthetic algebra experiment that asks learners to predict a function output before reusable JavaScript iframe media reveals the point (x, f(x)).",
  source:
    "Synthetic experiment brief supplied 2026-07-23; authored with Agent-First Course Graph Builder (Claude 2); no instructional evidence corpus was provided by design.",
  media_assets: labConfigs.flatMap(mediaAsset),
  capabilities: [
    {
      ref: capabilityRef,
      type: "knowledge_point",
      title: CAPABILITY_TITLE,
      description:
        "Given a displayed rule and selected input, predict the output, check it against the graph, and report the point with input first and output second.",
      rollup_node: { course_id: COURSE_ID, node_id: NODE_ID },
      criteria: [
        {
          id: "predict-output",
          title: "Predict the selected output",
          description:
            "Correctly predicts the displayed function's output while keeping the selected input fixed.",
          minimum_score: 0.7,
        },
        {
          id: "coordinate-order",
          title: "Report input before output",
          description:
            "Reports the graph point as (input, output) and explains which coordinate records each value.",
          minimum_score: 0.7,
        },
      ],
      evidence_policy: {
        minimum_ready_observations: 2,
        minimum_independent_confirmations: 1,
        minimum_acquisition: 0.7,
        minimum_confidence: 0.5,
        minimum_retention: 0.65,
        minimum_transfer: 0.75,
        minimum_fluency: 0.7,
      },
    },
  ],
  capability_edges: [],
  activities: [
    {
      id: `lesson:${COURSE_ID}:${NODE_ID}`,
      version: RELEASE_ID,
      kind: "lesson",
      title: NODE_TITLE,
      instructions:
        "Choose inputs, predict their outputs, and use each reveal to connect a rule with one point on its graph.",
      course_id: COURSE_ID,
      release_id: RELEASE_ID,
      node_id: NODE_ID,
      capability_targets: [capabilityRef],
      stages: [
        {
          id: "predict-reveal-and-practice",
          kind: "attempt",
          title: "Predict, reveal, then interpret fresh points",
          instructions:
            "Use the three prediction labs before completing fresh input-output and coordinate tasks.",
          estimated_minutes: 14,
          novelty: "acquisition",
          evidence_context: "scaffolded_practice",
          required: true,
        },
      ],
      support: {
        max_assistance_level: 3,
        allowed_kinds: ["hint", "explanation", "example"],
      },
      estimated_minutes: 14,
    },
  ],
  nodes: [
    {
      id: NODE_ID,
      title: NODE_TITLE,
      summary:
        "Predict a selected output, check it against the rule and graph, and read the revealed point as (x, f(x)).",
      knowledge_points: [
        {
          id: CAPABILITY_ID,
          title: CAPABILITY_TITLE,
          exposition:
            "A **function** gives one output for each allowed input. We write that output as $f(x)$. A point on its graph records input first and output second:\n\n$$(x,y)=(x,f(x)).$$\n\nUse the attached prediction lab for $f(x)=x$. Choose $x=3$, predict $3$, and check. The lab reveals $f(3)=3$, guides from both axes, and the point $(3,3)$. Next choose the input −2; the old result clears because a new input needs a new prediction. Predict an output of −2 and check again.\n\nThe horizontal coordinate records the input you chose. The rule produces the vertical coordinate. If a prediction misses, keep the selected input fixed and reevaluate the rule; changing the input would answer a different question.",
          example: exampleDouble,
          examples: [exampleDouble, exampleSquare],
          problems: [
            {
              id: "function-prediction-lab-calculate-coordinate",
              type: "written",
              prompt:
                "The function is $f(x)=4x$, and the selected input is $x=-2$. Predict $f(-2)$ and write the corresponding graph point as an ordered pair.",
              rubric:
                "The response must calculate the output as $-8$ and report $(-2,-8)$ with input first. Equivalent notation and a correct supporting calculation are acceptable.",
              sample_answer: "$f(-2)=4(-2)=-8$, so the point is $(-2,-8)$.",
              reserved_for_review: false,
            },
            {
              id: "function-prediction-lab-diagnose-coordinate-order",
              type: "multiple_choice",
              prompt:
                "For $f(x)=x-3$, selecting $x=5$ gives output $f(5)=2$. Which ordered pair is the point on the function graph?",
              choices: [
                { id: "A", text: "$(2,5)$" },
                { id: "B", text: "$(5,2)$" },
                { id: "C", text: "$(5,8)$" },
                { id: "D", text: "$(-5,2)$" },
              ],
              correct_answer: "B",
              rubric:
                "Choice B is the only point that puts selected input $5$ first and output $2$ second.",
              reserved_for_review: false,
            },
            {
              id: "function-prediction-lab-translate-readout",
              type: "written",
              prompt:
                "A checked prediction lab reports $g(-4)=4$. State the plotted ordered pair and identify which coordinate records the input.",
              rubric:
                "The response must give $(-4,4)$ and identify the first coordinate, $-4$, as the input. It may also identify $4$ as the output.",
              sample_answer:
                "The point is $(-4,4)$. Its first coordinate, $-4$, records the selected input.",
              reserved_for_review: false,
            },
            {
              id: "function-prediction-lab-compare-shared-output",
              type: "written",
              prompt:
                "For $h(x)=x^2$, predict and report the two graph points selected by $x=-5$ and $x=5$. Then state what the points share.",
              rubric:
                "The response must give $(-5,25)$ and $(5,25)$ and state that both points share output, or second coordinate, $25$, while their inputs differ.",
              sample_answer:
                "$h(-5)=25$ and $h(5)=25$, so the points are $(-5,25)$ and $(5,25)$. They share output $25$.",
              reserved_for_review: false,
            },
            {
              id: "function-prediction-lab-read-marker-review",
              type: "written",
              prompt:
                "A point on the graph of a function $f$ is marked at $(6,-1)$. State the selected input, the corresponding output, and the function-value statement in the form $f(\\_)=\\_$.",
              rubric:
                "The response must identify input $6$, output $-1$, and write $f(6)=-1$. Equivalent wording is acceptable.",
              sample_answer:
                "The selected input is $6$, the output is $-1$, and $f(6)=-1$.",
              reserved_for_review: true,
            },
            {
              id: "function-prediction-lab-repair-reversed-point-review",
              type: "written",
              prompt:
                "For $p(x)=3-x$, the selected input is $x=7$. Calculate the output and correct graph point, then explain why the proposed point $(-4,7)$ is reversed.",
              rubric:
                "The response must calculate $p(7)=-4$, report $(7,-4)$, and explain that $(-4,7)$ incorrectly places output before input.",
              sample_answer:
                "$p(7)=3-7=-4$, so the point is $(7,-4)$. The proposal puts output $-4$ before input $7$.",
              reserved_for_review: true,
            },
          ],
          media: [
            {
              asset_id: "function-prediction-lab-identity",
              role: "interactive exposition",
              caption:
                "Choose an input, predict its output, then reveal the guides and point. Try one correct and one deliberately incorrect prediction.",
              presentation: "wide",
            },
          ],
          example_media: [
            {
              example_index: 0,
              media: [
                {
                  asset_id: "function-prediction-lab-double",
                  role: "worked interactive example",
                  caption:
                    "Keep the input at −2, predict −4, and reveal why the rule 2x places the point at (−2, −4).",
                  presentation: "wide",
                },
              ],
            },
            {
              example_index: 1,
              media: [
                {
                  asset_id: "function-prediction-lab-square",
                  role: "worked interactive boundary example",
                  caption:
                    "Predict at −3 and 3 separately. Both reveals reach output 9 even though the inputs differ.",
                  presentation: "wide",
                },
              ],
            },
          ],
          key_prerequisites: [],
        },
      ],
      tags: ["course-orientation", "algebra", "functions", "interactive"],
    },
  ],
};

const sourceMap = {
  schema_version: 2,
  course_id: COURSE_ID,
  release_id: RELEASE_ID,
  authoring_skill: "skills/agent-first-course-graph-builder-claude-2",
  controlled_experiment:
    "Preserves the first function course's learner, mathematical scope, three configured rules, one-node shape, and assessment coverage while changing the interaction grammar to predict-then-reveal.",
  scope: [
    "One synthetic lesson on predicting and interpreting a selected function value as the graph point (x, f(x)); no instructional evidence corpus was supplied.",
  ],
  target_learner:
    "An early algebra learner who has seen a coordinate plane and can evaluate simple signed-integer expressions.",
  available_modalities: [
    "tutor text with KaTeX",
    "touch-, pointer-, slider-, keyboard-, and input/button-operable predict-then-reveal JavaScript function labs",
    "static SVG alternatives with text descriptions",
  ],
  tools_required: ["A browser capable of running the learner frontend; no network access is required by the interactive assets."],
  assumed_knowledge: [
    "Signed-integer arithmetic.",
    "Horizontal and vertical coordinate axes.",
    "Ordered pairs.",
    "Substitution into x, 2x, and x².",
  ],
  grounding_status: {
    production_acceptance: "rejected",
    reason:
      "The experiment explicitly replaces real course material with synthetic content, so the mathematical claims have no provided evidence anchors.",
    verdict_counts: { cited: 0, "revise-then-cite": 0, conflict: 0, uncited: 3 },
  },
  entries: [
    {
      source_anchor:
        "UNRESOLVED — no instructional corpus supplied; function-prediction-lab-claude-2-experiment-sol-u-v0.teaching-draft.md, section “Grounding status” records the exception.",
      source_atom:
        "The lesson teaches that a function gives one output per allowed input, that a graph point is ordered as (input, output), and that different inputs may share an output.",
      learner_action:
        "Given a displayed rule and selected input, predict the output, check it against the graph, and report the point as (x, f(x)).",
      disposition: "teach",
      source_role: "inferred",
      node_id: NODE_ID,
      knowledge_point_id: CAPABILITY_ID,
      verdict: "uncited",
      escalation:
        "To make this production-grounded, supply an algebra source that defines a function, establishes graph-coordinate order, and permits many-to-one input-output pairs.",
      representation_ledger: [
        {
          relationship:
            "A selected input and rule determine an output before the graph reveals the point (x, f(x)).",
          representation:
            "The reusable functionPredictionLabHTML renderer instantiated for x, 2x, and x².",
          learner_action:
            "Choose an input by touch, pointer, range control, or keyboard; enter a predicted output; check it; then compare the reveal.",
          fallback:
            "A generated labeled SVG for each rule plus complete worked text.",
        },
        {
          relationship:
            "Coordinate order is horizontal input first and vertical output second.",
          representation:
            "Labeled axes, dashed guides, a high-contrast marker, and a live ordered-pair readout.",
          learner_action:
            "After checking a prediction, trace from the selected x position to the revealed marker and across to its height.",
          fallback:
            "The exposition states (x, y) = (x, f(x)); the static SVG repeats the axis labels and point.",
        },
      ],
      terminology_ledger: [
        {
          term: "function",
          first_use: "knowledge-point exposition",
          classification: "locally defined",
        },
        {
          term: "ordered pair",
          first_use: "learner contract and problems",
          classification: "explicitly assumed",
        },
      ],
    },
  ],
};

function sha256(data) {
  return createHash("sha256").update(data).digest("hex");
}

function writeText(path, contents) {
  writeFileSync(path, contents.endsWith("\n") ? contents : `${contents}\n`, "utf8");
}

function prettyJSON(value) {
  return `${JSON.stringify(value, null, 2)}\n`;
}

function relativeToCourse(path) {
  return relative(HERE, path).replaceAll("\\", "/");
}

mkdirSync(ASSETS, { recursive: true });
for (const config of labConfigs) {
  assertLabConfig(config);
  writeText(join(ASSETS, `${config.file}.html`), functionPredictionLabHTML(config));
  writeText(join(ASSETS, `${config.file}.svg`), functionPredictionLabFallbackSVG(config));
}

const graphData = prettyJSON(course);
const sourceMapData = prettyJSON(sourceMap);
writeText(join(HERE, GRAPH_NAME), graphData);
writeText(join(HERE, SOURCE_MAP_NAME), sourceMapData);

const mediaFiles = labConfigs.flatMap((config) => [
  join(ASSETS, `${config.file}.html`),
  join(ASSETS, `${config.file}.svg`),
]);
const manifest = {
  schema_version: 4,
  canonical_builder: "skills/course-graph-builder",
  quality_policy: {
    minimum_problems_per_capability: 6,
    minimum_review_problems: 2,
    strict: true,
  },
  releases: [
    {
      course_id: COURSE_ID,
      release_id: RELEASE_ID,
      graph_path: GRAPH_NAME,
      source_map_path: SOURCE_MAP_NAME,
      status: "alpha",
      graph_sha256: sha256(graphData),
      source_map_sha256: sha256(sourceMapData),
      media: mediaFiles
        .map((path) => ({
          path: relativeToCourse(path),
          sha256: sha256(readFileSync(path)),
        }))
        .sort((left, right) => left.path.localeCompare(right.path)),
      quality_exceptions: [
        "content-debt:function-prediction-lab-claude-2-experiment:synthetic-course-has-no-instructional-evidence-corpus",
      ],
    },
  ],
};
writeText(join(HERE, "catalog-manifest.json"), prettyJSON(manifest));

console.log(
  `generated ${GRAPH_NAME}, ${SOURCE_MAP_NAME}, ${labConfigs.length} interactive HTML assets, ${labConfigs.length} SVG fallbacks, and an isolated release manifest`,
);
