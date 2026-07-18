import { APIError, api, courseMediaURL } from "./api.js";
import {
  clearStoredAnswers,
  readStoredAnswers,
  writeStoredAnswer,
} from "./answer-storage.js";
import {
  graphViewerCourseURL,
  learnerCourseURL,
  requestedCourseID,
} from "./dev-navigation.js";
import {
  buildWorkScreens,
  clamp,
  coverImageSize,
  courseProgress,
  dueReviewCount,
  mediaReferencesForScreen,
  masteredCount,
  previousScreenIndex,
  problemIsCompleted,
} from "./model.js";
import { renderInlineRichText, renderRichText } from "./rich-text.js";
import { renderActivityLibrary, renderActivityWorkspace, readingSelectionOffsets } from "./activity-workspace.js";
import {
  activityArtifactForStage,
  activityStageState,
  currentArtifactRevision,
  selectedPacketCitations,
} from "./workspace-model.js";

const root = document.querySelector("#app");
if (!(root instanceof HTMLDivElement)) {
  throw new Error("#app was not found");
}

const learnerID = resolveLearnerID();
const state = {
  view: "dashboard",
  loading: true,
  loadError: "",
  courses: [],
  profile: null,
  activeCourse: null,
  work: null,
  screens: [],
  screenIndex: 0,
  answers: new Map(),
  evaluations: new Map(),
  pendingAction: "",
  courseMessage: "",
  courseError: "",
  courseFinished: false,
  tutorOpen: false,
  tutorMessages: new Map(),
  tutorPending: new Set(),
  reportOpen: false,
  reportDraft: "",
  reportPending: false,
  reportSent: false,
  reportError: "",
  debugEnabled: false,
  graphViewerURL: "",
  debugOpen: false,
  debugPending: false,
  debugData: null,
  debugError: "",
  debugReviewPending: "",
  debugReviewError: "",
  today: null,
  weeklyOutlook: null,
  learningContract: null,
  knowledgeMap: null,
  placementReport: null,
  debrief: null,
  activities: [],
  activityAttempts: [],
  works: [],
  readingGuides: [],
  readingRecommendations: null,
  catalogSearch: null,
  catalogSearchQuery: "",
  catalogSearchPending: false,
  activeAttempt: null,
  activePacket: null,
  activeArtifact: null,
  activeDialogue: null,
  activeAssessment: null,
  studioGuidance: null,
  activeAnnotations: [],
  workspacePending: "",
  workspaceError: "",
  workspaceStageStartedAt: Date.now(),
  productPending: "",
  productError: "",
  alternativesOpen: false,
  lookedUp: false,
  referenceOpen: false,
  betNotice: "",
  betNoticeTitle: "",
  imageViewer: null,
  imageDrag: null,
  suppressImageClose: false,
  screenStartedAt: Date.now(),
};

root.addEventListener("click", handleClick);
root.addEventListener("submit", handleSubmit);
root.addEventListener("input", handleAnswerInput);
root.addEventListener("change", handleAnswerInput);
root.addEventListener("pointerdown", handleImagePointerDown);
root.addEventListener("pointermove", handleImagePointerMove);
root.addEventListener("pointerup", handleImagePointerEnd);
root.addEventListener("pointercancel", handleImagePointerCancel);
document.addEventListener("keydown", (event) => {
  if (state.imageViewer && (event.key === "Escape" || event.key === "Enter" || event.key === " ")) {
    event.preventDefault();
    closeImageViewer();
    return;
  }
  if (event.key !== "Escape") {
    return;
  }
  if (state.debugOpen) {
    closeDebug();
  } else if (state.reportOpen && !state.reportPending) {
    closeReport();
  } else if (state.tutorOpen) {
    state.tutorOpen = false;
    render();
  }
});

bootstrap();

async function bootstrap() {
  render();
  try {
    const [courses, profile, runtimeConfig, today, weeklyOutlook, learningContract, activities, attempts, works, readingGuides, readingRecommendations] = await Promise.all([
      api.courses(),
      api.learner(learnerID),
      api.runtimeConfig(),
      api.today(learnerID),
      api.weeklyOutlook(learnerID),
      api.learningContract(learnerID),
      api.activities(),
      api.activityAttempts(learnerID),
      api.works(),
      api.readingGuides(),
      api.readingRecommendations(learnerID),
    ]);
    state.courses = Array.isArray(courses) ? courses : [];
    state.profile = profile;
    state.debugEnabled = Boolean(runtimeConfig?.debug_ui);
    state.graphViewerURL = typeof runtimeConfig?.graph_viewer_url === "string"
      ? runtimeConfig.graph_viewer_url.trim()
      : "";
    state.today = today;
    state.weeklyOutlook = weeklyOutlook;
    state.learningContract = learningContract;
    state.activities = Array.isArray(activities?.activities) ? activities.activities : [];
    state.activityAttempts = Array.isArray(attempts?.attempts) ? attempts.attempts : [];
    state.works = Array.isArray(works?.works) ? works.works : [];
    state.readingGuides = Array.isArray(readingGuides?.reading_guides) ? readingGuides.reading_guides : [];
    state.readingRecommendations = readingRecommendations;
  } catch (error) {
    state.loadError = errorMessage(error);
  } finally {
    state.loading = false;
    render();
  }
  if (!state.loadError) {
    const courseID = requestedCourseID(window.location.search);
    if (state.courses.some((course) => course.id === courseID)) {
      await openCourse(courseID);
    }
  }
}

function render() {
  if (state.loading) {
    root.innerHTML = renderBootPage();
    return;
  }
  if (state.loadError) {
    root.innerHTML = renderLoadError();
    return;
  }

  switch (state.view) {
    case "courses":
      root.innerHTML = renderCoursesPage();
      break;
    case "profile":
      root.innerHTML = renderProfilePage();
      break;
    case "map":
      root.innerHTML = renderKnowledgeMapPage();
      break;
    case "plan":
      root.innerHTML = renderLearningPlanPage();
      break;
    case "placement":
      root.innerHTML = renderPlacementReportPage();
      break;
    case "debrief":
      root.innerHTML = renderDebriefPage();
      break;
    case "activities":
      root.innerHTML = renderActivityLibrary({
        activities: state.activities,
        attempts: state.activityAttempts,
        works: state.works,
        readingRecommendations: state.readingRecommendations,
        pending: state.workspacePending,
        error: state.workspaceError,
      });
      break;
    case "activity":
      root.innerHTML = renderActivityWorkspace({
        attempt: state.activeAttempt,
        packet: state.activePacket,
        artifact: state.activeArtifact,
        assessment: state.activeAssessment,
        guidance: state.studioGuidance,
        guide: state.readingGuides.find((guide) => guide.activity_id === state.activeAttempt?.activity_id && guide.activity_version === state.activeAttempt?.activity_version),
        annotations: state.activeAnnotations,
        pending: state.workspacePending,
        error: state.workspaceError,
      });
      break;
    case "course":
      root.innerHTML = renderCoursePage();
      break;
    default:
      root.innerHTML = renderDashboard();
  }

  requestAnimationFrame(() => {
    const messages = root.querySelectorAll(".tutor-messages");
    messages.forEach((element) => {
      element.scrollTop = element.scrollHeight;
    });
    if (state.imageViewer) {
      initializeImageViewer();
    }
  });
}

function renderBootPage() {
  return `
    <main class="boot-page" aria-busy="true">
      <div class="book-mark" aria-hidden="true">A</div>
      <p class="kicker">Aristutor</p>
      <h1>Opening your book…</h1>
      <div class="ink-loader" aria-hidden="true"><span></span><span></span><span></span></div>
    </main>
  `;
}

function renderLoadError() {
  return `
    <main class="boot-page error-page">
      <div class="book-mark" aria-hidden="true">!</div>
      <p class="kicker">The book would not open</p>
      <h1>Aristutor is out of reach.</h1>
      <p class="lede">${escapeHTML(state.loadError)}</p>
      <p class="fine-print">Start the backend with <code>aristutor serve</code>, then try again.</p>
      <button class="button primary-button" data-action="reload" type="button">Try again</button>
    </main>
  `;
}

function renderDashboard() {
  const recent = recentCourses();
  const profile = state.profile || emptyProfile();
  const totalMastered = masteredCount(profile);
  const due = dueReviewCount(profile);
  const active = recent.length;
  const xp = experiencePoints(profile);

  return `
    <div class="site-shell dashboard-shell">
      <header class="dashboard-masthead">
        <a class="wordmark" href="/" aria-label="Aristutor dashboard" data-action="dashboard">
          <span class="wordmark-initial" aria-hidden="true">A</span>
          <span><strong>Aristutor</strong><small>A quiet place to learn</small></span>
        </a>
        <div class="learner-summary">
          <button class="masthead-link" data-action="knowledge-map" type="button">Map</button>
          <button class="masthead-link" data-action="learning-plan" type="button">Plan</button>
          <button class="masthead-link" data-action="activities" type="button">Studio &amp; Reading</button>
          <span class="xp-chip" aria-label="${xp} experience points"><span aria-hidden="true">✦</span>${xp} XP</span>
          <p class="folio">Learner&nbsp;·&nbsp;${escapeHTML(learnerID)}</p>
        </div>
      </header>

      <main class="dashboard-main">
        <section class="dashboard-intro" aria-labelledby="dashboard-title">
          <p class="kicker">Your learning day</p>
          <h1 id="dashboard-title">Today’s useful struggle</h1>
          <p>Aristutor has balanced due retrieval, recovery, your goals, and the time you chose. The policy is visible, and the choice remains yours.</p>
        </section>

        ${renderCatalogSearch()}

        ${renderTodayPlan()}

        <div class="dashboard-grid">
          <section class="desk-pane recent-pane" aria-labelledby="recent-title">
            <div class="pane-heading">
              <div>
                <p class="pane-number">I</p>
                <h2 id="recent-title">Recent courses</h2>
              </div>
              ${recent.length ? `<span class="quiet-count">${recent.length} open</span>` : ""}
            </div>
            <div class="pane-body course-list compact-course-list">
              ${recent.length ? recent.slice(0, 3).map(renderRecentCourse).join("") : renderNoRecentCourses()}
            </div>
          </section>

          <section class="desk-pane catalog-pane" aria-labelledby="catalog-title">
            <div class="pane-heading">
              <div>
                <p class="pane-number">II</p>
                <h2 id="catalog-title">Courses</h2>
              </div>
              <span class="quiet-count">${state.courses.length} available</span>
            </div>
            <div class="pane-body">
              <p class="pane-copy">Browse the library and begin at the edge of what you already know.</p>
              <div class="catalog-preview">
                ${state.courses.slice(0, 3).map((course) => `
                  <button class="text-row" data-action="open-course" data-course-id="${escapeAttribute(course.id)}" type="button">
                    <span>${renderInlineRichText(course.title)}</span><span aria-hidden="true">→</span>
                  </button>
                `).join("") || `<p class="empty-note">No courses are on the shelf yet.</p>`}
              </div>
              <button class="underlined-button" data-action="courses" type="button">View the full course library</button>
            </div>
          </section>

          <section class="desk-pane profile-pane" aria-labelledby="profile-title">
            <div class="pane-heading">
              <div>
                <p class="pane-number">III</p>
                <h2 id="profile-title">Learner state</h2>
              </div>
              <span class="status-stamp">Profile</span>
            </div>
            <div class="pane-body">
              <div class="stat-strip" aria-label="Learner summary">
                ${renderStat(String(xp), "experience points")}
                ${renderStat(String(totalMastered), "lessons mastered")}
                ${renderStat(String(active), "courses opened")}
                ${renderStat(String(due), "reviews due")}
              </div>
              <p class="pane-copy">See your verified progress, review schedule, recovery plans, experience, and practice streak.</p>
              <button class="underlined-button" data-action="profile" type="button">Open learner state</button>
            </div>
          </section>

          <section class="desk-pane tutor-pane" aria-labelledby="general-tutor-title">
            <div class="pane-heading tutor-pane-heading">
              <div>
                <p class="pane-number">IV</p>
                <h2 id="general-tutor-title">Chat with the tutor</h2>
              </div>
              <span class="status-stamp">General</span>
            </div>
            ${renderTutorChat("general", "inline")}
          </section>
        </div>
      </main>
      ${renderFooter()}
    </div>
  `;
}

function renderCatalogSearch() {
  const results = state.catalogSearch?.results || [];
  return `<section class="catalog-search" aria-labelledby="catalog-search-title">
    <div><p class="kicker">Courses · Studio · Great Works</p><h2 id="catalog-search-title">What do you want to understand?</h2><p>Search the whole learning catalog. Results show whether to start, resume, review prerequisites, or simply browse.</p></div>
    <form data-catalog-search-form role="search"><label class="sr-only" for="catalog-search-query">Search the learning catalog</label><input id="catalog-search-query" name="query" type="search" minlength="2" maxlength="200" value="${escapeAttribute(state.catalogSearchQuery)}" placeholder="Try “memory”, “Latin”, or a work’s title" required><button class="button primary-button" type="submit" ${state.catalogSearchPending ? "disabled" : ""}>${state.catalogSearchPending ? "Searching…" : "Search"}</button></form>
    ${state.catalogSearch ? `<div class="catalog-search-results" aria-live="polite"><div class="catalog-search-summary"><strong>${results.length} result${results.length === 1 ? "" : "s"} for “${escapeHTML(state.catalogSearch.query)}”</strong><span>${escapeHTML(state.catalogSearch.policy_version || "deterministic search")}</span></div>${results.length ? results.map(renderCatalogSearchResult).join("") : `<p>No published course, workspace, or rights-cleared work matched. Try a broader concept.</p>`}</div>` : ""}
  </section>`;
}

function renderCatalogSearchResult(result) {
  let action = "";
  let label = "Inspect readiness";
  if (result.action === "course") {
    action = "open-course";
    label = "Open course";
  } else if (result.action === "activity" && result.attempt_id) {
    action = "open-attempt";
    label = "Resume workspace";
  } else if (result.action === "activity") {
    action = "start-activity";
    label = "Begin workspace";
  }
  return `<article class="catalog-search-result"><div><p class="workspace-card-kind">${escapeHTML(result.kind || "result")}</p><h3>${escapeHTML(result.title)}</h3>${result.subtitle ? `<p class="catalog-search-subtitle">${escapeHTML(result.subtitle)}</p>` : ""}<p>${escapeHTML(result.description || result.why || "")}</p><details><summary>Why and readiness</summary><p>${escapeHTML(result.why || "")}</p><p><strong>Readiness:</strong> ${escapeHTML(result.readiness || "")}</p></details></div><button class="button" ${action ? `data-action="${action}"` : "disabled"} data-course-id="${escapeAttribute(result.course_id || "")}" data-attempt-id="${escapeAttribute(result.attempt_id || "")}" data-activity-id="${escapeAttribute(result.activity_id || "")}" data-activity-version="${escapeAttribute(result.activity_version || "")}" type="button">${label}</button></article>`;
}

function renderTodayPlan() {
  const plan = state.today;
  if (!plan) {
    return `
      <section class="today-plan today-plan-empty" aria-busy="true">
        <p class="kicker">Today</p><h2>Building a time-budgeted plan…</h2>
      </section>
    `;
  }
  const items = Array.isArray(plan.items) ? plan.items : [];
  const alternatives = Array.isArray(plan.alternatives) ? plan.alternatives : [];
  const outlook = state.weeklyOutlook;
  return `
    <section class="today-plan" aria-labelledby="today-title">
      <div class="today-heading">
        <div>
          <p class="kicker">Today · ${escapeHTML(plan.policy_version || "deterministic policy")}</p>
          <h2 id="today-title">${plan.planned_minutes || plan.available_minutes || 0} minutes, chosen across your learning</h2>
        </div>
        <div class="today-budget" aria-label="Weekly learning budget">
          <strong>${Number(outlook?.remaining_minutes ?? Math.max(0, (plan.rolling_week_limit_minutes || 0) - (plan.rolling_week_used_minutes || 0)))} min</strong>
          <span>left this rolling week</span>
        </div>
      </div>
      <p class="today-explanation">${escapeHTML(plan.explanation || "")}</p>
      ${state.productError ? `<p class="report-error" role="alert">${escapeHTML(state.productError)}</p>` : ""}
      <div class="today-items">
        ${items.length ? items.map((candidate, index) => renderTodayCandidate(candidate, index === 0, false)).join("") : `
          <div class="today-empty"><strong>No session is scheduled.</strong><p>${escapeHTML(plan.explanation || "Choose a course to continue.")}</p></div>
        `}
      </div>
      ${alternatives.length ? `
        <button class="underlined-button today-alternatives-toggle" data-action="toggle-alternatives" type="button" aria-expanded="${state.alternativesOpen}">
          ${state.alternativesOpen ? "Hide alternatives" : `Compare ${alternatives.length} valid alternative${alternatives.length === 1 ? "" : "s"}`}
        </button>
        ${state.alternativesOpen ? `<div class="today-alternatives">${alternatives.map((candidate) => renderTodayCandidate(candidate, false, true)).join("")}</div>` : ""}
      ` : ""}
      <div class="today-links">
        <button class="underlined-button" data-action="knowledge-map" type="button">Inspect the knowledge map</button>
        <button class="underlined-button" data-action="learning-plan" type="button">Edit goals and time budget</button>
        <button class="underlined-button" data-action="activities" type="button">Open Studio &amp; Reading</button>
      </div>
    </section>
  `;
}

function renderTodayCandidate(candidate, primary, alternative) {
  const busy = state.productPending === `today:${candidate.id}`;
  const type = candidate.surface === "activity"
    ? `${capitalize(String(candidate.activity_kind || "activity").replaceAll("_", " "))}${candidate.resume ? " · resume" : ""}`
    : candidate.needs_clean_confirmation
    ? "No-help confirmation"
    : candidate.resume
      ? "Resume"
      : capitalize(candidate.item?.type || "lesson");
  return `
    <article class="today-item ${primary ? "today-item-primary" : ""} ${alternative ? "today-item-alternative" : ""}">
      <div class="today-item-copy">
        <div class="today-item-meta">
          <span>${escapeHTML(type)}</span><span>${Number(candidate.estimated_minutes || 0)} min</span>
          ${candidate.hard_constraint ? `<span class="today-priority">Protected</span>` : ""}
        </div>
        <h3>${renderInlineRichText(candidate.node_title || candidate.node_id)}</h3>
        <p class="today-course">${renderInlineRichText(candidate.course_title || candidate.course_id || "Learning workspaces")}</p>
        <p>${escapeHTML(candidate.why_now || "")}</p>
        <details class="recommendation-details">
          <summary>Why this is eligible</summary>
          <p>${escapeHTML(candidate.prerequisite_status || "")}</p>
          ${candidate.goal_served ? `<p><strong>Goal served:</strong> ${escapeHTML(candidate.goal_served)}</p>` : ""}
          ${candidate.review_cost_avoided_minutes ? `<p><strong>Review cost avoided:</strong> about ${Number(candidate.review_cost_avoided_minutes)} minutes</p>` : ""}
          ${candidate.estimated_recall ? `<p><strong>Estimated recall:</strong> ${Math.round(Number(candidate.estimated_recall) * 100)}%</p>` : ""}
          ${candidate.alternative_reason ? `<p><strong>Why it was not first:</strong> ${escapeHTML(candidate.alternative_reason)}</p>` : ""}
        </details>
      </div>
      <button class="button ${primary ? "primary-button" : ""}" data-action="start-today" data-candidate-id="${escapeAttribute(candidate.id)}" type="button" ${state.productPending ? "disabled" : ""}>
        ${busy ? "Opening…" : candidate.resume ? "Resume" : alternative ? "Choose instead" : "Begin"}
      </button>
    </article>
  `;
}

function renderRecentCourse(entry) {
  const { course, queue } = entry;
  const progress = courseProgress(course, state.profile);
  const currentItem = queue.items?.find((item) => !state.profile?.mastery?.[item.node_id]?.is_mastered) || queue.items?.[0];
  const currentNode = course.nodes?.find((node) => node.id === currentItem?.node_id);
  const status = progress.mastered === progress.total && progress.total > 0
    ? "Complete"
    : currentNode?.title || "Ready to continue";
  return `
    <button class="recent-course" data-action="open-course" data-course-id="${escapeAttribute(course.id)}" type="button">
      <span class="recent-course-main">
        <strong>${renderInlineRichText(course.title)}</strong>
        <small>${escapeHTML(status)}</small>
      </span>
      <span class="recent-course-progress">
        ${renderProgress(progress, `${course.title}: ${progress.mastered} of ${progress.total} lessons mastered`)}
        <small>${progress.percent}%</small>
      </span>
      <span class="row-arrow" aria-hidden="true">→</span>
    </button>
  `;
}

function renderNoRecentCourses() {
  return `
    <div class="empty-state">
      <span class="empty-glyph" aria-hidden="true">⌁</span>
      <div>
        <strong>Your place is waiting.</strong>
        <p>Open a course and it will appear here for an easy return.</p>
      </div>
      <button class="button small-button" data-action="courses" type="button">Browse courses</button>
    </div>
  `;
}

function renderCoursesPage() {
  return `
    <div class="site-shell inner-shell">
      ${renderInnerHeader("Course library", "Choose a course, then Aristutor will find your next useful lesson.")}
      <main class="library-main">
        <div class="section-heading">
          <p class="kicker">The shelves</p>
          <h1>Courses</h1>
          <p>${state.courses.length} ${state.courses.length === 1 ? "course" : "courses"} available</p>
        </div>
        <div class="course-library">
          ${state.courses.map(renderCourseCard).join("") || `
            <div class="empty-library">
              <h2>The shelves are empty.</h2>
              <p>Add a course through the Aristutor backend and it will appear here.</p>
            </div>
          `}
        </div>
      </main>
      ${renderFooter()}
    </div>
  `;
}

function renderCourseCard(course, index) {
  const progress = courseProgress(course, state.profile);
  const hasQueue = Boolean(state.profile?.queues?.[course.id]);
  const action = hasQueue ? "Continue course" : "Begin course";
  const diagnostic = state.profile?.diagnostics?.[course.id];
  return `
    <article class="course-card">
      <div class="course-card-index" aria-hidden="true">${roman(index + 1)}</div>
      <div class="course-card-copy">
        <p class="course-card-meta">${escapeHTML(course.source || "Aristutor course")}</p>
        <h2>${renderInlineRichText(course.title)}</h2>
        <div class="course-description rich-text">${renderRichText(course.description || "A course in the Aristutor library.")}</div>
        ${renderProgressSummary(progress)}
      </div>
      <div class="course-card-actions">
        ${diagnostic?.status === "active"
          ? `<button class="button" data-action="open-course" data-course-id="${escapeAttribute(course.id)}" type="button">Resume placement</button>`
          : diagnostic?.status !== "completed"
            ? `<button class="button" data-action="start-diagnostic" data-course-id="${escapeAttribute(course.id)}" type="button">${diagnostic?.status === "cancelled" ? "Restart placement" : "Placement check"}</button>`
            : ""}
        ${diagnostic ? `<button class="underlined-button" data-action="placement-report" data-course-id="${escapeAttribute(course.id)}" type="button">View placement report</button>` : ""}
        <button class="button course-card-action" data-action="open-course" data-course-id="${escapeAttribute(course.id)}" type="button">
          ${action}<span aria-hidden="true">→</span>
        </button>
      </div>
    </article>
  `;
}

function renderProfilePage() {
  const profile = state.profile || emptyProfile();
  const mastered = masteredCount(profile);
  const reviews = Object.keys(profile.reviews || {}).length;
  const openCourses = Object.keys(profile.queues || {}).length;
  const fluent = Object.values(profile.mastery || {}).filter((record) => record?.fluent).length;
  const remediationCases = Object.values(profile.remediations || {});
  const openRemediations = remediationCases.filter((remediation) => remediation?.status === "open").length;
  const escalatedRemediations = remediationCases.filter((remediation) => remediation?.status === "escalated").length;
  const capabilityRecords = Object.values(profile.capability_mastery || {});
  const certifiedCapabilities = capabilityRecords.filter((record) => record?.certified).length;
  const durableCapabilities = capabilityRecords.filter((record) => record?.durable).length;
  return `
    <div class="site-shell inner-shell">
      ${renderInnerHeader("Learner state", "A concise view of where you are now.")}
      <main class="profile-main">
        <section class="profile-title-block">
          <p class="kicker">Profile · ${escapeHTML(learnerID)}</p>
          <h1>Your learning record</h1>
          <p>These facts come from Aristutor’s event-sourced learner state, including review timing and tracked recovery work.</p>
        </section>
        <section class="profile-ledger" aria-label="Current learner statistics">
          ${renderLedgerRow("Lessons mastered", String(mastered), "Demonstrated mastery across all courses")}
          ${renderLedgerRow("Capabilities certified", String(certifiedCapabilities), `${durableCapabilities} supported by delayed retrieval or transfer`)}
          ${renderLedgerRow("Courses in progress", String(openCourses), "Courses with a learning queue")}
          ${renderLedgerRow("Reviews scheduled", String(reviews), "Concepts waiting for spaced retrieval")}
          ${renderLedgerRow("Fluent skills", String(fluent), "Mastered skills confirmed under a time-aware retrieval check")}
          ${renderLedgerRow("Recovery plans", String(openRemediations), escalatedRemediations ? `${escalatedRemediations} need a different intervention` : "Prerequisite practice followed by a target retest")}
          ${renderLedgerRow("Experience points", String(profile.rewards?.experience_points || 0), "Awarded only for verified lesson and review outcomes")}
          ${renderLedgerRow("Practice streak", String(profile.rewards?.current_streak || 0), `Longest streak: ${profile.rewards?.longest_streak || 0} days`)}
        </section>
        <div class="profile-product-links">
          <button class="button primary-button" data-action="knowledge-map" type="button">Open knowledge map</button>
          <button class="button" data-action="learning-plan" type="button">Edit learning plan</button>
        </div>
        ${state.debugEnabled ? renderDebugReviews() : ""}
        <aside class="margin-note">
          <span aria-hidden="true">✦</span>
          <p>Placement mastery is provisional until a later closed-book review confirms it.</p>
        </aside>
      </main>
      ${renderFooter()}
    </div>
  `;
}

function renderKnowledgeMapPage() {
  const knowledgeMap = state.knowledgeMap;
  return `
    <div class="site-shell inner-shell">
      ${renderInnerHeader("Knowledge map", "Evidence, uncertainty, readiness, and review in one place.")}
      <main class="product-main map-main">
        <section class="product-title-block">
          <p class="kicker">Your model · ${escapeHTML(knowledgeMap?.policy_version || "capability evidence")}</p>
          <h1>What you can do—and what comes next</h1>
          <p>Lesson nodes are shown as learning bundles. Open each one to inspect the capability evidence beneath it.</p>
        </section>
        ${state.productPending === "map" ? `<p class="product-loading" aria-busy="true">Projecting your evidence…</p>` : ""}
        ${state.productError ? `<p class="report-error" role="alert">${escapeHTML(state.productError)}</p>` : ""}
        <div class="knowledge-map-courses">
          ${(knowledgeMap?.courses || []).map((course) => `
            <section class="map-course" aria-labelledby="map-${escapeAttribute(safeID(course.course_id))}">
              <div class="map-course-heading">
                <h2 id="map-${escapeAttribute(safeID(course.course_id))}">${renderInlineRichText(course.title)}</h2>
                <button class="underlined-button" data-action="open-course" data-course-id="${escapeAttribute(course.course_id)}" type="button">Open course</button>
              </div>
              <div class="map-node-list">
                ${(course.nodes || []).map(renderKnowledgeMapNode).join("")}
              </div>
            </section>
          `).join("") || (!state.productPending ? `<p class="empty-note">No map nodes are available.</p>` : "")}
        </div>
      </main>
      ${renderFooter()}
    </div>
  `;
}

function renderKnowledgeMapNode(node) {
  const status = String(node.status || "unseen").replaceAll("_", " ");
  return `
    <details class="map-node map-status-${escapeAttribute(safeID(node.status || "unseen"))}" ${["confirmation_due", "review_due", "recovery"].includes(node.status) ? "open" : ""}>
      <summary>
        <span class="map-status-dot" aria-hidden="true"></span>
        <span><strong>${renderInlineRichText(node.title || node.ref?.node_id)}</strong><small>${escapeHTML(status)}</small></span>
        ${node.goal_ids?.length ? `<span class="map-goal">Goal path</span>` : ""}
      </summary>
      <div class="map-node-body">
        <p>${escapeHTML(node.why || "")}</p>
        ${node.prerequisites?.length ? `<p class="map-prerequisites"><strong>Prerequisites:</strong> ${node.prerequisites.map((reference) => escapeHTML(reference.node_id)).join(", ")}</p>` : ""}
        <div class="capability-list">
          ${(node.capabilities || []).map((capability) => `
            <article class="capability-row">
              <div><strong>${renderInlineRichText(capability.title || capability.ref?.capability_id)}</strong><small>${escapeHTML(String(capability.status || "unseen").replaceAll("_", " "))} · ${Number(capability.evidence_count || 0)} observation(s)</small></div>
              <div class="capability-vectors" aria-label="Capability estimates">
                ${renderCapabilityMeter("Acquire", capability.acquisition)}
                ${renderCapabilityMeter("Retain", capability.retention)}
                ${renderCapabilityMeter("Transfer", capability.transfer)}
                ${renderCapabilityMeter("Independent", capability.independence)}
              </div>
            </article>
          `).join("")}
        </div>
      </div>
    </details>
  `;
}

function renderCapabilityMeter(label, value) {
  const percent = Math.round(clamp(Number(value || 0), 0, 1) * 100);
  return `<span class="capability-meter"><small>${escapeHTML(label)}</small><span><i style="--meter:${percent}%"></i></span><em>${percent}%</em></span>`;
}

function renderLearningPlanPage() {
  const contract = state.learningContract || { weekly_minutes: 120, default_session_minutes: 20, goals: [] };
  return `
    <div class="site-shell inner-shell">
      ${renderInnerHeader("Learning plan", "Goals and workload guide the deterministic Today policy.")}
      <main class="product-main contract-main">
        <section class="product-title-block">
          <p class="kicker">Learning contract · version ${Number(contract.version || 1)}</p>
          <h1>Choose what progress should serve</h1>
          <p>Goals influence eligible-work ranking. They never bypass prerequisites, due retrieval, recovery, or the fresh no-help boundary.</p>
        </section>
        ${state.productError ? `<p class="report-error" role="alert">${escapeHTML(state.productError)}</p>` : ""}
        <form class="learning-contract-form" data-learning-contract-form>
          <fieldset>
            <legend>Time budget</legend>
            <label>Minutes per rolling week<input name="weekly_minutes" type="number" min="30" max="10080" value="${Number(contract.weekly_minutes || 120)}" required></label>
            <label>Default session minutes<input name="session_minutes" type="number" min="5" max="240" value="${Number(contract.default_session_minutes || 20)}" required></label>
          </fieldset>
          <fieldset>
            <legend>Add a goal</legend>
            <label>Goal title<input name="goal_title" type="text" maxlength="160" placeholder="e.g. Read primary sources with care"></label>
            <label>Course<select name="goal_course"><option value="">Choose a course</option>${state.courses.map((course) => `<option value="${escapeAttribute(course.id)}">${escapeHTML(course.title)}</option>`).join("")}</select></label>
            <label>Priority<select name="goal_priority"><option value="5">Highest</option><option value="4">High</option><option value="3" selected>Normal</option><option value="2">Low</option><option value="1">Exploratory</option></select></label>
          </fieldset>
          <fieldset>
            <legend>Working preferences</legend>
            <label>Preferred modalities<input name="modalities" type="text" value="${escapeAttribute((contract.preferred_modalities || []).join(", "))}" placeholder="writing, diagrams, dialogue"></label>
            <label>Constraints<input name="constraints" type="text" value="${escapeAttribute((contract.constraints || []).join(", "))}" placeholder="weekdays only, no audio"></label>
          </fieldset>
          <button class="button primary-button" type="submit" ${state.productPending === "contract" ? "disabled" : ""}>${state.productPending === "contract" ? "Saving…" : "Save learning contract"}</button>
        </form>
        <section class="contract-goals" aria-labelledby="contract-goals-title">
          <h2 id="contract-goals-title">Current goals</h2>
          ${(contract.goals || []).map((goal) => `
            <article class="contract-goal">
              <div><strong>${escapeHTML(goal.title)}</strong><small>Priority ${Number(goal.priority || 3)} · ${(goal.course_ids || []).map(courseTitle).join(", ") || "capability target"}</small></div>
              <button class="underlined-button" data-action="remove-goal" data-goal-id="${escapeAttribute(goal.id)}" type="button" ${state.productPending ? "disabled" : ""}>Remove</button>
            </article>
          `).join("") || `<p class="empty-note">No goal is set. Today will still protect reviews and choose eligible frontier work.</p>`}
        </section>
      </main>
      ${renderFooter()}
    </div>
  `;
}

function renderPlacementReportPage() {
  const report = state.placementReport;
  return `
    <div class="site-shell inner-shell">
      ${renderInnerHeader("Placement report", "What was sampled, inferred, and left uncertain.")}
      <main class="product-main placement-main">
        ${state.productPending === "placement" ? `<p class="product-loading" aria-busy="true">Preparing the placement explanation…</p>` : ""}
        ${state.productError ? `<p class="report-error" role="alert">${escapeHTML(state.productError)}</p>` : ""}
        ${report ? `
          <section class="product-title-block">
            <p class="kicker">${escapeHTML(report.status)} · ${escapeHTML(report.course_title)}</p>
            <h1>Your recommended starting edge</h1>
            <p>${escapeHTML(report.explanation)}</p>
          </section>
          <div class="placement-grid">
            ${renderPlacementList("Demonstrated", report.demonstrated_nodes, "Provisional until later closed-book confirmation")}
            ${renderPlacementList("Uncertain", report.uncertain_nodes, "Taught normally; never guessed mastered")}
            ${renderPlacementList("Start here", report.recommended_start, "Current prerequisite-ready frontier")}
          </div>
          <p class="placement-confidence">Placement confidence <strong>${Math.round(Number(report.estimated_placement_confidence || 0) * 100)}%</strong> from ${Number(report.questions_answered || 0)} sampled question(s).</p>
          <button class="button primary-button" data-action="open-course" data-course-id="${escapeAttribute(report.course_id)}" type="button">Continue from this placement</button>
        ` : ""}
      </main>
      ${renderFooter()}
    </div>
  `;
}

function renderPlacementList(title, values, note) {
  return `<section class="placement-column"><h2>${escapeHTML(title)}</h2><p>${escapeHTML(note)}</p><ul>${(values || []).map((value) => `<li>${escapeHTML(value)}</li>`).join("") || `<li>None yet</li>`}</ul></section>`;
}

function renderDebriefPage() {
  const debrief = state.debrief;
  return `
    <div class="site-shell inner-shell">
      ${renderInnerHeader("Session debrief", "What changed, what used help, and what returns later.")}
      <main class="product-main debrief-main">
        ${debrief ? `
          <section class="product-title-block">
            <p class="kicker">${Number(debrief.active_minutes || 0)} active minutes</p>
            <h1>Your evidence, not just completion</h1>
            <p>${escapeHTML(debrief.summary || "")}</p>
          </section>
          <div class="debrief-ledger">
            ${renderLedgerRow("Tasks attempted", String(debrief.attempts || 0), `${debrief.satisfactory || 0} satisfactory`)}
            ${renderLedgerRow("Independent evidence", String(debrief.independent_evidence || 0), "Can support capability certification when fresh and confident")}
            ${renderLedgerRow("Assisted evidence", String(debrief.assisted_evidence || 0), "Useful learning that schedules a no-help confirmation")}
            ${renderLedgerRow("Capabilities practiced", String((debrief.capabilities || []).length), "Qualified to the exact course release")}
          </div>
          ${renderDebriefNotes("What went well", debrief.wins)}
          ${renderDebriefNotes("What will return", debrief.follow_ups)}
          ${debrief.next ? `<aside class="debrief-next"><p class="kicker">Next recommendation</p><h2>${renderInlineRichText(debrief.next.node_title)}</h2><p>${escapeHTML(debrief.next.why_now)}</p></aside>` : ""}
          <div class="message-actions">
            ${state.work ? `<button class="button primary-button" data-action="resume-after-debrief" type="button">Continue current course</button>` : ""}
            <button class="button" data-action="dashboard" type="button">Return to Today</button>
          </div>
        ` : `<p class="product-loading">No completed session is ready to debrief.</p>`}
      </main>
      ${renderFooter()}
    </div>
  `;
}

function renderDebriefNotes(title, notes) {
  if (!Array.isArray(notes) || !notes.length) return "";
  return `<section class="debrief-notes"><h2>${escapeHTML(title)}</h2><ul>${notes.map((note) => `<li>${escapeHTML(note)}</li>`).join("")}</ul></section>`;
}

function courseTitle(courseID) {
  return state.courses.find((course) => course.id === courseID)?.title || courseID;
}

function renderDebugReviews() {
  const reviews = Object.values(state.profile?.reviews || {})
    .map((review) => {
      const course = state.courses.find((candidate) => candidate.nodes?.some((node) => node.id === review.node_id));
      const node = course?.nodes?.find((candidate) => candidate.id === review.node_id);
      const queue = course ? state.profile?.queues?.[course.id] : null;
      const queuedItem = queue?.items?.find((item) => item.node_id === review.node_id && (item.type === "review" || item.type === "remedy"));
      return { review, course, node, queuedItem };
    })
    .sort((left, right) => Date.parse(left.review.due_at || "") - Date.parse(right.review.due_at || ""));

  return `
    <section class="debug-reviews" aria-labelledby="debug-reviews-title">
      <div class="debug-section-heading">
        <div>
          <p class="kicker">Debug mode</p>
          <h2 id="debug-reviews-title">Scheduled reviews</h2>
        </div>
        <span class="debug-badge">Raw state</span>
      </div>
      ${state.debugReviewError ? `<p class="report-error" role="alert">${escapeHTML(state.debugReviewError)}</p>` : ""}
      ${reviews.length ? `
        <div class="debug-review-list">
          ${reviews.map(({ review, course, node, queuedItem }) => {
            const due = Date.parse(review.due_at || "");
            const isDue = Number.isFinite(due) && due <= Date.now();
            const key = `${course?.id || "unknown"}:${review.node_id}`;
            return `
              <article class="debug-review-row">
                <div>
                  <strong>${renderInlineRichText(node?.title || review.node_id || "Unknown review")}</strong>
                  <small>${escapeHTML(course?.title || "Course not found")} · ${Number.isFinite(due) ? escapeHTML(new Date(due).toLocaleString()) : "No due date"}</small>
                </div>
                <div class="debug-review-state">
                  <span>${isDue ? "Due now" : "Upcoming"}</span>
                  <span>${queuedItem ? `In queue · ${escapeHTML(queuedItem.type)}` : "Not in queue"}</span>
                </div>
                <button
                  class="button small-button"
                  data-action="debug-review-now"
                  data-course-id="${escapeAttribute(course?.id || "")}"
                  data-node-id="${escapeAttribute(review.node_id || "")}"
                  type="button"
                  ${!course || state.debugReviewPending ? "disabled" : ""}
                >${state.debugReviewPending === key ? "Opening…" : "Review now"}</button>
              </article>
            `;
          }).join("")}
        </div>
      ` : `<p class="debug-empty">No reviews are currently scheduled for this learner.</p>`}
    </section>
  `;
}

function renderCoursePage() {
  const course = state.activeCourse;
  if (!course) {
    return renderDashboard();
  }

  const screen = currentScreen();
  const onProblem = screen?.kind === "problem";
  const placementActive = state.work?.item?.type === "diagnostic"
    || state.profile?.diagnostics?.[course.id]?.status === "active"
    || state.pendingAction === "start-diagnostic";
  const tutorDisabled = !screen || onProblem || Boolean(state.pendingAction);
  const reportDisabled = !screen || state.reportPending;

  return `
    <div class="course-workspace ${state.tutorOpen ? "tutor-is-open" : ""} ${state.reportOpen ? "report-is-open" : ""} ${state.debugOpen ? "debug-is-open" : ""} ${state.imageViewer ? "image-is-open" : ""}">
      <header class="course-toolbar" ${state.imageViewer ? "inert" : ""}>
        <button
          class="toolbar-button back-button"
          data-action="${placementActive ? "exit-diagnostic" : "dashboard"}"
          type="button"
          aria-label="${placementActive ? "Exit placement and return to the dashboard" : "Back to dashboard"}"
          ${placementActive && state.pendingAction ? "disabled" : ""}
        >
          <span aria-hidden="true">←</span><span>${placementActive ? "Exit placement" : "Dashboard"}</span>
        </button>
        <div class="course-toolbar-title">
          <strong>${renderInlineRichText(course.title)}</strong>
          <small>${screen && state.work ? `${state.work.lesson_bet ? "Lesson bet" : capitalize(state.work.item?.type || "lesson")} · ${state.screenIndex + 1} of ${state.screens.length}` : "Course"}</small>
        </div>
        <div class="toolbar-actions">
          <span class="xp-chip toolbar-xp" aria-label="${experiencePoints(state.profile)} experience points"><span aria-hidden="true">✦</span>${experiencePoints(state.profile)} XP</span>
          ${state.graphViewerURL ? `
            <a
              class="toolbar-button graph-button"
              href="${escapeAttribute(graphViewerCourseURL(state.graphViewerURL, window.location.href, learnerID, course.id))}"
              aria-label="View ${escapeAttribute(course.title || course.id)} as a course graph"
              title="View course graph"
            ><span aria-hidden="true"><svg viewBox="0 0 24 24" focusable="false"><path d="M7 7.5 17 5m-9 3.5 3 7m2-1 5-6"/><circle cx="5" cy="8" r="2.5"/><circle cx="18.5" cy="5" r="2.5"/><circle cx="12" cy="18" r="2.5"/></svg></span><span class="toolbar-action-label">Graph</span></a>
          ` : ""}
          <button
            class="toolbar-button report-button"
            data-action="open-report"
            type="button"
            aria-label="Report this page"
            title="Report a problem with this page"
            ${reportDisabled ? "disabled" : ""}
          ><span aria-hidden="true">!</span><span class="toolbar-action-label">Report</span></button>
          ${state.debugEnabled ? `
            <button
              class="toolbar-button debug-button"
              data-action="open-debug"
              type="button"
              aria-label="Open raw page data"
              title="Open raw page data"
              ${!screen || state.debugPending ? "disabled" : ""}
            ><span aria-hidden="true">{ }</span><span class="toolbar-action-label">Debug</span></button>
          ` : ""}
          <button
            class="toolbar-button tutor-button"
            data-action="open-tutor"
            type="button"
            aria-label="Ask the tutor"
            title="${onProblem ? "Tutor chat is unavailable during problems" : "Ask the tutor"}"
            ${tutorDisabled ? "disabled" : ""}
          ><span aria-hidden="true">?</span><span class="toolbar-action-label">Tutor</span></button>
        </div>
      </header>

      <main class="course-stage" ${state.imageViewer ? "inert" : ""}>
        ${renderCourseStage(course, screen)}
      </main>
      ${state.tutorOpen && screen && !onProblem ? renderTutorOverlay() : ""}
      ${state.reportOpen && screen ? renderReportOverlay(screen) : ""}
      ${state.debugOpen && screen ? renderDebugOverlay() : ""}
      ${state.imageViewer ? renderImageViewer() : ""}
    </div>
  `;
}

function renderCourseStage(course, screen) {
  if (state.courseError) {
    return `
      <section class="course-message-card error-card">
        <p class="kicker">A page is missing</p>
        <h1>We could not open this course.</h1>
        <p>${escapeHTML(state.courseError)}</p>
        <div class="message-actions">
          <button class="button primary-button" data-action="retry-course" type="button">Try again</button>
          <button class="button" data-action="dashboard" type="button">Return to dashboard</button>
        </div>
      </section>
    `;
  }

  if (state.courseFinished) {
    const progress = courseProgress(course, state.profile);
    const courseComplete = progress.total > 0 && progress.mastered === progress.total;
    const xp = experiencePoints(state.profile);
    const escalated = Object.values(state.profile?.remediations || {}).find((remediation) =>
      remediation?.status === "escalated" && remediation?.target?.course_id === course.id,
    );
    if (escalated) {
      return `
        <section class="course-message-card error-card">
          <p class="kicker">Recovery plan paused</p>
          <h1>This topic needs a different approach.</h1>
          <p>Two recovery checks did not yet verify the target skill, so Aristutor has stopped repeating the same plan. The result is saved for a tutor or content review.</p>
          <div class="message-actions">
            <button class="button primary-button" data-action="dashboard" type="button">Return to dashboard</button>
            <button class="button" data-action="profile" type="button">View learner state</button>
          </div>
        </section>
      `;
    }
    return `
      <section class="course-message-card completion-card">
        <div class="completion-mark" aria-hidden="true">✓</div>
        <p class="kicker">${courseComplete ? "Course complete" : "Place marked"}</p>
        <h1>${courseComplete ? "Congratulations on completing the course!" : "That lesson is complete."}</h1>
        <p>${courseComplete
          ? `You have mastered all ${progress.total} lessons. Your learner state and future review schedule are up to date.`
          : `Your learner state has been updated. You have mastered ${progress.mastered} of ${progress.total} lessons in this course.`}</p>
        ${renderProgress(progress, `${progress.mastered} of ${progress.total} lessons mastered`)}
        <p class="completion-xp"><span aria-hidden="true">✦</span><strong>${xp} XP</strong> total</p>
        <div class="message-actions">
          ${courseComplete
            ? `<button class="button primary-button" data-action="dashboard" type="button">Return to dashboard</button>`
            : `<button class="button primary-button" data-action="continue-course" type="button">Continue course</button>
               <button class="button" data-action="dashboard" type="button">Return to dashboard</button>`}
        </div>
      </section>
    `;
  }

  if (!screen || !state.work) {
    return `
      <section class="course-message-card loading-course" aria-busy="true">
        <div class="book-mark" aria-hidden="true">${escapeHTML((course.title || "A").charAt(0))}</div>
        <p class="kicker">${renderInlineRichText(course.title)}</p>
        <h1>${escapeHTML(state.courseMessage || "Finding your place…")}</h1>
        <p>Aristutor is looking at your learner state and choosing the next useful page.</p>
        <div class="ink-loader" aria-hidden="true"><span></span><span></span><span></span></div>
      </section>
    `;
  }

  const work = state.work;
  return `
    <article class="lesson-paper ${work.lesson_bet ? "lesson-bet-paper" : ""}">
      <div class="lesson-running-head">
        <span>${renderInlineRichText(course.title)}</span>
        <span>${renderInlineRichText(work.node?.title || "Lesson")}</span>
      </div>
      <div class="page-progress" aria-hidden="true">
        <span style="--page-progress: ${Math.round(((state.screenIndex + 1) / state.screens.length) * 100)}%"></span>
      </div>
      <div class="lesson-content">
        ${renderLessonBetStatus(work)}
        ${renderScreen(work, screen)}
      </div>
      ${renderLessonNavigation(screen)}
    </article>
  `;
}

function renderScreen(work, screen) {
  const knowledgePoint = screen.knowledgePoint;
  const chapterTitle = work.node?.title || "Lesson";
  const summary = work.node?.summary || "";

  if (screen.kind === "lesson") {
    return `
      <section class="reading-page lesson-page" aria-labelledby="page-title">
        <p class="page-kind"><span aria-hidden="true">§</span> Lesson</p>
        <h1 id="page-title">${renderInlineRichText(knowledgePoint.title || chapterTitle)}</h1>
        ${summary ? `<div class="chapter-deck rich-text">${renderRichText(summary)}</div>` : ""}
        <div class="ornament" aria-hidden="true">⁂</div>
        <div class="prose">${renderProse(knowledgePoint.exposition)}</div>
        ${renderScreenMedia(work, screen)}
        ${renderLessonBetOffer(work)}
      </section>
    `;
  }

  if (screen.kind === "example") {
    return `
      <section class="reading-page example-page" aria-labelledby="page-title">
        <p class="page-kind"><span aria-hidden="true">№</span> Worked example</p>
        <h1 id="page-title">${renderInlineRichText(knowledgePoint.title || chapterTitle)}</h1>
        <div class="worked-example">
          <span class="example-number" aria-hidden="true">${String(screen.exampleIndex + 1).padStart(2, "0")}</span>
          <div class="prose">${renderProse(screen.content)}</div>
          ${renderScreenMedia(work, screen)}
        </div>
        ${renderLessonBetOffer(work)}
      </section>
    `;
  }

  return renderProblemScreen(work, screen);
}

function renderLessonBetStatus(work) {
  if (work?.lesson_bet) {
    const count = Array.isArray(work.lesson_bet.selected_problems)
      ? work.lesson_bet.selected_problems.length
      : state.screens.length;
    return `
      <aside class="lesson-bet-status" role="status">
        <span aria-hidden="true">⚡</span>
        <div><strong>Your bet is on.</strong><p>Pass ${count === 1 ? "this problem" : "both problems"} to skip the lesson. One miss returns you to your saved page.</p></div>
      </aside>
    `;
  }
  if (state.betNotice) {
    return `
      <aside class="lesson-bet-status lesson-bet-return" role="status">
        <span aria-hidden="true">↩</span>
        <div><strong>${escapeHTML(state.betNoticeTitle || "Back to your place.")}</strong><p>${escapeHTML(state.betNotice)}</p></div>
      </aside>
    `;
  }
  return "";
}

function renderLessonBetOffer(work) {
  if (!work?.can_bet || work?.lesson_bet) {
    return "";
  }
  return `
    <aside class="lesson-bet-offer">
      <div>
        <p class="kicker">Already know this?</p>
        <strong>Bet on your understanding.</strong>
        <p>Pass a one- or two-problem check and move straight to the next lesson.</p>
      </div>
      <button class="button lesson-bet-button" data-action="start-lesson-bet" type="button" ${state.pendingAction ? "disabled" : ""}>
        ${state.pendingAction === "start-lesson-bet" ? "Placing bet…" : "Bet I know this"}
      </button>
    </aside>
  `;
}

function renderProblemScreen(work, screen) {
  const problem = screen.problem;
  const knowledgePoint = screen.knowledgePoint;
  const key = problemKey(screen);
  const completed = problemIsCompleted(work.position, knowledgePoint.id, problem.id);
  const evaluation = state.evaluations.get(key);
  const answer = state.answers.get(key) || "";
  const isMultipleChoice = problem.type === "multiple_choice" && Array.isArray(problem.choices);
  const reviewPractice = work.item?.type === "review" || work.item?.type === "remedy";

  return `
    <section class="reading-page problem-page" aria-labelledby="page-title">
      <div class="problem-heading">
        <p class="page-kind"><span aria-hidden="true">${work.lesson_bet ? "⚡" : "✎"}</span> ${work.lesson_bet ? "Lesson bet" : "Problem"} ${screen.problemNumber}</p>
        <span class="closed-book-note">${work.lesson_bet ? "Skip check" : work.item?.type === "diagnostic" ? "Placement check" : "Closed book"} · tutor paused</span>
      </div>
      <h1 id="page-title">${renderInlineRichText(knowledgePoint.title || work.node?.title || "Problem")}</h1>
      <div class="problem-prompt rich-text">${renderRichText(problem.prompt)}</div>
      ${renderScreenMedia(work, screen)}
      <div class="answer-area ${completed ? "is-complete" : ""}">
        ${isMultipleChoice
          ? renderChoices(problem, answer, completed)
          : renderWrittenAnswer(answer, completed)}
      </div>
      ${renderDebugProblemSkip(completed)}
      ${renderEvaluation(evaluation, completed)}
      ${reviewPractice ? renderReferencePanel(knowledgePoint) : ""}
    </section>
  `;
}

function renderReferencePanel(knowledgePoint) {
  if (!state.referenceOpen) {
    return `<button class="underlined-button reference-button" data-action="open-reference" type="button" ${state.pendingAction ? "disabled" : ""}>Use reference (this review will not count as recalled)</button>`;
  }
  const examples = [knowledgePoint?.example, ...(Array.isArray(knowledgePoint?.examples) ? knowledgePoint.examples : [])].filter(Boolean);
  return `
    <aside class="reference-panel">
      <p class="kicker">Reference opened · recall credit disabled</p>
      <div class="prose">${renderProse(knowledgePoint?.exposition || "")}</div>
      ${examples.map((example) => `<div class="worked-example"><div class="prose">${renderProse(example)}</div></div>`).join("")}
    </aside>
  `;
}

function renderDebugProblemSkip(completed) {
  if (!state.debugEnabled || completed) {
    return "";
  }
  const pending = state.pendingAction === "debug-skip-problem";
  return `
    <div class="debug-problem-skip">
      <span><b>Debug only</b> · records a correct attempt without calling the model</span>
      <button class="button small-button" data-action="debug-skip-problem" type="button" ${state.pendingAction ? "disabled" : ""}>
        ${pending ? "Skipping…" : "Skip as correct"}
      </button>
    </div>
  `;
}

function renderScreenMedia(work, screen) {
  const references = mediaReferencesForScreen(work, screen);
  if (!references.length) {
    return "";
  }
  return `<div class="page-media" aria-label="Page media">${references.map(renderMediaReference).join("")}</div>`;
}

function renderMediaReference(reference) {
  const assets = Array.isArray(state.work?.media_assets) ? state.work.media_assets : [];
  const asset = assets.find((candidate) => candidate.id === reference?.asset_id);
  if (!asset) {
    return state.debugEnabled
      ? `<p class="media-missing">Missing media asset: ${escapeHTML(reference?.asset_id || "unknown")}</p>`
      : "";
  }
  const source = courseMediaURL(state.activeCourse.id, asset.id);
  const caption = reference?.caption || asset.caption || "";
  const title = asset.alt || caption || asset.id;
  const role = reference?.role ? `<span class="media-role">${escapeHTML(reference.role)}</span>` : "";
  let body = "";
  switch (asset.kind) {
    case "image":
      body = renderZoomableImage(source, asset.alt || caption || asset.id, asset.id);
      break;
    case "video": {
      const poster = asset.poster_asset_id
        ? ` poster="${escapeAttribute(courseMediaURL(state.activeCourse.id, asset.poster_asset_id))}"`
        : "";
      body = `<video src="${escapeAttribute(source)}" controls preload="metadata"${poster}>${escapeHTML(asset.alt || "Video")}</video>`;
      break;
    }
    case "audio":
      body = `<div class="audio-media"><span aria-hidden="true">◉</span><audio src="${escapeAttribute(source)}" controls preload="metadata">${escapeHTML(asset.alt || "Audio")}</audio></div>`;
      break;
    case "interactive":
      body = `<iframe src="${escapeAttribute(source)}" title="${escapeAttribute(title)}" loading="lazy" sandbox="allow-scripts" referrerpolicy="no-referrer"></iframe>`;
      break;
    default:
      return "";
  }
  const transcript = asset.transcript
    ? `<details class="media-transcript"><summary>Transcript</summary><div class="rich-text">${renderRichText(asset.transcript)}</div></details>`
    : "";
  const fallback = assets.find((candidate) => candidate.id === asset.fallback_asset_id);
  const fallbackMarkup = fallback?.kind === "image"
    ? `<details class="media-fallback"><summary>Static alternative</summary>${renderZoomableImage(courseMediaURL(state.activeCourse.id, fallback.id), fallback.alt || fallback.caption || fallback.id, fallback.id)}${fallback.caption ? `<div class="rich-text">${renderRichText(fallback.caption)}</div>` : ""}</details>`
    : "";
  return `
    <figure class="media-figure media-${escapeAttribute(asset.kind)} ${escapeAttribute(reference?.presentation || "")}">
      ${role}${body}
      ${caption ? `<figcaption class="rich-text">${renderRichText(caption)}</figcaption>` : ""}
      ${transcript}
      ${fallbackMarkup}
    </figure>
  `;
}

function renderZoomableImage(source, alt, assetID) {
  return `
    <button
      class="media-image-trigger"
      data-action="open-image"
      data-image-src="${escapeAttribute(source)}"
      data-image-alt="${escapeAttribute(alt)}"
      data-asset-id="${escapeAttribute(assetID)}"
      type="button"
      aria-label="Open full-screen image: ${escapeAttribute(alt)}"
    >
      <img src="${escapeAttribute(source)}" alt="${escapeAttribute(alt)}" loading="lazy" decoding="async" />
      <span class="media-expand-hint" aria-hidden="true">Expand</span>
    </button>
  `;
}

function renderImageViewer() {
  const viewer = state.imageViewer;
  if (!viewer) {
    return "";
  }
  return `
    <div
      class="image-viewer"
      data-action="close-image"
      role="dialog"
      aria-modal="true"
      aria-label="Full-screen image: ${escapeAttribute(viewer.alt)}"
      tabindex="-1"
    >
      <div class="image-viewer-viewport" data-image-pan-viewport>
        <img
          class="image-viewer-image"
          data-image-pan-source
          src="${escapeAttribute(viewer.src)}"
          alt="${escapeAttribute(viewer.alt)}"
          draggable="false"
        />
      </div>
      <button class="image-viewer-close" data-action="close-image" type="button" aria-label="Close full-screen image">×</button>
      <p class="image-viewer-instructions">Drag to pan · tap or click anywhere to close</p>
    </div>
  `;
}

function renderChoices(problem, answer, completed) {
  return `
    <fieldset class="choice-list" ${completed ? "disabled" : ""}>
      <legend class="sr-only">Choose one answer</legend>
      ${problem.choices.map((choice) => `
        <label class="choice ${answer === choice.id ? "is-selected" : ""}">
          <input
            type="radio"
            name="problem-answer"
            value="${escapeAttribute(choice.id)}"
            data-answer-input
            ${answer === choice.id ? "checked" : ""}
          />
          <span class="choice-letter" aria-hidden="true">${escapeHTML(choice.id)}</span>
          <span class="choice-content">${renderInlineRichText(choice.text)}</span>
        </label>
      `).join("")}
    </fieldset>
  `;
}

function renderWrittenAnswer(answer, completed) {
  return `
    <label class="written-answer">
      <span>Your answer</span>
      <textarea
        rows="6"
        data-answer-input
        placeholder="Write in your own words…"
        ${completed ? "disabled" : ""}
      >${escapeHTML(answer)}</textarea>
    </label>
  `;
}

function renderEvaluation(evaluation, completed) {
  if (!evaluation && completed) {
    return `
      <aside class="evaluation success-evaluation" role="status">
        <strong><span aria-hidden="true">✓</span> Answer accepted</strong>
        <p>This problem is complete. Continue when you are ready.</p>
      </aside>
    `;
  }
  if (!evaluation) {
    return `<p class="answer-guidance">The Next button checks your answer. It will stay unavailable until you write or select one.</p>`;
  }
  const success = evaluation.satisfactory;
  return `
    <aside class="evaluation ${success ? "success-evaluation" : "retry-evaluation"}" role="status">
      <strong><span aria-hidden="true">${success ? "✓" : "↺"}</span> ${success ? "Satisfactory" : "Try once more"}</strong>
      ${evaluation.feedback ? `<div class="evaluation-copy rich-text">${renderRichText(evaluation.feedback)}</div>` : ""}
      ${evaluation.hint ? `<div class="hint rich-text"><b>Consider:</b> ${renderRichText(evaluation.hint)}</div>` : ""}
    </aside>
  `;
}

function renderLessonNavigation(screen) {
  const atStart = state.screenIndex === 0;
  const atEnd = state.screenIndex === state.screens.length - 1;
  const completed = screen.kind === "problem" && problemIsCompleted(
    state.work?.position,
    screen.knowledgePoint.id,
    screen.problem.id,
  );
  const answer = screen.kind === "problem" ? (state.answers.get(problemKey(screen)) || "").trim() : "";
  const nextDisabled = Boolean(state.pendingAction) || (screen.kind === "problem" && !completed && !answer);
  const itemType = state.work?.item?.type || "lesson";
  let nextLabel = atEnd
    ? state.work?.lesson_bet ? "Finish bet" : itemType === "diagnostic" ? "Submit check" : itemType === "lesson" ? "Finish lesson" : itemType === "retest" ? "Finish recovery check" : "Finish review"
    : "Next";
  let nextNote = "";
  if (screen.kind === "problem" && !completed) {
    nextLabel = "Next";
    nextNote = "checks answer";
  }

  return `
    <nav class="lesson-navigation" aria-label="Lesson pages">
      <button class="page-button previous-button" data-action="previous-screen" type="button" ${atStart || state.pendingAction ? "disabled" : ""}>
        <span aria-hidden="true">←</span><span>Previous</span>
      </button>
      <div class="page-number" aria-live="polite">
        <span>${state.screenIndex + 1}</span><i aria-hidden="true"></i><span>${state.screens.length}</span>
      </div>
      <button class="page-button next-button" data-action="next-screen" type="button" ${nextDisabled ? "disabled" : ""}>
        <span class="next-label">${state.pendingAction ? "Working…" : nextLabel}${nextNote ? `<small>${nextNote}</small>` : ""}</span><span aria-hidden="true">→</span>
      </button>
    </nav>
  `;
}

function renderTutorOverlay() {
  const context = courseTutorContext();
  return `
    <div class="tutor-backdrop" data-action="close-tutor" role="presentation">
      <aside class="tutor-overlay" role="dialog" aria-modal="true" aria-labelledby="lesson-tutor-title" data-tutor-dialog>
        <div class="tutor-overlay-heading">
          <div>
            <p class="kicker">In the margin</p>
            <h2 id="lesson-tutor-title">Ask the tutor</h2>
          </div>
          <button class="close-button" data-action="close-tutor" type="button" aria-label="Close tutor">×</button>
        </div>
        ${renderTutorChat(context, "overlay")}
      </aside>
    </div>
  `;
}

function renderReportOverlay(screen) {
  const pageLabel = `${capitalize(screen.kind)} ${state.screenIndex + 1} of ${state.screens.length}`;
  return `
    <div class="report-backdrop" data-action="close-report" role="presentation">
      <aside class="report-dialog" role="dialog" aria-modal="true" aria-labelledby="report-title" data-report-dialog>
        <div class="report-heading">
          <div>
            <p class="kicker">Page report · ${escapeHTML(pageLabel)}</p>
            <h2 id="report-title">What seems wrong?</h2>
          </div>
          <button class="close-button" data-action="close-report" type="button" aria-label="Close report">×</button>
        </div>
        ${state.reportSent ? `
          <div class="report-confirmation" role="status">
            <span aria-hidden="true">✓</span>
            <h3>Report recorded.</h3>
            <p>Thank you. Your note was logged with this page’s course context.</p>
            <button class="button primary-button" data-action="close-report" type="button">Done</button>
          </div>
        ` : `
          <form class="report-form" data-report-form>
            <label for="page-report">Describe the ambiguity, mistake, formatting issue, or anything else that made this page difficult to use.</label>
            <textarea
              id="page-report"
              name="message"
              rows="6"
              maxlength="4000"
              placeholder="For example: I can read this problem in two different ways…"
              ${state.reportPending ? "disabled" : ""}
              required
            >${escapeHTML(state.reportDraft)}</textarea>
            ${state.reportError ? `<p class="report-error" role="alert">${escapeHTML(state.reportError)}</p>` : ""}
            <div class="report-actions">
              <button class="button" data-action="close-report" type="button" ${state.reportPending ? "disabled" : ""}>Cancel</button>
              <button class="button primary-button" type="submit" ${state.reportPending ? "disabled" : ""}>${state.reportPending ? "Sending…" : "Send report"}</button>
            </div>
          </form>
        `}
      </aside>
    </div>
  `;
}

function renderDebugOverlay() {
  const raw = state.debugData ? JSON.stringify(state.debugData, null, 2) : "";
  return `
    <div class="debug-backdrop" data-action="close-debug" role="presentation">
      <aside class="debug-dialog" role="dialog" aria-modal="true" aria-labelledby="debug-title" data-debug-dialog>
        <div class="debug-heading">
          <div>
            <p class="kicker">Debug mode · unredacted</p>
            <h2 id="debug-title">Raw page data</h2>
          </div>
          <button class="close-button" data-action="close-debug" type="button" aria-label="Close debug data">×</button>
        </div>
        ${state.debugPending ? `<p class="debug-loading" role="status">Loading the source node…</p>` : ""}
        ${state.debugError ? `<p class="report-error" role="alert">${escapeHTML(state.debugError)}</p>` : ""}
        ${raw ? `
          <div class="debug-data-actions">
            <span>Includes rubrics, sample answers, and correct choices.</span>
            <button class="button small-button" data-action="copy-debug" type="button">Copy JSON</button>
          </div>
          <pre class="debug-json"><code>${escapeHTML(raw)}</code></pre>
        ` : ""}
      </aside>
    </div>
  `;
}

function renderTutorChat(context, variant) {
  const messages = tutorMessages(context);
  const pending = state.tutorPending.has(context);
  const isGeneral = context === "general";
  return `
    <div class="tutor-chat tutor-chat-${variant}">
      <div class="tutor-messages" aria-live="polite" aria-relevant="additions">
        ${messages.map((message) => `
          <div class="chat-message ${message.role === "learner" ? "learner-message" : "tutor-message"} ${message.error ? "chat-error" : ""}">
            <span class="message-speaker">${message.role === "learner" ? "You" : message.error ? "Note" : "Tutor"}</span>
            <div>${renderProse(message.text)}</div>
          </div>
        `).join("")}
        ${pending ? `
          <div class="chat-message tutor-message thinking-message" role="status">
            <span class="message-speaker">Tutor</span>
            <div class="typing-mark" aria-label="Thinking"><span></span><span></span><span></span></div>
          </div>
        ` : ""}
      </div>
      <form class="tutor-compose" data-tutor-form data-context="${escapeAttribute(context)}">
        <label class="sr-only" for="tutor-input-${escapeAttribute(safeID(context))}">${isGeneral ? "Ask a general question" : "Ask about this lesson"}</label>
        <textarea
          id="tutor-input-${escapeAttribute(safeID(context))}"
          name="question"
          rows="2"
          placeholder="${isGeneral ? "What would you like to understand?" : "Ask about this page…"}"
          ${pending ? "disabled" : ""}
          required
        ></textarea>
        <button type="submit" ${pending ? "disabled" : ""} aria-label="Send question"><span aria-hidden="true">↑</span></button>
      </form>
      <p class="tutor-fine-print">${isGeneral ? "Grounded in the available courses and your learner state." : "For concepts and examples. Tutor help pauses during problems."}</p>
    </div>
  `;
}

function renderInnerHeader(title, subtitle) {
  return `
    <header class="inner-header">
      <button class="toolbar-button back-button" data-action="dashboard" type="button" aria-label="Back to dashboard">
        <span aria-hidden="true">←</span><span>Dashboard</span>
      </button>
      <div class="inner-header-title">
        <strong>${escapeHTML(title)}</strong>
        <small>${escapeHTML(subtitle)}</small>
      </div>
      <span class="wordmark-initial small-initial" aria-hidden="true">A</span>
    </header>
  `;
}

function renderFooter() {
  return `
    <footer class="site-footer">
      <span>Aristutor</span><span aria-hidden="true">·</span><span>Learn by doing</span>
    </footer>
  `;
}

function renderStat(value, label) {
  return `<div class="stat"><strong>${escapeHTML(value)}</strong><span>${escapeHTML(label)}</span></div>`;
}

function renderLedgerRow(label, value, description) {
  return `
    <div class="ledger-row">
      <div><strong>${escapeHTML(label)}</strong><small>${escapeHTML(description)}</small></div>
      <span>${escapeHTML(value)}</span>
    </div>
  `;
}

function renderProgress(progress, label) {
  return `
    <span class="progress-track" role="progressbar" aria-label="${escapeAttribute(label)}" aria-valuemin="0" aria-valuemax="100" aria-valuenow="${progress.percent}">
      <span style="--progress: ${progress.percent}%"></span>
    </span>
  `;
}

function renderProgressSummary(progress) {
  const label = progress.total
    ? `${progress.mastered} of ${progress.total} lessons mastered`
    : "Course has no lessons";
  return `
    <div class="course-progress-summary">
      ${renderProgress(progress, label)}
      <span>${escapeHTML(label)}</span>
    </div>
  `;
}

async function handleClick(event) {
  const target = event.target;
  if (!(target instanceof Element)) {
    return;
  }
  const actionElement = target.closest("[data-action]");
  if (!(actionElement instanceof HTMLElement)) {
    return;
  }
  const action = actionElement.dataset.action;

  if (action === "close-tutor" && target.closest("[data-tutor-dialog]") && !target.closest(".close-button")) {
    return;
  }
  if (action === "close-report" && actionElement.classList.contains("report-backdrop") && target.closest("[data-report-dialog]")) {
    return;
  }
  if (action === "close-debug" && actionElement.classList.contains("debug-backdrop") && target.closest("[data-debug-dialog]")) {
    return;
  }

  switch (action) {
    case "reload":
      window.location.reload();
      break;
    case "dashboard":
      event.preventDefault();
      showDashboard();
      break;
    case "courses":
      state.view = "courses";
      state.tutorOpen = false;
      renderAndTop();
      break;
    case "activities":
      state.view = "activities";
      state.workspaceError = "";
      renderAndTop();
      break;
    case "start-activity":
      await startActivity(
        actionElement.dataset.activityId || "",
        actionElement.dataset.activityVersion || "",
      );
      break;
    case "open-attempt":
      await openActivityAttempt(actionElement.dataset.attemptId || "");
      break;
    case "queue-assessment":
      await queueWorkspaceAssessment();
      break;
    case "queue-stage-assessment":
      await queueWorkspaceAssessment("blind");
      break;
    case "refresh-assessment":
      await refreshWorkspaceAssessment();
      break;
    case "advance-assessment":
      await advanceAssessedStage();
      break;
    case "capture-annotation":
      captureReadingSelection(actionElement);
      break;
    case "refresh-attempt":
      await openActivityAttempt(state.activeAttempt?.id || "");
      break;
    case "knowledge-map":
      await openKnowledgeMap();
      break;
    case "learning-plan":
      state.view = "plan";
      state.productError = "";
      renderAndTop();
      break;
    case "placement-report":
      await openPlacementReport(actionElement.dataset.courseId || "");
      break;
    case "start-today":
      await startTodayCandidate(actionElement.dataset.candidateId || "");
      break;
    case "toggle-alternatives":
      state.alternativesOpen = !state.alternativesOpen;
      render();
      break;
    case "remove-goal":
      await removeLearningGoal(actionElement.dataset.goalId || "");
      break;
    case "resume-after-debrief":
      state.view = state.activeCourse ? "course" : "dashboard";
      renderAndTop();
      break;
    case "profile":
      state.view = "profile";
      state.tutorOpen = false;
      renderAndTop();
      break;
    case "open-course":
      await openCourse(actionElement.dataset.courseId || "");
      break;
    case "start-diagnostic":
      await startDiagnostic(actionElement.dataset.courseId || "");
      break;
    case "exit-diagnostic":
      await exitDiagnostic();
      break;
    case "retry-course":
    case "continue-course":
      await loadCourseWork(true);
      break;
    case "previous-screen":
      await moveToScreen(previousScreenIndex(state.screenIndex, state.screens.length));
      break;
    case "next-screen":
      await handleNextScreen();
      break;
    case "start-lesson-bet":
      await startLessonBet();
      break;
    case "open-tutor":
      state.tutorOpen = true;
      state.reportOpen = false;
      state.debugOpen = false;
      render();
      requestAnimationFrame(() => root.querySelector(".tutor-overlay textarea")?.focus());
      break;
    case "close-tutor":
      state.tutorOpen = false;
      render();
      break;
    case "open-report":
      state.tutorOpen = false;
      state.debugOpen = false;
      state.reportOpen = true;
      state.reportDraft = "";
      state.reportSent = false;
      state.reportError = "";
      render();
      requestAnimationFrame(() => root.querySelector(".report-dialog textarea")?.focus());
      break;
    case "close-report":
      if (!state.reportPending) {
        closeReport();
      }
      break;
    case "open-debug":
      await openDebug();
      break;
    case "close-debug":
      closeDebug();
      break;
    case "copy-debug":
      await copyDebugData(actionElement);
      break;
    case "debug-review-now":
      await startDebugReviewNow(actionElement.dataset.courseId || "", actionElement.dataset.nodeId || "");
      break;
    case "debug-skip-problem":
      await debugSkipCurrentProblem();
      break;
    case "open-reference":
		await openReference();
      break;
    case "open-image":
      openImageViewer(actionElement);
      break;
    case "close-image":
      if (state.suppressImageClose) {
        state.suppressImageClose = false;
      } else {
        closeImageViewer();
      }
      break;
  }
}

function openImageViewer(element) {
  const src = element.dataset.imageSrc || "";
  if (!src) {
    return;
  }
  state.tutorOpen = false;
  state.reportOpen = false;
  state.debugOpen = false;
  state.imageViewer = {
    src,
    alt: element.dataset.imageAlt || "Instructional image",
    assetID: element.dataset.assetId || "",
  };
  state.imageDrag = null;
  state.suppressImageClose = false;
  render();
}

function closeImageViewer() {
  const assetID = state.imageViewer?.assetID || "";
  state.imageViewer = null;
  state.imageDrag = null;
  state.suppressImageClose = false;
  render();
  requestAnimationFrame(() => {
    const triggers = [...root.querySelectorAll("[data-action='open-image']")];
    triggers.find((element) => element.dataset.assetId === assetID)?.focus();
  });
}

function initializeImageViewer() {
  const viewer = root.querySelector(".image-viewer");
  const viewport = root.querySelector("[data-image-pan-viewport]");
  const image = root.querySelector("[data-image-pan-source]");
  if (!(viewer instanceof HTMLElement) || !(viewport instanceof HTMLElement) || !(image instanceof HTMLImageElement)) {
    return;
  }
  viewer.focus({ preventScroll: true });
  const sizeAndCenter = () => {
    const size = coverImageSize(image.naturalWidth, image.naturalHeight, viewport.clientWidth, viewport.clientHeight);
    if (!size.width || !size.height) {
      return;
    }
    image.style.width = `${size.width}px`;
    image.style.height = `${size.height}px`;
    viewport.scrollLeft = Math.max(0, (size.width - viewport.clientWidth) / 2);
    viewport.scrollTop = Math.max(0, (size.height - viewport.clientHeight) / 2);
  };
  if (image.complete && image.naturalWidth > 0) {
    sizeAndCenter();
  } else {
    image.addEventListener("load", sizeAndCenter, { once: true });
  }
}

function handleImagePointerDown(event) {
  const target = event.target;
  if (!(target instanceof Element) || event.button !== 0 || !state.imageViewer) {
    return;
  }
  const viewport = target.closest("[data-image-pan-viewport]");
  if (!(viewport instanceof HTMLElement)) {
    return;
  }
  event.preventDefault();
  viewport.setPointerCapture(event.pointerId);
  viewport.classList.add("is-dragging");
  state.imageDrag = {
    pointerID: event.pointerId,
    viewport,
    startX: event.clientX,
    startY: event.clientY,
    scrollLeft: viewport.scrollLeft,
    scrollTop: viewport.scrollTop,
    moved: false,
  };
}

function handleImagePointerMove(event) {
  const drag = state.imageDrag;
  if (!drag || drag.pointerID !== event.pointerId) {
    return;
  }
  const deltaX = event.clientX - drag.startX;
  const deltaY = event.clientY - drag.startY;
  if (Math.hypot(deltaX, deltaY) > 5) {
    drag.moved = true;
  }
  drag.viewport.scrollLeft = drag.scrollLeft - deltaX;
  drag.viewport.scrollTop = drag.scrollTop - deltaY;
}

function handleImagePointerEnd(event) {
  const drag = state.imageDrag;
  if (!drag || drag.pointerID !== event.pointerId) {
    return;
  }
  drag.viewport.classList.remove("is-dragging");
  if (drag.viewport.hasPointerCapture(event.pointerId)) {
    drag.viewport.releasePointerCapture(event.pointerId);
  }
  state.imageDrag = null;
  if (!drag.moved) {
    closeImageViewer();
    return;
  }
  state.suppressImageClose = true;
}

function handleImagePointerCancel(event) {
  const drag = state.imageDrag;
  if (!drag || drag.pointerID !== event.pointerId) {
    return;
  }
  drag.viewport.classList.remove("is-dragging");
  state.imageDrag = null;
  state.suppressImageClose = false;
}

async function openDebug() {
  const screen = currentScreen();
  const work = state.work;
  const course = state.activeCourse;
  if (!state.debugEnabled || !screen || !work || !course || state.debugPending) {
    return;
  }
  state.tutorOpen = false;
  state.reportOpen = false;
  state.debugOpen = true;
  state.debugPending = true;
  state.debugData = null;
  state.debugError = "";
  render();
  try {
    const response = await api.debugNode(course.id, work.item.node_id);
    state.debugData = {
      course_id: course.id,
      page_kind: screen.kind,
      screen_index: state.screenIndex,
      current: {
        knowledge_point_id: screen.knowledgePoint?.id || "",
        example_index: screen.kind === "example" ? screen.exampleIndex : null,
        problem_id: screen.kind === "problem" ? (screen.problem?.id || "") : null,
      },
      media_assets: response?.media_assets || [],
      node: response?.node || null,
    };
  } catch (error) {
    state.debugError = errorMessage(error);
  } finally {
    state.debugPending = false;
    render();
  }
}

async function openReference() {
	const work = state.work;
	const course = state.activeCourse;
	const screen = currentScreen();
	if (!work || !course || !screen || state.pendingAction) {
		return;
	}
	state.pendingAction = "reference";
	state.courseError = "";
	render();
	try {
		await api.recordAssistance(learnerID, course.id, {
			session_id: work.queue.session_id,
			queue_id: work.queue.id,
			node_id: work.item.node_id,
			knowledge_point_id: screen.knowledgePoint?.id || "",
			problem_id: screen.problem?.id || "",
			kind: "reference_opened",
			level: 3,
			target: "review source material",
			content_revealed: true,
		});
		state.lookedUp = true;
		state.referenceOpen = true;
	} catch (error) {
		state.courseError = errorMessage(error);
	} finally {
		state.pendingAction = "";
		render();
	}
}

function closeDebug() {
  state.debugOpen = false;
  state.debugPending = false;
  state.debugData = null;
  state.debugError = "";
  render();
}

async function copyDebugData(button) {
  if (!state.debugData) {
    return;
  }
  try {
    await navigator.clipboard.writeText(JSON.stringify(state.debugData, null, 2));
    if (button instanceof HTMLButtonElement) {
      button.textContent = "Copied";
    }
  } catch (error) {
    state.debugError = errorMessage(error);
    render();
  }
}

async function startDebugReviewNow(courseID, nodeID) {
  if (!state.debugEnabled || !courseID || !nodeID || state.debugReviewPending) {
    return;
  }
  const key = `${courseID}:${nodeID}`;
  state.debugReviewPending = key;
  state.debugReviewError = "";
  render();
  try {
    await api.startDebugReview(learnerID, courseID, nodeID);
    state.profile = await api.learner(learnerID);
    state.debugReviewPending = "";
    await openCourse(courseID);
  } catch (error) {
    state.debugReviewError = errorMessage(error);
  } finally {
    state.debugReviewPending = "";
    render();
  }
}

async function handleSubmit(event) {
  const form = event.target;
  if (!(form instanceof HTMLFormElement)) {
    return;
  }
  if (form.matches("[data-report-form]")) {
    event.preventDefault();
    await submitPageReport(form);
    return;
  }
  if (form.matches("[data-learning-contract-form]")) {
    event.preventDefault();
    await saveLearningContract(form);
    return;
  }
  if (form.matches("[data-catalog-search-form]")) {
    event.preventDefault();
    await searchCatalog(form);
    return;
  }
  if (form.matches("[data-reading-annotation-form]")) {
    event.preventDefault();
    await submitReadingAnnotation(form);
    return;
  }
  if (form.matches("[data-workspace-response-form]")) {
    event.preventDefault();
    await submitWorkspaceResponse(form);
    return;
  }
  if (!form.matches("[data-tutor-form]")) {
    return;
  }
  event.preventDefault();
  const context = form.dataset.context || "general";
  const formData = new FormData(form);
  const question = String(formData.get("question") || "").trim();
  if (!question || state.tutorPending.has(context)) {
    return;
  }

  const messages = tutorMessages(context);
  messages.push({ role: "learner", text: question });
  state.tutorPending.add(context);
  render();

  try {
    let result;
    if (context === "general") {
      result = await api.askGeneralTutor(learnerID, question);
    } else {
      const work = state.work;
      if (!work) {
        throw new Error("The lesson context is no longer open.");
      }
      const screen = currentScreen();
      result = await api.askCourseTutor(learnerID, state.activeCourse.id, {
        session_id: work.queue.id ? work.queue.session_id : "",
        queue_id: work.queue.id,
        node_id: work.item.node_id,
        knowledge_point_id: screen?.knowledgePoint?.id || "",
        problem_id: screen?.kind === "problem" ? (screen.problem?.id || "") : "",
        screen_index: state.screenIndex,
        question,
      });
    }
    messages.push({ role: "tutor", text: result?.answer || "I could not form an answer." });
  } catch (error) {
    messages.push({ role: "tutor", text: errorMessage(error), error: true });
  } finally {
    state.tutorPending.delete(context);
    render();
    requestAnimationFrame(() => {
      root.querySelector(`[data-context="${CSS.escape(context)}"] textarea`)?.focus();
    });
  }
}

async function startActivity(activityID, activityVersion) {
  if (!activityID || state.workspacePending) return;
  state.workspacePending = `start:${activityID}`;
  state.workspaceError = "";
  render();
  try {
    const attempt = await api.startActivityAttempt(learnerID, {
      activity_id: activityID,
      activity_version: activityVersion,
    });
    state.activityAttempts = [attempt, ...state.activityAttempts.filter((item) => item.id !== attempt.id)];
    state.workspacePending = "";
    await openActivityAttempt(attempt.id);
  } catch (error) {
    state.workspaceError = errorMessage(error);
  } finally {
    state.workspacePending = "";
    render();
  }
}

async function searchCatalog(form) {
  if (state.catalogSearchPending) return;
  const query = String(new FormData(form).get("query") || "").trim();
  if (query.length < 2) return;
  state.catalogSearchQuery = query;
  state.catalogSearchPending = true;
  state.productError = "";
  render();
  try {
    state.catalogSearch = await api.search(learnerID, query);
  } catch (error) {
    state.productError = errorMessage(error);
  } finally {
    state.catalogSearchPending = false;
    render();
    requestAnimationFrame(() => root.querySelector(".catalog-search-results")?.scrollIntoView({ behavior: "smooth", block: "nearest" }));
  }
}

async function openActivityAttempt(attemptID) {
  if (!attemptID) return;
  state.view = "activity";
  state.activeAttempt = null;
  state.activePacket = null;
  state.activeArtifact = null;
  state.activeDialogue = null;
  state.activeAssessment = null;
  state.studioGuidance = null;
  state.activeAnnotations = [];
  state.workspacePending = "load-workspace";
  state.workspaceError = "";
  renderAndTop();
  try {
    const response = await api.activityAttempt(learnerID, attemptID);
    state.activeAttempt = response?.attempt || null;
    const [artifactResponse, assessmentResponse, packet, annotationResponse] = await Promise.all([
      api.artifacts(learnerID),
      api.assessments(learnerID),
      loadActivityPacket(state.activeAttempt),
      state.activeAttempt?.definition?.kind === "reading"
        ? api.readingAnnotations(learnerID, attemptID)
        : Promise.resolve({ annotations: [] }),
    ]);
    state.activePacket = packet;
    const artifactSummaries = (artifactResponse?.artifacts || []).filter((item) => item.attempt_id === attemptID);
    const artifactDetails = await Promise.all(artifactSummaries.map((item) => api.artifact(learnerID, item.id)));
    state.activeArtifact = activityArtifactForStage(state.activeAttempt, artifactDetails);
    state.activeAnnotations = annotationResponse?.annotations || [];
    state.activeAssessment = assessmentForActivityStage(
      state.activeAttempt,
      (assessmentResponse?.assessments || []).filter((item) => item.attempt_id === attemptID),
    );
    state.workspaceStageStartedAt = Date.now();
  } catch (error) {
    state.workspaceError = errorMessage(error);
  } finally {
    state.workspacePending = "";
    render();
  }
}

async function submitWorkspaceResponse(form) {
  const attempt = state.activeAttempt;
  const stage = activityStageState(attempt).stage;
  if (!attempt || !stage || state.workspacePending) return;
  const data = new FormData(form);
  const response = String(data.get("response") || "").trim();
  const assistanceCost = Number(data.get("assistance_cost") || 0);
  const selectedSegments = data.getAll("citation_segment").map(String);
  const citations = selectedPacketCitations(state.activePacket, selectedSegments);
  const durationMS = Math.max(0, Math.min(14_400_000, Date.now() - state.workspaceStageStartedAt));
  state.workspacePending = "submit-stage";
  state.workspaceError = "";
  render();
  try {
    const isStudioIntervention = attempt.definition?.kind === "studio" && ["coach", "reflect"].includes(stage.kind);
    if (isStudioIntervention) {
      const result = await api.studioIntervention(learnerID, attempt.id, { message: response, duration_ms: durationMS });
      state.activeAttempt = result.attempt;
      state.activeDialogue = result.dialogue;
      state.studioGuidance = result.guidance;
      state.activePacket = await loadActivityPacket(state.activeAttempt);
      state.activityAttempts = [
        state.activeAttempt,
        ...state.activityAttempts.filter((item) => item.id !== state.activeAttempt.id),
      ];
      state.workspaceStageStartedAt = Date.now();
      return;
    }
    let artifactRevisionID = "";
    let dialogueID = "";
    if (stage.requires_artifact) {
      const current = currentArtifactRevision(state.activeArtifact);
      if (state.activeArtifact && current) {
        state.activeArtifact = await api.reviseArtifact(
          learnerID,
          state.activeArtifact.artifact.id,
          {
            parent_revision_id: current.id,
            stage_id: stage.id,
            body: response,
            citations,
          },
        );
      } else {
        state.activeArtifact = await api.createArtifact(learnerID, {
          attempt_id: attempt.id,
          kind: attempt.definition?.kind || "response",
          title: attempt.definition?.title || "Learning artifact",
          stage_id: stage.id,
          body: response,
          citations,
        });
      }
      artifactRevisionID = state.activeArtifact?.artifact?.current_revision_id || "";
    }
    if (stage.requires_dialogue) {
      if (!state.activeDialogue) {
        state.activeDialogue = await api.startDialogue(learnerID, {
          attempt_id: attempt.id,
          mode: "socratic",
        });
      }
      state.activeDialogue = await api.addDialogueTurn(learnerID, state.activeDialogue.id, {
        role: "learner",
        content: response,
        citations,
      });
      dialogueID = state.activeDialogue.id;
    }
    state.activeAttempt = await api.submitActivityStage(learnerID, attempt.id, {
      stage_id: stage.id,
      response: stage.requires_artifact ? "" : response,
      artifact_revision_id: artifactRevisionID,
      dialogue_id: dialogueID,
      assistance_cost: assistanceCost,
      duration_ms: durationMS,
    });
    if (attempt.definition?.kind === "studio" && stage.kind === "revise") {
      state.activeAssessment = await api.queueAssessment(learnerID, {
        attempt_id: attempt.id,
        artifact_revision_id: artifactRevisionID,
        kind: "blind",
      });
    }
    if (attempt.definition?.kind === "studio" && stage.kind === "transfer") {
      state.activeAssessment = await api.queueAssessment(learnerID, {
        attempt_id: attempt.id,
        artifact_revision_id: artifactRevisionID,
        kind: "transfer",
      });
    }
    if (attempt.definition?.kind === "reading" && stage.kind === "reflect") {
      state.activeAssessment = await api.queueAssessment(learnerID, {
        attempt_id: attempt.id,
        artifact_revision_id: artifactRevisionID,
        kind: "reading_after",
      });
    }
    if (attempt.definition?.kind === "reading" && stage.kind === "transfer") {
      state.activeAssessment = await api.queueAssessment(learnerID, {
        attempt_id: attempt.id,
        artifact_revision_id: artifactRevisionID,
        kind: "reading_delayed",
      });
    }
    if (activityStageState(state.activeAttempt).complete && state.activeAttempt.status !== "completed") {
      state.activeAttempt = await api.completeActivityAttempt(learnerID, attempt.id);
    }
    state.activePacket = await loadActivityPacket(state.activeAttempt);
    state.activeArtifact = activityArtifactForStage(state.activeAttempt, state.activeArtifact ? [state.activeArtifact] : []);
    state.activityAttempts = [
      state.activeAttempt,
      ...state.activityAttempts.filter((item) => item.id !== state.activeAttempt.id),
    ];
    state.workspaceStageStartedAt = Date.now();
  } catch (error) {
    state.workspaceError = errorMessage(error);
  } finally {
    state.workspacePending = "";
    render();
    requestAnimationFrame(() => root.querySelector("#workspace-response")?.focus());
  }
}

async function loadActivityPacket(attempt) {
  if (!attempt?.source_packet_id) return null;
  const access = await api.activitySourcePacket(learnerID, attempt.id);
  if (access?.available && access.packet) return access.packet;
  return {
    id: attempt.source_packet_id,
    closed_for_stage: true,
    closed_reason: access?.closed_reason || "Sources are unavailable during this stage.",
    segments: [],
  };
}

function captureReadingSelection(actionElement) {
  const segmentID = actionElement.dataset.segmentId || "";
  const form = actionElement.closest("[data-reading-annotation-form]");
  const source = root.querySelector(`[data-reading-segment-body][data-segment-id="${CSS.escape(segmentID)}"]`);
  if (!(form instanceof HTMLFormElement) || !(source instanceof HTMLElement)) return;
  const offsets = readingSelectionOffsets(source);
  const status = form.querySelector("[data-annotation-anchor]");
  if (!offsets) {
    if (status) status.textContent = "Select a phrase within this passage before anchoring the note.";
    return;
  }
  form.elements.namedItem("start_offset").value = String(offsets.startOffset);
  form.elements.namedItem("end_offset").value = String(offsets.endOffset);
  if (status) status.textContent = `Anchored selection: “${offsets.quote}”`;
  form.querySelector("textarea")?.focus();
}

async function submitReadingAnnotation(form) {
  const attempt = state.activeAttempt;
  if (!attempt || attempt.definition?.kind !== "reading" || state.workspacePending) return;
  const data = new FormData(form);
  const startOffset = Number(data.get("start_offset"));
  const endOffset = Number(data.get("end_offset"));
  const body = String(data.get("body") || "").trim();
  if (!Number.isInteger(startOffset) || !Number.isInteger(endOffset) || endOffset <= startOffset) {
    state.workspaceError = "Highlight source text and use the selection before adding an annotation.";
    render();
    return;
  }
  state.workspacePending = "add-annotation";
  state.workspaceError = "";
  render();
  try {
    const annotation = await api.addReadingAnnotation(learnerID, attempt.id, {
      segment_id: String(data.get("segment_id") || form.dataset.segmentId || ""),
      start_offset: startOffset,
      end_offset: endOffset,
      kind: String(data.get("kind") || "marginalia"),
      body,
    });
    state.activeAnnotations = [...state.activeAnnotations, annotation];
  } catch (error) {
    state.workspaceError = errorMessage(error);
  } finally {
    state.workspacePending = "";
    render();
  }
}

function assessmentForActivityStage(attempt, assessments) {
  const jobs = assessments || [];
  if (attempt?.definition?.kind !== "reading") return jobs[0] || null;
  const stageState = activityStageState(attempt);
  if (stageState.complete) {
    return jobs.find((job) => job.kind === "reading_delayed") || jobs.find((job) => job.kind === "reading_after") || null;
  }
  if (stageState.stage?.kind === "transfer") {
    return jobs.find((job) => job.kind === "reading_after") || null;
  }
  return null;
}

async function queueWorkspaceAssessment(kind = "blind") {
  const attempt = state.activeAttempt;
  const revision = currentArtifactRevision(state.activeArtifact);
  if (!attempt || !revision || state.workspacePending) return;
  state.workspacePending = "queue-assessment";
  state.workspaceError = "";
  render();
  try {
    state.activeAssessment = await api.queueAssessment(learnerID, {
      attempt_id: attempt.id,
      artifact_revision_id: revision.id,
      kind,
    });
  } catch (error) {
    state.workspaceError = errorMessage(error);
  } finally {
    state.workspacePending = "";
    render();
  }
}

async function refreshWorkspaceAssessment() {
  const attempt = state.activeAttempt;
  if (!attempt || state.workspacePending) return;
  state.workspacePending = "refresh-assessment";
  state.workspaceError = "";
  render();
  try {
    const response = await api.assessments(learnerID);
    state.activeAssessment = assessmentForActivityStage(
      attempt,
      (response?.assessments || []).filter((item) => item.attempt_id === attempt.id),
    );
  } catch (error) {
    state.workspaceError = errorMessage(error);
  } finally {
    state.workspacePending = "";
    render();
  }
}

async function advanceAssessedStage() {
  const attempt = state.activeAttempt;
  const stage = activityStageState(attempt).stage;
  const revision = currentArtifactRevision(state.activeArtifact);
  if (!attempt || stage?.kind !== "assess" || !revision || state.activeAssessment?.status !== "completed" || state.workspacePending) return;
  state.workspacePending = "submit-stage";
  state.workspaceError = "";
  render();
  try {
    state.activeAttempt = await api.submitActivityStage(learnerID, attempt.id, {
      stage_id: stage.id,
      artifact_revision_id: revision.id,
      assistance_cost: 0,
      duration_ms: Math.max(0, Math.min(14_400_000, Date.now() - state.workspaceStageStartedAt)),
    });
    state.activePacket = await loadActivityPacket(state.activeAttempt);
    state.activityAttempts = [
      state.activeAttempt,
      ...state.activityAttempts.filter((item) => item.id !== state.activeAttempt.id),
    ];
    state.workspaceStageStartedAt = Date.now();
  } catch (error) {
    state.workspaceError = errorMessage(error);
  } finally {
    state.workspacePending = "";
    render();
  }
}

async function saveLearningContract(form) {
  if (state.productPending) return;
  const data = new FormData(form);
  const weeklyMinutes = Number(data.get("weekly_minutes"));
  const sessionMinutes = Number(data.get("session_minutes"));
  const title = String(data.get("goal_title") || "").trim();
  const courseID = String(data.get("goal_course") || "").trim();
  const goals = [...(state.learningContract?.goals || [])];
  if ((title && !courseID) || (!title && courseID)) {
    state.productError = "A new goal needs both a title and a course.";
    render();
    return;
  }
  if (title && courseID) {
    goals.push({
      id: `goal-${Date.now()}`,
      title,
      course_ids: [courseID],
      target_capabilities: [],
      priority: Number(data.get("goal_priority") || 3),
    });
  }
  const payload = {
    weekly_minutes: weeklyMinutes,
    default_session_minutes: sessionMinutes,
    goals,
    preferred_modalities: commaSeparatedValues(data.get("modalities")),
    constraints: commaSeparatedValues(data.get("constraints")),
  };
  state.productPending = "contract";
  state.productError = "";
  render();
  try {
    state.learningContract = await api.updateLearningContract(learnerID, payload);
    state.profile = await api.learner(learnerID);
    await refreshProductSurfaces();
  } catch (error) {
    state.productError = errorMessage(error);
  } finally {
    state.productPending = "";
    render();
  }
}

function contractUpdatePayload(contract, goals) {
  return {
    weekly_minutes: Number(contract.weekly_minutes || 120),
    default_session_minutes: Number(contract.default_session_minutes || 20),
    goals,
    preferred_modalities: contract.preferred_modalities || [],
    constraints: contract.constraints || [],
  };
}

function commaSeparatedValues(value) {
  return String(value || "").split(",").map((item) => item.trim()).filter(Boolean);
}

async function submitPageReport(form) {
  const message = String(new FormData(form).get("message") || "").trim();
  const screen = currentScreen();
  const work = state.work;
  if (!message || !screen || !work || state.reportPending) {
    return;
  }
  state.reportDraft = message;
  state.reportPending = true;
  state.reportError = "";
  render();
  try {
    await api.reportPage(learnerID, state.activeCourse.id, {
      session_id: work.queue.session_id,
      queue_id: work.queue.id,
      node_id: work.item.node_id,
      knowledge_point_id: screen.knowledgePoint?.id || "",
      problem_id: screen.kind === "problem" ? (screen.problem?.id || "") : "",
      screen_index: state.screenIndex,
      page_kind: screen.kind,
      message,
    });
    state.reportSent = true;
  } catch (error) {
    state.reportError = errorMessage(error);
  } finally {
    state.reportPending = false;
    render();
  }
}

function closeReport() {
  state.reportOpen = false;
  state.reportDraft = "";
  state.reportPending = false;
  state.reportSent = false;
  state.reportError = "";
  render();
}

function handleAnswerInput(event) {
  const target = event.target;
  if (!(target instanceof HTMLInputElement || target instanceof HTMLTextAreaElement) || !target.matches("[data-answer-input]")) {
    return;
  }
  const screen = currentScreen();
  if (!screen || screen.kind !== "problem") {
    return;
  }
  const key = problemKey(screen);
  state.answers.set(key, target.value);
  writeStoredAnswer(browserStorage(), answerStorageScope(state.work), key, target.value);
  if (target instanceof HTMLInputElement) {
    root.querySelectorAll(".choice").forEach((choice) => choice.classList.remove("is-selected"));
    target.closest(".choice")?.classList.add("is-selected");
  }
  const next = root.querySelector("[data-action='next-screen']");
  if (next instanceof HTMLButtonElement && !state.pendingAction) {
    next.disabled = !target.value.trim();
  }
}

function showDashboard() {
  setCourseLocation("");
  state.view = "dashboard";
  state.tutorOpen = false;
  state.reportOpen = false;
  state.debugOpen = false;
  state.pendingAction = "";
  renderAndTop();
  refreshProfile();
  refreshProductSurfaces();
}

async function openKnowledgeMap() {
  state.view = "map";
  state.productPending = "map";
  state.productError = "";
  renderAndTop();
  try {
    state.knowledgeMap = await api.knowledgeMap(learnerID);
  } catch (error) {
    state.productError = errorMessage(error);
  } finally {
    state.productPending = "";
    render();
  }
}

async function openPlacementReport(courseID) {
  if (!courseID) return;
  state.view = "placement";
  state.placementReport = null;
  state.productPending = "placement";
  state.productError = "";
  renderAndTop();
  try {
    state.placementReport = await api.placementReport(learnerID, courseID);
  } catch (error) {
    state.productError = errorMessage(error);
  } finally {
    state.productPending = "";
    render();
  }
}

async function startTodayCandidate(candidateID) {
  if (!candidateID || state.productPending) return;
  const firstID = state.today?.items?.[0]?.id || "";
  const candidate = [...(state.today?.items || []), ...(state.today?.alternatives || [])]
    .find((item) => item.id === candidateID);
  if (!candidate) return;
  state.productPending = `today:${candidateID}`;
  state.productError = "";
  render();
  try {
    const result = await api.startToday(learnerID, {
      candidate_id: candidateID,
      plan_minutes: state.today?.requested_minutes || state.learningContract?.default_session_minutes || 20,
      override_reason: candidateID === firstID ? "" : "Learner selected a valid alternative from Today.",
    });
    state.productPending = "";
    await refreshProfile();
    if (result?.activity_attempt?.id || candidate.surface === "activity") {
      const attemptID = result?.activity_attempt?.id || candidate.attempt_id;
      if (result?.activity_attempt) {
        state.activityAttempts = [result.activity_attempt, ...state.activityAttempts.filter((item) => item.id !== result.activity_attempt.id)];
      }
      await openActivityAttempt(attemptID);
    } else {
      await openCourse(candidate.course_id);
    }
  } catch (error) {
    state.productError = errorMessage(error);
  } finally {
    state.productPending = "";
    render();
  }
}

async function removeLearningGoal(goalID) {
  if (!goalID || state.productPending || !state.learningContract) return;
  const contract = state.learningContract;
  state.productPending = "contract";
  state.productError = "";
  render();
  try {
    state.learningContract = await api.updateLearningContract(learnerID, contractUpdatePayload(contract, (contract.goals || []).filter((goal) => goal.id !== goalID)));
    await refreshProductSurfaces();
  } catch (error) {
    state.productError = errorMessage(error);
  } finally {
    state.productPending = "";
    render();
  }
}

async function openCourse(courseID) {
  const course = state.courses.find((candidate) => candidate.id === courseID);
  if (!course) {
    return;
  }
  setCourseLocation(course.id);
  state.activeCourse = course;
  state.view = "course";
  state.work = null;
  state.screens = [];
  state.courseFinished = false;
  state.courseError = "";
  state.tutorOpen = false;
  state.reportOpen = false;
  state.debugOpen = false;
  renderAndTop();
  await loadCourseWork(true);
}

async function startDiagnostic(courseID) {
  const course = state.courses.find((candidate) => candidate.id === courseID);
  if (!course || state.pendingAction) return;
  setCourseLocation(course.id);
  state.activeCourse = course;
  state.view = "course";
  state.work = null;
  state.screens = [];
  state.courseFinished = false;
  state.courseError = "";
  state.courseMessage = "Preparing your placement check…";
  state.pendingAction = "start-diagnostic";
  renderAndTop();
  try {
    await api.startDiagnostic(learnerID, courseID);
    state.profile = await api.learner(learnerID);
    setWork(await api.next(learnerID, courseID));
  } catch (error) {
    state.courseError = errorMessage(error);
  } finally {
    state.pendingAction = "";
    render();
  }
}

async function exitDiagnostic() {
  const course = state.activeCourse;
  if (!course || state.pendingAction) {
    return;
  }
  state.pendingAction = "cancel-diagnostic";
  render();
  try {
    state.profile = await api.cancelDiagnostic(learnerID, course.id);
    state.pendingAction = "";
    setCourseLocation("");
    state.view = "dashboard";
    state.activeCourse = null;
    state.work = null;
    state.screens = [];
    state.screenIndex = 0;
    state.courseMessage = "";
    state.courseError = "";
    state.courseFinished = false;
    state.tutorOpen = false;
    state.reportOpen = false;
    state.debugOpen = false;
    renderAndTop();
  } catch (error) {
    state.pendingAction = "";
    state.courseError = errorMessage(error);
    render();
  }
}

async function loadCourseWork(allowGeneration) {
  const course = state.activeCourse;
  if (!course || state.pendingAction) {
    return;
  }
  state.pendingAction = "load-course";
  state.courseError = "";
  state.courseFinished = false;
  state.work = null;
  state.screens = [];
  state.courseMessage = "Finding your place…";
  render();

  try {
    let work;
    try {
      work = await api.next(learnerID, course.id);
    } catch (error) {
      if (!allowGeneration || !isUnavailableQueue(error)) {
        throw error;
      }
      const progress = courseProgress(course, state.profile);
      if (progress.total > 0 && progress.mastered === progress.total) {
        state.courseFinished = true;
        state.courseMessage = "";
        return;
      }
      state.courseMessage = "Preparing your next lesson…";
      render();
      await api.generateQueue(learnerID, course.id);
      work = await api.next(learnerID, course.id);
    }
    setWork(work);
  } catch (error) {
    state.courseError = errorMessage(error);
  } finally {
    state.pendingAction = "";
    render();
  }
}

function setWork(work) {
  state.work = work;
  state.screens = buildWorkScreens(work?.node, { retrievalOnly: work?.item?.type !== "lesson" || Boolean(work?.lesson_bet) });
  state.screenIndex = state.screens.length
    ? clamp(Number(work?.position?.screen_index || 0), 0, state.screens.length - 1)
    : 0;
  const problemKeys = new Set(
    state.screens
      .filter((screen) => screen.kind === "problem")
      .map(problemKey),
  );
  state.answers = new Map(
    [...readStoredAnswers(browserStorage(), answerStorageScope(work))]
      .filter(([key]) => problemKeys.has(key)),
  );
  state.evaluations = new Map();
  state.courseFinished = false;
  state.courseError = "";
  state.reportOpen = false;
  state.debugOpen = false;
  state.lookedUp = false;
  state.referenceOpen = false;
  state.betNotice = "";
  state.betNoticeTitle = "";
  state.screenStartedAt = Date.now();
}

async function startLessonBet() {
  const work = state.work;
  const screen = currentScreen();
  if (!work?.can_bet || work.lesson_bet || !screen || screen.kind === "problem" || state.pendingAction) {
    return;
  }
  state.pendingAction = "start-lesson-bet";
  state.betNotice = "";
  state.betNoticeTitle = "";
  render();
  try {
    const betWork = await api.startLessonBet(learnerID, state.activeCourse.id, {
      session_id: work.queue.session_id,
      queue_id: work.queue.id,
      node_id: work.item.node_id,
      screen_index: state.screenIndex,
    });
    setWork(betWork);
    window.scrollTo({ top: 0, behavior: "smooth" });
  } catch (error) {
    state.betNotice = errorMessage(error);
    state.betNoticeTitle = "Could not place the bet.";
  } finally {
    state.pendingAction = "";
    render();
  }
}

async function moveToScreen(nextIndex) {
  if (!state.work || state.pendingAction || nextIndex < 0 || nextIndex >= state.screens.length) {
    return;
  }
  if (state.work.lesson_bet) {
    state.screenIndex = nextIndex;
    state.screenStartedAt = Date.now();
    state.reportOpen = false;
    state.debugOpen = false;
    state.tutorOpen = false;
    window.scrollTo({ top: 0, behavior: "smooth" });
    render();
    return;
  }
  state.pendingAction = "save-progress";
  render();
  try {
    await api.progress(learnerID, state.activeCourse.id, {
      session_id: state.work.queue.session_id,
      queue_id: state.work.queue.id,
      node_id: state.work.item.node_id,
      screen_index: nextIndex,
    });
    state.screenIndex = nextIndex;
    state.screenStartedAt = Date.now();
    state.reportOpen = false;
    state.debugOpen = false;
    if (currentScreen()?.kind === "problem") {
      state.tutorOpen = false;
    }
    window.scrollTo({ top: 0, behavior: "smooth" });
  } catch (error) {
    state.courseError = errorMessage(error);
  } finally {
    state.pendingAction = "";
    render();
  }
}

async function handleNextScreen() {
  const screen = currentScreen();
  if (!screen || !state.work || state.pendingAction) {
    return;
  }

  if (screen.kind === "problem") {
    const completed = problemIsCompleted(
      state.work.position,
      screen.knowledgePoint.id,
      screen.problem.id,
    );
    if (!completed) {
      await submitCurrentAnswer(screen);
      return;
    }
  }

  if (state.screenIndex === state.screens.length - 1) {
    await finishCurrentWork();
    return;
  }
  await moveToScreen(state.screenIndex + 1);
}

async function submitCurrentAnswer(screen) {
  const answer = (state.answers.get(problemKey(screen)) || "").trim();
  if (!answer || state.pendingAction) {
    return;
  }
  state.pendingAction = "submit-answer";
  render();
  try {
    const work = state.work;
    const evaluation = await api.answer(learnerID, state.activeCourse.id, {
      session_id: work.queue.session_id,
      queue_id: work.queue.id,
      node_id: work.item.node_id,
      knowledge_point_id: screen.knowledgePoint.id,
      problem_id: screen.problem.id,
      answer,
      duration_ms: Math.max(1, Date.now() - state.screenStartedAt),
    });
    work.can_bet = false;
    state.evaluations.set(problemKey(screen), evaluation);
    if (evaluation?.satisfactory) {
      markProblemCompleted(work, screen);
    } else if (evaluation?.lesson_bet_failed) {
      const feedback = evaluation.feedback || "The check found something worth reviewing before you move on.";
      const restoredWork = await api.next(learnerID, state.activeCourse.id);
      setWork(restoredWork);
      state.betNotice = `${feedback} Continue from the page you saved.`;
      state.betNoticeTitle = "Back to your place.";
      window.scrollTo({ top: 0, behavior: "smooth" });
    }
  } catch (error) {
    state.evaluations.set(problemKey(screen), {
      satisfactory: false,
      feedback: errorMessage(error),
    });
  } finally {
    state.screenStartedAt = Date.now();
    state.pendingAction = "";
    render();
  }
}

async function debugSkipCurrentProblem() {
  const screen = currentScreen();
  const work = state.work;
  if (!state.debugEnabled || !work || screen?.kind !== "problem" || state.pendingAction) {
    return;
  }
  state.pendingAction = "debug-skip-problem";
  render();
  try {
    const evaluation = await api.debugSkipProblem(learnerID, state.activeCourse.id, {
      session_id: work.queue.session_id,
      queue_id: work.queue.id,
      node_id: work.item.node_id,
      knowledge_point_id: screen.knowledgePoint.id,
      problem_id: screen.problem.id,
    });
    work.can_bet = false;
    state.evaluations.set(problemKey(screen), evaluation);
    markProblemCompleted(work, screen);
    state.pendingAction = "";
    if (state.screenIndex === state.screens.length - 1) {
      await finishCurrentWork();
    } else {
      await moveToScreen(state.screenIndex + 1);
    }
  } catch (error) {
    state.evaluations.set(problemKey(screen), {
      satisfactory: false,
      feedback: errorMessage(error),
    });
  } finally {
    if (state.pendingAction === "debug-skip-problem") {
      state.pendingAction = "";
    }
    render();
  }
}

function markProblemCompleted(work, screen) {
  if (problemIsCompleted(work.position, screen.knowledgePoint.id, screen.problem.id)) {
    return;
  }
  if (!Array.isArray(work.position.completed_problems)) {
    work.position.completed_problems = [];
  }
  work.position.completed_problems.push({
    knowledge_point_id: screen.knowledgePoint.id,
    problem_id: screen.problem.id,
  });
}

async function finishCurrentWork() {
  const work = state.work;
  if (!work || state.pendingAction) {
    return;
  }
  state.pendingAction = "finish-work";
  render();
  try {
    const total = state.screens.filter((screen) => screen.kind === "problem").length;
    const correct = state.screens.filter((screen) =>
      screen.kind === "problem" &&
      problemIsCompleted(work.position, screen.knowledgePoint.id, screen.problem.id),
    ).length;
    state.profile = await api.finish(learnerID, state.activeCourse.id, {
      session_id: work.queue.session_id,
      item: work.item,
      correct,
      total,
    });
    clearStoredAnswers(browserStorage(), answerStorageScope(work));

    try {
      state.debrief = await api.debrief(learnerID, work.queue.session_id);
    } catch {
      state.debrief = null;
    }

    try {
      const nextWork = await api.next(learnerID, state.activeCourse.id);
      setWork(nextWork);
      window.scrollTo({ top: 0, behavior: "smooth" });
    } catch (error) {
      if (!isUnavailableQueue(error)) {
        throw error;
      }
      state.work = null;
      state.screens = [];
      state.courseFinished = true;
    }
    if (state.debrief) {
      state.view = "debrief";
      window.scrollTo({ top: 0, behavior: "smooth" });
    }
    refreshProductSurfaces();
  } catch (error) {
    state.courseError = errorMessage(error);
  } finally {
    state.pendingAction = "";
    render();
  }
}

async function refreshProfile() {
  try {
    state.profile = await api.learner(learnerID);
    if (state.view === "dashboard" || state.view === "profile" || state.view === "courses") {
      render();
    }
  } catch {
    // The current screen remains usable; foreground actions surface their errors.
  }
}

async function refreshProductSurfaces() {
  try {
    const [today, weeklyOutlook, learningContract, readingRecommendations] = await Promise.all([
      api.today(learnerID),
      api.weeklyOutlook(learnerID),
      api.learningContract(learnerID),
      api.readingRecommendations(learnerID),
    ]);
    state.today = today;
    state.weeklyOutlook = weeklyOutlook;
    state.learningContract = learningContract;
    state.readingRecommendations = readingRecommendations;
    if (["dashboard", "profile", "plan", "debrief"].includes(state.view)) {
      render();
    }
  } catch {
    // Foreground product actions surface errors; a stale summary remains safe.
  }
}

function recentCourses() {
  const queues = state.profile?.queues || {};
  return Object.entries(queues)
    .map(([courseID, queue]) => ({
      course: state.courses.find((course) => course.id === courseID),
      queue,
    }))
    .filter((entry) => entry.course)
    .sort((left, right) => Date.parse(right.queue?.created_at || "") - Date.parse(left.queue?.created_at || ""));
}

function tutorMessages(context) {
  if (!state.tutorMessages.has(context)) {
    const text = context === "general"
      ? "Ask me about the available courses, your learning path, or a concept you want to understand."
      : "What would you like clarified on this lesson page? I can explain the idea or give another small example.";
    state.tutorMessages.set(context, [{ role: "tutor", text }]);
  }
  return state.tutorMessages.get(context);
}

function courseTutorContext() {
  return state.work ? `course:${state.activeCourse?.id}:${state.work.item?.node_id}` : "course";
}

function currentScreen() {
  return state.screens[state.screenIndex] || null;
}

function problemKey(screen) {
  return `${screen.knowledgePoint.id}:${screen.problem.id}`;
}

function answerStorageScope(work) {
  return {
    learnerID,
    courseID: state.activeCourse?.id || "",
    sessionID: work?.queue?.session_id || "",
    queueID: work?.queue?.id || "",
    nodeID: work?.item?.node_id || "",
    itemType: work?.item?.type || "",
    remediationID: work?.item?.remediation_id || "",
  };
}

function browserStorage() {
  try {
    return window.localStorage;
  } catch {
    return null;
  }
}

function isUnavailableQueue(error) {
  const message = errorMessage(error).toLowerCase();
  return message.includes("no queue") || message.includes("no actionable remaining items");
}

function errorMessage(error) {
  if (error instanceof APIError || error instanceof Error) {
    return error.message;
  }
  return "An unexpected error occurred.";
}

function resolveLearnerID() {
  const queryValue = new URLSearchParams(window.location.search).get("learner");
  let stored = "";
  try {
    stored = window.localStorage.getItem("aristutor.learner-id") || "";
  } catch {
    // Storage may be disabled; the stable fallback below is enough.
  }
  const raw = queryValue || stored || "learner";
  const normalized = raw.trim().replace(/[^a-zA-Z0-9._-]+/g, "-").replace(/^-+|-+$/g, "").slice(0, 80) || "learner";
  try {
    window.localStorage.setItem("aristutor.learner-id", normalized);
  } catch {
    // See above.
  }
  return normalized;
}

function setCourseLocation(courseID) {
  const href = learnerCourseURL(window.location.href, learnerID, courseID);
  window.history.replaceState(null, "", href);
}

function renderAndTop() {
  render();
  window.scrollTo({ top: 0, behavior: "auto" });
}

function emptyProfile() {
  return { learner_id: learnerID, mastery: {}, capability_mastery: {}, reviews: {}, queues: {}, remediations: {}, rewards: {}, metadata: {} };
}

function experiencePoints(profile) {
  const value = Number(profile?.rewards?.experience_points);
  return Number.isFinite(value) && value > 0 ? Math.floor(value) : 0;
}

function renderProse(value) {
  const rendered = renderRichText(value);
  if (!rendered) {
    return "<p>There is no text on this page yet.</p>";
  }
  return rendered;
}

function escapeHTML(value) {
  return String(value ?? "")
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#039;");
}

function escapeAttribute(value) {
  return escapeHTML(value);
}

function capitalize(value) {
  const text = String(value || "");
  return text ? text.charAt(0).toUpperCase() + text.slice(1) : "";
}

function safeID(value) {
  return String(value).replace(/[^a-zA-Z0-9_-]/g, "-");
}

function roman(value) {
  const numerals = ["I", "II", "III", "IV", "V", "VI", "VII", "VIII", "IX", "X"];
  return numerals[value - 1] || String(value);
}
