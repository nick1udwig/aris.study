import {
  activityStageState,
  activityWorkspaceName,
  annotationCountForStage,
  currentArtifactRevision,
  readingAnnotationQuote,
  readingCitationOptions,
  readingCitationSelectionKeys,
  readingPageState,
  sourcesAreVisible,
} from "./workspace-model.js";

export function renderActivityLibrary({ activities = [], attempts = [], works = [], readingRecommendations = null, pending = "", error = "", showAppNavigation = true } = {}) {
  const latest = new Map();
  attempts.forEach((attempt) => {
    const key = activityVersionKey(attempt.activity_id, attempt.activity_version);
    if (!latest.has(key)) latest.set(key, attempt);
  });
  return `
    <div class="site-shell inner-shell">
      ${showAppNavigation ? workspaceBackButton() : ""}
      <main class="workspace-library-main" id="main-content">
        <section class="product-title-block">
          <p class="kicker">Studio &amp; Reading</p>
          <h1>Choose a workspace</h1>
          <p>Open a guided reading or structured studio activity.</p>
        </section>
        ${error ? `<p class="report-error" role="alert">${escapeHTML(error)}</p>` : ""}
        ${renderReadingRecommendations(readingRecommendations, latest, pending)}
        <div class="workspace-library-grid">
          ${activities.map((activity) => renderActivityCard(activity, latest.get(activityVersionKey(activity.id, activity.version)), pending)).join("") || `
            <section class="workspace-empty" aria-labelledby="workspace-empty-title">
              <p class="kicker">Studio</p>
              <h2 id="workspace-empty-title">No studio activities yet</h2>
              <p>Published studio activities will appear here.</p>
            </section>`}
        </div>
        ${works.length ? `<section class="workspace-corpus"><h2>Source shelf</h2><ul>${works.map((entry) => {
          const sourceURL = (entry.editions || []).find((edition) => edition.source_url)?.source_url || "";
          return `<li><strong>${escapeHTML(entry.work?.title)}</strong><span>${escapeHTML(entry.work?.creator || "Unknown creator")} · ${(entry.editions || []).length} edition(s)</span>${sourceURL ? `<a href="${escapeAttribute(sourceURL)}" target="_blank" rel="noreferrer">Source edition <span aria-hidden="true">↗</span></a>` : ""}</li>`;
        }).join("")}</ul></section>` : ""}
      </main>
    </div>`;
}

function renderReadingRecommendations(recommendations, attempts, pending) {
  if (!recommendations?.recommended && !(recommendations?.alternatives || []).length) return "";
  const recommended = recommendations.recommended;
  return `<section class="reading-next-work" aria-labelledby="reading-next-title">
    <div class="reading-next-heading"><div><p class="kicker">Great Works guide · ${escapeHTML(recommendations.policy_version || "inspectable policy")}</p><h2 id="reading-next-title">${recommended ? "A useful work to read next" : "Build the foundations for your next work"}</h2></div></div>
    <p>${escapeHTML(recommendations.explanation || "The recommendation combines readiness, goals, interests, and prior work.")}</p>
    ${recommended ? renderRecommendedWork(recommended, attempts.get(activityVersionKey(recommended.guide?.activity_id, recommended.guide?.activity_version)), pending, true) : ""}
    ${(recommendations.alternatives || []).length ? `<details class="reading-alternatives"><summary>Compare ${(recommendations.alternatives || []).length} other guided work(s)</summary><div>${recommendations.alternatives.map((item) => renderRecommendedWork(item, attempts.get(activityVersionKey(item.guide?.activity_id, item.guide?.activity_version)), pending, false)).join("")}</div></details>` : ""}
  </section>`;
}

function activityVersionKey(activityID, activityVersion) {
  return `${activityID || ""}\u0000${activityVersion || ""}`;
}

function renderRecommendedWork(recommendation, attempt, pending, primary) {
  const guide = recommendation.guide || {};
  const action = attempt ? "open-attempt" : "start-activity";
  const ready = recommendation.readiness === "ready now";
  return `<article class="recommended-work ${primary ? "is-primary" : ""}">
    <div><p class="workspace-card-kind">${escapeHTML(ready ? "Ready now" : "Foundation needed")}</p><h3>${escapeHTML(guide.title || "Guided reading")}</h3><p>${escapeHTML(recommendation.why || "")}</p><details><summary>Readiness and fit</summary><p>${escapeHTML(recommendation.readiness || "")}</p>${recommendation.goal_served ? `<p><strong>Goal served:</strong> ${escapeHTML(recommendation.goal_served)}</p>` : ""}<p><strong>Time:</strong> ${Number(recommendation.estimated_minutes || 0)} minutes across reading and later retrieval.</p></details></div>
    <button class="button ${primary ? "primary-button" : ""}" data-action="${action}" data-attempt-id="${escapeAttribute(attempt?.id || "")}" data-activity-id="${escapeAttribute(guide.activity_id || "")}" data-activity-version="${escapeAttribute(guide.activity_version || "")}" type="button" ${pending || (!ready && !attempt) ? "disabled" : ""}>${attempt ? "Resume guide" : ready ? "Begin guided reading" : "Not ready yet"}</button>
  </article>`;
}

function renderActivityCard(activity, attempt, pending) {
  const busy = pending === `start:${activity.id}`;
  const status = attempt?.status === "completed" ? "Completed" : attempt ? "In progress" : `${Number(activity.estimated_minutes || 0)} min`;
  return `
    <article class="workspace-card">
      <div class="workspace-card-kind">${escapeHTML(activityWorkspaceName(activity.kind))}</div>
      <h2>${escapeHTML(activity.title)}</h2>
      <p>${escapeHTML(activity.instructions || "A structured activity with durable evidence.")}</p>
      <div class="workspace-card-meta"><span>${status}</span><span>${(activity.stages || []).length} stage(s)</span></div>
      <button class="button ${attempt ? "" : "primary-button"}" data-action="${attempt ? "open-attempt" : "start-activity"}" data-attempt-id="${escapeAttribute(attempt?.id || "")}" data-activity-id="${escapeAttribute(activity.id)}" data-activity-version="${escapeAttribute(activity.version)}" type="button" ${pending ? "disabled" : ""}>${busy ? "Opening…" : attempt ? "Open workspace" : "Begin"}</button>
    </article>`;
}

export function renderActivityWorkspace({
  attempt,
  packet,
  artifact,
  assessment,
  guidance,
  guide,
  annotations = [],
  pending = "",
  error = "",
  readingPageIndex = null,
  readingPromptPosition = null,
  readingPromptCollapsed = false,
  readingAnnotationComposer = null,
  readingResponseOpen = false,
  readingStageResponseOpen = false,
  readingStageResponseDraft = null,
  workspaceResponseDraft = null,
  readingStageFeedback = null,
  readingStageResponseAnimate = false,
  readingVisibleHighlightIDs = [],
  showAppNavigation = true,
} = {}) {
  if (!attempt) {
    return `<main class="boot-page"><p class="kicker">Workspace</p><h1>Opening your work…</h1></main>`;
  }
  const definition = attempt.definition || {};
  if (definition.kind === "reading") {
    return renderReadingWorkspace({
      attempt,
      packet,
      artifact,
      assessment,
      guide,
      annotations,
      pending,
      error,
      readingPageIndex,
      readingPromptPosition,
      readingPromptCollapsed,
      readingAnnotationComposer,
      readingResponseOpen,
      readingStageResponseOpen,
      readingStageResponseDraft,
      readingStageFeedback,
      readingStageResponseAnimate,
      readingVisibleHighlightIDs,
      showAppNavigation,
    });
  }
  const stageState = activityStageState(attempt);
  const stage = stageState.stage;
  const revision = currentArtifactRevision(artifact);
  const sourceVisible = sourcesAreVisible(attempt, packet);
  const guideStep = (guide?.steps || []).find((item) => item.id === stage?.id) || null;
  return `
    <div class="activity-workspace">
      <header class="activity-toolbar ${showAppNavigation ? "has-local-navigation" : ""}">
        ${showAppNavigation ? `<button class="toolbar-button back-button" data-action="activities" type="button"><span aria-hidden="true">←</span><span>Workspaces</span></button>` : ""}
        <div><strong>${escapeHTML(definition.title || attempt.activity_id)}</strong><small>${escapeHTML(activityWorkspaceName(definition.kind))}</small></div>
        <span class="workspace-status">${escapeHTML(attempt.status || "active")}</span>
      </header>
      <main class="activity-workspace-main" id="main-content">
        <aside class="activity-stage-rail" aria-label="Activity stages">
          <p class="kicker">Progress · ${stageState.percent}%</p>
          <ol>${stageState.stages.map((item, index) => `<li class="${index < stageState.index ? "is-complete" : index === stageState.index ? "is-current" : ""}" ${index === stageState.index ? 'aria-current="step"' : ""}><span>${index < stageState.index ? "✓" : index + 1}</span><div><strong>${escapeHTML(item.title)}</strong><small>${escapeHTML(String(item.kind || "stage"))}</small></div></li>`).join("")}</ol>
        </aside>
        <section class="activity-stage-panel" aria-labelledby="activity-stage-title">
          ${error ? `<p class="report-error" role="alert">${escapeHTML(error)}</p>` : ""}
          ${stageState.terminal
            ? renderCompletedWorkspace(attempt, artifact, assessment, pending)
            : renderActiveStage({ attempt, definition, stage, revision, packet, sourceVisible, assessment, guidance, guideStep, annotations, pending, workspaceResponseDraft })}
        </section>
        <aside class="source-packet-panel" aria-label="Source packet">
          ${packet ? sourceVisible ? renderSourcePacket(packet) : `<div class="closed-book-boundary"><span aria-hidden="true">◫</span><strong>Sources closed for this stage</strong><p>${escapeHTML(packet.closed_reason || "Your source packet will return after the independent attempt.")}</p></div>` : `<div class="source-empty"><strong>No source packet</strong><p>This activity draws on your existing knowledge.</p></div>`}
        </aside>
      </main>
    </div>`;
}

function renderReadingWorkspace({
  attempt,
  packet,
  artifact,
  assessment,
  guide,
  annotations,
  pending,
  error,
  readingPageIndex,
  readingPromptPosition,
  readingPromptCollapsed,
  readingAnnotationComposer,
  readingResponseOpen,
  readingStageResponseOpen,
  readingStageResponseDraft,
  readingStageFeedback,
  readingStageResponseAnimate,
  readingVisibleHighlightIDs,
  showAppNavigation,
}) {
  const stageState = activityStageState(attempt);
  const stage = stageState.stage;
  const revision = currentArtifactRevision(artifact);
  const sourceVisible = sourcesAreVisible(attempt, packet);
  const guideStep = (guide?.steps || []).find((item) => item.id === stage?.id) || null;
  const pages = readingPageState(packet, guideStep, readingPageIndex);
  const availableAt = Date.parse(attempt.stage_available_at || "");
  const delayed = Number.isFinite(availableAt) && availableAt > Date.now();
  const requiredAnnotations = Number(stage?.requires_annotations || 0);
  const annotationCount = annotationCountForStage(annotations, stage?.id);
  const annotationsReady = !requiredAnnotations || annotationCount >= requiredAnnotations;
  const hasTextPage = Boolean(sourceVisible && pages.page);
  const readingModalOpen = Boolean(readingAnnotationComposer || readingStageResponseOpen);
  let content;

  if (stageState.terminal) {
    content = `<section class="reading-state-page reading-complete-page">${renderCompletedWorkspace(attempt, artifact, assessment, pending)}</section>`;
  } else if (delayed) {
    content = `<section class="reading-state-page" aria-labelledby="activity-stage-title">
      <p class="kicker">Delayed reading</p>
      <div class="delayed-stage" role="status"><strong>Spacing interval in progress</strong><p>This response opens ${escapeHTML(new Date(availableAt).toLocaleString())}. Waiting protects the retrieval signal.</p><button class="button" data-action="refresh-attempt" type="button" ${pending ? "disabled" : ""}>Check availability</button></div>
      <h1 id="activity-stage-title">${escapeHTML(stage.title)}</h1>
      <p>${escapeHTML(stage.instructions || guideStep?.prompt || "Return after the spacing interval.")}</p>
    </section>`;
  } else if (hasTextPage) {
    content = renderReadingPageDeck({ packet, pageState: pages, stage, guideStep, annotations, annotationsReady, annotationCount, pending, readingVisibleHighlightIDs });
  } else {
    content = renderReadingStatePage({ attempt, packet, stage, guideStep, sourceVisible, assessment, pending });
  }

  return `<div class="activity-workspace reading-workspace">
    ${showAppNavigation ? `<button class="reading-back-button" data-action="activities" type="button" aria-label="Back to Workspaces" ${readingModalOpen ? "inert" : ""}>${backArrowIcon()}</button>` : ""}
    <div class="reading-progress-shell">
      <div class="reading-progress-track" role="progressbar" aria-label="Reading progress" aria-valuemin="0" aria-valuemax="100" aria-valuenow="${stageState.percent}"><span style="--reading-progress: ${stageState.percent}%"></span></div>
      <span>${stageState.complete ? "Complete" : stageState.readyToFinalize ? "Ready to finish" : `Step ${stageState.index + 1} of ${stageState.stages.length}`}</span>
    </div>
    <main class="reading-room-main" id="main-content" ${readingModalOpen ? "inert" : ""}>
      ${error ? `<p class="reading-room-error report-error" role="alert">${escapeHTML(error)}</p>` : ""}
      ${content}
    </main>
    ${!stageState.terminal && !delayed && hasTextPage && !readingModalOpen ? renderFloatingReadingPrompt({ stage, guideStep, annotationCount, requiredAnnotations, position: readingPromptPosition, collapsed: readingPromptCollapsed }) : ""}
    ${!stageState.terminal && !delayed && stage?.requires_artifact && !readingModalOpen ? renderReadingResponseControls({ attempt, stage, revision, assessment, packet, guideStep, annotations, sourceVisible, pending, open: readingResponseOpen, draft: readingStageResponseDraft, feedback: readingStageFeedback }) : ""}
    ${readingAnnotationComposer ? renderReadingAnnotationComposer(attempt, stage, readingAnnotationComposer, pending) : ""}
    ${readingStageResponseOpen ? renderReadingStageResponse({ attempt, stage, guideStep, packet, annotations, draft: readingStageResponseDraft, feedback: readingStageFeedback, pending, error, animate: readingStageResponseAnimate }) : ""}
  </div>`;
}

function renderReadingPageDeck({ packet, pageState, stage, guideStep, annotations, annotationsReady, annotationCount, pending, readingVisibleHighlightIDs }) {
  const segment = pageState.page;
  const currentStepSegments = new Set(guideStep?.segment_ids || []);
  const canAnnotate = stage?.kind === "attempt" && currentStepSegments.has(segment.id);
  const withheldCount = Number(packet?.withheld_count || 0);
  const remainingNotes = Math.max(0, Number(stage?.requires_annotations || 0) - annotationCount);
  const nextControl = pageState.canNext
    ? `<button class="reading-page-turn reading-page-turn-next" data-action="reading-next-page" type="button" aria-label="Next reading page"><span>Next</span><b aria-hidden="true">→</b></button>`
    : stage?.kind === "attempt"
      ? `<span class="reading-page-advance"><button class="reading-page-turn reading-page-turn-next" data-action="open-reading-stage-response" type="button" ${pending || !annotationsReady ? "disabled" : ""} aria-label="Continue to the next reading page"><span>${pending === "submit-stage" ? "Saving…" : "Next page"}</span><b aria-hidden="true">→</b></button></span>`
      : "";
  return `<section class="reading-page-deck" data-reading-page-deck data-reading-page-index="${pageState.index}" aria-label="Reading pages">
    <article class="reading-sheet" data-reading-page tabindex="-1">
      <header class="reading-sheet-heading">
        <span>${escapeHTML(segment.stable_locator || `Page ${pageState.index + 1}`)}</span>
        <strong>${escapeHTML(segment.title || packet?.title || "Reading")}</strong>
      </header>
      <div class="reading-sheet-text" tabindex="0" ${canAnnotate ? `data-reading-segment-body data-segment-id="${escapeAttribute(segment.id)}"` : ""}>${renderAnnotatedSegmentText(segment, annotations, readingVisibleHighlightIDs)}</div>
      ${renderSegmentAnnotations(segment, annotations, { simple: true, visibleHighlightIDs: readingVisibleHighlightIDs })}
      ${canAnnotate ? `<p class="reading-highlight-hint"><strong>To add a note:</strong> press and hold a word, adjust the highlight handles, then tap <span>Add note</span>.</p>` : ""}
    </article>
    <div class="reading-page-foot">
      <span>Page ${pageState.index + 1} of ${pageState.pages.length}</span>
      ${withheldCount && !pageState.canNext ? `<span>${withheldCount} later ${withheldCount === 1 ? "page remains" : "pages remain"} sealed</span>` : ""}
      ${stage?.requires_annotations ? `<span>${Math.min(annotationCount, Number(stage.requires_annotations))} of ${Number(stage.requires_annotations)} notes</span>` : ""}
    </div>
    <nav class="reading-page-turns" aria-label="Reading page navigation">
      <button class="reading-page-turn reading-page-turn-previous" data-action="reading-previous-page" type="button" ${!pageState.canPrevious ? "disabled" : ""} aria-label="Previous reading page"><b aria-hidden="true">←</b><span>Previous</span></button>
      ${nextControl}
    </nav>
    ${stage?.kind === "attempt" && !annotationsReady ? `<p class="reading-annotation-gate" role="status">Add ${remainingNotes} more ${remainingNotes === 1 ? "note" : "notes"} before turning the page.</p>` : ""}
    ${canAnnotate ? `<button class="reading-selection-action" data-action="use-reading-selection" data-reading-selection-action type="button" hidden><span aria-hidden="true">✎</span><span>Add note</span></button>` : ""}
  </section>`;
}

function renderReadingStatePage({ attempt, packet, stage, guideStep, sourceVisible, assessment, pending }) {
  if (!stage) return `<section class="reading-state-page"><p>There is no active reading step.</p></section>`;
  const independent = stage.independent
    ? `<div class="independence-boundary"><strong>Independent evidence</strong><span>Complete this response without reopening the text or earlier feedback.</span></div>`
    : "";
  const sealed = stage.kind === "transfer" && assessment?.feedback_withheld
    ? `<div class="sealed-reading-feedback" role="status"><strong>Your immediate interpretation is assessed and sealed.</strong><span>Reconstruct the work first. Feedback opens only after this delayed response is preserved.</span></div>`
    : "";
  if (stage.kind === "orient") {
    return `<section class="reading-state-page reading-orient-page" aria-labelledby="activity-stage-title">
      <p class="kicker">Before reading</p><h1 id="activity-stage-title">${escapeHTML(stage.title)}</h1>
      <p>${escapeHTML(guideStep?.prompt || stage.instructions || "Prepare to read.")}</p>
      <form data-workspace-response-form data-attempt-id="${escapeAttribute(attempt.id)}" data-stage-id="${escapeAttribute(stage.id)}"><input type="hidden" name="response" value=""><input type="hidden" name="assistance_cost" value="0"><button class="button primary-button" type="submit" ${pending ? "disabled" : ""}>${pending === "submit-stage" ? "Opening…" : "Begin reading"}</button></form>
    </section>`;
  }
  return `<section class="reading-state-page" aria-labelledby="activity-stage-title">
    <p class="kicker">${escapeHTML(stage.independent ? "Closed book" : "Reading response")}</p>
    <h1 id="activity-stage-title">${escapeHTML(stage.title)}</h1>
    <p>${escapeHTML(guideStep?.prompt || stage.instructions || "Complete this reading step.")}</p>
    ${sealed}${independent}
    ${packet && !sourceVisible ? `<div class="closed-book-boundary"><span aria-hidden="true">◫</span><strong>Text closed for this response</strong><p>${escapeHTML(packet.closed_reason || "The reading will return after this independent response.")}</p></div>` : ""}
  </section>`;
}

function renderFloatingReadingPrompt({ stage, guideStep, annotationCount, requiredAnnotations, position, collapsed }) {
  const prompts = guideStep?.annotation_prompts || [];
  const x = Number(position?.x);
  const y = Number(position?.y);
  const positionStyle = Number.isFinite(x) && Number.isFinite(y)
    ? ` style="left:${Math.round(x)}px;top:${Math.round(y)}px;right:auto"`
    : "";
  return `<aside class="reading-prompt-bubble ${collapsed ? "is-collapsed" : ""}" role="note" aria-label="Reading prompt"${positionStyle}>
    <button class="reading-prompt-toggle" data-action="toggle-reading-prompt" type="button" aria-expanded="${!collapsed}" aria-label="${collapsed ? "Open" : "Minimize"} reading prompt">
      <span class="reading-prompt-label">Reading prompt</span>
      <span class="reading-prompt-collapsed-icon" aria-hidden="true">?</span>
      <span class="reading-prompt-content" ${collapsed ? "hidden" : ""}>
        <span>${escapeHTML(guideStep?.prompt || stage?.instructions || "Read closely.")}</span>
        ${prompts.map((prompt) => `<strong>${escapeHTML(prompt)}</strong>`).join("")}
        ${requiredAnnotations ? `<small>${Math.min(annotationCount, requiredAnnotations)} of ${requiredAnnotations} notes saved</small>` : ""}
      </span>
    </button>
    <button class="reading-prompt-handle" data-reading-prompt-handle type="button" aria-label="Drag reading prompt"><span aria-hidden="true">⠿</span></button>
  </aside>`;
}

function renderReadingAnnotationComposer(attempt, stage, composer, pending) {
  return `<div class="reading-note-layer" data-action="cancel-reading-annotation" role="presentation">
    <form class="reading-note-composer" data-reading-annotation-form data-reading-annotation-dialog data-attempt-id="${escapeAttribute(attempt.id)}" data-stage-id="${escapeAttribute(stage?.id || "")}" data-segment-id="${escapeAttribute(composer.segmentID || "")}" role="dialog" aria-modal="true" aria-labelledby="reading-note-title">
      <div class="reading-note-heading"><div><span>Note on</span><strong id="reading-note-title">“${escapeHTML(composer.quote || "Highlighted text")}”</strong></div><button data-action="cancel-reading-annotation" type="button" aria-label="Cancel note">×</button></div>
      <input type="hidden" name="segment_id" value="${escapeAttribute(composer.segmentID || "")}"><input type="hidden" name="start_offset" value="${Number(composer.startOffset)}"><input type="hidden" name="end_offset" value="${Number(composer.endOffset)}"><input type="hidden" name="kind" value="marginalia">
      <label for="reading-note-body">Your note</label><textarea id="reading-note-body" name="body" rows="4" maxlength="10000" placeholder="What do you notice?" required>${escapeHTML(composer.body || "")}</textarea>
      <button class="button primary-button" type="submit" ${pending ? "disabled" : ""}>${pending === "add-annotation" ? "Saving…" : "Save note"}</button>
    </form>
  </div>`;
}

function renderReadingStageResponse({ attempt, stage, guideStep, packet, annotations, draft, feedback, pending, error, animate }) {
  const prompt = readingPrimaryPrompt(stage, guideStep);
  const selected = draft?.stageID === stage?.id ? (draft.citationKeys || draft.citationIDs || []) : [];
  const reviewed = readingFeedbackReviewed(feedback, stage);
  const revising = feedback?.stageID === stage?.id && feedback.revising;
  return `<div class="reading-stage-response-layer ${animate ? "is-entering" : ""}" data-action="cancel-reading-stage-response" role="presentation">
    <form class="reading-stage-response-modal" data-workspace-response-form data-reading-stage-response-form data-reading-stage-response-dialog data-attempt-id="${escapeAttribute(attempt.id)}" data-stage-id="${escapeAttribute(stage?.id || "")}" role="dialog" aria-modal="true" aria-labelledby="reading-stage-response-title">
      <div class="reading-stage-response-heading">
        <p class="kicker">Before the next page</p>
        <button data-action="cancel-reading-stage-response" type="button" aria-label="Close explanation">×</button>
      </div>
      <h2 id="reading-stage-response-title">${escapeHTML(prompt)}</h2>
      <label for="reading-stage-explanation">Your explanation</label>
      <textarea id="reading-stage-explanation" name="response" rows="6" maxlength="200000" placeholder="What in the text supports your answer?" ${reviewed ? "readonly" : ""} required>${escapeHTML(draft?.response || "")}</textarea>
      ${renderReadingCitationChoices(packet, annotations, selected, "Citations from the reading")}
      <input type="hidden" name="assistance_cost" value="0">
      ${error ? `<p class="report-error" role="alert">${escapeHTML(error)}</p>` : ""}
      ${renderReadingFeedbackPanel(feedback, stage, { previous: revising })}
      <div class="reading-stage-response-actions">
        ${reviewed
          ? `<button class="button" data-action="revise-reading-stage-response" type="button" ${pending ? "disabled" : ""}>Revise answer</button>`
          : `<button class="button" data-action="cancel-reading-stage-response" type="button" ${pending ? "disabled" : ""}>Keep reading</button>`}
        <button class="button primary-button" type="submit" ${pending ? "disabled" : ""}>${readingFeedbackSubmitLabel({ pending, reviewed, feedback })}</button>
      </div>
    </form>
  </div>`;
}

function renderReadingResponseControls({ attempt, stage, revision, assessment, packet, guideStep, annotations, sourceVisible, pending, open, draft, feedback }) {
  const label = stage.kind === "transfer" ? "Retrieval response" : "Final response";
  const prompt = readingPrimaryPrompt(stage, guideStep);
  const feedbackEnabled = stage.kind === "reflect";
  const selected = draft?.stageID === stage.id
    ? (draft.citationKeys || draft.citationIDs || [])
    : readingCitationSelectionKeys(packet, annotations, revision?.citations || []);
  const response = draft?.stageID === stage.id ? draft.response : revision?.body || "";
  const reviewed = feedbackEnabled && readingFeedbackReviewed(feedback, stage);
  const revising = feedbackEnabled && feedback?.stageID === stage.id && feedback.revising;
  return `<button class="reading-response-button" data-action="toggle-reading-response" type="button" aria-expanded="${open}" aria-controls="reading-response-bubble"><span aria-hidden="true">✎</span><span>${label}</span></button>
    ${open ? `<aside class="reading-response-bubble" id="reading-response-bubble" role="dialog" aria-modal="false" aria-labelledby="reading-response-title">
      <div class="reading-response-heading"><div><span>${escapeHTML(attempt.definition?.title || "Guided reading")}</span><strong id="reading-response-title">${escapeHTML(stage.title || label)}</strong></div><button data-action="toggle-reading-response" type="button" aria-label="Close response">×</button></div>
      ${stage.kind === "transfer" && assessment?.feedback_withheld ? `<p class="reading-response-sealed">Earlier feedback stays sealed until this response is saved.</p>` : ""}
      <form class="workspace-response-form reading-response-form" data-workspace-response-form data-attempt-id="${escapeAttribute(attempt.id)}" data-stage-id="${escapeAttribute(stage.id)}" ${feedbackEnabled ? "data-reading-feedback-form" : ""}>
        <p class="reading-response-prompt">${escapeHTML(prompt)}</p>
        <label for="workspace-response">${label}</label><textarea id="workspace-response" name="response" rows="9" maxlength="200000" ${reviewed ? "readonly" : ""} required>${escapeHTML(response)}</textarea>
        ${sourceVisible ? renderReadingCitationChoices(packet, annotations, selected, "Citations from the reading") : ""}
        <input type="hidden" name="assistance_cost" value="${feedback?.assistanceUsed ? 1 : 0}">
        ${renderReadingFeedbackPanel(feedback, stage, { previous: revising })}
        <div class="reading-stage-response-actions">
          ${reviewed ? `<button class="button" data-action="revise-reading-stage-response" type="button" ${pending ? "disabled" : ""}>Revise answer</button>` : ""}
          <button class="button primary-button" type="submit" ${pending ? "disabled" : ""}>${feedbackEnabled ? readingFeedbackSubmitLabel({ pending, reviewed, feedback }) : pending === "submit-stage" ? "Saving…" : "Save and continue"}</button>
        </div>
      </form>
    </aside>` : ""}`;
}

function readingPrimaryPrompt(stage, guideStep) {
  return (guideStep?.annotation_prompts || []).find((prompt) => String(prompt || "").trim())
    || guideStep?.prompt
    || stage?.instructions
    || stage?.title
    || "What does this passage show?";
}

function renderReadingCitationChoices(packet, annotations, selectedKeys = [], legend = "Citations") {
  const options = readingCitationOptions(packet, annotations);
  if (!options.length) return "";
  const selected = new Set(selectedKeys || []);
  return `<fieldset class="workspace-citations reading-citation-choices"><legend>${escapeHTML(legend)}</legend><p>Select the exact highlighted note your explanation uses. Choose a whole passage only when no note captures the evidence.</p>${options.map((option) => {
    const segment = option.segment;
    const checked = selected.has(option.key) || (option.kind === "segment" && selected.has(String(segment.id)));
    if (option.kind === "annotation") {
      return `<label class="reading-citation-note"><input type="checkbox" name="citation_reference" value="${escapeAttribute(option.key)}" ${checked ? "checked" : ""}><span><strong>${escapeHTML(segment.stable_locator || "Passage")}${segment.title ? ` · ${escapeHTML(segment.title)}` : ""} · Highlighted note</strong><q>${escapeHTML(option.quote)}</q>${option.annotation?.body ? `<small>${escapeHTML(option.annotation.body)}</small>` : ""}</span></label>`;
    }
    const body = String(segment.body || "").replace(/\s+/g, " ").trim();
    const excerpt = body.length > 150 ? `${body.slice(0, 147).trimEnd()}…` : body;
    return `<label class="reading-citation-passage"><input type="checkbox" name="citation_reference" value="${escapeAttribute(option.key)}" ${checked ? "checked" : ""}><span><strong>${escapeHTML(segment.stable_locator || "Passage")}${segment.title ? ` · ${escapeHTML(segment.title)}` : ""} · Whole passage</strong>${excerpt ? `<small>${escapeHTML(excerpt)}</small>` : ""}</span></label>`;
  }).join("")}</fieldset>`;
}

function readingFeedbackReviewed(feedback, stage) {
  return feedback?.stageID === stage?.id && !feedback.revising;
}

function renderReadingFeedbackPanel(feedback, stage, { previous = false } = {}) {
  if (feedback?.stageID !== stage?.id || (!readingFeedbackReviewed(feedback, stage) && !previous)) return "";
  const hasError = Boolean(feedback.error);
  return `<aside class="reading-checkpoint-feedback ${hasError ? "has-error" : ""}" ${hasError ? 'role="alert"' : 'role="status"'} aria-live="polite">
    <strong>${hasError ? "Feedback is unavailable right now" : previous ? "Previous reading tutor feedback" : "Reading tutor feedback"}</strong>
    <p>${escapeHTML(feedback.error || feedback.feedback || "Your explanation is saved and ready to continue.")}</p>
  </aside>`;
}

function readingFeedbackSubmitLabel({ pending, reviewed, feedback }) {
  if (pending === "reading-feedback") return "Reading…";
  if (pending === "submit-stage") return "Saving…";
  if (!reviewed) return "Get feedback";
  return feedback?.error ? "Continue without feedback" : "Save and continue";
}

function renderActiveStage({ attempt, definition, stage, revision, packet, sourceVisible, assessment, guidance, guideStep, annotations, pending, workspaceResponseDraft }) {
  const availableAt = Date.parse(attempt.stage_available_at || "");
  const delayed = Number.isFinite(availableAt) && availableAt > Date.now();
  const header = `
    <p class="kicker">${escapeHTML(String(stage.kind || "stage"))}${stage.independent ? " · independent" : ""}</p>
    <h1 id="activity-stage-title">${escapeHTML(stage.title)}</h1>
    <p class="workspace-instructions">${escapeHTML(stage.instructions || definition.instructions || "Complete this stage, then preserve your response as evidence.")}</p>
    ${renderReadingPrompt(guideStep, stage, annotations)}
    ${guidance ? renderStudioGuidance(guidance) : ""}
    ${definition.kind === "reading" && stage.kind === "transfer" && assessment?.feedback_withheld ? `<div class="sealed-reading-feedback" role="status"><strong>Your immediate interpretation is assessed and sealed.</strong><span>Reconstruct the work first. Feedback opens only after this delayed response is preserved.</span></div>` : ""}
    ${stage.independent ? `<div class="independence-boundary"><strong>Independent evidence</strong><span>Complete this stage without help. Assistance changes how the evidence is interpreted; it never erases the learning.</span></div>` : ""}`;
  if (stage.kind === "assess") {
    return header + renderAssessmentGate(assessment, revision, pending);
  }
  if (delayed) {
    return header + `<div class="delayed-stage" role="status"><strong>Spacing interval in progress</strong><p>This transfer opens ${escapeHTML(new Date(availableAt).toLocaleString())}. Waiting protects the retrieval signal.</p><button class="button" data-action="refresh-attempt" type="button" ${pending ? "disabled" : ""}>Check availability</button></div>`;
  }
  const intervention = definition.kind === "studio" && ["coach", "reflect"].includes(stage.kind);
  const label = intervention
    ? stage.kind === "coach" ? "What would you like the coach to inspect?" : "What should the critic pressure-test?"
    : stage.requires_dialogue ? "Opening claim or question"
      : stage.requires_artifact ? (revision ? "Revise your artifact" : "Create your artifact") : "Your response";
  const button = intervention
    ? stage.kind === "coach" ? "Ask the coach and continue" : "Run criterion critic"
    : "Save and continue";
  const annotationsReady = !stage.requires_annotations || annotationCountForStage(annotations, stage.id) >= Number(stage.requires_annotations);
  const draft = workspaceResponseDraft?.attemptID === attempt.id && workspaceResponseDraft?.stageID === stage.id
    ? workspaceResponseDraft
    : null;
  const response = draft ? String(draft.response || "") : intervention ? "" : revision?.body || "";
  const selectedSegments = new Set(draft?.citationSegments || []);
  return `${header}
    <form class="workspace-response-form" data-workspace-response-form data-attempt-id="${escapeAttribute(attempt.id)}" data-stage-id="${escapeAttribute(stage.id)}">
      <label for="workspace-response">${label}</label>
      <textarea id="workspace-response" name="response" rows="14" maxlength="200000" required>${escapeHTML(response)}</textarea>
      ${sourceVisible && packet?.segments?.length ? `<fieldset class="workspace-citations"><legend>Cite the source segments you used</legend>${packet.segments.map((segment) => `<label><input type="checkbox" name="citation_segment" value="${escapeAttribute(segment.id)}" ${selectedSegments.has(segment.id) ? "checked" : ""}><span><strong>${escapeHTML(segment.stable_locator)}</strong> ${escapeHTML(segment.title || "Source segment")}</span></label>`).join("")}</fieldset>` : ""}
      ${intervention ? "" : `<label class="workspace-assistance"><span>Assistance used</span><select name="assistance_cost">${renderAssistanceOptions(definition.support?.max_assistance_level, draft?.assistanceCost)}</select></label>`}
      ${!annotationsReady ? `<p class="annotation-gate-note" role="status">Add ${Number(stage.requires_annotations) - annotationCountForStage(annotations, stage.id)} more anchored annotation(s) in the source panel to continue.</p>` : ""}
      <button class="button primary-button" type="submit" ${pending || !annotationsReady ? "disabled" : ""}>${pending === "submit-stage" ? "Working…" : button}</button>
    </form>`;
}

function renderReadingPrompt(guideStep, stage, annotations) {
  if (!guideStep) return "";
  const prompts = guideStep.annotation_prompts || [];
  const required = Number(stage?.requires_annotations || 0);
  const count = annotationCountForStage(annotations, stage?.id);
  if (!prompts.length && !required) return "";
  return `<aside class="reading-step-guide" aria-label="Reading guide prompts">
    <strong>Read with a purpose</strong>
    ${prompts.length ? `<ul>${prompts.map((prompt) => `<li>${escapeHTML(prompt)}</li>`).join("")}</ul>` : ""}
    ${required ? `<p>${Math.min(count, required)} of ${required} required anchored annotation(s) recorded.</p>` : ""}
  </aside>`;
}

function renderAssessmentGate(assessment, revision, pending) {
  if (!revision) return `<p class="report-error" role="alert">No revision is available to assess.</p>`;
  if (!assessment) {
    return `<div class="assessment-gate"><strong>Blind assessment required</strong><p>The assessor receives only this revision, the rubric, and allowed sources.</p><button class="button primary-button" data-action="queue-stage-assessment" type="button" ${pending ? "disabled" : ""}>Queue blind assessment</button></div>`;
  }
  const status = String(assessment.status || "queued");
  if (["queued", "running"].includes(status)) {
    return `<div class="assessment-gate" role="status"><strong>Blind assessment ${escapeHTML(status)}</strong><p>The durable worker may finish after you leave this page.</p><button class="button" data-action="refresh-assessment" type="button" ${pending ? "disabled" : ""}>Refresh status</button></div>`;
  }
  if (status === "needs_review" || status === "failed") {
    return `<div class="assessment-gate needs-review" role="status"><strong>${status === "failed" ? "Assessment failed safely" : "Adjudication required"}</strong><p>No learning claim will be made until a second assessment or educator resolves this result.</p><button class="button" data-action="refresh-assessment" type="button" ${pending ? "disabled" : ""}>Refresh status</button></div>`;
  }
  return `<div class="assessment-gate" role="status"><strong>Blind assessment sealed</strong><p>${assessment.feedback_withheld ? "Feedback remains hidden until the delayed transfer is preserved." : "The revision has a completed criterion assessment."}</p><button class="button primary-button" data-action="advance-assessment" type="button" ${pending ? "disabled" : ""}>Continue to delayed transfer</button></div>`;
}

function renderStudioGuidance(guidance) {
  return `<aside class="studio-guidance" aria-label="Studio guidance"><p class="kicker">${escapeHTML(guidance.mode || "coach")}</p>${(guidance.observations || []).map((item) => `<p><strong>Observation:</strong> ${escapeHTML(item)}</p>`).join("")}${(guidance.questions || []).map((item) => `<p><strong>Question:</strong> ${escapeHTML(item)}</p>`).join("")}<p><strong>Next move:</strong> ${escapeHTML(guidance.next_move || "")}</p></aside>`;
}

function renderSourcePacket(packet) {
  return `<div class="source-packet-heading"><p class="kicker">Source packet · ${escapeHTML(packet.version)}</p><h2>${escapeHTML(packet.title)}</h2><p>${escapeHTML(packet.instructions || "Use stable locators when citing.")}</p></div><div class="source-segments">${(packet.segments || []).map((segment) => `<article id="source-${escapeAttribute(segment.id)}"><header><strong>${escapeHTML(segment.stable_locator)}</strong><span>${escapeHTML(segment.title || "")}</span></header><p tabindex="0">${escapeHTML(segment.body)}</p></article>`).join("")}</div>${packet.withheld_count ? `<p class="withheld-note">${Number(packet.withheld_count)} later segment(s) are intentionally withheld.</p>` : ""}`;
}

function renderSegmentAnnotations(segment, annotations, { simple = false, visibleHighlightIDs = [] } = {}) {
  const items = keyedSegmentAnnotations(segment, annotations);
  if (!items.length) return "";
  const visible = new Set(visibleHighlightIDs || []);
  return `<div class="reading-annotations" aria-label="Annotations for ${escapeAttribute(segment.stable_locator)}"><p class="kicker">Your notes</p><ul>${items.map(({ annotation, highlightID }) => {
    const shown = visible.has(highlightID);
    return `<li><span class="reading-annotation-body">${escapeHTML(annotation.body)}</span><button class="reading-highlight-toggle" data-action="toggle-reading-highlight" data-reading-highlight-toggle="${escapeAttribute(highlightID)}" type="button" aria-pressed="${shown}">${shown ? "Hide highlight" : "Show highlighted text"}</button>${simple ? "" : `<span class="reading-annotation-kind">${escapeHTML(String(annotation.kind || "note").replaceAll("_", " "))}</span><small>Characters ${Number(annotation.start_offset)}–${Number(annotation.end_offset)} · immutable anchor</small>`}</li>`;
  }).join("")}</ul></div>`;
}

function keyedSegmentAnnotations(segment, annotations) {
  return (annotations || []).map((annotation, index) => ({
    annotation,
    highlightID: String(annotation.id || `${segment.id}:${annotation.start_offset}:${annotation.end_offset}:${index}`),
  })).filter(({ annotation }) => annotation.segment_id === segment.id && readingAnnotationQuote(segment, annotation));
}

function renderAnnotatedSegmentText(segment, annotations, visibleHighlightIDs = []) {
  const runes = Array.from(String(segment?.body || ""));
  const visible = new Set(visibleHighlightIDs || []);
  const items = keyedSegmentAnnotations(segment, annotations).map((item) => ({
    ...item,
    start: Number(item.annotation.start_offset),
    end: Number(item.annotation.end_offset),
  }));
  if (!items.length) return escapeHTML(runes.join(""));
  const boundaries = [...new Set([0, runes.length, ...items.flatMap((item) => [item.start, item.end])])].sort((left, right) => left - right);
  let html = "";
  for (let index = 0; index < boundaries.length - 1; index += 1) {
    const start = boundaries[index];
    const end = boundaries[index + 1];
    let chunk = escapeHTML(runes.slice(start, end).join(""));
    const active = items.filter((item) => item.start <= start && item.end >= end);
    for (const item of active) {
      chunk = `<span class="reading-text-highlight ${visible.has(item.highlightID) ? "is-visible" : ""}" data-reading-highlight-id="${escapeAttribute(item.highlightID)}">${chunk}</span>`;
    }
    html += chunk;
  }
  return html;
}

/** Toggle one anchored note directly in rendered prose. Keeping this DOM-only
 * avoids replacing the reading page (and losing its selection/scroll state). */
export function toggleReadingHighlight(container, highlightID, forceVisible) {
  if (!container || !highlightID) return false;
  const buttons = [...container.querySelectorAll("[data-reading-highlight-toggle]")]
    .filter((button) => button.getAttribute("data-reading-highlight-toggle") === String(highlightID));
  const highlights = [...container.querySelectorAll("[data-reading-highlight-id]")]
    .filter((highlight) => highlight.getAttribute("data-reading-highlight-id") === String(highlightID));
  const currentlyVisible = highlights.some((highlight) => highlight.classList.contains("is-visible"));
  const visible = typeof forceVisible === "boolean" ? forceVisible : !currentlyVisible;
  highlights.forEach((highlight) => highlight.classList.toggle("is-visible", visible));
  buttons.forEach((button) => {
    button.setAttribute("aria-pressed", String(visible));
    button.textContent = visible ? "Hide highlight" : "Show highlighted text";
  });
  return visible;
}

export function readingSelectionOffsets(container, selection = globalThis.getSelection?.()) {
  if (!container || !selection || selection.rangeCount !== 1 || selection.isCollapsed) return null;
  const range = selection.getRangeAt(0);
  if (!container.contains(range.startContainer) || !container.contains(range.endContainer)) return null;
  const quote = range.toString();
  if (!quote.trim()) return null;
  const prefix = range.cloneRange();
  prefix.selectNodeContents(container);
  prefix.setEnd(range.startContainer, range.startOffset);
  const startOffset = Array.from(prefix.toString()).length;
  return { startOffset, endOffset: startOffset + Array.from(quote).length, quote };
}

function renderCompletedWorkspace(attempt, artifact, assessment, pending) {
  const revision = currentArtifactRevision(artifact);
  const finalized = attempt?.status === "completed";
  const managedAssessment = ["studio", "reading"].includes(attempt?.definition?.kind);
  return `<div class="workspace-complete">
    <p class="kicker">Stages complete</p><h1 id="activity-stage-title">${finalized ? "Your work is preserved" : "Ready to finish"}</h1>
    <p>${finalized ? "The artifact and its revision history remain separate from coaching and assessment." : "Your final response is saved. Finish the activity to preserve completion and queue its required assessment together."}</p>
    ${revision ? `<article class="artifact-preview"><p class="kicker">Current revision · ${escapeHTML(revision.content_hash?.slice(0, 10) || "saved")}</p><p>${escapeHTML(revision.body)}</p></article>` : ""}
    ${!finalized ? `<button class="button primary-button" data-action="finalize-activity" type="button" ${pending ? "disabled" : ""}>${pending === "finalize-activity" ? "Finishing…" : "Finish activity"}</button>` : assessment ? `<div class="assessment-status" role="status"><strong>${escapeHTML(String(assessment.status || "queued").replaceAll("_", " "))}</strong><span>${escapeHTML(assessment.feedback_withheld ? "Feedback is sealed until delayed transfer." : assessment.result?.summary || assessment.error || "Assessment is waiting in the durable queue.")}</span></div>` : managedAssessment ? `<button class="button" data-action="refresh-assessment" type="button" ${pending ? "disabled" : ""}>${pending === "refresh-assessment" ? "Checking…" : "Check assessment queue"}</button>` : revision ? `<button class="button primary-button" data-action="queue-assessment" type="button" ${pending ? "disabled" : ""}>${pending === "queue-assessment" ? "Submitting…" : "Submit for assessment"}</button>` : ""}
  </div>`;
}

function workspaceBackButton() {
  return `<button class="reading-back-button workspace-library-back" data-action="dashboard" type="button" aria-label="Back to Today">${backArrowIcon()}</button>`;
}

function backArrowIcon() {
  return `<svg viewBox="0 0 24 24" aria-hidden="true" focusable="false"><path d="M14.5 5.5 8 12l6.5 6.5"></path></svg>`;
}

function renderAssistanceOptions(maximum, selected = 0) {
  const labels = ["None", "Prompt or nudge", "Substantive coaching", "Worked support", "Direct model", "Full solution"];
  const max = Math.max(0, Math.min(5, Number(maximum ?? 0)));
  const selectedLevel = Math.max(0, Math.min(max, Number(selected ?? 0)));
  return labels.slice(0, max + 1).map((label, level) => `<option value="${level}" ${level === selectedLevel ? "selected" : ""}>${label}</option>`).join("");
}

function escapeHTML(value) {
  return String(value ?? "").replace(/[&<>'"]/g, (character) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", "'": "&#39;", '"': "&quot;" })[character]);
}

function escapeAttribute(value) { return escapeHTML(value); }
