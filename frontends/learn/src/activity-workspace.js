import {
  activityStageState,
  activityWorkspaceName,
  currentArtifactRevision,
  sourcesAreVisible,
} from "./workspace-model.js";

export function renderActivityLibrary({ activities = [], attempts = [], works = [], pending = "", error = "" } = {}) {
  const latest = new Map();
  attempts.forEach((attempt) => {
    if (!latest.has(attempt.activity_id)) latest.set(attempt.activity_id, attempt);
  });
  return `
    <div class="site-shell inner-shell">
      ${workspaceHeader("Learning workspaces", "Practice, make, discuss, and read with evidence-aware structure.")}
      <main class="workspace-library-main" id="main-content">
        <section class="product-title-block">
          <p class="kicker">Beyond chat</p>
          <h1>Choose a bounded learning experience</h1>
          <p>Each workspace preserves sources, drafts, coaching, assessments, and later retrieval as durable learning evidence.</p>
        </section>
        ${error ? `<p class="report-error" role="alert">${escapeHTML(error)}</p>` : ""}
        <div class="workspace-library-grid">
          ${activities.map((activity) => renderActivityCard(activity, latest.get(activity.id), pending)).join("") || `
            <section class="workspace-empty" aria-labelledby="workspace-empty-title">
              <p class="kicker">The workbench is ready</p>
              <h2 id="workspace-empty-title">No published activities yet</h2>
              <p>Course lessons still use the same activity contract. Studio and Great Works activities appear here once an administrator publishes them.</p>
            </section>`}
        </div>
        ${works.length ? `<section class="workspace-corpus"><h2>Source shelf</h2><ul>${works.map((entry) => `<li><strong>${escapeHTML(entry.work?.title)}</strong><span>${escapeHTML(entry.work?.creator || "Unknown creator")} · ${(entry.editions || []).length} edition(s)</span></li>`).join("")}</ul></section>` : ""}
      </main>
    </div>`;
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

export function renderActivityWorkspace({ attempt, packet, artifact, assessment, guidance, pending = "", error = "" } = {}) {
  if (!attempt) {
    return `<main class="boot-page"><p class="kicker">Workspace</p><h1>Opening your work…</h1></main>`;
  }
  const definition = attempt.definition || {};
  const stageState = activityStageState(attempt);
  const stage = stageState.stage;
  const revision = currentArtifactRevision(artifact);
  const sourceVisible = sourcesAreVisible(attempt, packet);
  return `
    <div class="activity-workspace">
      <header class="activity-toolbar">
        <button class="toolbar-button back-button" data-action="activities" type="button"><span aria-hidden="true">←</span><span>Workspaces</span></button>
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
          ${stageState.complete
            ? renderCompletedWorkspace(attempt, artifact, assessment, pending)
            : renderActiveStage({ attempt, definition, stage, revision, packet, sourceVisible, assessment, guidance, pending })}
        </section>
        <aside class="source-packet-panel" aria-label="Source packet">
          ${packet ? sourceVisible ? renderSourcePacket(packet) : `<div class="closed-book-boundary"><span aria-hidden="true">◫</span><strong>Sources closed for this stage</strong><p>${escapeHTML(packet.closed_reason || "Your source packet will return after the independent attempt.")}</p></div>` : `<div class="source-empty"><strong>No source packet</strong><p>This activity draws on your existing knowledge.</p></div>`}
        </aside>
      </main>
    </div>`;
}

function renderActiveStage({ attempt, definition, stage, revision, packet, sourceVisible, assessment, guidance, pending }) {
  const availableAt = Date.parse(attempt.stage_available_at || "");
  const delayed = Number.isFinite(availableAt) && availableAt > Date.now();
  const header = `
    <p class="kicker">${escapeHTML(String(stage.kind || "stage"))}${stage.independent ? " · independent" : ""}</p>
    <h1 id="activity-stage-title">${escapeHTML(stage.title)}</h1>
    <p class="workspace-instructions">${escapeHTML(stage.instructions || definition.instructions || "Complete this stage, then preserve your response as evidence.")}</p>
    ${guidance ? renderStudioGuidance(guidance) : ""}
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
  return `${header}
    <form class="workspace-response-form" data-workspace-response-form>
      <label for="workspace-response">${label}</label>
      <textarea id="workspace-response" name="response" rows="14" maxlength="200000" required>${intervention ? "" : escapeHTML(revision?.body || "")}</textarea>
      ${sourceVisible && packet?.segments?.length ? `<fieldset class="workspace-citations"><legend>Cite the source segments you used</legend>${packet.segments.map((segment) => `<label><input type="checkbox" name="citation_segment" value="${escapeAttribute(segment.id)}"><span><strong>${escapeHTML(segment.stable_locator)}</strong> ${escapeHTML(segment.title || "Source segment")}</span></label>`).join("")}</fieldset>` : ""}
      ${intervention ? "" : `<label class="workspace-assistance"><span>Assistance used</span><select name="assistance_cost">${renderAssistanceOptions(definition.support?.max_assistance_level)}</select></label>`}
      <button class="button primary-button" type="submit" ${pending ? "disabled" : ""}>${pending === "submit-stage" ? "Working…" : button}</button>
    </form>`;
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
  return `<div class="source-packet-heading"><p class="kicker">Source packet · ${escapeHTML(packet.version)}</p><h2>${escapeHTML(packet.title)}</h2><p>${escapeHTML(packet.instructions || "Use stable locators when citing.")}</p></div><div class="source-segments">${(packet.segments || []).map((segment) => `<article id="source-${escapeAttribute(segment.id)}"><header><strong>${escapeHTML(segment.stable_locator)}</strong><span>${escapeHTML(segment.title || "")}</span></header><p>${escapeHTML(segment.body)}</p></article>`).join("")}</div>${packet.withheld_count ? `<p class="withheld-note">${Number(packet.withheld_count)} later segment(s) are intentionally withheld.</p>` : ""}`;
}

function renderCompletedWorkspace(attempt, artifact, assessment, pending) {
  const revision = currentArtifactRevision(artifact);
  return `<div class="workspace-complete">
    <p class="kicker">Stages complete</p><h1 id="activity-stage-title">Your work is preserved</h1>
    <p>The artifact and its revision history remain separate from coaching and assessment.</p>
    ${revision ? `<article class="artifact-preview"><p class="kicker">Current revision · ${escapeHTML(revision.content_hash?.slice(0, 10) || "saved")}</p><p>${escapeHTML(revision.body)}</p></article>` : ""}
    ${assessment ? `<div class="assessment-status" role="status"><strong>${escapeHTML(String(assessment.status || "queued").replaceAll("_", " "))}</strong><span>${escapeHTML(assessment.feedback_withheld ? "Feedback is sealed until delayed transfer." : assessment.result?.summary || assessment.error || "Assessment is waiting in the durable queue.")}</span></div>` : revision ? `<button class="button primary-button" data-action="queue-assessment" type="button" ${pending ? "disabled" : ""}>${pending === "queue-assessment" ? "Submitting…" : "Submit for assessment"}</button>` : ""}
  </div>`;
}

function workspaceHeader(title, subtitle) {
  return `<header class="inner-header"><button class="wordmark compact-wordmark" data-action="dashboard" type="button" aria-label="Back to Today"><span class="wordmark-initial" aria-hidden="true">A</span><span><strong>Aristutor</strong><small>${escapeHTML(title)}</small></span></button><p>${escapeHTML(subtitle)}</p></header>`;
}

function renderAssistanceOptions(maximum) {
  const labels = ["None", "Prompt or nudge", "Substantive coaching", "Worked support", "Direct model", "Full solution"];
  const max = Math.max(0, Math.min(5, Number(maximum ?? 0)));
  return labels.slice(0, max + 1).map((label, level) => `<option value="${level}">${label}</option>`).join("");
}

function escapeHTML(value) {
  return String(value ?? "").replace(/[&<>'"]/g, (character) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", "'": "&#39;", '"': "&quot;" })[character]);
}

function escapeAttribute(value) { return escapeHTML(value); }
