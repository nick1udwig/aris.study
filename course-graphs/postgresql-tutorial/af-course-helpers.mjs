import crypto from 'node:crypto';

export function assert(condition, message) {
  if (!condition) throw new Error(message);
}

export function escapeXml(value) {
  return String(value)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;');
}

export function wrapWords(value, maximumCharacters = 25) {
  const words = String(value).trim().split(/\s+/).filter(Boolean);
  const lines = [];
  let current = '';
  for (const word of words) {
    if (!current) current = word;
    else if (`${current} ${word}`.length <= maximumCharacters) current += ` ${word}`;
    else {
      lines.push(current);
      current = word;
    }
  }
  if (current) lines.push(current);
  return lines;
}

export function written(id, prompt, rubric, sampleAnswer, reservedForReview = false) {
  return {
    id,
    type: 'written',
    prompt,
    rubric,
    sample_answer: sampleAnswer,
    reserved_for_review: reservedForReview,
  };
}

let multipleChoiceSequence = 0;

export function multipleChoice(
  id,
  prompt,
  choiceTexts,
  correctIndex,
  rubric,
  reservedForReview = false,
) {
  assert(choiceTexts.length >= 3 && choiceTexts.length <= 5, `${id}: expected 3-5 choices`);
  assert(correctIndex >= 0 && correctIndex < choiceTexts.length, `${id}: invalid correct index`);
  const choiceIds = ['A', 'B', 'C', 'D', 'E'];
  // Balance answer positions over the authored course in deterministic source
  // order. Hashing IDs clustered lessons because their long prefixes match.
  const desiredCorrectPosition = multipleChoiceSequence % choiceTexts.length;
  multipleChoiceSequence += 1;
  const rotation = (correctIndex - desiredCorrectPosition + choiceTexts.length) % choiceTexts.length;
  const choices = choiceTexts.slice(rotation).concat(choiceTexts.slice(0, rotation));
  const rotatedCorrect = (correctIndex - rotation + choiceTexts.length) % choiceTexts.length;
  return {
    id,
    type: 'multiple_choice',
    prompt,
    choices: choices.map((text, index) => ({ id: choiceIds[index], text })),
    correct_answer: choiceIds[rotatedCorrect],
    rubric,
    reserved_for_review: reservedForReview,
  };
}

export function validateLessonSpec(spec) {
  assert(spec.id && spec.kp && spec.kp.id, 'lesson and knowledge-point IDs are required');
  assert(Array.isArray(spec.kp.examples) && spec.kp.examples.length >= 2, `${spec.id}: need concrete examples`);
  assert(Array.isArray(spec.kp.problems) && spec.kp.problems.length === 6, `${spec.id}: need exactly six authored problems`);
  const acquisition = spec.kp.problems.filter((problem) => problem.reserved_for_review === false);
  const review = spec.kp.problems.filter((problem) => problem.reserved_for_review === true);
  assert(acquisition.length === 4, `${spec.id}: need four acquisition problems`);
  assert(review.length === 2, `${spec.id}: need two reserved-review problems`);
  assert(new Set(spec.kp.problems.map((problem) => problem.id)).size === 6, `${spec.id}: duplicate problem IDs`);
  return spec;
}

function svgTextLines(lines, x, y, lineHeight, className, anchor = 'start') {
  return `<text x="${x}" y="${y}" class="${className}" text-anchor="${anchor}">${lines
    .map((line, index) => `<tspan x="${x}" dy="${index === 0 ? 0 : lineHeight}">${escapeXml(line)}</tspan>`)
    .join('')}</text>`;
}

export function renderFlowSvg(spec) {
  assert(Array.isArray(spec.stages) && spec.stages.length >= 3 && spec.stages.length <= 6, `${spec.id}: flow needs 3-6 stages`);
  // Keep the whole trace short enough that the learner frontend's viewport-
  // height cap does not shrink a six-stage diagram into unreadable type. A
  // compact two-column snake stays near-square and remains legible at 360 px.
  const cardWidth = 230;
  const cardHeight = 128;
  const columnGap = 20;
  const rowGap = 24;
  const margin = 30;
  const titleLines = wrapWords(spec.title, 26);
  const subtitleLines = wrapWords(spec.subtitle, 55);
  assert(titleLines.length <= 2, `${spec.id}: title needs more than two lines`);
  assert(subtitleLines.length <= 2, `${spec.id}: subtitle needs more than two lines`);
  const header = 100 + (titleLines.length - 1) * 31 + (subtitleLines.length - 1) * 20;
  const bottomMargin = 24;
  const width = 540;
  const rowCount = Math.ceil(spec.stages.length / 2);
  const height = header + rowCount * cardHeight + (rowCount - 1) * rowGap + bottomMargin;
  const positions = [
    { column: 0, row: 0 },
    { column: 1, row: 0 },
    { column: 1, row: 1 },
    { column: 0, row: 1 },
    { column: 0, row: 2 },
    { column: 1, row: 2 },
  ];
  const cards = spec.stages.map((stage, index) => {
    const position = positions[index];
    const x = margin + position.column * (cardWidth + columnGap);
    const y = header + position.row * (cardHeight + rowGap);
    const heading = wrapWords(stage.heading, 15);
    const body = wrapWords(stage.body, 22);
    assert(heading.length <= 2, `${spec.id}: stage ${index + 1} heading wraps too far`);
    assert(body.length <= 3, `${spec.id}: stage ${index + 1} body wraps beyond its card`);
    const headingText = svgTextLines(heading, x + 48, y + 29, 20, 'card-heading');
    const bodyText = svgTextLines(body, x + 16, y + 78, 18, 'card-body');
    return {
      x,
      y,
      position,
      markup: `<g class="card"><rect x="${x}" y="${y}" width="${cardWidth}" height="${cardHeight}" rx="16"/>` +
        `<circle cx="${x + 24}" cy="${y + 24}" r="14"/><text x="${x + 24}" y="${y + 29}" class="step" text-anchor="middle">${index + 1}</text>` +
        `${headingText}${bodyText}</g>`,
    };
  });
  const arrows = cards.slice(0, -1).map((card, index) => {
    const next = cards[index + 1];
    if (card.position.row === next.position.row) {
      const direction = Math.sign(next.x - card.x);
      const x1 = direction > 0 ? card.x + cardWidth + 3 : card.x - 3;
      const x2 = direction > 0 ? next.x - 3 : next.x + cardWidth + 3;
      const arrowY = card.y + cardHeight / 2;
      return `<path d="M ${x1} ${arrowY} H ${x2}" class="arrow" marker-end="url(#arrowhead)"/>`;
    }
    const arrowX = card.x + cardWidth / 2;
    const y1 = card.y + cardHeight + 5;
    const y2 = next.y - 5;
    return `<path d="M ${arrowX} ${y1} V ${y2}" class="arrow" marker-end="url(#arrowhead)"/>`;
  });
  return `<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${width} ${height}" role="img" aria-labelledby="title description">
  <title id="title">${escapeXml(spec.title)}</title>
  <desc id="description">${escapeXml(spec.alt)}</desc>
  <defs>
    <marker id="arrowhead" markerWidth="10" markerHeight="8" refX="9" refY="4" orient="auto"><path d="M 0 0 L 10 4 L 0 8 z" fill="#53627a"/></marker>
    <filter id="shadow" x="-20%" y="-20%" width="140%" height="150%"><feDropShadow dx="0" dy="3" stdDeviation="4" flood-color="#172033" flood-opacity="0.13"/></filter>
  </defs>
  <style>
    .bg { fill: #f6f8fb; }
    .eyebrow { fill: ${spec.accent ?? '#6d4aff'}; font: 700 12px ui-sans-serif, system-ui, sans-serif; letter-spacing: 1.7px; }
    .title { fill: #172238; font: 750 27px ui-sans-serif, system-ui, sans-serif; }
    .subtitle { fill: #526079; font: 16px ui-sans-serif, system-ui, sans-serif; }
    .card rect { fill: #fff; stroke: #cbd4e2; stroke-width: 2; filter: url(#shadow); }
    .card circle { fill: ${spec.accent ?? '#6d4aff'}; }
    .step { fill: #fff; font: 750 13px ui-sans-serif, system-ui, sans-serif; }
    .card-heading { fill: #172238; font: 700 18px ui-sans-serif, system-ui, sans-serif; }
    .card-body { fill: #45536c; font: 18px ui-sans-serif, system-ui, sans-serif; }
    .arrow { fill: none; stroke: #53627a; stroke-width: 3; }
    .footer { fill: #526079; font: 14px ui-sans-serif, system-ui, sans-serif; }
  </style>
  <rect width="${width}" height="${height}" rx="22" class="bg"/>
  <text x="${margin}" y="28" class="eyebrow">${escapeXml(spec.eyebrow ?? 'TRACE THE DATA')}</text>
  ${svgTextLines(titleLines, margin, 61, 31, 'title')}
  ${svgTextLines(subtitleLines, margin, 86 + (titleLines.length - 1) * 31, 20, 'subtitle')}
  ${arrows.join('\n  ')}
  ${cards.map((card) => card.markup).join('\n  ')}
</svg>
`;
}

function joinRow(x, y, width, label, style = '') {
  return `<rect x="${x}" y="${y}" width="${width}" height="30" rx="6" class="row ${style}"/><text x="${x + 10}" y="${y + 21}" class="row-text">${escapeXml(label)}</text>`;
}

export function renderJoinSvg(spec) {
  assert(spec.left.rows.length <= 4 && spec.right.rows.length <= 4 && spec.result.rows.length <= 5, `${spec.id}: join visual is intentionally small`);
  const width = 600;
  const height = 560;
  const tableY = 130;
  const resultY = 330;
  const rowGap = 34;
  const leftX = 30;
  const rightX = 340;
  const resultX = 100;
  const leftWidth = 230;
  const rightWidth = 230;
  const resultWidth = 400;
  const leftRows = spec.left.rows.map((row, index) => joinRow(leftX, tableY + index * rowGap, leftWidth, row.label, row.unmatched ? 'unmatched' : '')).join('');
  const rightRows = spec.right.rows.map((row, index) => joinRow(rightX, tableY + index * rowGap, rightWidth, row.label)).join('');
  const resultRows = spec.result.rows.map((row, index) => joinRow(resultX, resultY + index * rowGap, resultWidth, row.label, row.nullExtended ? 'null-row' : '')).join('');
  const matchLines = spec.matches.map(([leftIndex, rightIndex]) => {
    const y1 = tableY + leftIndex * rowGap + 15;
    const y2 = tableY + rightIndex * rowGap + 15;
    return `<path d="M ${leftX + leftWidth + 4} ${y1} C 280 ${y1}, 320 ${y2}, ${rightX - 4} ${y2}" class="match" marker-end="url(#dot)"/>`;
  }).join('');
  const legend = [
    'Solid connectors show ON-key matches.',
    spec.left.rows.some((row) => row.unmatched) ? 'A dashed source row has no match.' : '',
    spec.result.rows.some((row) => row.nullExtended) ? 'Amber marks a NULL-extended result.' : '',
  ].filter(Boolean).join(' ');
  const legendLines = wrapWords(legend, 70);
  assert(legendLines.length <= 2, `${spec.id}: join legend needs more than two lines`);
  const legendMarkup = svgTextLines(legendLines, 30, 522, 18, 'footer');
  return `<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${width} ${height}" role="img" aria-labelledby="title description">
  <title id="title">${escapeXml(spec.title)}</title>
  <desc id="description">${escapeXml(spec.alt)}</desc>
  <defs>
    <marker id="dot" markerWidth="5" markerHeight="5" refX="2.5" refY="2.5"><circle cx="2.5" cy="2.5" r="2.2" fill="#6d4aff"/></marker>
    <marker id="arrowhead" markerWidth="10" markerHeight="8" refX="9" refY="4" orient="auto"><path d="M 0 0 L 10 4 L 0 8 z" fill="#53627a"/></marker>
  </defs>
  <style>
    .bg { fill: #f6f8fb; }
    .title { fill: #172238; font: 750 27px ui-sans-serif, system-ui, sans-serif; }
    .subtitle { fill: #526079; font: 16px ui-sans-serif, system-ui, sans-serif; }
    .footer { fill: #526079; font: 15px ui-sans-serif, system-ui, sans-serif; }
    .heading { fill: #172238; font: 700 16px ui-sans-serif, system-ui, sans-serif; }
    .row { fill: #fff; stroke: #cbd4e2; stroke-width: 2; }
    .row.unmatched { stroke: #d06436; stroke-dasharray: 6 4; }
    .row.null-row { fill: #fff5e9; stroke: #d06436; }
    .row-text { fill: #24324a; font: 17px ui-monospace, SFMono-Regular, Consolas, monospace; }
    .match { fill: none; stroke: #6d4aff; stroke-width: 3; }
    .result-arrow { fill: none; stroke: #53627a; stroke-width: 3; }
  </style>
  <rect width="${width}" height="${height}" rx="22" class="bg"/>
  <text x="30" y="42" class="title">${escapeXml(spec.title)}</text>
  <text x="30" y="70" class="subtitle">${escapeXml(spec.subtitle)}</text>
  <text x="${leftX}" y="108" class="heading">${escapeXml(spec.left.heading)}</text>
  <text x="${rightX}" y="108" class="heading">${escapeXml(spec.right.heading)}</text>
  ${leftRows}${rightRows}${matchLines}
  <path d="M 300 282 V 310" class="result-arrow" marker-end="url(#arrowhead)"/>
  <text x="${resultX}" y="316" class="heading">${escapeXml(spec.result.heading)}</text>
  ${resultRows}
  ${legendMarkup}
</svg>
`;
}

export function renderVisual(spec) {
  if (spec.type === 'flow') return renderFlowSvg(spec);
  if (spec.type === 'join') return renderJoinSvg(spec);
  throw new Error(`unknown visual type ${spec.type}`);
}

export function sha256(data) {
  return crypto.createHash('sha256').update(data).digest('hex');
}
