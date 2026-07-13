/**
 * Turn the backend's lesson node into the pages presented by both the web app
 * and the CLI: exposition, worked example(s), then problems for each knowledge
 * point.
 *
 * @param {any} node
 * @param {{retrievalOnly?: boolean}} [options]
 * @returns {Array<any>}
 */
export function buildWorkScreens(node, options = {}) {
  const screens = [];
  let problemNumber = 0;
  const knowledgePoints = Array.isArray(node?.knowledge_points) ? node.knowledge_points : [];

  knowledgePoints.forEach((knowledgePoint, knowledgePointIndex) => {
    if (!options.retrievalOnly) {
      screens.push({
        kind: "lesson",
        knowledgePointIndex,
        knowledgePoint,
      });

      examplesFor(knowledgePoint).forEach((content, exampleIndex) => {
        screens.push({
          kind: "example",
          knowledgePointIndex,
          knowledgePoint,
          exampleIndex,
          content,
        });
      });
    }

    const problems = Array.isArray(knowledgePoint?.problems) ? knowledgePoint.problems : [];
    problems.forEach((problem, problemIndex) => {
      problemNumber += 1;
      screens.push({
        kind: "problem",
        knowledgePointIndex,
        knowledgePoint,
        problemIndex,
        problem,
        problemNumber,
      });
    });
  });

  return screens;
}

/** @param {any} knowledgePoint */
export function examplesFor(knowledgePoint) {
  const candidates = [
    knowledgePoint?.example,
    ...(Array.isArray(knowledgePoint?.examples) ? knowledgePoint.examples : []),
  ];
  const seen = new Set();
  return candidates
    .map((value) => (typeof value === "string" ? value.trim() : ""))
    .filter((value) => {
      if (!value || seen.has(value)) {
        return false;
      }
      seen.add(value);
      return true;
    });
}

/** @param {any} work @param {any} screen */
export function mediaReferencesForScreen(work, screen) {
  if (screen?.kind === "lesson") {
    return [
      ...(screen.knowledgePointIndex === 0 && Array.isArray(work?.node?.media) ? work.node.media : []),
      ...(Array.isArray(screen.knowledgePoint?.media) ? screen.knowledgePoint.media : []),
    ];
  }
  if (screen?.kind === "example") {
    const groups = Array.isArray(screen.knowledgePoint?.example_media)
      ? screen.knowledgePoint.example_media
      : [];
    return groups
      .filter((group) => Number(group?.example_index) === screen.exampleIndex)
      .flatMap((group) => Array.isArray(group?.media) ? group.media : []);
  }
  return Array.isArray(screen?.problem?.media) ? screen.problem.media : [];
}

/** @param {any} position @param {string} knowledgePointID @param {string} problemID */
export function problemIsCompleted(position, knowledgePointID, problemID) {
  const completed = Array.isArray(position?.completed_problems) ? position.completed_problems : [];
  return completed.some(
    (item) =>
      item.knowledge_point_id === knowledgePointID &&
      item.problem_id === problemID,
  );
}

/** @param {any} course @param {any} profile */
export function courseProgress(course, profile) {
  const nodes = Array.isArray(course?.nodes) ? course.nodes : [];
  const mastered = nodes.filter((node) => profile?.mastery?.[node.id]?.is_mastered).length;
  const total = nodes.length;
  return {
    mastered,
    total,
    percent: total === 0 ? 0 : Math.round((mastered / total) * 100),
  };
}

/** @param {any} profile */
export function masteredCount(profile) {
  return Object.values(profile?.mastery || {}).filter((record) => record?.is_mastered).length;
}

/** @param {any} profile */
export function dueReviewCount(profile) {
  const now = Date.now();
  return Object.values(profile?.reviews || {}).filter((review) => {
    const due = Date.parse(review?.due_at || "");
    return Number.isFinite(due) && due <= now;
  }).length;
}

/** @param {any} course @param {any} queue */
export function currentQueueNode(course, queue) {
  if (!queue || !Array.isArray(queue.items)) {
    return null;
  }
  const mastered = new Set();
  const item = queue.items.find((candidate) => !mastered.has(candidate.node_id)) || queue.items[0];
  return course?.nodes?.find((node) => node.id === item?.node_id) || null;
}

/** @param {any} value @param {number} minimum @param {number} maximum */
export function clamp(value, minimum, maximum) {
  return Math.min(maximum, Math.max(minimum, value));
}

/**
 * Size an image to cover a viewport without changing its aspect ratio. The
 * overflowing axis is intentionally pannable in the full-screen viewer.
 *
 * @param {number} naturalWidth
 * @param {number} naturalHeight
 * @param {number} viewportWidth
 * @param {number} viewportHeight
 */
export function coverImageSize(naturalWidth, naturalHeight, viewportWidth, viewportHeight) {
  if (![naturalWidth, naturalHeight, viewportWidth, viewportHeight].every((value) => Number.isFinite(value) && value > 0)) {
    return { width: 0, height: 0 };
  }
  const scale = Math.max(viewportWidth / naturalWidth, viewportHeight / naturalHeight);
  return {
    width: naturalWidth * scale,
    height: naturalHeight * scale,
  };
}

/**
 * Return the previous lesson page without crossing the beginning boundary.
 * Debug mode exposes extra tools, but it must preserve the learner-visible
 * page order so repeated Previous clicks cannot loop through the work item.
 *
 * @param {number} currentIndex
 * @param {number} screenCount
 */
export function previousScreenIndex(currentIndex, screenCount) {
  if (screenCount <= 0) {
    return -1;
  }
  if (currentIndex > 0) {
    return currentIndex - 1;
  }
  return -1;
}
