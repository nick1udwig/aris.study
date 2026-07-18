const crypto = require('crypto');
const fs = require('fs');
const path = require('path');

const repositoryRoot = path.resolve(__dirname, '..');

function slug(value) {
  return String(value)
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-|-$/g, '');
}

function assert(condition, message) {
  if (!condition) throw new Error(message);
}

function xml(value) {
  return String(value)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;');
}

function wrapWords(value, maximumCharacters = 25) {
  const words = String(value).trim().split(/\s+/);
  const lines = [];
  let current = '';
  for (const word of words) {
    if (!current) {
      current = word;
    } else if (`${current} ${word}`.length <= maximumCharacters) {
      current += ` ${word}`;
    } else {
      lines.push(current);
      current = word;
    }
  }
  if (current) lines.push(current);
  return lines;
}

function intersects(left, right, padding = 0) {
  return !(
    left.x + left.width + padding <= right.x ||
    right.x + right.width + padding <= left.x ||
    left.y + left.height + padding <= right.y ||
    right.y + right.height + padding <= left.y
  );
}

/**
 * Render a deliberately conservative left-to-right flow. Connectors occupy only
 * the fixed gutters between boxes, and all text stays inside measured boxes.
 * The preflight assertions make the two historical overlap classes impossible:
 * boxes cannot overlap one another and no connector can enter a non-endpoint box.
 */
function renderFlowSvg(spec) {
  const stages = spec.stages;
  assert(Array.isArray(stages) && stages.length >= 3 && stages.length <= 5, `${spec.id}: expected 3-5 stages`);
  const boxWidth = 210;
  const boxHeight = 174;
  const gap = 58;
  const margin = 54;
  const headerHeight = 112;
  const footerHeight = 64;
  const width = margin * 2 + stages.length * boxWidth + (stages.length - 1) * gap;
  const height = headerHeight + boxHeight + footerHeight;
  const boxes = stages.map((stage, index) => ({
    x: margin + index * (boxWidth + gap),
    y: headerHeight,
    width: boxWidth,
    height: boxHeight,
    stage,
  }));

  for (let left = 0; left < boxes.length; left += 1) {
    for (let right = left + 1; right < boxes.length; right += 1) {
      assert(!intersects(boxes[left], boxes[right], 12), `${spec.id}: stage boxes collide`);
    }
  }

  const arrows = [];
  for (let index = 0; index < boxes.length - 1; index += 1) {
    const from = boxes[index];
    const to = boxes[index + 1];
    const x1 = from.x + from.width + 8;
    const x2 = to.x - 8;
    const y = from.y + from.height / 2;
    assert(x2 > x1, `${spec.id}: connector gutter collapsed`);
    for (let candidate = 0; candidate < boxes.length; candidate += 1) {
      if (candidate === index || candidate === index + 1) continue;
      const probe = { x: x1, y: y - 2, width: x2 - x1, height: 4 };
      assert(!intersects(probe, boxes[candidate]), `${spec.id}: connector crosses stage ${candidate + 1}`);
    }
    arrows.push(`<path d="M ${x1} ${y} H ${x2}" class="arrow" marker-end="url(#arrowhead)"/>`);
  }

  const cards = boxes.map((box, index) => {
    const headingLines = wrapWords(box.stage.heading, 22);
    const bodyLines = wrapWords(box.stage.body, 27);
    assert(headingLines.length <= 2, `${spec.id}: heading too tall at stage ${index + 1}`);
    assert(bodyLines.length <= 5, `${spec.id}: body too tall at stage ${index + 1}`);
    const heading = headingLines.map((line, lineIndex) =>
      `<tspan x="${box.x + 18}" dy="${lineIndex === 0 ? 0 : 22}">${xml(line)}</tspan>`
    ).join('');
    const bodyStart = box.y + 77 + Math.max(0, headingLines.length - 1) * 16;
    const body = bodyLines.map((line, lineIndex) =>
      `<tspan x="${box.x + 18}" dy="${lineIndex === 0 ? 0 : 20}">${xml(line)}</tspan>`
    ).join('');
    return `
      <g class="stage">
        <rect x="${box.x}" y="${box.y}" width="${box.width}" height="${box.height}" rx="18"/>
        <circle cx="${box.x + 26}" cy="${box.y + 27}" r="15"/>
        <text x="${box.x + 26}" y="${box.y + 33}" text-anchor="middle" class="number">${index + 1}</text>
        <text x="${box.x + 50}" y="${box.y + 31}" class="heading">${heading}</text>
        <text x="${box.x + 18}" y="${bodyStart}" class="body">${body}</text>
      </g>`;
  }).join('');

  return `<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${width} ${height}" role="img" aria-labelledby="title description">
  <title id="title">${xml(spec.title)}</title>
  <desc id="description">${xml(spec.alt)}</desc>
  <defs>
    <marker id="arrowhead" markerWidth="10" markerHeight="8" refX="9" refY="4" orient="auto">
      <path d="M 0 0 L 10 4 L 0 8 z" fill="#526079"/>
    </marker>
    <filter id="shadow" x="-20%" y="-20%" width="140%" height="140%">
      <feDropShadow dx="0" dy="3" stdDeviation="4" flood-color="#172033" flood-opacity="0.14"/>
    </filter>
  </defs>
  <style>
    .background { fill: #f7f8fb; }
    .eyebrow { fill: ${spec.accent || '#5b4fd9'}; font: 700 13px ui-sans-serif, system-ui, sans-serif; letter-spacing: 1.8px; }
    .title { fill: #182238; font: 750 28px ui-sans-serif, system-ui, sans-serif; }
    .subtitle { fill: #526079; font: 15px ui-sans-serif, system-ui, sans-serif; }
    .arrow { fill: none; stroke: #526079; stroke-width: 3; }
    .stage rect { fill: #ffffff; stroke: #cad2df; stroke-width: 2; filter: url(#shadow); }
    .stage circle { fill: ${spec.accent || '#5b4fd9'}; }
    .number { fill: white; font: 750 14px ui-sans-serif, system-ui, sans-serif; }
    .heading { fill: #182238; font: 700 16px ui-sans-serif, system-ui, sans-serif; }
    .body { fill: #44516a; font: 14px ui-sans-serif, system-ui, sans-serif; }
    .footer { fill: #526079; font: 13px ui-sans-serif, system-ui, sans-serif; }
  </style>
  <rect class="background" width="${width}" height="${height}" rx="24"/>
  <text x="${margin}" y="32" class="eyebrow">${xml(spec.eyebrow || 'TRACE THE CONTRACT')}</text>
  <text x="${margin}" y="66" class="title">${xml(spec.title)}</text>
  <text x="${margin}" y="91" class="subtitle">${xml(spec.subtitle)}</text>
  ${arrows.join('\n  ')}
  ${cards}
  <text x="${margin}" y="${height - 25}" class="footer">Arrows show production or control flow; numbered cards carry the meaning, so color is never required.</text>
</svg>
`;
}

function written(id, prompt, rubric, sampleAnswer, reservedForReview = false) {
  return {
    id,
    type: 'written',
    prompt,
    rubric,
    sample_answer: sampleAnswer,
    reserved_for_review: reservedForReview,
  };
}

function multipleChoice(id, prompt, choices, correctIndex, rubric, reservedForReview = false) {
  assert(choices.length >= 3, `${id}: multiple choice needs at least three choices`);
  assert(correctIndex >= 0 && correctIndex < choices.length, `${id}: invalid correct index`);
  const ids = ['A', 'B', 'C', 'D', 'E'];
  const offset = [...id].reduce((total, character) => total + character.charCodeAt(0), 0) % choices.length;
  const rotatedChoices = choices.slice(offset).concat(choices.slice(0, offset));
  const rotatedCorrectIndex = (correctIndex - offset + choices.length) % choices.length;
  const calibratedRubric = rubric.replace(/\bChoice [A-E]\b/g, `Choice ${ids[rotatedCorrectIndex]}`);
  return {
    id,
    type: 'multiple_choice',
    prompt,
    choices: rotatedChoices.map((text, index) => ({ id: ids[index], text })),
    correct_answer: ids[rotatedCorrectIndex],
    rubric: calibratedRubric,
    reserved_for_review: reservedForReview,
  };
}

function problemBank(prefix, context, cases) {
  assert(cases.length === 6, `${prefix}: the current skill requires exactly six deliberately authored cases here`);
  return cases.map((item, index) => {
    const id = `${prefix}-${['trace', 'diagnose', 'repair', 'decide', 'transfer', 'review'][index]}`;
    const prompt = `${context}\n\n${item.prompt}`;
    const reserved = index >= 4;
    if (item.choices) {
      return multipleChoice(id, prompt, item.choices, item.correct, item.rubric, reserved);
    }
    return written(id, prompt, item.rubric, item.answer, reserved);
  });
}

function mediaAsset(courseKey, node, assetDirectory) {
  return {
    id: node.visual.id,
    kind: 'image',
    src: `${assetDirectory}/${node.visual.id}.svg`,
    mime_type: 'image/svg+xml',
    alt: node.visual.alt,
    caption: node.visual.caption,
    metadata: {
      generator: `course-graphs/${courseKey}/build-sol-u-v1.js`,
      generation_method: 'deterministic collision-preflight SVG',
      source_node: node.id,
      license: 'original course asset; repository policy applies',
      color_dependency: 'none; sequence, numbering, labels, and arrows carry meaning',
      overlap_prevention: 'fixed non-overlapping card grid; connectors restricted to measured gutters; line-count assertions',
      instructional_use: 'canonical worked example during acquisition',
    },
  };
}

function buildNode(spec) {
  return {
    id: spec.id,
    title: spec.title,
    summary: spec.summary,
    media: [],
    knowledge_points: spec.knowledgePoints.map((kp) => ({
      id: kp.id,
      title: kp.title,
      exposition: kp.exposition,
      example: kp.example,
      examples: [kp.example],
      problems: problemBank(kp.id, kp.problemContext, kp.cases),
      media: [],
      example_media: [{
        example_index: 0,
        media: [{
          asset_id: spec.visual.id,
          role: 'worked-example-diagram',
          caption: spec.visual.caption,
          presentation: 'full-width',
        }],
      }],
      ...(kp.keyPrerequisites && kp.keyPrerequisites.length ? { key_prerequisites: kp.keyPrerequisites } : {}),
    })),
    tags: spec.tags,
  };
}

function hashSourceFiles(files) {
  const hash = crypto.createHash('sha256');
  const manifest = [];
  for (const relativePath of [...files].sort()) {
    const absolutePath = path.join(repositoryRoot, relativePath);
    const data = fs.readFileSync(absolutePath);
    const digest = crypto.createHash('sha256').update(data).digest('hex');
    manifest.push({ path: relativePath, sha256: digest, bytes: data.length });
    hash.update(relativePath);
    hash.update('\0');
    hash.update(data);
    hash.update('\0');
  }
  return { scope_sha256: hash.digest('hex'), files: manifest };
}

function writeCoursePackage(spec) {
  const outputDirectory = path.join(repositoryRoot, 'course-graphs', spec.directory);
  const assetDirectoryName = 'assets-sol-u-v1';
  const assetDirectory = path.join(outputDirectory, assetDirectoryName);
  fs.mkdirSync(assetDirectory, { recursive: true });

  const mediaAssets = spec.nodes.map((node) => mediaAsset(spec.directory, node, assetDirectoryName));
  for (const node of spec.nodes) {
    const visual = renderFlowSvg(node.visual);
    fs.writeFileSync(path.join(assetDirectory, `${node.visual.id}.svg`), visual);
  }

  const course = {
    id: spec.id,
    title: spec.title,
    description: spec.description,
    source: spec.source,
    media_assets: mediaAssets,
    nodes: spec.nodes.map(buildNode),
    edges: spec.edges,
    inter_course_edges: [],
  };
  const graphPath = path.join(outputDirectory, `${spec.fileStem}-sol-u-v1.json`);
  fs.writeFileSync(graphPath, `${JSON.stringify(course, null, 2)}\n`);

  const sourceFingerprint = hashSourceFiles(spec.sourceFiles);
  const sourceMap = spec.sourceMap({ sourceFingerprint, course });
  const sourceMapPath = path.join(outputDirectory, `${spec.fileStem}-sol-u-v1.source-map.json`);
  fs.writeFileSync(sourceMapPath, `${JSON.stringify(sourceMap, null, 2)}\n`);

  return {
    graphPath: path.relative(repositoryRoot, graphPath),
    sourceMapPath: path.relative(repositoryRoot, sourceMapPath),
    assetDirectory: path.relative(repositoryRoot, assetDirectory),
    counts: {
      nodes: course.nodes.length,
      knowledgePoints: course.nodes.flatMap((node) => node.knowledge_points).length,
      problems: course.nodes.flatMap((node) => node.knowledge_points).flatMap((kp) => kp.problems).length,
      edges: course.edges.length,
      mediaAssets: course.media_assets.length,
    },
  };
}

module.exports = {
  problemBank,
  renderFlowSvg,
  repositoryRoot,
  slug,
  writeCoursePackage,
};
