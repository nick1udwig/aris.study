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

export function sourcesAreVisible(attempt, packet) {
  if (!packet || packet.closed_for_stage) return false;
  const { stage } = activityStageState(attempt);
  const closedBook = Boolean(packet.closed_book || attempt?.definition?.support?.require_closed_book);
  return !(closedBook && stage?.independent);
}
