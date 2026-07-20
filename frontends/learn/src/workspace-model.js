/** Return the current stage and progress without mutating the attempt. */
export function activityStageState(attempt) {
  const stages = Array.isArray(attempt?.definition?.stages) ? attempt.definition.stages : [];
  const rawIndex = Number(attempt?.current_stage_index || 0);
  const index = Math.max(0, Math.min(rawIndex, stages.length));
  return {
    stages,
    index,
    stage: index < stages.length ? stages[index] : null,
    complete: attempt?.status === "completed" || index >= stages.length,
    percent: stages.length ? Math.round((index / stages.length) * 100) : 0,
  };
}

export function activityWorkspaceName(kind) {
  switch (kind) {
    case "studio": return "Studio";
    case "reading": return "Reading Room";
    case "source_response": return "Source Lab";
    case "dialogue": return "Dialogue";
    case "transfer": return "Transfer Lab";
    default: return "Learning workspace";
  }
}

export function selectedPacketCitations(packet, selectedSegmentIDs) {
  const selected = new Set(selectedSegmentIDs || []);
  return (packet?.segments || [])
    .filter((segment) => selected.has(segment.id))
    .map((segment) => ({
      edition_id: segment.edition_id,
      segment_id: segment.id,
      locator: segment.stable_locator,
    }));
}

export function currentArtifactRevision(artifact) {
  const revisionID = artifact?.artifact?.current_revision_id;
  return (artifact?.revisions || []).find((revision) => revision.id === revisionID) || null;
}

/** Select the artifact relevant to the current stage without exposing an earlier
 * response as the starting text for independent delayed reading retrieval. */
export function activityArtifactForStage(attempt, artifacts) {
  const { stage } = activityStageState(attempt);
  const details = Array.isArray(artifacts) ? artifacts : [];
  if (!stage) return details[0] || null;
  const matching = details.find((artifact) => currentArtifactRevision(artifact)?.stage_id === stage?.id);
  if (matching) return matching;
  if (attempt?.definition?.kind === "reading") return null;
  return details[0] || null;
}

export function annotationCountForStage(annotations, stageID) {
  return (annotations || []).filter((annotation) => annotation.step_id === stageID).length;
}

/** Resolve the visible reading page without letting stale UI state point past
 * the progressively revealed source packet. A null requested index opens the
 * newest segment assigned to the current guide step. */
export function readingPageState(packet, guideStep, requestedIndex = null) {
  const pages = Array.isArray(packet?.segments) ? packet.segments : [];
  const currentSegmentIDs = new Set(guideStep?.segment_ids || []);
  let defaultIndex = -1;
  pages.forEach((page, index) => {
    if (currentSegmentIDs.has(page.id)) defaultIndex = index;
  });
  if (defaultIndex < 0) defaultIndex = Math.max(0, pages.length - 1);
  const numericIndex = Number(requestedIndex);
  const hasRequestedIndex = requestedIndex !== null && requestedIndex !== undefined && Number.isInteger(numericIndex);
  const index = pages.length
    ? Math.max(0, Math.min(hasRequestedIndex ? numericIndex : defaultIndex, pages.length - 1))
    : 0;
  return {
    pages,
    index,
    page: pages[index] || null,
    canPrevious: pages.length > 0 && index > 0,
    canNext: pages.length > 0 && index < pages.length - 1,
  };
}

/** Return a deliberate horizontal swipe direction while ignoring short or
 * mostly vertical motion. */
export function horizontalSwipeDirection(startX, startY, endX, endY, threshold = 64) {
  const deltaX = Number(endX) - Number(startX);
  const deltaY = Number(endY) - Number(startY);
  if (!Number.isFinite(deltaX) || !Number.isFinite(deltaY) || Math.abs(deltaX) < threshold || Math.abs(deltaX) <= Math.abs(deltaY) * 1.15) {
    return "";
  }
  return deltaX < 0 ? "left" : "right";
}

export function sourcesAreVisible(attempt, packet) {
  if (!packet || packet.closed_for_stage) return false;
  const { stage } = activityStageState(attempt);
  return !stage?.closed_book;
}
