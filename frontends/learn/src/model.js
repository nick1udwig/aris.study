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
  const ready = nodes.filter((node) => nodeReadyToLayer(course, profile, node.id)).length;
  const total = nodes.length;
  return {
    ready,
    total,
    percent: total === 0 ? 0 : Math.round((ready / total) * 100),
  };
}

/** @param {any} profile */
export function readyCapabilityCount(profile) {
  return Object.values(profile?.capability_state || {}).filter((record) => record?.ready_to_layer).length;
}

/** @param {any} profile */
export function dueReviewCount(profile) {
  const now = Date.now();
  const dueCapabilities = new Set();
  Object.entries(profile?.capability_state || {}).forEach(([key, record]) => {
    const dueAt = Date.parse(record?.next_review_at || "");
    if (Number.isFinite(dueAt) && dueAt <= now) dueCapabilities.add(key);
  });
  Object.entries(profile?.placement_hypotheses || {}).forEach(([key, hypothesis]) => {
    const confirmBy = Date.parse(hypothesis?.confirm_by || "");
    if (Number.isFinite(confirmBy) && confirmBy <= now) dueCapabilities.add(key);
  });
  return dueCapabilities.size;
}

/** Return the earliest future clean-confirmation or recovery review for this course, if any. */
export function nextPendingRecoveryReview(course, profile, now = Date.now()) {
  return Object.values(profile?.capability_state || {})
    .filter((record) => {
      const dueAt = Date.parse(record?.next_review_at || "");
      return (record?.recovery_required === true || record?.needs_clean_confirmation === true)
        && record?.capability?.course_id === course?.id
        && Number.isFinite(dueAt)
        && dueAt > now;
    })
    .sort((left, right) => Date.parse(left.next_review_at) - Date.parse(right.next_review_at))[0] || null;
}

/** Whether this queue item has already been completed in its current attempt scope. */
export function queueItemIsFinished(profile, courseID, queueID, nodeID) {
  if (!courseID || !queueID || !nodeID) return false;
  return profile?.metadata?.[`finished_queue_item:${courseID}:${queueID}:${nodeID}`] === true;
}

/** @param {any} course @param {any} profile @param {string} nodeID */
export function nodeReadyToLayer(course, profile, nodeID) {
  const targets = (Array.isArray(course?.capabilities) ? course.capabilities : [])
    .filter((capability) => capability?.rollup_node?.course_id === course?.id && capability?.rollup_node?.node_id === nodeID);
  if (targets.length > 0) {
    return targets.every((capability) => capabilityReadyOrPlaced(profile, capability.ref));
  }
  return Object.values(profile?.activity_progress || {}).some((progress) =>
    progress?.course_id === course?.id && progress?.node_id === nodeID && Number(progress?.completions || 0) > 0,
  );
}

/** @param {any} profile @param {any} reference */
function capabilityReadyOrPlaced(profile, reference) {
  const state = capabilityState(profile, reference);
  if (state?.recovery_required) return false;
  if (state?.ready_to_layer === true) return true;
  const key = capabilityKey(reference);
  return Boolean(key && profile?.placement_hypotheses?.[key]);
}

/** @param {any} profile @param {any} reference */
function capabilityState(profile, reference) {
  const key = capabilityKey(reference);
  return key ? profile?.capability_state?.[key] || null : null;
}

/** @param {any} reference */
function capabilityKey(reference) {
  if (!reference?.course_id || !reference?.release_id || !reference?.capability_id) return "";
  return `${reference.course_id}::${reference.release_id}::${reference.capability_id}`;
}

/** @param {any} course @param {any} queue */
export function currentQueueNode(course, queue) {
  if (!queue || !Array.isArray(queue.items)) {
    return null;
  }
  const item = queue.items[0];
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
 * Size an image so the whole image is visible inside a viewport. This is the
 * safe initial scale for phones; the full-resolution image remains available
 * through pinch gestures and the viewer's explicit zoom controls.
 *
 * @param {number} naturalWidth
 * @param {number} naturalHeight
 * @param {number} viewportWidth
 * @param {number} viewportHeight
 */
export function containImageSize(naturalWidth, naturalHeight, viewportWidth, viewportHeight) {
  if (![naturalWidth, naturalHeight, viewportWidth, viewportHeight].every((value) => Number.isFinite(value) && value > 0)) {
    return { width: 0, height: 0 };
  }
  const widthScale = viewportWidth / naturalWidth;
  const heightScale = viewportHeight / naturalHeight;
  if (widthScale <= heightScale) {
    return { width: viewportWidth, height: naturalHeight * widthScale };
  }
  return { width: naturalWidth * heightScale, height: viewportHeight };
}

/**
 * Scale a fitted image by the change in distance between two pointers. Invalid
 * pointer samples leave the current zoom unchanged, and the result stays
 * within the viewer's supported zoom range.
 *
 * @param {number} startZoom
 * @param {number} startDistance
 * @param {number} currentDistance
 * @param {number} [minimum]
 * @param {number} [maximum]
 */
export function pinchImageZoom(startZoom, startDistance, currentDistance, minimum = 1, maximum = 4) {
  const initialZoom = clamp(Number.isFinite(startZoom) ? startZoom : minimum, minimum, maximum);
  if (!Number.isFinite(startDistance) || startDistance <= 0 || !Number.isFinite(currentDistance) || currentDistance <= 0) {
    return initialZoom;
  }
  return clamp(initialZoom * (currentDistance / startDistance), minimum, maximum);
}

/**
 * Lay out a zoomed image and, when supplied, keep a normalized point on the
 * image beneath a particular point in the viewport.
 *
 * @param {number} baseWidth
 * @param {number} baseHeight
 * @param {number} zoom
 * @param {number} viewportWidth
 * @param {number} viewportHeight
 * @param {{imageX: number, imageY: number, viewportX: number, viewportY: number} | null} [anchor]
 */
export function imageZoomLayout(baseWidth, baseHeight, zoom, viewportWidth, viewportHeight, anchor = null) {
  if (![baseWidth, baseHeight, zoom, viewportWidth, viewportHeight].every((value) => Number.isFinite(value) && value > 0)) {
    return { width: 0, height: 0, marginLeft: 0, marginTop: 0, scrollLeft: 0, scrollTop: 0 };
  }
  const width = baseWidth * zoom;
  const height = baseHeight * zoom;
  const marginLeft = Math.max(0, (viewportWidth - width) / 2);
  const marginTop = Math.max(0, (viewportHeight - height) / 2);
  const maximumScrollLeft = Math.max(0, width + marginLeft - viewportWidth);
  const maximumScrollTop = Math.max(0, height + marginTop - viewportHeight);
  const desiredScrollLeft = anchor
    ? clamp(anchor.imageX, 0, 1) * width + marginLeft - anchor.viewportX
    : (width - viewportWidth) / 2;
  const desiredScrollTop = anchor
    ? clamp(anchor.imageY, 0, 1) * height + marginTop - anchor.viewportY
    : (height - viewportHeight) / 2;
  return {
    width,
    height,
    marginLeft,
    marginTop,
    scrollLeft: clamp(desiredScrollLeft, 0, maximumScrollLeft),
    scrollTop: clamp(desiredScrollTop, 0, maximumScrollTop),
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
