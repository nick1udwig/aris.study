/** Return the current stage and progress without mutating the attempt. */
export function activityStageState(attempt) {
  const stages = Array.isArray(attempt?.definition?.stages) ? attempt.definition.stages : [];
  const rawIndex = Number(attempt?.current_stage_index || 0);
  const index = Math.max(0, Math.min(rawIndex, stages.length));
  const complete = attempt?.status === "completed";
  const stagesComplete = index >= stages.length;
  return {
    stages,
    index,
    stage: index < stages.length ? stages[index] : null,
    complete,
    stagesComplete,
    terminal: complete || stagesComplete,
    readyToFinalize: !complete && attempt?.status === "active" && stagesComplete,
    percent: complete ? 100 : stages.length ? Math.round((index / stages.length) * 100) : 0,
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

/** Build stable reading-citation choices from both immutable passages and the
 * learner's anchored notes. A note citation preserves its exact Unicode-safe
 * offsets and quote so later feedback and assessment can use more than a
 * section-level locator. */
export function readingCitationOptions(packet, annotations = []) {
  const options = [];
  for (const segment of packet?.segments || []) {
    options.push({
      key: `segment:${segment.id}`,
      kind: "segment",
      segment,
      citation: {
        edition_id: segment.edition_id,
        segment_id: segment.id,
        locator: segment.stable_locator,
      },
    });
    (annotations || []).forEach((annotation) => {
      if (annotation.segment_id !== segment.id) return;
      const quote = readingAnnotationQuote(segment, annotation);
      if (!quote || !annotation.id) return;
      const annotationID = String(annotation.id);
      options.push({
        key: `annotation:${annotationID}`,
        kind: "annotation",
        segment,
        annotation,
        quote,
        citation: {
          edition_id: annotation.edition_id || segment.edition_id,
          segment_id: segment.id,
          locator: annotation.locator || segment.stable_locator,
          annotation_id: annotation.id,
          start_offset: Number(annotation.start_offset),
          end_offset: Number(annotation.end_offset),
          quote,
          note: String(annotation.body || "").trim(),
        },
      });
    });
  }
  return options;
}

export function selectedReadingCitations(packet, annotations, selectedKeys) {
  const selected = new Set(selectedKeys || []);
  const citations = readingCitationOptions(packet, annotations)
    .filter((option) => selected.has(option.key) || (option.kind === "segment" && selected.has(String(option.segment.id))))
    .map((option) => ({ ...option.citation }));
  const seen = new Set();
  return citations.filter((citation) => {
    const key = JSON.stringify(citation);
    if (seen.has(key)) return false;
    seen.add(key);
    return true;
  });
}

export function readingCitationSelectionKeys(packet, annotations, citations = []) {
  const options = readingCitationOptions(packet, annotations);
  const selected = [];
  for (const citation of citations || []) {
    const exact = options.find((option) => option.kind === "annotation" && (
      (citation.annotation_id && option.citation.annotation_id === citation.annotation_id)
      || (option.segment.id === citation.segment_id
        && Number(option.citation.start_offset) === Number(citation.start_offset)
        && Number(option.citation.end_offset) === Number(citation.end_offset)
        && option.citation.note === String(citation.note || ""))
    ));
    if (exact) {
      selected.push(exact.key);
      continue;
    }
    const passage = options.find((option) => option.kind === "segment" && option.segment.id === citation.segment_id);
    if (passage) selected.push(passage.key);
  }
  return [...new Set(selected)];
}

export function readingAnnotationQuote(segment, annotation) {
  const runes = Array.from(String(segment?.body || ""));
  const start = Number(annotation?.start_offset);
  const end = Number(annotation?.end_offset);
  if (!Number.isInteger(start) || !Number.isInteger(end) || start < 0 || end <= start || end > runes.length) return "";
  return runes.slice(start, end).join("");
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
