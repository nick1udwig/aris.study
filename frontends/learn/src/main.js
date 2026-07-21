import { APIError, api, courseMediaURL } from "./api.js";
import { renderAppHeader } from "./app-chrome.js";
import { createAppState } from "./app-state.js";
import { hashPasswordForLogin } from "./auth.js";
import {
  clearStoredAnswers,
  readStoredAnswers,
  writeStoredAnswer,
} from "./answer-storage.js";
import {
  clearStoredDraft,
  readStoredDraft,
  writeStoredDraft,
} from "./draft-storage.js";
import {
  graphViewerCourseURL,
  learnerCourseURL,
  requestedCourseID,
} from "./dev-navigation.js";
import {
  buildWorkScreens,
  clamp,
  containImageSize,
  courseProgress,
  dueReviewCount,
  imageZoomLayout,
  mediaReferencesForScreen,
  nextPendingRecoveryReview,
  nodeReadyToLayer,
  pinchImageZoom,
  previousScreenIndex,
  problemIsCompleted,
  queueItemIsFinished,
  readyCapabilityCount,
} from "./model.js";
import {
  ONBOARDING_STEP_COUNT,
  onboardingRequired,
  renderOnboarding,
  requestedCourseValues,
} from "./onboarding.js";
import { renderInlineRichText, renderRichText } from "./rich-text.js";
import { renderActivityLibrary, renderActivityWorkspace, readingSelectionOffsets, toggleReadingHighlight } from "./activity-workspace.js";
import {
  activityArtifactForStage,
  activityStageState,
  currentArtifactRevision,
  horizontalSwipeDirection,
  readingCitationOptions,
  readingCitationSelectionKeys,
  readingPageState,
  selectedPacketCitations,
  selectedReadingCitations,
} from "./workspace-model.js";

const root = document.querySelector("#app");
if (!(root instanceof HTMLDivElement)) {
  throw new Error("#app was not found");
}

let learnerID = "";
let lessonBetTipStorageKey = "";
const menuNavigationViews = new Set(["dashboard", "courses", "profile", "tutor", "map", "plan", "placement", "debrief", "activities"]);
const imageZoomSteps = [1, 1.35, 1.8, 2.5, 3.25, 4];
const minimumImageZoom = imageZoomSteps[0];
const maximumImageZoom = imageZoomSteps.at(-1);
let renderRevision = 0;
const state = createAppState();

root.addEventListener("click", handleClick);
root.addEventListener("submit", handleSubmit);
root.addEventListener("keydown", handleTutorComposerKeyDown);
root.addEventListener("input", handleAnswerInput);
root.addEventListener("change", handleAnswerInput);
root.addEventListener("pointerdown", handleImagePointerDown);
root.addEventListener("pointermove", handleImagePointerMove);
root.addEventListener("pointerup", handleImagePointerEnd);
root.addEventListener("pointercancel", handleImagePointerCancel);
root.addEventListener("pointerdown", handleMobileNavPointerDown);
root.addEventListener("pointermove", handleMobileNavPointerMove);
root.addEventListener("pointerup", handleMobileNavPointerEnd);
root.addEventListener("pointercancel", handleMobileNavPointerCancel);
root.addEventListener("pointerdown", handleReadingPointerDown);
root.addEventListener("pointermove", handleReadingPointerMove);
root.addEventListener("pointerup", handleReadingPointerEnd);
root.addEventListener("pointercancel", handleReadingPointerCancel);
root.addEventListener("keyup", handleReadingSelectionKeyUp);
root.addEventListener("focusin", handleMobileTutorFocus);
document.addEventListener("selectionchange", handleReadingSelectionChange);
document.addEventListener("keydown", (event) => {
  if (state.chrome.imageViewer && event.key === "Escape") {
    event.preventDefault();
    closeImageViewer();
    return;
  }
  if (event.key !== "Escape") {
    return;
  }
  if (state.chrome.mobileNavOpen) {
    void closeMobileNav();
  } else if (state.reading.annotationComposer) {
    closeReadingAnnotationComposer();
  } else if (state.reading.stageResponseOpen) {
    closeReadingStageResponse();
  } else if (state.reading.responseOpen) {
    state.reading.responseOpen = false;
    render();
  } else if (state.debug.open) {
    closeDebug();
  } else if (state.report.open && !state.report.pending) {
    closeReport();
  } else if (state.tutor.open) {
    state.tutor.open = false;
    render();
  }
});

synchronizeVisualViewport();
window.addEventListener("resize", synchronizeVisualViewport);
window.visualViewport?.addEventListener("resize", synchronizeVisualViewport);
window.visualViewport?.addEventListener("scroll", synchronizeVisualViewport);
window.addEventListener("aris-study:session-expired", handleSessionExpired, { once: true });

bootstrap();

async function bootstrap() {
  render();
  try {
    const session = await api.session();
    useAuthenticatedSession(session);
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
    state.product.courses = Array.isArray(courses) ? courses : [];
    state.product.profile = profile;
    if (onboardingIsOpen()) state.route.view = "courses";
    state.debug.enabled = Boolean(runtimeConfig?.debug_ui);
    state.debug.graphViewerURL = typeof runtimeConfig?.graph_viewer_url === "string"
      ? runtimeConfig.graph_viewer_url.trim()
      : "";
    state.product.today = today;
    state.product.weeklyOutlook = weeklyOutlook;
    state.product.learningContract = learningContract;
    state.product.activities = Array.isArray(activities?.activities) ? activities.activities : [];
    state.product.activityAttempts = Array.isArray(attempts?.attempts) ? attempts.attempts : [];
    state.product.works = Array.isArray(works?.works) ? works.works : [];
    state.product.readingGuides = Array.isArray(readingGuides?.reading_guides) ? readingGuides.reading_guides : [];
    state.product.readingRecommendations = readingRecommendations;
  } catch (error) {
    if (error instanceof APIError && error.status === 401 && !state.auth.authenticated) {
      state.auth.loginError = "";
    } else {
      state.auth.loadError = errorMessage(error);
    }
  } finally {
    state.auth.checked = true;
    state.auth.loading = false;
    render();
  }
  if (state.auth.authenticated && !state.auth.loadError && !onboardingIsOpen()) {
    const courseID = requestedCourseID(window.location.search);
    if (state.product.courses.some((course) => course.id === courseID)) {
      await openCourse(courseID);
    }
  }
}

function render() {
  captureVisibleDrafts();
  const revision = ++renderRevision;
  const onboardingOpen = onboardingIsOpen();
  document.body.classList.toggle("onboarding-open", onboardingOpen);
  const priorLessonScroller = root.querySelector(".course-stage");
  if (!state.course.resetLessonScroll && priorLessonScroller instanceof HTMLElement) {
    state.course.lessonScrollTop = priorLessonScroller.scrollTop;
  } else if (state.course.resetLessonScroll) {
    state.course.lessonScrollTop = 0;
  }

  if (state.auth.loading) {
    root.innerHTML = renderBootPage();
    state.course.resetLessonScroll = false;
    return;
  }
  if (state.auth.loadError) {
    root.innerHTML = renderLoadError();
    state.course.resetLessonScroll = false;
    return;
  }
  if (state.auth.checked && !state.auth.authenticated) {
    root.innerHTML = renderLoginPage();
    state.course.resetLessonScroll = false;
    return;
  }

  synchronizeReadingUIStage();

  let pageHTML = "";
  switch (state.route.view) {
    case "courses":
      pageHTML = renderCoursesPage();
      break;
    case "profile":
      pageHTML = renderProfilePage();
      break;
    case "tutor":
      pageHTML = renderTutorPage();
      break;
    case "map":
      pageHTML = renderKnowledgeMapPage();
      break;
    case "plan":
      pageHTML = renderLearningPlanPage();
      break;
    case "placement":
      pageHTML = renderPlacementReportPage();
      break;
    case "debrief":
      pageHTML = renderDebriefPage();
      break;
    case "activities":
      pageHTML = renderActivityLibrary({
        activities: state.product.activities,
        attempts: state.product.activityAttempts,
        works: state.product.works,
        readingRecommendations: state.product.readingRecommendations,
        pending: state.workspace.pending,
        error: state.workspace.error,
        showAppNavigation: false,
      });
      break;
    case "activity":
      pageHTML = renderActivityWorkspace({
        attempt: state.workspace.attempt,
        packet: state.workspace.packet,
        artifact: state.workspace.artifact,
        assessment: state.workspace.assessment,
        guidance: state.workspace.guidance,
        guide: state.product.readingGuides.find((guide) => guide.activity_id === state.workspace.attempt?.activity_id && guide.activity_version === state.workspace.attempt?.activity_version),
        annotations: state.workspace.annotations,
        pending: state.workspace.pending,
        error: state.workspace.error,
        readingPageIndex: state.reading.pageIndex,
        readingPromptPosition: state.reading.promptPosition,
        readingPromptCollapsed: state.reading.promptCollapsed,
        readingAnnotationComposer: state.reading.annotationComposer,
        readingResponseOpen: state.reading.responseOpen,
        readingStageResponseOpen: state.reading.stageResponseOpen,
        readingStageResponseDraft: state.reading.stageResponseDraft,
        workspaceResponseDraft: state.workspace.responseDraft,
        readingStageFeedback: state.reading.stageFeedback,
        readingStageResponseAnimate: state.reading.stageResponseAnimate,
        readingVisibleHighlightIDs: [...state.reading.visibleHighlightIDs],
        showAppNavigation: false,
      });
      break;
    case "enroll":
      pageHTML = renderEnrollmentPage();
      break;
    case "course":
      pageHTML = renderCoursePage();
      break;
    default:
      pageHTML = renderDashboard();
  }

  root.innerHTML = `${renderAppChrome()}<div class="app-content" ${state.chrome.mobileNavOpen || state.tutor.open || onboardingOpen ? "inert" : ""}>${pageHTML}</div>${state.tutor.open ? renderTutorOverlay() : ""}${onboardingOpen ? renderOnboarding({
    step: state.onboarding.step,
    courses: state.product.courses,
    draft: state.onboarding.draft,
    pending: state.onboarding.pending,
    error: state.onboarding.error,
  }) : ""}`;

  const lessonScrollTop = state.course.lessonScrollTop;
  const restoreLessonScroll = () => {
    if (revision !== renderRevision) return;
    const scroller = root.querySelector(".course-stage");
    if (scroller instanceof HTMLElement) {
      scroller.scrollTop = lessonScrollTop;
    }
  };
  restoreLessonScroll();
  state.course.resetLessonScroll = false;

  requestAnimationFrame(() => {
    restoreLessonScroll();
    const messages = root.querySelectorAll(".tutor-messages");
    messages.forEach((element) => {
      element.scrollTop = element.scrollHeight;
    });
    if (state.chrome.imageViewer) {
      initializeImageViewer();
    }
    if (state.reading.selectionDraft) {
      updateReadingSelectionAction();
    }
    if (onboardingOpen) {
      positionOnboardingSpotlight();
      root.querySelector("[data-onboarding-dialog]")?.focus({ preventScroll: true });
    }
  });
}

function positionOnboardingSpotlight() {
  const spotlight = root.querySelector("[data-onboarding-spotlight]");
  if (!(spotlight instanceof HTMLElement)) return;
  const target = state.onboarding.step === 0
    ? visibleElement(".section-heading h1")
    : state.onboarding.step === 1
      ? visibleElement(".app-tutor-control")
      : null;
  if (!(target instanceof HTMLElement)) return;

  const rect = target.getBoundingClientRect();
  const viewport = window.visualViewport;
  const viewportLeft = Number(viewport?.offsetLeft || 0);
  const viewportTop = Number(viewport?.offsetTop || 0);
  const viewportWidth = Number(viewport?.width || window.innerWidth);
  const viewportHeight = Number(viewport?.height || window.innerHeight);
  const padding = state.onboarding.step === 0 ? 12 : 8;
  const left = Math.max(viewportLeft + 6, rect.left - padding);
  const top = Math.max(viewportTop + 6, rect.top - padding);
  const right = Math.min(viewportLeft + viewportWidth - 6, rect.right + padding);
  const bottom = Math.min(viewportTop + viewportHeight - 6, rect.bottom + padding);
  spotlight.style.left = `${Math.round(left)}px`;
  spotlight.style.top = `${Math.round(top)}px`;
  spotlight.style.width = `${Math.max(44, Math.round(right - left))}px`;
  spotlight.style.height = `${Math.max(44, Math.round(bottom - top))}px`;
  spotlight.classList.add("is-positioned");
}

function onboardingIsOpen() {
  return state.onboarding.eligible && onboardingRequired(state.product.profile);
}

function useAuthenticatedSession(session) {
  const authenticatedLearnerID = String(session?.learner_id || "").trim();
  if (!authenticatedLearnerID) {
    throw new Error("The authenticated session has no learner identity.");
  }
  learnerID = authenticatedLearnerID;
  // Updated servers always send this flag. Treat its absence as eligible so
  // local mocks and rolling deployments still fall back to the profile state.
  state.onboarding.eligible = session?.onboarding_required !== false;
  lessonBetTipStorageKey = `aris.study.${learnerID}.lesson-bet-tip-dismissed`;
  state.course.betTipVisible = !readBooleanPreference(lessonBetTipStorageKey);
  state.auth.authenticated = true;
  state.auth.sessionExpired = false;
}

function handleSessionExpired() {
  captureVisibleDrafts();
  state.requests.course.invalidate();
  state.requests.workspace.invalidate();
  state.auth.sessionExpired = true;
  state.auth.authenticated = false;
  state.auth.checked = true;
  state.auth.loading = false;
  state.auth.loginPending = false;
  state.auth.loginError = "";
  state.course.pendingAction = "";
  state.workspace.pending = "";
  state.product.pending = "";
  state.tutor.pending.clear();
  render();
  requestAnimationFrame(() => root.querySelector("#login-password")?.focus());
}

function synchronizeVisualViewport() {
  const viewport = window.visualViewport;
  const height = Math.max(1, Math.round(Number(viewport?.height || window.innerHeight)));
  const offsetTop = Math.max(0, Math.round(Number(viewport?.offsetTop || 0)));
  document.documentElement.style.setProperty("--app-visual-height", `${height}px`);
  document.documentElement.style.setProperty("--app-visual-offset-top", `${offsetTop}px`);
  if (onboardingIsOpen()) requestAnimationFrame(positionOnboardingSpotlight);
  if (state.route.view === "activity" && state.workspace.attempt?.definition?.kind === "reading") {
    requestAnimationFrame(clampReadingPromptToViewport);
  }
}

function handleMobileTutorFocus(event) {
  const target = event.target;
  if (!(target instanceof HTMLTextAreaElement) || !target.closest(".tutor-chat-page")) return;
  window.setTimeout(() => {
    synchronizeVisualViewport();
    const messages = root.querySelector(".tutor-chat-page .tutor-messages");
    if (messages instanceof HTMLElement) messages.scrollTop = messages.scrollHeight;
  }, 60);
}

function handleTutorComposerKeyDown(event) {
  const target = event.target;
  if (
    event.key !== "Enter" ||
    event.shiftKey ||
    event.isComposing ||
    !(target instanceof HTMLTextAreaElement) ||
    !target.closest("[data-tutor-form]") ||
    !window.matchMedia("(min-width: 721px)").matches
  ) {
    return;
  }
  const form = target.closest("[data-tutor-form]");
  if (!(form instanceof HTMLFormElement) || target.disabled) return;
  event.preventDefault();
  form.requestSubmit();
}

function renderBootPage() {
  return `
    <main class="boot-page" aria-busy="true">
      <div class="book-mark" aria-hidden="true">A</div>
      <p class="kicker">aris.study</p>
      <h1>Opening your book…</h1>
      <div class="ink-loader" aria-hidden="true"><span></span><span></span><span></span></div>
    </main>
  `;
}

function renderLoginPage() {
  return `
    <main class="login-page">
      <section class="login-card" aria-labelledby="login-title">
        <div class="book-mark" aria-hidden="true">A</div>
        <p class="kicker">aris.study</p>
        <h1 id="login-title">Open your learning desk.</h1>
        <p class="lede">Sign in with the account your administrator created for you.</p>
        ${state.auth.sessionExpired ? `<p class="login-error" role="status">Your session expired. Sign in again to continue. Drafts from this device have been preserved.</p>` : ""}
        <form class="login-form" data-login-form>
          <label for="login-username">Username</label>
          <input id="login-username" name="username" type="text" autocomplete="username" autocapitalize="none" spellcheck="false" maxlength="80" value="${escapeAttribute(state.auth.loginUsername)}" required autofocus>
          <label for="login-password">Password</label>
          <input id="login-password" name="password" type="password" autocomplete="current-password" required>
          ${state.auth.loginError ? `<p class="login-error" role="alert">${escapeHTML(state.auth.loginError)}</p>` : ""}
          <button class="button primary-button login-button" type="submit" ${state.auth.loginPending ? "disabled" : ""}>${state.auth.loginPending ? "Signing in…" : "Sign in"}</button>
        </form>
      </section>
    </main>
  `;
}

function renderLoadError() {
  return `
    <main class="boot-page error-page">
      <div class="book-mark" aria-hidden="true">!</div>
      <p class="kicker">The book would not open</p>
      <h1>aris.study is out of reach.</h1>
      <p class="lede">${escapeHTML(state.auth.loadError)}</p>
      <p class="fine-print">Start the backend with <code>aris-study serve</code>, then try again.</p>
      <button class="button primary-button" data-action="reload" type="button">Try again</button>
    </main>
  `;
}

function renderDashboard() {
  const recent = recentCourses();
  const profile = state.product.profile || emptyProfile();
  const totalReady = readyCapabilityCount(profile);
  const due = dueReviewCount(profile);
  const active = recent.length;
  const xp = experiencePoints(profile);

  return `
    <div class="site-shell dashboard-shell">
      <main class="dashboard-main">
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
              <span class="quiet-count">${state.product.courses.length} available</span>
            </div>
            <div class="pane-body">
              <p class="pane-copy">Browse the library and begin at the edge of what you already know.</p>
              <div class="catalog-preview">
                ${state.product.courses.slice(0, 3).map((course) => `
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
                ${renderStat(String(totalReady), "capabilities ready")}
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

function mobileNavigationEnabled() {
  return appHeaderNavigation().kind === "menu";
}

function renderAppChrome() {
  const profile = state.product.profile || emptyProfile();
  const xp = experiencePoints(profile);
  const navigation = appHeaderNavigation();
  const obscured = state.tutor.open || state.report.open || state.debug.open || state.chrome.imageViewer || state.reading.annotationComposer || state.reading.stageResponseOpen;
  return `<div class="mobile-app-navigation ${state.chrome.mobileNavOpen ? "mobile-nav-is-open" : ""} ${state.chrome.mobileNavClosing ? "mobile-nav-is-closing" : ""} ${obscured ? "app-chrome-is-obscured" : ""}" ${onboardingIsOpen() ? "inert" : ""}>
    ${renderMobileDashboardNav(recentCourses())}
    ${navigation.kind === "menu" ? `<span class="mobile-edge-swipe-zone" data-mobile-edge-swipe aria-hidden="true"></span>` : ""}
    <div>${renderAppHeader({
      navigation,
      navigationOpen: state.chrome.mobileNavOpen,
      xp,
      xpAction: state.route.view === "course" && state.course.active ? "course-progress" : "profile",
      tutorAction: headerTutorAction(),
      tutorLabel: headerTutorLabel(),
      tutorDisabled: headerTutorDisabled(),
      courseActions: state.route.view === "course" ? renderCourseHeaderActions() : "",
    })}</div>
    ${state.product.searchOpen ? `<div class="mobile-floating-search">${renderCatalogSearch("mobile-catalog")}</div>` : ""}
  </div>`;
}

function appHeaderNavigation() {
  if (state.route.view === "course") {
    const placementActive = state.course.work?.item?.type === "diagnostic"
      || state.product.profile?.diagnostics?.[state.course.active?.id]?.status === "active"
      || state.course.pendingAction === "start-diagnostic";
    return {
      kind: "back",
      action: placementActive ? "exit-diagnostic" : "dashboard",
      label: placementActive ? "Exit placement and return to Today" : "Back to Today",
    };
  }
  if (state.route.view === "activity") return { kind: "back", action: "activities", label: "Back to workspaces" };
  if (state.route.view === "enroll") return { kind: "back", action: "courses", label: "Back to courses" };
  if (state.route.view === "map" && state.route.progressCourseID) return { kind: "back", action: "return-to-course", label: "Back to course" };
  if (menuNavigationViews.has(state.route.view)) return { kind: "menu", action: "toggle-mobile-nav", label: state.chrome.mobileNavOpen ? "Close navigation" : "Open navigation" };
  return { kind: "back", action: "dashboard", label: "Back to Today" };
}

function courseTutorAvailable() {
  const screen = currentScreen();
  return state.route.view === "course" && Boolean(screen) && screen.kind !== "problem" && !state.course.pendingAction;
}

function readingTutorAvailable() {
  if (state.route.view !== "activity" || state.workspace.attempt?.definition?.kind !== "reading" || state.workspace.pending) return false;
  const stageState = activityStageState(state.workspace.attempt);
  const stage = stageState.stage;
  return !stageState.terminal && Boolean(stage) && !stage.independent && !stage.closed_book
    && ["orient", "attempt"].includes(stage.kind)
    && !state.reading.annotationComposer && !state.reading.stageResponseOpen;
}

function contextualTutorAvailable() {
  return courseTutorAvailable() || readingTutorAvailable();
}

function headerTutorAction() {
  if (contextualTutorAvailable()) return "open-tutor";
  if (state.route.view === "enroll" || state.route.view === "tutor") return "focus-page-tutor";
  return "open-general-tutor";
}

function headerTutorDisabled() {
  return (state.route.view === "course" && currentScreen()?.kind === "problem")
    || (state.route.view === "activity" && state.workspace.attempt?.definition?.kind === "reading" && !readingTutorAvailable());
}

function headerTutorLabel() {
  if (state.route.view === "course" && currentScreen()?.kind === "problem") return "Tutor pauses during questions";
  if (state.route.view === "activity" && state.workspace.attempt?.definition?.kind === "reading" && !readingTutorAvailable()) {
    return "Tutor pauses during independent reading responses";
  }
  if (contextualTutorAvailable() || state.route.view === "enroll") return "Chat with Tutor about this page";
  return "Chat with Tutor";
}

function renderCourseHeaderActions() {
  const course = state.course.active;
  const screen = currentScreen();
  if (!course) return "";
  return `${state.debug.graphViewerURL ? `
    <a class="app-circle-control app-course-tool" href="${escapeAttribute(graphViewerCourseURL(state.debug.graphViewerURL, window.location.href, learnerID, course.id))}" aria-label="View course graph" title="View course graph">
      <svg viewBox="0 0 24 24" aria-hidden="true" focusable="false"><path d="M7 7.5 17 5m-9 3.5 3 7m2-1 5-6"/><circle cx="5" cy="8" r="2.5"/><circle cx="18.5" cy="5" r="2.5"/><circle cx="12" cy="18" r="2.5"/></svg>
    </a>` : ""}
    <button class="app-circle-control app-course-tool" data-action="open-report" type="button" aria-label="Report this course page" title="Report this course page" ${!screen || state.report.pending ? "disabled" : ""}>!</button>
    ${state.debug.enabled ? `<button class="app-circle-control app-course-tool app-debug-tool" data-action="open-debug" type="button" aria-label="Open raw course page data" title="Open raw course page data" ${!screen || state.debug.pending ? "disabled" : ""}>{ }</button>` : ""}`;
}

function renderMobileDashboardNav(recent) {
  const open = state.chrome.mobileNavOpen;
  return `<div class="mobile-nav-backdrop ${open ? "is-open" : ""}" data-action="close-mobile-nav" aria-hidden="${!open}">
    <aside class="mobile-dashboard-nav" id="mobile-dashboard-nav" data-mobile-nav-panel role="dialog" aria-modal="true" aria-labelledby="mobile-nav-title" ${open ? "" : "inert"}>
      <div class="mobile-nav-heading"><div><span class="kicker">aris.study</span><strong id="mobile-nav-title">Your learning</strong></div><button data-action="close-mobile-nav" type="button" aria-label="Close navigation">×</button></div>
      <nav class="mobile-primary-nav" aria-label="Main navigation">
        <button data-action="dashboard" type="button" ${state.route.view === "dashboard" ? 'aria-current="page"' : ""}><span><b aria-hidden="true">⌂</b><strong>Today</strong></span><span aria-hidden="true">→</span></button>
        <button data-action="courses" type="button" ${state.route.view === "courses" ? 'aria-current="page"' : ""}><span><b aria-hidden="true">▤</b><strong>All Courses</strong></span><span aria-hidden="true">→</span></button>
        <button data-action="activities" type="button" ${state.route.view === "activities" ? 'aria-current="page"' : ""}><span><b aria-hidden="true">◇</b><strong>Studio &amp; Reading</strong></span><span aria-hidden="true">→</span></button>
      </nav>
      <section class="mobile-recent-courses" aria-labelledby="mobile-recent-title">
        <div><h2 id="mobile-recent-title">Recent Courses</h2>${recent.length ? `<span>${recent.length}</span>` : ""}</div>
        <div class="mobile-recent-list">${recent.length ? recent.slice(0, 4).map(renderRecentCourse).join("") : `<p>No recent courses yet.</p>`}</div>
      </section>
      <nav class="mobile-nav-actions" aria-label="Learner tools">
        <button data-action="toggle-catalog-search" type="button"><span><b aria-hidden="true">⌕</b><strong>Search</strong></span><span aria-hidden="true">→</span></button>
        <button data-action="knowledge-map" type="button" ${state.route.view === "map" ? 'aria-current="page"' : ""}><span><b aria-hidden="true">⌘</b><strong>Knowledge Map</strong></span><span aria-hidden="true">→</span></button>
        <button data-action="learning-plan" type="button" ${state.route.view === "plan" ? 'aria-current="page"' : ""}><span><b aria-hidden="true">☷</b><strong>Learning Plan</strong></span><span aria-hidden="true">→</span></button>
        <button data-action="profile" type="button" ${state.route.view === "profile" ? 'aria-current="page"' : ""}><span><b aria-hidden="true">◎</b><strong>Learner State</strong></span><span aria-hidden="true">→</span></button>
        <button data-action="open-general-tutor" type="button" ${state.route.view === "tutor" ? 'aria-current="page"' : ""}><span><b aria-hidden="true">◌</b><strong>Chat with the tutor</strong></span><span aria-hidden="true">→</span></button>
        <button data-action="logout" type="button"><span><b aria-hidden="true">↪</b><strong>Sign out</strong></span><span aria-hidden="true">→</span></button>
      </nav>
    </aside>
  </div>`;
}

function renderTutorPage() {
  return `<div class="site-shell inner-shell tutor-page-shell">
    ${renderInnerHeader("Chat with the tutor", "Talk through your courses, plans, and learning goals.")}
    <main class="tutor-page-main" id="main-content">
      <section class="tutor-page-heading"><p class="kicker">Tutor</p><h1>What are you working toward?</h1><p>Ask about your plan or courses. You can also ask the tutor to set or revise a learning goal.</p></section>
      ${renderTutorChat("general", "page")}
    </main>
  </div>`;
}

function renderCatalogSearch(prefix = "catalog") {
  const results = state.product.search?.results || [];
  const panelID = `${prefix}-search-panel`;
  const inputID = `${prefix}-search-query`;
  return `<section class="catalog-search" id="${escapeAttribute(panelID)}" aria-label="Search courses and reading">
    <div class="catalog-search-heading"><strong>Search</strong><button class="catalog-search-close" data-action="close-catalog-search" type="button" aria-label="Close search">×</button></div>
    <form data-catalog-search-form role="search"><label class="sr-only" for="${escapeAttribute(inputID)}">Search courses and reading</label><input id="${escapeAttribute(inputID)}" data-catalog-search-input name="query" type="search" minlength="2" maxlength="200" value="${escapeAttribute(state.product.searchQuery)}" placeholder="Courses, topics, or books" required><button class="button primary-button" type="submit" ${state.product.searchPending ? "disabled" : ""}>${state.product.searchPending ? "…" : "Search"}</button></form>
    ${state.product.error ? `<p class="report-error" role="alert">${escapeHTML(state.product.error)}</p>` : ""}
    ${state.product.search ? `<div class="catalog-search-results" aria-live="polite"><div class="catalog-search-summary"><strong>${results.length} result${results.length === 1 ? "" : "s"} for “${escapeHTML(state.product.search.query)}”</strong></div>${results.length ? results.map(renderCatalogSearchResult).join("") : `<p>No matching course, workspace, or book. Try a broader search.</p>`}</div>` : ""}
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
  const plan = state.product.today;
  if (!plan) {
    return `
      <section class="today-plan today-plan-empty" aria-busy="true">
        <p class="kicker">Today</p><h2>Building a time-budgeted plan…</h2>
      </section>
    `;
  }
  const items = Array.isArray(plan.items) ? plan.items : [];
  const alternatives = Array.isArray(plan.alternatives) ? plan.alternatives : [];
  const outlook = state.product.weeklyOutlook;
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
      ${state.product.error ? `<p class="report-error" role="alert">${escapeHTML(state.product.error)}</p>` : ""}
      <div class="today-items">
        ${items.length ? items.map((candidate, index) => renderTodayCandidate(candidate, index === 0, false)).join("") : `
          <div class="today-empty"><strong>No session is scheduled.</strong><p>${escapeHTML(plan.explanation || "Choose a course to continue.")}</p></div>
        `}
      </div>
      ${alternatives.length ? `
        <button class="underlined-button today-alternatives-toggle" data-action="toggle-alternatives" type="button" aria-expanded="${state.course.alternativesOpen}">
          ${state.course.alternativesOpen ? "Hide alternatives" : `Compare ${alternatives.length} valid alternative${alternatives.length === 1 ? "" : "s"}`}
        </button>
        ${state.course.alternativesOpen ? `<div class="today-alternatives">${alternatives.map((candidate) => renderTodayCandidate(candidate, false, true)).join("")}</div>` : ""}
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
  const busy = state.product.pending === `today:${candidate.id}`;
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
      <button class="button ${primary ? "primary-button" : ""}" data-action="start-today" data-candidate-id="${escapeAttribute(candidate.id)}" type="button" ${state.product.pending ? "disabled" : ""}>
        ${busy ? "Opening…" : candidate.resume ? "Resume" : alternative ? "Choose instead" : "Begin"}
      </button>
    </article>
  `;
}

function renderRecentCourse(entry) {
  const { course, queue } = entry;
  const progress = courseProgress(course, state.product.profile);
  const currentItem = queue.items?.find((item) => !nodeReadyToLayer(course, state.product.profile, item.node_id)) || queue.items?.[0];
  const currentNode = course.nodes?.find((node) => node.id === currentItem?.node_id);
  const status = progress.ready === progress.total && progress.total > 0
    ? "Complete"
    : currentNode?.title || "Ready to continue";
  return `
    <button class="recent-course" data-action="open-course" data-course-id="${escapeAttribute(course.id)}" type="button">
      <span class="recent-course-main">
        <strong>${renderInlineRichText(course.title)}</strong>
        <small>${escapeHTML(status)}</small>
      </span>
      <span class="recent-course-progress">
        ${renderProgress(progress, `${course.title}: ${progress.ready} of ${progress.total} learning nodes ready`)}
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
      ${renderInnerHeader("Course library", "Choose a course, then aris.study will find your next useful lesson.")}
      <main class="library-main">
        <div class="section-heading">
          <p class="kicker">The shelves</p>
          <h1>Courses</h1>
          <p>${state.product.courses.length} ${state.product.courses.length === 1 ? "course" : "courses"} available</p>
        </div>
        <div class="course-library">
          ${state.product.courses.map(renderCourseCard).join("") || `
            <div class="empty-library">
              <h2>The shelves are empty.</h2>
              <p>Add a course through the aris.study backend and it will appear here.</p>
            </div>
          `}
        </div>
      </main>
      ${renderFooter()}
    </div>
  `;
}

function renderCourseCard(course, index) {
  const progress = courseProgress(course, state.product.profile);
  const hasQueue = Boolean(state.product.profile?.queues?.[course.id]);
  const diagnostic = state.product.profile?.diagnostics?.[course.id];
  const needsEnrollment = courseNeedsEnrollment(course.id);
  const action = hasQueue || diagnostic?.status === "active" ? "Continue course" : "Begin course";
  return `
    <article class="course-card">
      <div class="course-card-index" aria-hidden="true">${roman(index + 1)}</div>
      <div class="course-card-copy">
        <p class="course-card-meta">${escapeHTML(course.source || "aris.study course")}</p>
        <h2>${renderInlineRichText(course.title)}</h2>
        <div class="course-description rich-text">${renderRichText(course.description || "A course in the aris.study library.")}</div>
        ${renderProgressSummary(progress)}
      </div>
      <div class="course-card-actions">
        ${diagnostic?.status === "active"
          ? `<button class="button" data-action="open-course" data-course-id="${escapeAttribute(course.id)}" type="button">Resume placement</button>`
          : diagnostic?.status !== "completed"
            ? `<button class="button" data-action="start-diagnostic" data-course-id="${escapeAttribute(course.id)}" type="button">${diagnostic?.status === "cancelled" ? "Restart placement" : "Placement check"}</button>`
            : ""}
        ${diagnostic ? `<button class="underlined-button" data-action="placement-report" data-course-id="${escapeAttribute(course.id)}" type="button">View placement report</button>` : ""}
        <button class="button course-card-action" data-action="${needsEnrollment ? "enroll-course" : "open-course"}" data-course-id="${escapeAttribute(course.id)}" type="button">
          ${action}<span aria-hidden="true">→</span>
        </button>
      </div>
    </article>
  `;
}

function renderEnrollmentPage() {
  const course = state.product.courses.find((candidate) => candidate.id === state.route.enrollmentCourseID);
  if (!course) return renderCoursesPage();
  const contract = state.product.learningContract || { default_session_minutes: 20, goals: [] };
  const goal = courseLearningGoal(course.id);
  const tutorContext = `enroll:${course.id}`;
  return `
    <div class="site-shell inner-shell">
      ${renderInnerHeader("Begin course", course.title || "Course setup")}
      <main class="product-main enrollment-main">
        <section class="product-title-block">
          <p class="kicker">${escapeHTML(course.source || "Course")}</p>
          <h1>${renderInlineRichText(course.title)}</h1>
          <p>Choose a manageable session length and tell aris.study what you want this course to help you do.</p>
        </section>
        ${state.product.error ? `<p class="report-error" role="alert">${escapeHTML(state.product.error)}</p>` : ""}
        <div class="enrollment-grid">
          <form class="enrollment-form" data-enrollment-form data-course-id="${escapeAttribute(course.id)}">
            <label>Minutes per study session<input name="session_minutes" type="number" min="5" max="240" value="${Number(contract.default_session_minutes || 20)}" required></label>
            <label>What do you want this course to help you do?<textarea name="goal_title" rows="4" maxlength="160" placeholder="For example: understand the ideas well enough to explain them clearly" required>${escapeHTML(goal?.title || "")}</textarea></label>
            ${goal
              ? `<p class="enrollment-goal-confirmation" role="status"><span aria-hidden="true">✓</span><span><strong>Goal set for this course</strong>It is filled in above. You can edit it or begin now.</span></p>`
              : `<p class="fine-print">You can write the goal yourself or ask the tutor to shape and set it. You can change it later.</p>`}
            <button class="button primary-button" type="submit" ${state.product.pending === "enrollment" ? "disabled" : ""}>${state.product.pending === "enrollment" ? "Saving…" : goal ? "Begin course" : "Save and begin"}</button>
          </form>
          <section class="enrollment-tutor" aria-labelledby="enrollment-tutor-title">
            <div class="pane-heading"><div><p class="kicker">Optional</p><h2 id="enrollment-tutor-title">Talk it through with the tutor</h2></div></div>
            <p>Explain how ${renderInlineRichText(course.title)} fits into your plans. The tutor can turn that conversation into your learning goal.</p>
            ${renderTutorChat(tutorContext, "inline")}
          </section>
        </div>
      </main>
      ${renderFooter()}
    </div>
  `;
}

function renderProfilePage() {
  const profile = state.product.profile || emptyProfile();
  const capabilityRecords = Object.values(profile.capability_state || {});
  const readyCapabilities = readyCapabilityCount(profile);
  const scheduledReviewKeys = new Set(Object.entries(profile.capability_state || {})
    .filter(([, record]) => Number.isFinite(Date.parse(record?.next_review_at || "")))
    .map(([key]) => key));
  Object.entries(profile.placement_hypotheses || {}).forEach(([key, hypothesis]) => {
    if (Number.isFinite(Date.parse(hypothesis?.confirm_by || ""))) scheduledReviewKeys.add(key);
  });
  const reviews = scheduledReviewKeys.size;
  const conditionalPlacements = Object.keys(profile.placement_hypotheses || {}).length;
  const openCourses = Object.keys(profile.queues || {}).length;
  const automaticCapabilities = capabilityRecords.filter((record) => record?.automatic).length;
  const remediationCases = Object.values(profile.remediations || {});
  const openRemediations = remediationCases.filter((remediation) => remediation?.status === "open").length;
  const escalatedRemediations = remediationCases.filter((remediation) => remediation?.status === "escalated").length;
  const confirmedCapabilities = capabilityRecords.filter((record) => record?.independently_confirmed).length;
  const durableCapabilities = capabilityRecords.filter((record) => record?.durable).length;
  return `
    <div class="site-shell inner-shell">
      ${renderInnerHeader("Learner state", "A concise view of where you are now.")}
      <main class="profile-main">
        <section class="profile-title-block">
          <p class="kicker">Profile · ${escapeHTML(learnerID)}</p>
          <h1>Your learning record</h1>
          <p>These facts come from aris.study’s event-sourced learner state, including review timing and tracked recovery work.</p>
        </section>
        <section class="profile-ledger" aria-label="Current learner statistics">
          ${renderLedgerRow("Capabilities ready to layer", String(readyCapabilities), "Acquisition demonstrated against authored criteria")}
          ${renderLedgerRow("Conditional placements", String(conditionalPlacements), "Diagnostic navigation hypotheses awaiting direct confirmation")}
          ${renderLedgerRow("Independently confirmed", String(confirmedCapabilities), `${durableCapabilities} supported by delayed retrieval or transfer`)}
          ${renderLedgerRow("Courses in progress", String(openCourses), "Courses with a learning queue")}
          ${renderLedgerRow("Reviews scheduled", String(reviews), "Concepts waiting for spaced retrieval")}
          ${renderLedgerRow("Automatic capabilities", String(automaticCapabilities), "Fast, independent performance that preserves working memory")}
          ${renderLedgerRow("Recovery plans", String(openRemediations), escalatedRemediations ? `${escalatedRemediations} need a different intervention` : "Prerequisite practice followed by a target retest")}
          ${renderLedgerRow("Experience points", String(profile.rewards?.experience_points || 0), "Awarded only for verified lesson and review outcomes")}
          ${renderLedgerRow("Practice streak", String(profile.rewards?.current_streak || 0), `Longest streak: ${profile.rewards?.longest_streak || 0} days`)}
        </section>
        <div class="profile-product-links">
          <button class="button primary-button" data-action="knowledge-map" type="button">Open knowledge map</button>
          <button class="button" data-action="learning-plan" type="button">Edit learning plan</button>
        </div>
        ${state.debug.enabled ? renderDebugReviews() : ""}
        <aside class="margin-note">
          <span aria-hidden="true">✦</span>
          <p>Placement readiness is conditional until unprimed evidence independently confirms it.</p>
        </aside>
      </main>
      ${renderFooter()}
    </div>
  `;
}

function renderKnowledgeMapPage() {
  const knowledgeMap = state.product.knowledgeMap;
  const courseProgressView = state.route.progressCourseID
    ? (knowledgeMap?.courses || []).filter((course) => course.course_id === state.route.progressCourseID)
    : (knowledgeMap?.courses || []);
  const progressCourse = state.product.courses.find((course) => course.id === state.route.progressCourseID);
  return `
    <div class="site-shell inner-shell">
      ${renderInnerHeader(progressCourse ? `${progressCourse.title} progress` : "Knowledge map", "Evidence, uncertainty, readiness, and review in one place.")}
      <main class="product-main map-main">
        <section class="product-title-block">
          <p class="kicker">${progressCourse ? "Course progress" : "Your model"} · ${escapeHTML(knowledgeMap?.policy_version || "capability evidence")}</p>
          <h1>${progressCourse ? renderInlineRichText(progressCourse.title) : "What you can do—and what comes next"}</h1>
          <p>${progressCourse ? "This course view connects your XP to demonstrated capability evidence, upcoming review, and the next useful work." : "Lesson nodes are shown as learning bundles. Open each one to inspect the capability evidence beneath it."}</p>
        </section>
        ${state.product.pending === "map" ? `<p class="product-loading" aria-busy="true">Projecting your evidence…</p>` : ""}
        ${state.product.error ? `<p class="report-error" role="alert">${escapeHTML(state.product.error)}</p>` : ""}
        <div class="knowledge-map-courses">
          ${courseProgressView.map((course) => `
            <section class="map-course" aria-labelledby="map-${escapeAttribute(safeID(course.course_id))}">
              <div class="map-course-heading">
                <h2 id="map-${escapeAttribute(safeID(course.course_id))}">${renderInlineRichText(course.title)}</h2>
                <button class="underlined-button" data-action="open-course" data-course-id="${escapeAttribute(course.course_id)}" type="button">Open course</button>
              </div>
              <div class="map-node-list">
                ${(course.nodes || []).map(renderKnowledgeMapNode).join("")}
              </div>
            </section>
          `).join("") || (!state.product.pending ? `<p class="empty-note">No map nodes are available.</p>` : "")}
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
  const contract = state.product.learningContract || { weekly_minutes: 120, default_session_minutes: 20, goals: [] };
  return `
    <div class="site-shell inner-shell">
      ${renderInnerHeader("Study settings", "Session length and learning goals")}
      <main class="product-main contract-main">
        <section class="product-title-block">
          <p class="kicker">Your plan</p>
          <h1>Keep the commitment simple</h1>
          <p>Choose how long you usually want to work. Your course goals tell Today what that time should serve.</p>
        </section>
        ${state.product.error ? `<p class="report-error" role="alert">${escapeHTML(state.product.error)}</p>` : ""}
        <form class="learning-contract-form" data-learning-contract-form>
          <label class="primary-session-setting">Minutes per study session<input name="session_minutes" type="number" min="5" max="240" value="${Number(contract.default_session_minutes || 20)}" required></label>
          <details class="advanced-contract-settings">
            <summary>Advanced settings</summary>
            <div>
              <fieldset>
                <legend>Workload limit</legend>
                <label>Minutes per rolling week<input name="weekly_minutes" type="number" min="30" max="10080" value="${Number(contract.weekly_minutes || 120)}" required></label>
              </fieldset>
              <fieldset>
                <legend>Add a goal manually</legend>
                <label>Goal title<input name="goal_title" type="text" maxlength="160" placeholder="e.g. Read primary sources with care"></label>
                <label>Course<select name="goal_course"><option value="">Choose a course</option>${state.product.courses.map((course) => `<option value="${escapeAttribute(course.id)}">${escapeHTML(course.title)}</option>`).join("")}</select></label>
                <label>Priority<select name="goal_priority"><option value="5">Highest</option><option value="4">High</option><option value="3" selected>Normal</option><option value="2">Low</option><option value="1">Exploratory</option></select></label>
              </fieldset>
              <fieldset>
                <legend>Working preferences</legend>
                <label>Preferred modalities<input name="modalities" type="text" value="${escapeAttribute((contract.preferred_modalities || []).join(", "))}" placeholder="writing, diagrams, dialogue"></label>
                <label>Constraints<input name="constraints" type="text" value="${escapeAttribute((contract.constraints || []).join(", "))}" placeholder="weekdays only, no audio"></label>
              </fieldset>
            </div>
          </details>
          <button class="button primary-button" type="submit" ${state.product.pending === "contract" ? "disabled" : ""}>${state.product.pending === "contract" ? "Saving…" : "Save settings"}</button>
        </form>
        <section class="contract-goals" aria-labelledby="contract-goals-title">
          <div><h2 id="contract-goals-title">Course goals</h2><p>Ask the tutor below to set or revise a goal in plain language.</p></div>
          ${(contract.goals || []).map((goal) => `
            <article class="contract-goal">
              <div><strong>${escapeHTML(goal.title)}</strong><small>${(goal.course_ids || []).map(courseTitle).join(", ") || "Capability goal"}</small></div>
              <button class="underlined-button" data-action="remove-goal" data-goal-id="${escapeAttribute(goal.id)}" type="button" ${state.product.pending ? "disabled" : ""}>Remove</button>
            </article>
          `).join("") || `<p class="empty-note">No goal is set yet. Add one when you begin a course or ask the tutor below.</p>`}
        </section>
        <section class="plan-tutor" aria-labelledby="plan-tutor-title">
          <div class="pane-heading"><div><p class="kicker">Goals</p><h2 id="plan-tutor-title">Edit with the tutor</h2></div></div>
          ${renderTutorChat("general:learning-plan", "inline")}
        </section>
      </main>
      ${renderFooter()}
    </div>
  `;
}

function renderPlacementReportPage() {
  const report = state.product.placementReport;
  return `
    <div class="site-shell inner-shell">
      ${renderInnerHeader("Placement report", "What was sampled, inferred, and left uncertain.")}
      <main class="product-main placement-main">
        ${state.product.pending === "placement" ? `<p class="product-loading" aria-busy="true">Preparing the placement explanation…</p>` : ""}
        ${state.product.error ? `<p class="report-error" role="alert">${escapeHTML(state.product.error)}</p>` : ""}
        ${report ? `
          <section class="product-title-block">
            <p class="kicker">${escapeHTML(report.status)} · ${escapeHTML(report.course_title)}</p>
            <h1>Your recommended starting edge</h1>
            <p>${escapeHTML(report.explanation)}</p>
          </section>
          <div class="placement-grid">
            ${renderPlacementList("Passed probes", report.passed_probes, "Historical activity-level outcomes; not mastery evidence")}
            ${renderPlacementList("Missed probes", report.failed_probes, "Historical activity-level outcomes; capabilities are taught normally")}
            ${renderPlacementHypotheses("Direct hypotheses", report.direct_hypotheses, "Exact capabilities provisionally placed from a passed probe")}
            ${renderPlacementHypotheses("Inferred hypotheses", report.inferred_hypotheses, "Prerequisites provisionally placed by graph inference")}
            ${renderPlacementList("Start here", report.recommended_activities, "Current capability-derived activity frontier")}
          </div>
          <p class="placement-confidence">Probe-budget coverage <strong>${Math.round(Number(report.sampling_coverage || 0) * 100)}%</strong> from ${Number(report.questions_answered || 0)} of ${Number(report.max_questions || 0)} possible sampled question(s). Confidence belongs to each provisional capability hypothesis, not to this coverage count.</p>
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

function renderPlacementHypotheses(title, hypotheses, note) {
  const labels = (hypotheses || []).map((hypothesis) => {
    const capability = hypothesis.capability || {};
    return `${capability.course_id || "unknown course"} / ${capability.capability_id || "unknown capability"}`;
  });
  return renderPlacementList(title, labels, note);
}

function renderDebriefPage() {
  const debrief = state.product.debrief;
  const nextBusy = Boolean(debrief?.next && state.product.pending === `today:${debrief.next.id}`);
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
          ${debrief.next ? `
            <aside class="debrief-next">
              <p class="kicker">Next recommendation</p>
              <h2>${renderInlineRichText(debrief.next.node_title)}</h2>
              <p>${escapeHTML(debrief.next.why_now)}</p>
              <button class="button primary-button" data-action="start-today" data-candidate-id="${escapeAttribute(debrief.next.id)}" type="button" ${state.product.pending ? "disabled" : ""}>
                ${nextBusy ? "Opening…" : debrief.next.resume ? "Resume next step" : "Start next step"}
              </button>
              ${state.product.error ? `<p class="report-error" role="alert">${escapeHTML(state.product.error)}</p>` : ""}
            </aside>
          ` : ""}
          <div class="message-actions">
            ${state.course.work ? `<button class="button primary-button" data-action="resume-after-debrief" type="button">Continue current course</button>` : ""}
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
  return state.product.courses.find((course) => course.id === courseID)?.title || courseID;
}

function renderDebugReviews() {
  const scheduled = new Map(Object.entries(state.product.profile?.capability_state || {})
    .filter(([, record]) => Number.isFinite(Date.parse(record?.next_review_at || ""))));
  Object.entries(state.product.profile?.placement_hypotheses || {}).forEach(([key, hypothesis]) => {
    const current = scheduled.get(key);
    if (!current || Date.parse(hypothesis?.confirm_by || "") < Date.parse(current?.next_review_at || "")) {
      scheduled.set(key, {
        capability: hypothesis.capability,
        rollup_node: hypothesis.rollup_node,
        next_review_at: hypothesis.confirm_by,
        placement_basis: hypothesis.basis,
      });
    }
  });
  const reviews = [...scheduled.values()]
    .map((record) => {
      const reference = record?.capability || {};
      const nodeID = record?.rollup_node?.node_id || "";
      const course = state.product.courses.find((candidate) => candidate.id === reference.course_id);
      const node = course?.nodes?.find((candidate) => candidate.id === nodeID);
      const capability = course?.capabilities?.find((candidate) =>
        candidate?.ref?.course_id === reference.course_id
        && candidate?.ref?.release_id === reference.release_id
        && candidate?.ref?.capability_id === reference.capability_id,
      );
      const queue = course ? state.product.profile?.queues?.[course.id] : null;
      const queuedItem = queue?.items?.find((item) => item.node_id === nodeID
        && (item.type === "review" || item.type === "remedy")
        && !queueItemIsFinished(state.product.profile, course.id, queue.id, item.node_id));
      return { record, course, node, nodeID, capability, queuedItem };
    })
    .sort((left, right) => Date.parse(left.record.next_review_at || "") - Date.parse(right.record.next_review_at || ""));

  return `
    <section class="debug-reviews" aria-labelledby="debug-reviews-title">
      <div class="debug-section-heading">
        <div>
          <p class="kicker">Debug mode</p>
          <h2 id="debug-reviews-title">Scheduled reviews</h2>
        </div>
        <span class="debug-badge">Raw state</span>
      </div>
      ${state.debug.reviewError ? `<p class="report-error" role="alert">${escapeHTML(state.debug.reviewError)}</p>` : ""}
      ${reviews.length ? `
        <div class="debug-review-list">
          ${reviews.map(({ record, course, node, nodeID, capability, queuedItem }) => {
            const due = Date.parse(record.next_review_at || "");
            const isDue = Number.isFinite(due) && due <= Date.now();
            const key = `${course?.id || "unknown"}:${nodeID}`;
            return `
              <article class="debug-review-row">
                <div>
                  <strong>${renderInlineRichText(capability?.title || node?.title || nodeID || "Unknown capability")}</strong>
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
                  data-node-id="${escapeAttribute(nodeID)}"
                  type="button"
                  ${!course || state.debug.reviewPending ? "disabled" : ""}
                >${state.debug.reviewPending === key ? "Opening…" : "Review now"}</button>
              </article>
            `;
          }).join("")}
        </div>
      ` : `<p class="debug-empty">No reviews are currently scheduled for this learner.</p>`}
    </section>
  `;
}

function renderCoursePage() {
  const course = state.course.active;
  if (!course) {
    return renderDashboard();
  }

  const screen = currentScreen();

  return `
    <div class="course-workspace ${state.tutor.open ? "tutor-is-open" : ""} ${state.report.open ? "report-is-open" : ""} ${state.debug.open ? "debug-is-open" : ""} ${state.chrome.imageViewer ? "image-is-open" : ""}">
      <main class="course-stage" ${state.chrome.imageViewer ? "inert" : ""}>
        ${renderCourseStage(course, screen)}
      </main>
      ${state.report.open && screen ? renderReportOverlay(screen) : ""}
      ${state.debug.open && screen ? renderDebugOverlay() : ""}
      ${state.chrome.imageViewer ? renderImageViewer() : ""}
    </div>
  `;
}

function renderCourseStage(course, screen) {
  if (state.course.error) {
    return `
      <section class="course-message-card error-card">
        <p class="kicker">A page is missing</p>
        <h1>We could not open this course.</h1>
        <p>${escapeHTML(state.course.error)}</p>
        <div class="message-actions">
          <button class="button primary-button" data-action="retry-course" type="button">Try again</button>
          <button class="button" data-action="dashboard" type="button">Return to dashboard</button>
        </div>
      </section>
    `;
  }

  if (state.course.finished) {
    const progress = courseProgress(course, state.product.profile);
    const courseComplete = progress.total > 0 && progress.ready === progress.total;
    const xp = experiencePoints(state.product.profile);
    const escalated = Object.values(state.product.profile?.remediations || {}).find((remediation) =>
      remediation?.status === "escalated" && remediation?.target?.course_id === course.id,
    );
    if (escalated) {
      return `
        <section class="course-message-card error-card">
          <p class="kicker">Recovery plan paused</p>
          <h1>This topic needs a different approach.</h1>
          <p>Two recovery checks did not yet verify the target skill, so aris.study has stopped repeating the same plan. The result is saved for a tutor or content review.</p>
          <div class="message-actions">
            <button class="button primary-button" data-action="dashboard" type="button">Return to dashboard</button>
            <button class="button" data-action="profile" type="button">View learner state</button>
          </div>
        </section>
      `;
    }
    const pendingRecovery = nextPendingRecoveryReview(course, state.product.profile);
    if (pendingRecovery) {
      const dueAt = new Date(pendingRecovery.next_review_at);
      return `
        <section class="course-message-card completion-card">
          <div class="completion-mark" aria-hidden="true">◷</div>
          <p class="kicker">Recovery review scheduled</p>
          <h1>Let’s try this again tomorrow.</h1>
          <p>This capability needs spaced, independent confirmation. Other eligible problems are served first; there is nothing else ready in this course right now. The fresh check will be available ${escapeHTML(dueAt.toLocaleString())}.</p>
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
          ? `All ${progress.total} learning nodes are ready to layer. Stronger confirmation and durability can continue through later review.`
          : `Your learner state has been updated. ${progress.ready} of ${progress.total} learning nodes are ready to layer in this course.`}</p>
        ${renderProgress(progress, `${progress.ready} of ${progress.total} learning nodes ready`)}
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

  if (!screen || !state.course.work) {
    return `
      <section class="course-message-card loading-course" aria-busy="true">
        <div class="book-mark" aria-hidden="true">${escapeHTML((course.title || "A").charAt(0))}</div>
        <p class="kicker">${renderInlineRichText(course.title)}</p>
        <h1>${escapeHTML(state.course.message || "Finding your place…")}</h1>
        <p>aris.study is looking at your learner state and choosing the next useful page.</p>
        <div class="ink-loader" aria-hidden="true"><span></span><span></span><span></span></div>
      </section>
    `;
  }

  const work = state.course.work;
  return `
    <article class="lesson-paper ${work.lesson_bet ? "lesson-bet-paper" : ""}">
      <div class="page-progress" aria-hidden="true">
        <span style="--page-progress: ${Math.round(((state.course.screenIndex + 1) / state.course.screens.length) * 100)}%"></span>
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
      </section>
    `;
  }

  return renderProblemScreen(work, screen);
}

function renderLessonBetStatus(work) {
  if (state.course.betNotice) {
    return `
      <aside class="lesson-bet-status lesson-bet-return" role="status">
        <span aria-hidden="true">↩</span>
        <div><strong>${escapeHTML(state.course.betNoticeTitle || "Back to the lesson.")}</strong><p>${escapeHTML(state.course.betNotice)}</p></div>
      </aside>
    `;
  }
  return "";
}

function renderProblemScreen(work, screen) {
  const problem = screen.problem;
  const knowledgePoint = screen.knowledgePoint;
  const key = problemKey(screen);
  const completed = problemIsCompleted(work.position, knowledgePoint.id, problem.id);
  const evaluation = state.course.evaluations.get(key);
  const answer = state.course.answers.get(key) || "";
  const isMultipleChoice = problem.type === "multiple_choice" && Array.isArray(problem.choices);
  const reviewPractice = work.item?.type === "review" || work.item?.type === "remedy";
  const supportOpen = state.course.problemSupportOpen.has(key) || Boolean(evaluation && !evaluation.satisfactory);
  const canReviewIdea = !work.lesson_bet && work.item?.type !== "diagnostic";
  const attemptSupported = state.course.attemptSupported || Number(work.assistance_cost || 0) > 0;
  const boundaryLabel = work.lesson_bet
    ? "Skip check · tutor paused"
    : work.item?.type === "diagnostic"
      ? "Placement check · tutor paused"
      : attemptSupported
        ? "Supported attempt · recall credit disabled"
        : "Closed book · tutor paused";

  return `
    <section class="reading-page problem-page" aria-labelledby="page-title">
      <div class="problem-heading">
        <p class="page-kind"><span aria-hidden="true">${work.lesson_bet ? "⚡" : "✎"}</span> ${work.lesson_bet ? "Lesson bet" : "Problem"} ${screen.problemNumber}</p>
        <span class="closed-book-note">${boundaryLabel}</span>
      </div>
      <h1 id="page-title">${renderInlineRichText(knowledgePoint.title || work.node?.title || "Problem")}</h1>
      <div class="problem-prompt rich-text">${renderRichText(problem.prompt)}</div>
      ${attemptSupported ? `<p class="supported-attempt-note" role="status"><strong>Support remains active for this activity.</strong> Answers from here are saved as supported practice, not clean independent recall.</p>` : ""}
      ${renderScreenMedia(work, screen)}
      <div class="answer-area ${completed ? "is-complete" : ""}">
        ${isMultipleChoice
          ? renderChoices(problem, answer, completed)
          : renderWrittenAnswer(answer, completed)}
      </div>
      ${renderDebugProblemSkip(completed)}
      ${renderEvaluation(evaluation, completed)}
      ${renderProblemSupport(work, screen, evaluation, completed)}
      ${!completed && (reviewPractice || supportOpen) && canReviewIdea ? renderReferencePanel(work, screen, { showTrigger: !supportOpen }) : ""}
    </section>
  `;
}

function renderReferencePanel(work, screen, { showTrigger = true } = {}) {
  if (!state.course.referenceOpen) {
    return showTrigger
      ? `<button class="underlined-button reference-button" data-action="open-reference" type="button" ${state.course.pendingAction ? "disabled" : ""}>Use reference (this attempt will be recorded as supported)</button>`
      : "";
  }
  const knowledgePoint = screen?.knowledgePoint;
  const examples = [knowledgePoint?.example, ...(Array.isArray(knowledgePoint?.examples) ? knowledgePoint.examples : [])].filter(Boolean);
  const lessonScreen = { ...screen, kind: "lesson" };
  return `
    <aside class="reference-panel">
      <p class="kicker">Reference opened · recall credit disabled</p>
      <div class="prose">${renderProse(knowledgePoint?.exposition || "")}</div>
      ${renderScreenMedia(work, lessonScreen)}
      ${examples.map((example, exampleIndex) => `<div class="worked-example"><div class="prose">${renderProse(example)}</div>${renderScreenMedia(work, { ...screen, kind: "example", exampleIndex })}</div>`).join("")}
    </aside>
  `;
}

function renderProblemSupport(work, screen, evaluation, completed) {
  if (completed) return "";
  if (work.lesson_bet) {
    return `
      <div class="problem-support-entry">
        <button class="underlined-button" data-action="defer-problem" type="button" ${state.course.pendingAction ? "disabled" : ""}>Return to the lesson</button>
        <span>End the optional bet without guessing.</span>
      </div>
    `;
  }
  const key = problemKey(screen);
  const diagnostic = work.item?.type === "diagnostic";
  const open = state.course.problemSupportOpen.has(key) || Boolean(evaluation && !evaluation.satisfactory);
  const pending = Boolean(state.course.pendingAction);
  if (diagnostic && !open) {
    return `
      <div class="problem-support-entry">
        <button class="underlined-button" data-action="defer-problem" type="button" ${pending ? "disabled" : ""}>I don’t know</button>
        <span>Placement questions can be left unanswered.</span>
      </div>
    `;
  }
  if (!open) {
    return `
      <div class="problem-support-entry">
        <button class="underlined-button" data-action="open-problem-support" type="button" ${pending ? "disabled" : ""}>${state.course.pendingAction === "problem-support" ? "Building a smaller step…" : "I’m stuck"}</button>
        <span ${state.course.problemSupportError ? 'role="alert"' : ""}>${state.course.problemSupportError ? escapeHTML(state.course.problemSupportError) : "Get a smaller step or try a different question."}</span>
      </div>
    `;
  }

  const alternativeIndex = nextAlternativeProblemIndex(screen);
  const canReviewIdea = !diagnostic;
  const scaffold = state.course.problemScaffolds.get(key) || "";
  const moveLabel = diagnostic
    ? "I don’t know — continue placement"
    : alternativeIndex >= 0
      ? "Try another question"
      : "Move on for now";
  return `
    <aside class="problem-support" aria-labelledby="problem-support-title">
      <p class="kicker">${diagnostic ? "Placement boundary" : "Take a smaller step"}</p>
      <h2 id="problem-support-title">${diagnostic ? "It is okay not to know this yet." : "You’re not trapped on this question."}</h2>
      ${diagnostic ? `
        <p>This check is locating the edge of what you know. Continuing records “not yet” and gives you different work next.</p>
      ` : scaffold
        ? `<div class="problem-scaffold-content"><p class="kicker">A different way into the idea</p><div class="prose">${renderProse(scaffold)}</div></div>`
        : `<p>Ask for one smaller step or a new representation. The scaffold uses this lesson’s explanation and examples, while leaving the problem’s answer for you.</p>`}
      ${state.course.problemSupportError ? `<p class="problem-support-error" role="alert">${escapeHTML(state.course.problemSupportError)}</p>` : ""}
      <div class="problem-support-actions">
        ${!diagnostic && !scaffold ? `<button class="button primary-button" data-action="open-problem-support" type="button" ${pending ? "disabled" : ""}>${state.course.pendingAction === "problem-support" ? "Building…" : "Try a smaller step"}</button>` : ""}
        ${canReviewIdea && !state.course.referenceOpen ? `<button class="button" data-action="open-reference" type="button" ${pending ? "disabled" : ""}>Review the lesson idea</button>` : ""}
        <button class="button ${diagnostic || alternativeIndex < 0 ? "" : "primary-button"}" data-action="defer-problem" type="button" ${pending ? "disabled" : ""}>${state.course.pendingAction === "defer-problem" ? "Saving…" : moveLabel}</button>
      </div>
      <p class="problem-support-note">Support and “not yet” choices are saved with the attempt, so they help choose what you should see next without counting as clean recall.</p>
    </aside>
  `;
}

function renderDebugProblemSkip(completed) {
  if (!state.debug.enabled || completed) {
    return "";
  }
  const pending = state.course.pendingAction === "debug-skip-problem";
  return `
    <div class="debug-problem-skip">
      <span><b>Debug only</b> · records a correct attempt without calling the model</span>
      <button class="button small-button" data-action="debug-skip-problem" type="button" ${state.course.pendingAction ? "disabled" : ""}>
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
  const assets = Array.isArray(state.course.work?.media_assets) ? state.course.work.media_assets : [];
  const asset = assets.find((candidate) => candidate.id === reference?.asset_id);
  if (!asset) {
    return state.debug.enabled
      ? `<p class="media-missing">Missing media asset: ${escapeHTML(reference?.asset_id || "unknown")}</p>`
      : "";
  }
  const source = courseMediaURL(state.course.active.id, asset.id);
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
        ? ` poster="${escapeAttribute(courseMediaURL(state.course.active.id, asset.poster_asset_id))}"`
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
    ? `<details class="media-fallback"><summary>Static alternative</summary>${renderZoomableImage(courseMediaURL(state.course.active.id, fallback.id), fallback.alt || fallback.caption || fallback.id, fallback.id)}${fallback.caption ? `<div class="rich-text">${renderRichText(fallback.caption)}</div>` : ""}</details>`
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
  const viewer = state.chrome.imageViewer;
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
      <div class="image-viewer-controls" aria-label="Image zoom controls">
        <button data-action="image-zoom-out" type="button" aria-label="Zoom out">−</button>
        <button data-action="image-zoom-reset" type="button" aria-label="Fit image to screen">Fit</button>
        <button data-action="image-zoom-in" type="button" aria-label="Zoom in">+</button>
      </div>
      <p class="image-viewer-instructions">Fit to screen · pinch or use controls to zoom · drag to pan</p>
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
  if (evaluation.deferred) {
    return `
      <aside class="evaluation retry-evaluation" role="status">
        <strong><span aria-hidden="true">→</span> Marked “not yet”</strong>
        <p>${escapeHTML(evaluation.feedback || "This question was left for later practice.")}</p>
      </aside>
    `;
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
  const atStart = state.course.screenIndex === 0;
  const atEnd = state.course.screenIndex === state.course.screens.length - 1;
  const completed = screen.kind === "problem" && problemIsCompleted(
    state.course.work?.position,
    screen.knowledgePoint.id,
    screen.problem.id,
  );
  const deferred = screen.kind === "problem" && state.course.deferredProblems.has(problemKey(screen));
  const answer = screen.kind === "problem" ? (state.course.answers.get(problemKey(screen)) || "").trim() : "";
  const nextDisabled = Boolean(state.course.pendingAction) || (screen.kind === "problem" && !completed && !deferred && !answer);
  const itemType = state.course.work?.item?.type || "lesson";
  let nextLabel = atEnd
    ? state.course.work?.lesson_bet ? "Finish bet" : itemType === "diagnostic" ? "Submit check" : itemType === "lesson" ? "Finish lesson" : itemType === "retest" ? "Finish recovery check" : "Finish review"
    : "Next";
  let nextNote = "";
  if (screen.kind === "problem" && !completed && !deferred) {
    nextLabel = "Next";
    nextNote = "checks answer";
  }

  return `
    <nav class="lesson-navigation" aria-label="Lesson pages">
      <button class="page-button previous-button" data-action="previous-screen" type="button" ${atStart || state.course.pendingAction ? "disabled" : ""}>
        <span aria-hidden="true">←</span><span>Previous</span>
      </button>
      <div class="lesson-navigation-center">
        <div class="page-number" aria-live="polite">
          <span>${state.course.screenIndex + 1}</span><i aria-hidden="true"></i><span>${state.course.screens.length}</span>
        </div>
        ${renderLessonBetControl(screen)}
      </div>
      <button class="page-button next-button" data-action="next-screen" type="button" ${nextDisabled ? "disabled" : ""}>
        <span class="next-label">${state.course.pendingAction ? "Working…" : nextLabel}${nextNote ? `<small>${nextNote}</small>` : ""}</span><span aria-hidden="true">→</span>
      </button>
    </nav>
  `;
}

function renderLessonBetControl(screen) {
  const work = state.course.work;
  if (work?.lesson_bet) {
    const count = Array.isArray(work.lesson_bet.selected_problems) ? work.lesson_bet.selected_problems.length : 1;
    return `<span class="lesson-bet-nav-button is-active" role="status" title="Pass ${count === 1 ? "this check" : "both checks"} to skip the lesson"><span aria-hidden="true">⚡</span> Bet on</span>`;
  }
  if (!work?.can_bet || screen?.kind === "problem") return "";
  const tipID = "lesson-bet-tip";
  return `<div class="lesson-bet-control">
    <button class="lesson-bet-nav-button" data-action="start-lesson-bet" type="button" ${state.course.pendingAction ? "disabled" : ""} ${state.course.betTipVisible ? `aria-describedby="${tipID}"` : ""}><span aria-hidden="true">⚡</span> ${state.course.pendingAction === "start-lesson-bet" ? "…" : "Bet"}</button>
    ${state.course.betTipVisible ? `<aside class="lesson-bet-tip" id="${tipID}" role="tooltip"><strong>Already know this?</strong><p>Bet on your understanding: pass a short check to skip this lesson.</p><label><input data-action="dismiss-bet-tip" type="checkbox"> Don’t show this again</label></aside>` : ""}
  </div>`;
}

function renderTutorOverlay() {
  const reading = readingTutorLocation();
  const isReading = Boolean(reading);
  const screen = currentScreen();
  const context = isReading ? readingTutorContext(reading) : courseTutorContext();
  if (!isReading && (!state.course.active || !state.course.work || !screen || screen.kind === "problem")) return "";
  const backLabel = isReading ? "Back to reading" : "Back to course";
  const contextLabel = isReading
    ? [reading.page?.stable_locator, reading.page?.title || reading.step?.title].filter(Boolean).join(" · ")
    : `${state.course.active.title} · ${screen.knowledgePoint?.title || state.course.work.node?.title || "Current page"}`;
  return `
    <div class="tutor-backdrop" data-action="close-tutor" role="presentation">
      <aside class="tutor-overlay" role="dialog" aria-modal="true" aria-labelledby="lesson-tutor-title" data-tutor-dialog>
        <div class="tutor-overlay-heading">
          <button class="contextual-tutor-back" data-action="close-tutor" type="button" aria-label="${escapeAttribute(backLabel)}">
            <svg viewBox="0 0 24 24" aria-hidden="true" focusable="false"><path d="M14.5 5.5 8 12l6.5 6.5"></path></svg><span>${escapeHTML(backLabel)}</span>
          </button>
          <div>
            <p class="kicker">${isReading ? "Reading margin" : "Lesson margin"}</p>
            <h2 id="lesson-tutor-title">${isReading ? "Ask about this reading page" : "Ask about this course page"}</h2>
            <p class="tutor-context-line">${escapeHTML(contextLabel)}</p>
          </div>
        </div>
        ${renderTutorChat(context, "overlay")}
      </aside>
    </div>
  `;
}

function renderReportOverlay(screen) {
  const pageLabel = `${capitalize(screen.kind)} ${state.course.screenIndex + 1} of ${state.course.screens.length}`;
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
        ${state.report.sent ? `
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
              ${state.report.pending ? "disabled" : ""}
              required
            >${escapeHTML(state.report.draft)}</textarea>
            ${state.report.error ? `<p class="report-error" role="alert">${escapeHTML(state.report.error)}</p>` : ""}
            <div class="report-actions">
              <button class="button" data-action="close-report" type="button" ${state.report.pending ? "disabled" : ""}>Cancel</button>
              <button class="button primary-button" type="submit" ${state.report.pending ? "disabled" : ""}>${state.report.pending ? "Sending…" : "Send report"}</button>
            </div>
          </form>
        `}
      </aside>
    </div>
  `;
}

function renderDebugOverlay() {
  const raw = state.debug.data ? JSON.stringify(state.debug.data, null, 2) : "";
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
        ${state.debug.pending ? `<p class="debug-loading" role="status">Loading the source node…</p>` : ""}
        ${state.debug.error ? `<p class="report-error" role="alert">${escapeHTML(state.debug.error)}</p>` : ""}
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
  const pending = state.tutor.pending.has(context);
  const isGeneral = isGeneralTutorContext(context);
  const isEnrollment = context.startsWith("enroll:");
  const isReading = context.startsWith("reading:");
  return `
    <div class="tutor-chat tutor-chat-${variant}">
      <div class="tutor-messages" aria-live="polite" aria-relevant="additions">
        ${messages.map((message, messageIndex) => `
          <div class="chat-message ${message.role === "learner" ? "learner-message" : "tutor-message"} ${message.error ? "chat-error" : ""}">
            <span class="message-speaker">${message.role === "learner" ? "You" : message.error ? "Note" : "Tutor"}</span>
            <div>${renderProse(message.text)}</div>
            ${message.goalUpdated ? `
              <div class="chat-goal-update-row">
                <span class="chat-goal-update">${escapeHTML(message.goalUpdateLabel || "Goal updated")}</span>
                ${message.goalUndoAvailable ? `
                  <button
                    class="chat-goal-undo"
                    data-action="undo-tutor-goal-update"
                    data-context="${escapeAttribute(context)}"
                    data-message-index="${messageIndex}"
                    type="button"
                    ${message.goalUndoPending ? "disabled" : ""}
                  >${message.goalUndoPending ? "Undoing…" : "Undo"}</button>
                ` : ""}
              </div>
              ${message.goalUndoError ? `<p class="chat-goal-undo-error" role="alert">${escapeHTML(message.goalUndoError)}</p>` : ""}
            ` : ""}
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
        <label class="sr-only" for="tutor-input-${escapeAttribute(safeID(context))}">${isGeneral ? "Ask a general question" : isReading ? "Ask about this reading page" : "Ask about this lesson"}</label>
        <textarea
          id="tutor-input-${escapeAttribute(safeID(context))}"
          name="question"
          rows="2"
          placeholder="${isEnrollment ? "How does this course fit your goals?" : isGeneral ? "Ask about your plan or courses…" : isReading ? "Ask about a word or passage…" : "Ask about this page…"}"
          ${pending ? "disabled" : ""}
          required
        >${escapeHTML(tutorDraft(context))}</textarea>
        <button type="submit" ${pending ? "disabled" : ""} aria-label="Send question"><span aria-hidden="true">↑</span></button>
      </form>
      <p class="tutor-fine-print">${isGeneral ? "The tutor can set or revise a goal when you ask it to." : isReading ? "Uses this page and its reading prompt. Later pages stay sealed." : "For concepts and examples. Tutor help pauses during problems."}</p>
    </div>
  `;
}

function renderInnerHeader(title, subtitle) {
  void title;
  void subtitle;
  return "";
}

function renderFooter() {
  return `
    <footer class="site-footer">
      <span>aris.study</span><span aria-hidden="true">·</span><span>Learn by doing</span>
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
    ? `${progress.ready} of ${progress.total} learning nodes ready`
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

  if (action === "close-tutor" && target.closest("[data-tutor-dialog]") && !target.closest("button[data-action='close-tutor']")) {
    return;
  }
  if (action === "close-report" && actionElement.classList.contains("report-backdrop") && target.closest("[data-report-dialog]")) {
    return;
  }
  if (action === "close-debug" && actionElement.classList.contains("debug-backdrop") && target.closest("[data-debug-dialog]")) {
    return;
  }
  if (action === "close-mobile-nav" && actionElement.classList.contains("mobile-nav-backdrop") && target.closest("[data-mobile-nav-panel]")) {
    return;
  }
  if (action === "cancel-reading-annotation" && actionElement.classList.contains("reading-note-layer") && target.closest("[data-reading-annotation-dialog]")) {
    return;
  }
  if (action === "cancel-reading-stage-response" && actionElement.classList.contains("reading-stage-response-layer") && target.closest("[data-reading-stage-response-dialog]")) {
    return;
  }

  switch (action) {
    case "onboarding-next":
      if (onboardingIsOpen() && !state.onboarding.pending) {
        state.onboarding.step = Math.min(ONBOARDING_STEP_COUNT - 1, state.onboarding.step + 1);
        state.onboarding.error = "";
        render();
      }
      break;
    case "onboarding-back":
      if (onboardingIsOpen() && !state.onboarding.pending) {
        state.onboarding.step = Math.max(0, state.onboarding.step - 1);
        state.onboarding.error = "";
        render();
      }
      break;
    case "reload":
      window.location.reload();
      break;
    case "logout":
      if (actionElement instanceof HTMLButtonElement) actionElement.disabled = true;
      try {
        await api.logout();
        window.location.assign("/");
      } catch (error) {
        state.product.error = errorMessage(error);
        if (actionElement instanceof HTMLButtonElement) actionElement.disabled = false;
        render();
      }
      break;
    case "dashboard":
      event.preventDefault();
      if (state.chrome.mobileNavOpen) await closeMobileNav({ restoreFocus: false });
      showDashboard();
      break;
    case "toggle-mobile-nav":
      if (state.chrome.mobileNavOpen) {
        await closeMobileNav();
        break;
      }
      state.chrome.mobileNavClosing = false;
      state.chrome.mobileNavOpen = true;
      state.product.searchOpen = false;
      render();
      requestAnimationFrame(() => root.querySelector(".mobile-dashboard-nav [data-action='close-mobile-nav']")?.focus());
      break;
    case "close-mobile-nav":
      await closeMobileNav();
      break;
    case "open-general-tutor":
      if (state.chrome.mobileNavOpen) await closeMobileNav({ restoreFocus: false });
      invalidateRouteLoads();
      state.product.searchOpen = false;
      state.tutor.open = false;
      state.route.view = "tutor";
      renderAndTop();
      break;
    case "focus-page-tutor": {
      const context = state.route.view === "enroll" ? `enroll:${state.route.enrollmentCourseID}` : "general";
      const input = root.querySelector(`[data-context="${CSS.escape(context)}"] textarea`);
      input?.scrollIntoView({ behavior: window.matchMedia("(prefers-reduced-motion: reduce)").matches ? "auto" : "smooth", block: "center" });
      input?.focus({ preventScroll: true });
      break;
    }
    case "toggle-catalog-search":
      if (state.chrome.mobileNavOpen) await closeMobileNav({ restoreFocus: false });
      state.product.searchOpen = !state.product.searchOpen;
      if (state.product.searchOpen) state.product.error = "";
      render();
      if (state.product.searchOpen) requestAnimationFrame(focusCatalogSearchInput);
      break;
    case "close-catalog-search":
      closeCatalogSearch();
      break;
    case "courses":
      if (state.chrome.mobileNavOpen) await closeMobileNav({ restoreFocus: false });
      invalidateRouteLoads();
      state.product.searchOpen = false;
      state.route.view = "courses";
      state.tutor.open = false;
      renderAndTop();
      break;
    case "activities":
      if (state.chrome.mobileNavOpen) await closeMobileNav({ restoreFocus: false });
      invalidateRouteLoads();
      state.product.searchOpen = false;
      state.route.view = "activities";
      state.workspace.error = "";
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
    case "finalize-activity":
      await finalizeActivityAttempt();
      break;
    case "queue-assessment":
      await queueWorkspaceAssessment();
      break;
    case "queue-stage-assessment":
      await queueWorkspaceAssessment();
      break;
    case "refresh-assessment":
      await refreshWorkspaceAssessment();
      break;
    case "advance-assessment":
      await advanceAssessedStage();
      break;
    case "reading-previous-page":
      changeReadingPage(-1);
      break;
    case "reading-next-page":
      changeReadingPage(1);
      break;
    case "advance-reading-stage": {
      event.preventDefault();
      const form = actionElement.closest("[data-reading-advance-form]");
      if (form instanceof HTMLFormElement && !actionElement.hasAttribute("disabled")) form.requestSubmit();
      break;
    }
    case "open-reading-stage-response": {
      if (!actionElement.hasAttribute("disabled")) openReadingStageResponse();
      break;
    }
    case "cancel-reading-stage-response":
      closeReadingStageResponse();
      break;
    case "revise-reading-stage-response":
      if (state.reading.stageFeedback) {
        state.reading.stageFeedback = { ...state.reading.stageFeedback, revising: true, assistanceUsed: true, error: "" };
      }
      render();
      requestAnimationFrame(() => root.querySelector(state.reading.stageResponseOpen ? "#reading-stage-explanation" : "#workspace-response")?.focus());
      break;
    case "toggle-reading-response":
      state.reading.responseOpen = !state.reading.responseOpen;
      if (state.reading.responseOpen) initializeReadingResponseDraft();
      render();
      if (state.reading.responseOpen) requestAnimationFrame(() => root.querySelector("#workspace-response")?.focus());
      break;
    case "toggle-reading-highlight": {
      const highlightID = actionElement.dataset.readingHighlightToggle || "";
      const visible = toggleReadingHighlight(root, highlightID);
      if (visible) state.reading.visibleHighlightIDs.add(highlightID);
      else state.reading.visibleHighlightIDs.delete(highlightID);
      break;
    }
    case "toggle-reading-prompt":
      state.reading.promptCollapsed = !state.reading.promptCollapsed;
      render();
      requestAnimationFrame(clampReadingPromptToViewport);
      break;
    case "use-reading-selection":
      openReadingAnnotationFromDraft();
      break;
    case "cancel-reading-annotation":
      closeReadingAnnotationComposer();
      break;
    case "refresh-attempt":
      await openActivityAttempt(state.workspace.attempt?.id || "");
      break;
    case "knowledge-map":
      if (state.chrome.mobileNavOpen) await closeMobileNav({ restoreFocus: false });
      state.route.progressCourseID = "";
      await openKnowledgeMap();
      break;
    case "course-progress":
      state.route.progressCourseID = state.course.active?.id || "";
      await openKnowledgeMap();
      break;
    case "return-to-course":
      invalidateRouteLoads();
      state.route.progressCourseID = "";
      state.route.view = state.course.active ? "course" : "dashboard";
      renderAndTop();
      break;
    case "learning-plan":
      if (state.chrome.mobileNavOpen) await closeMobileNav({ restoreFocus: false });
      invalidateRouteLoads();
      state.route.view = "plan";
      state.product.error = "";
      renderAndTop();
      break;
    case "placement-report":
      await openPlacementReport(actionElement.dataset.courseId || "");
      break;
    case "start-today":
      await startTodayCandidate(actionElement.dataset.candidateId || "");
      break;
    case "toggle-alternatives":
      state.course.alternativesOpen = !state.course.alternativesOpen;
      render();
      break;
    case "remove-goal":
      await removeLearningGoal(actionElement.dataset.goalId || "");
      break;
    case "undo-tutor-goal-update":
      await undoTutorGoalUpdate(
        actionElement.dataset.context || "general",
        Number(actionElement.dataset.messageIndex),
      );
      break;
    case "resume-after-debrief":
      invalidateRouteLoads();
      state.route.view = state.course.active ? "course" : "dashboard";
      renderAndTop();
      break;
    case "profile":
      if (state.chrome.mobileNavOpen) await closeMobileNav({ restoreFocus: false });
      invalidateRouteLoads();
      state.route.progressCourseID = "";
      state.product.searchOpen = false;
      state.route.view = "profile";
      state.tutor.open = false;
      renderAndTop();
      break;
    case "open-course":
      if (state.chrome.mobileNavOpen) await closeMobileNav({ restoreFocus: false });
      await openCourse(actionElement.dataset.courseId || "");
      break;
    case "enroll-course":
      openEnrollment(actionElement.dataset.courseId || "");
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
      await moveToScreen(previousScreenIndex(state.course.screenIndex, state.course.screens.length));
      break;
    case "next-screen":
      await handleNextScreen();
      break;
    case "start-lesson-bet":
      await startLessonBet();
      break;
    case "dismiss-bet-tip":
      dismissLessonBetTip();
      break;
    case "open-tutor":
      if (!contextualTutorAvailable()) break;
      state.tutor.open = true;
      state.report.open = false;
      state.debug.open = false;
      render();
      requestAnimationFrame(() => root.querySelector(".tutor-overlay textarea")?.focus());
      break;
    case "close-tutor":
      state.tutor.open = false;
      render();
      requestAnimationFrame(() => root.querySelector(".app-tutor-control")?.focus());
      break;
    case "open-report":
      state.tutor.open = false;
      state.debug.open = false;
      state.report.open = true;
      state.report.draft = "";
      state.report.sent = false;
      state.report.error = "";
      render();
      requestAnimationFrame(() => root.querySelector(".report-dialog textarea")?.focus());
      break;
    case "close-report":
      if (!state.report.pending) {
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
    case "open-problem-support":
      await openProblemSupport();
      break;
    case "defer-problem":
      await deferCurrentProblem();
      break;
    case "open-reference":
      await openReference();
      break;
    case "open-image":
      openImageViewer(actionElement);
      break;
    case "image-zoom-in":
      changeImageZoom(1);
      break;
    case "image-zoom-out":
      changeImageZoom(-1);
      break;
    case "image-zoom-reset":
      resetImageZoom();
      break;
    case "close-image":
      if (target.closest("[data-image-pan-viewport]")) {
        break;
      }
      closeImageViewer();
      break;
  }
}

function openImageViewer(element) {
  const src = element.dataset.imageSrc || "";
  if (!src) {
    return;
  }
  state.tutor.open = false;
  state.report.open = false;
  state.debug.open = false;
  state.chrome.imageViewer = {
    src,
    alt: element.dataset.imageAlt || "Instructional image",
    assetID: element.dataset.assetId || "",
    zoom: 1,
    baseWidth: 0,
    baseHeight: 0,
  };
  state.chrome.imageDrag = null;
  render();
}

function closeImageViewer() {
  const assetID = state.chrome.imageViewer?.assetID || "";
  state.chrome.imageViewer = null;
  state.chrome.imageDrag = null;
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
    const horizontalMargin = Math.min(32, viewport.clientWidth * 0.08);
    const verticalMargin = Math.min(112, viewport.clientHeight * 0.16);
    const size = containImageSize(
      image.naturalWidth,
      image.naturalHeight,
      Math.max(1, viewport.clientWidth - horizontalMargin),
      Math.max(1, viewport.clientHeight - verticalMargin),
    );
    if (!size.width || !size.height) {
      return;
    }
    state.chrome.imageViewer.baseWidth = size.width;
    state.chrome.imageViewer.baseHeight = size.height;
    applyImageZoom({ center: true });
  };
  if (image.complete && image.naturalWidth > 0) {
    sizeAndCenter();
  } else {
    image.addEventListener("load", sizeAndCenter, { once: true });
  }
}

function applyImageZoom({ center = false, anchor = null } = {}) {
  const viewer = state.chrome.imageViewer;
  const viewport = root.querySelector("[data-image-pan-viewport]");
  const image = root.querySelector("[data-image-pan-source]");
  if (!viewer?.baseWidth || !viewer?.baseHeight || !(viewport instanceof HTMLElement) || !(image instanceof HTMLImageElement)) return;
  const priorWidth = Math.max(1, image.getBoundingClientRect().width || viewer.baseWidth);
  const priorHeight = Math.max(1, image.getBoundingClientRect().height || viewer.baseHeight);
  const priorMarginLeft = Math.max(0, (viewport.clientWidth - priorWidth) / 2);
  const priorMarginTop = Math.max(0, (viewport.clientHeight - priorHeight) / 2);
  const zoomAnchor = anchor || {
    imageX: (viewport.scrollLeft + viewport.clientWidth / 2 - priorMarginLeft) / priorWidth,
    imageY: (viewport.scrollTop + viewport.clientHeight / 2 - priorMarginTop) / priorHeight,
    viewportX: viewport.clientWidth / 2,
    viewportY: viewport.clientHeight / 2,
  };
  const layout = imageZoomLayout(
    viewer.baseWidth,
    viewer.baseHeight,
    viewer.zoom,
    viewport.clientWidth,
    viewport.clientHeight,
    center ? null : zoomAnchor,
  );
  image.style.width = `${layout.width}px`;
  image.style.height = `${layout.height}px`;
  image.style.marginLeft = `${layout.marginLeft}px`;
  image.style.marginTop = `${layout.marginTop}px`;
  viewport.scrollLeft = layout.scrollLeft;
  viewport.scrollTop = layout.scrollTop;
  const out = root.querySelector("[data-action='image-zoom-out']");
  const reset = root.querySelector("[data-action='image-zoom-reset']");
  const input = root.querySelector("[data-action='image-zoom-in']");
  if (out instanceof HTMLButtonElement) out.disabled = viewer.zoom <= minimumImageZoom;
  if (reset instanceof HTMLButtonElement) reset.disabled = viewer.zoom === minimumImageZoom;
  if (input instanceof HTMLButtonElement) input.disabled = viewer.zoom >= maximumImageZoom;
}

function changeImageZoom(direction) {
  if (!state.chrome.imageViewer) return;
  const current = state.chrome.imageViewer.zoom;
  const next = direction > 0
    ? imageZoomSteps.find((value) => value > current + 0.01) || maximumImageZoom
    : [...imageZoomSteps].reverse().find((value) => value < current - 0.01) || minimumImageZoom;
  state.chrome.imageViewer.zoom = next;
  applyImageZoom();
}

function resetImageZoom() {
  if (!state.chrome.imageViewer) return;
  state.chrome.imageViewer.zoom = minimumImageZoom;
  applyImageZoom({ center: true });
}

function handleImagePointerDown(event) {
  const target = event.target;
  if (!(target instanceof Element) || event.button !== 0 || !state.chrome.imageViewer) {
    return;
  }
  const viewport = target.closest("[data-image-pan-viewport]");
  if (!(viewport instanceof HTMLElement)) {
    return;
  }
  const existingGesture = state.chrome.imageDrag;
  if (existingGesture && existingGesture.viewport !== viewport) {
    return;
  }
  event.preventDefault();
  const gesture = existingGesture || {
    viewport,
    pointers: new Map(),
    mode: "pan",
    pan: null,
    pinch: null,
  };
  if (gesture.pointers.has(event.pointerId) || gesture.pointers.size >= 2) {
    return;
  }
  gesture.pointers.set(event.pointerId, { x: event.clientX, y: event.clientY });
  state.chrome.imageDrag = gesture;
  try {
    viewport.setPointerCapture(event.pointerId);
  } catch {
    // Pointer capture can disappear if the viewer closes during pointerdown.
  }
  if (gesture.pointers.size === 1) {
    startImagePan(gesture, event.pointerId);
    return;
  }
  if (!startImagePinch(gesture)) {
    gesture.pointers.delete(event.pointerId);
    releaseImagePointer(viewport, event.pointerId);
  }
}

function handleImagePointerMove(event) {
  const gesture = state.chrome.imageDrag;
  const pointer = gesture?.pointers.get(event.pointerId);
  if (!gesture || !pointer) {
    return;
  }
  event.preventDefault();
  pointer.x = event.clientX;
  pointer.y = event.clientY;
  if (gesture.mode === "pinch" && gesture.pinch) {
    const [firstID, secondID] = gesture.pinch.pointerIDs;
    const first = gesture.pointers.get(firstID);
    const second = gesture.pointers.get(secondID);
    const viewer = state.chrome.imageViewer;
    if (!first || !second || !viewer) return;
    const distance = imagePointerDistance(first, second);
    const midpoint = imagePointerMidpoint(first, second);
    const bounds = gesture.viewport.getBoundingClientRect();
    viewer.zoom = pinchImageZoom(
      gesture.pinch.startZoom,
      gesture.pinch.startDistance,
      distance,
      minimumImageZoom,
      maximumImageZoom,
    );
    applyImageZoom({
      anchor: {
        imageX: gesture.pinch.imageX,
        imageY: gesture.pinch.imageY,
        viewportX: midpoint.x - bounds.left,
        viewportY: midpoint.y - bounds.top,
      },
    });
    return;
  }
  const pan = gesture.pan;
  if (!pan || pan.pointerID !== event.pointerId) return;
  const deltaX = event.clientX - pan.startX;
  const deltaY = event.clientY - pan.startY;
  gesture.viewport.scrollLeft = pan.scrollLeft - deltaX;
  gesture.viewport.scrollTop = pan.scrollTop - deltaY;
}

function handleImagePointerEnd(event) {
  finishImagePointer(event);
}

function handleImagePointerCancel(event) {
  finishImagePointer(event);
}

function startImagePan(gesture, pointerID) {
  const pointer = gesture.pointers.get(pointerID);
  if (!pointer) return;
  gesture.mode = "pan";
  gesture.pan = {
    pointerID,
    startX: pointer.x,
    startY: pointer.y,
    scrollLeft: gesture.viewport.scrollLeft,
    scrollTop: gesture.viewport.scrollTop,
  };
  gesture.pinch = null;
  gesture.viewport.classList.add("is-dragging");
  gesture.viewport.classList.remove("is-pinching");
}

function startImagePinch(gesture) {
  const entries = [...gesture.pointers.entries()].slice(0, 2);
  const viewer = state.chrome.imageViewer;
  if (entries.length < 2 || !viewer?.baseWidth || !viewer?.baseHeight) {
    return false;
  }
  const [[firstID, first], [secondID, second]] = entries;
  const startDistance = imagePointerDistance(first, second);
  if (startDistance <= 0) {
    return false;
  }
  const midpoint = imagePointerMidpoint(first, second);
  const bounds = gesture.viewport.getBoundingClientRect();
  const viewportX = midpoint.x - bounds.left;
  const viewportY = midpoint.y - bounds.top;
  const width = viewer.baseWidth * viewer.zoom;
  const height = viewer.baseHeight * viewer.zoom;
  const marginLeft = Math.max(0, (gesture.viewport.clientWidth - width) / 2);
  const marginTop = Math.max(0, (gesture.viewport.clientHeight - height) / 2);
  gesture.mode = "pinch";
  gesture.pan = null;
  gesture.pinch = {
    pointerIDs: [firstID, secondID],
    startDistance,
    startZoom: viewer.zoom,
    imageX: clamp((gesture.viewport.scrollLeft + viewportX - marginLeft) / width, 0, 1),
    imageY: clamp((gesture.viewport.scrollTop + viewportY - marginTop) / height, 0, 1),
  };
  gesture.viewport.classList.remove("is-dragging");
  gesture.viewport.classList.add("is-pinching");
  return true;
}

function finishImagePointer(event) {
  const gesture = state.chrome.imageDrag;
  if (!gesture?.pointers.has(event.pointerId)) {
    return;
  }
  gesture.pointers.delete(event.pointerId);
  releaseImagePointer(gesture.viewport, event.pointerId);
  if (gesture.pointers.size === 0) {
    gesture.viewport.classList.remove("is-dragging", "is-pinching");
    state.chrome.imageDrag = null;
    return;
  }
  const [remainingPointerID] = gesture.pointers.keys();
  startImagePan(gesture, remainingPointerID);
}

function releaseImagePointer(viewport, pointerID) {
  if (viewport.hasPointerCapture(pointerID)) {
    viewport.releasePointerCapture(pointerID);
  }
}

function imagePointerDistance(first, second) {
  return Math.hypot(second.x - first.x, second.y - first.y);
}

function imagePointerMidpoint(first, second) {
  return {
    x: (first.x + second.x) / 2,
    y: (first.y + second.y) / 2,
  };
}

function handleMobileNavPointerDown(event) {
  const target = event.target;
  if (!(target instanceof Element) || !mobileNavigationEnabled() || state.chrome.mobileNavOpen || !window.matchMedia("(max-width: 720px)").matches) {
    return;
  }
  const edge = target.closest("[data-mobile-edge-swipe]");
  if (!(edge instanceof HTMLElement)) return;
  state.chrome.mobileNavGesture = {
    pointerID: event.pointerId,
    edge,
    startX: event.clientX,
    startY: event.clientY,
    active: false,
    cancelled: false,
  };
}

function handleMobileNavPointerMove(event) {
  const gesture = state.chrome.mobileNavGesture;
  if (!gesture || gesture.pointerID !== event.pointerId || gesture.cancelled) return;
  const deltaX = Math.max(0, event.clientX - gesture.startX);
  const deltaY = event.clientY - gesture.startY;
  if (!gesture.active && Math.abs(deltaY) > 12 && Math.abs(deltaY) > deltaX) {
    gesture.cancelled = true;
    return;
  }
  if (!gesture.active && deltaX > 10 && deltaX > Math.abs(deltaY) * 1.15) {
    gesture.active = true;
    gesture.edge.setPointerCapture(event.pointerId);
  }
  if (!gesture.active) return;
  event.preventDefault();
  const panel = root.querySelector(".mobile-dashboard-nav");
  const backdrop = root.querySelector(".mobile-nav-backdrop");
  if (!(panel instanceof HTMLElement) || !(backdrop instanceof HTMLElement)) return;
  const width = Math.max(1, panel.getBoundingClientRect().width);
  const progress = Math.min(1, deltaX / width);
  panel.style.transform = `translateX(${Math.round(-width + Math.min(deltaX, width))}px)`;
  backdrop.style.background = `rgb(20 17 13 / ${Math.round(progress * 36)}%)`;
}

function handleMobileNavPointerEnd(event) {
  const gesture = state.chrome.mobileNavGesture;
  if (!gesture || gesture.pointerID !== event.pointerId) return;
  const direction = gesture.cancelled ? "" : horizontalSwipeDirection(
    gesture.startX,
    gesture.startY,
    event.clientX,
    event.clientY,
    54,
  );
  if (gesture.edge.hasPointerCapture(event.pointerId)) gesture.edge.releasePointerCapture(event.pointerId);
  state.chrome.mobileNavGesture = null;
  if (direction === "right") {
    if (state.chrome.mobileNavCloseTimer) window.clearTimeout(state.chrome.mobileNavCloseTimer);
    state.chrome.mobileNavCloseTimer = 0;
    state.chrome.mobileNavClosing = false;
    state.chrome.mobileNavOpen = true;
    state.product.searchOpen = false;
    render();
    requestAnimationFrame(() => root.querySelector(".mobile-dashboard-nav [data-action='close-mobile-nav']")?.focus());
    return;
  }
  resetMobileNavGestureStyles();
}

function handleMobileNavPointerCancel(event) {
  if (state.chrome.mobileNavGesture?.pointerID !== event.pointerId) return;
  state.chrome.mobileNavGesture = null;
  resetMobileNavGestureStyles();
}

function resetMobileNavGestureStyles() {
  const panel = root.querySelector(".mobile-dashboard-nav");
  const backdrop = root.querySelector(".mobile-nav-backdrop");
  if (panel instanceof HTMLElement) panel.style.removeProperty("transform");
  if (backdrop instanceof HTMLElement) backdrop.style.removeProperty("background");
}

function closeMobileNav({ restoreFocus = true } = {}) {
  if (!state.chrome.mobileNavOpen) return Promise.resolve();
  if (state.chrome.mobileNavClosing) {
    const wait = window.matchMedia("(prefers-reduced-motion: reduce)").matches ? 1 : 160;
    return new Promise((resolve) => window.setTimeout(resolve, wait));
  }
  state.chrome.mobileNavClosing = true;
  state.chrome.mobileNavGesture = null;
  render();
  const wait = window.matchMedia("(prefers-reduced-motion: reduce)").matches ? 1 : 160;
  return new Promise((resolve) => {
    state.chrome.mobileNavCloseTimer = window.setTimeout(() => {
      state.chrome.mobileNavOpen = false;
      state.chrome.mobileNavClosing = false;
      state.chrome.mobileNavCloseTimer = 0;
      render();
      if (restoreFocus) requestAnimationFrame(() => root.querySelector("[data-action='toggle-mobile-nav']")?.focus());
      resolve();
    }, wait);
  });
}

function handleReadingPointerDown(event) {
  const target = event.target;
  if (!(target instanceof Element) || state.route.view !== "activity" || state.workspace.attempt?.definition?.kind !== "reading") return;
  const promptHandle = target.closest("[data-reading-prompt-handle]");
  if (promptHandle instanceof HTMLElement) {
    const bubble = promptHandle.closest(".reading-prompt-bubble");
    if (!(bubble instanceof HTMLElement)) return;
    event.preventDefault();
    promptHandle.setPointerCapture(event.pointerId);
    const bounds = bubble.getBoundingClientRect();
    state.reading.promptDrag = {
      pointerID: event.pointerId,
      handle: promptHandle,
      bubble,
      offsetX: event.clientX - bounds.left,
      offsetY: event.clientY - bounds.top,
    };
    return;
  }
  if (event.pointerType !== "touch" || target.closest("button, input, textarea, select, form, a")) return;
  if (target.closest("[data-reading-segment-body]")) return;
  const deck = target.closest("[data-reading-page-deck]");
  if (!(deck instanceof HTMLElement)) return;
  state.reading.pageSwipe = {
    pointerID: event.pointerId,
    deck,
    startX: event.clientX,
    startY: event.clientY,
    active: false,
    cancelled: false,
  };
}

function handleReadingPointerMove(event) {
  const drag = state.reading.promptDrag;
  if (drag?.pointerID === event.pointerId) {
    event.preventDefault();
    const margin = 8;
    const viewport = visualViewportBounds();
    const x = clamp(event.clientX - drag.offsetX, viewport.left + margin, Math.max(viewport.left + margin, viewport.right - drag.bubble.offsetWidth - margin));
    const minimumTop = readingPromptMinimumTop(viewport, margin);
    const y = clamp(event.clientY - drag.offsetY, minimumTop, Math.max(minimumTop, viewport.bottom - drag.bubble.offsetHeight - margin));
    drag.bubble.style.left = `${Math.round(x)}px`;
    drag.bubble.style.top = `${Math.round(y)}px`;
    drag.bubble.style.right = "auto";
    state.reading.promptPosition = { x, y };
    return;
  }
  const swipe = state.reading.pageSwipe;
  if (!swipe || swipe.pointerID !== event.pointerId || swipe.cancelled) return;
  const deltaX = event.clientX - swipe.startX;
  const deltaY = event.clientY - swipe.startY;
  if (!swipe.active && Math.abs(deltaY) > 14 && Math.abs(deltaY) > Math.abs(deltaX)) {
    swipe.cancelled = true;
    return;
  }
  if (!swipe.active && Math.abs(deltaX) > 16 && Math.abs(deltaX) > Math.abs(deltaY) * 1.15) {
    swipe.active = true;
    swipe.deck.setPointerCapture(event.pointerId);
  }
  if (!swipe.active) return;
  event.preventDefault();
  const page = swipe.deck.querySelector("[data-reading-page]");
  if (page instanceof HTMLElement) {
    const resistance = Math.max(-110, Math.min(110, deltaX * 0.42));
    page.style.transform = `translateX(${resistance}px) rotate(${resistance / 90}deg)`;
  }
}

function handleReadingPointerEnd(event) {
  const drag = state.reading.promptDrag;
  if (drag?.pointerID === event.pointerId) {
    if (drag.handle.hasPointerCapture(event.pointerId)) drag.handle.releasePointerCapture(event.pointerId);
    state.reading.promptDrag = null;
    return;
  }
  const swipe = state.reading.pageSwipe;
  if (swipe?.pointerID === event.pointerId) {
    const direction = swipe.cancelled ? "" : horizontalSwipeDirection(
      swipe.startX,
      swipe.startY,
      event.clientX,
      event.clientY,
    );
    if (swipe.deck.hasPointerCapture(event.pointerId)) swipe.deck.releasePointerCapture(event.pointerId);
    const page = swipe.deck.querySelector("[data-reading-page]");
    if (page instanceof HTMLElement) page.style.removeProperty("transform");
    state.reading.pageSwipe = null;
    if (direction) {
      changeReadingPage(direction === "left" ? 1 : -1);
      return;
    }
  }
  scheduleReadingSelectionCapture({
    openComposer: event.pointerType !== "touch",
    delays: event.pointerType === "touch" ? [60, 220, 480] : [0, 100],
  });
}

function handleReadingPointerCancel(event) {
  if (state.reading.promptDrag?.pointerID === event.pointerId) {
    state.reading.promptDrag = null;
  }
  if (state.reading.pageSwipe?.pointerID === event.pointerId) {
    const page = state.reading.pageSwipe.deck.querySelector("[data-reading-page]");
    if (page instanceof HTMLElement) page.style.removeProperty("transform");
    state.reading.pageSwipe = null;
  }
}

function clampReadingPromptToViewport() {
  const bubble = root.querySelector(".reading-prompt-bubble");
  if (!(bubble instanceof HTMLElement)) return;
  const viewport = visualViewportBounds();
  const bounds = bubble.getBoundingClientRect();
  const margin = 8;
  const x = clamp(bounds.left, viewport.left + margin, Math.max(viewport.left + margin, viewport.right - bounds.width - margin));
  const minimumTop = readingPromptMinimumTop(viewport, margin);
  const y = clamp(bounds.top, minimumTop, Math.max(minimumTop, viewport.bottom - bounds.height - margin));
  bubble.style.left = `${Math.round(x)}px`;
  bubble.style.top = `${Math.round(y)}px`;
  bubble.style.right = "auto";
  state.reading.promptPosition = { x, y };
}

function readingPromptMinimumTop(viewport, margin = 8) {
  const header = root.querySelector(".app-header");
  const headerBottom = header instanceof HTMLElement ? header.getBoundingClientRect().bottom : viewport.top;
  const progressLabel = root.querySelector(".reading-progress-shell > span");
  const progressBottom = progressLabel instanceof HTMLElement ? progressLabel.getBoundingClientRect().bottom : viewport.top;
  return Math.max(viewport.top + margin, headerBottom + 12, progressBottom + 12);
}

function visualViewportBounds() {
  const viewport = window.visualViewport;
  const left = Number(viewport?.offsetLeft || 0);
  const top = Number(viewport?.offsetTop || 0);
  return {
    left,
    top,
    right: left + Number(viewport?.width || window.innerWidth),
    bottom: top + Number(viewport?.height || window.innerHeight),
  };
}

function handleReadingSelectionKeyUp(event) {
  if (event.shiftKey && state.route.view === "activity" && state.workspace.attempt?.definition?.kind === "reading") {
    scheduleReadingSelectionCapture({ openComposer: true, delays: [0, 80] });
  }
}

function handleReadingSelectionChange() {
  if (state.route.view !== "activity" || state.workspace.attempt?.definition?.kind !== "reading" || state.reading.annotationComposer) return;
  scheduleReadingSelectionCapture({ openComposer: false, delays: [120, 320] });
}

function scheduleReadingSelectionCapture({ openComposer = false, delays = [0] } = {}) {
  window.clearTimeout(state.reading.selectionCaptureTimer);
  const remaining = [...delays];
  const attemptCapture = () => {
    if (captureReadingSelectionFromDOM({ openComposer }) || !remaining.length) return;
    state.reading.selectionCaptureTimer = window.setTimeout(attemptCapture, remaining.shift());
  };
  state.reading.selectionCaptureTimer = window.setTimeout(attemptCapture, remaining.shift() || 0);
}

function captureReadingSelectionFromDOM({ openComposer = false } = {}) {
  if (state.route.view !== "activity" || state.reading.annotationComposer || state.workspace.pending || state.workspace.attempt?.definition?.kind !== "reading") return false;
  const selection = window.getSelection();
  if (!selection || selection.rangeCount !== 1 || selection.isCollapsed) return false;
  const anchorElement = selection.anchorNode?.nodeType === Node.ELEMENT_NODE ? selection.anchorNode : selection.anchorNode?.parentElement;
  const source = anchorElement instanceof Element ? anchorElement.closest("[data-reading-segment-body]") : null;
  if (!(source instanceof HTMLElement)) return false;
  const offsets = readingSelectionOffsets(source, selection);
  if (!offsets) return false;
  state.reading.selectionDraft = {
    segmentID: source.dataset.segmentId || "",
    startOffset: offsets.startOffset,
    endOffset: offsets.endOffset,
    quote: truncateText(offsets.quote.trim(), 180),
  };
  state.workspace.error = "";
  if (openComposer) openReadingAnnotationFromDraft();
  else updateReadingSelectionAction();
  return true;
}

function updateReadingSelectionAction() {
  const draft = state.reading.selectionDraft;
  const button = root.querySelector("[data-reading-selection-action]");
  if (!draft || !(button instanceof HTMLButtonElement)) return;
  button.hidden = false;
  button.title = `Add a note to “${truncateText(draft.quote, 60)}”`;
  button.setAttribute("aria-label", "Add a note to the highlighted text");
}

function openReadingAnnotationFromDraft() {
  const draft = state.reading.selectionDraft;
  if (!draft || state.reading.annotationComposer || state.workspace.pending) return;
  state.reading.annotationComposer = { ...draft };
  state.reading.selectionDraft = null;
  persistReadingAnnotationDraft();
  window.getSelection()?.removeAllRanges();
  render();
  requestAnimationFrame(() => root.querySelector("#reading-note-body")?.focus());
}

function closeReadingAnnotationComposer() {
  const attempt = state.workspace.attempt;
  const stage = activityStageState(attempt).stage;
  const segmentID = state.reading.annotationComposer?.segmentID || "";
  state.reading.annotationComposer = null;
  state.reading.selectionDraft = null;
  clearReadingAnnotationDraft(attempt, stage);
  render();
  if (segmentID) requestAnimationFrame(() => root.querySelector(`[data-reading-segment-body][data-segment-id="${CSS.escape(segmentID)}"]`)?.focus());
}

function openReadingStageResponse() {
  if (state.workspace.pending || state.reading.stageResponseOpen) return;
  const stage = activityStageState(state.workspace.attempt).stage;
  if (!stage) return;
  if (state.reading.stageResponseDraft?.stageID !== stage.id) {
    state.reading.stageResponseDraft = { stageID: stage.id, response: "", citationKeys: defaultReadingCitationKeys(stage) };
    state.reading.stageFeedback = null;
  }
  state.reading.stageResponseOpen = true;
  state.reading.stageResponseAnimate = true;
  state.reading.responseOpen = false;
  state.workspace.error = "";
  render();
  requestAnimationFrame(() => {
    state.reading.stageResponseAnimate = false;
    root.querySelector("#reading-stage-explanation")?.focus();
  });
}

function closeReadingStageResponse() {
  state.reading.stageResponseOpen = false;
  state.reading.stageResponseAnimate = false;
  render();
  requestAnimationFrame(() => root.querySelector("[data-action='open-reading-stage-response']")?.focus());
}

function initializeReadingResponseDraft() {
  const stage = activityStageState(state.workspace.attempt).stage;
  if (!stage || state.reading.stageResponseDraft?.stageID === stage.id) return;
  const revision = currentArtifactRevision(state.workspace.artifact);
  state.reading.stageResponseDraft = {
    stageID: stage.id,
    response: revision?.body || "",
    citationKeys: defaultReadingCitationKeys(stage, revision),
  };
  state.reading.stageFeedback = null;
}

function defaultReadingCitationKeys(stage, revision = null) {
  if (revision?.citations?.length) {
    return readingCitationSelectionKeys(state.workspace.packet, state.workspace.annotations, revision.citations);
  }
  return readingCitationOptions(state.workspace.packet, state.workspace.annotations)
    .filter((option) => option.kind === "annotation" && (stage?.kind !== "attempt" || option.annotation?.step_id === stage.id))
    .map((option) => option.key);
}

function changeReadingPage(delta) {
  if (state.workspace.attempt?.definition?.kind !== "reading" || state.workspace.pending) return;
  const stage = activityStageState(state.workspace.attempt).stage;
  const guide = state.product.readingGuides.find((candidate) => candidate.activity_id === state.workspace.attempt.activity_id && candidate.activity_version === state.workspace.attempt.activity_version);
  const guideStep = (guide?.steps || []).find((item) => item.id === stage?.id) || null;
  const pages = readingPageState(state.workspace.packet, guideStep, state.reading.pageIndex);
  const nextIndex = pages.index + delta;
  if (nextIndex >= 0 && nextIndex < pages.pages.length) {
    state.reading.pageIndex = nextIndex;
    state.reading.annotationComposer = null;
    state.reading.selectionDraft = null;
    state.reading.responseOpen = false;
    render();
    window.scrollTo({ top: 0, behavior: "auto" });
    requestAnimationFrame(() => root.querySelector("[data-reading-page]")?.focus({ preventScroll: true }));
    return;
  }
  if (delta > 0 && stage?.kind === "attempt") {
    const button = root.querySelector("[data-action='open-reading-stage-response']");
    if (button instanceof HTMLButtonElement && !button.disabled) openReadingStageResponse();
  }
}

function synchronizeReadingUIStage() {
  if (state.workspace.attempt?.definition?.kind !== "reading") return;
  const stage = activityStageState(state.workspace.attempt).stage;
  const key = `${state.workspace.attempt.id}:${stage?.id || "complete"}`;
  if (state.reading.stageID === key) return;
  state.reading.stageID = key;
  state.reading.pageIndex = null;
  state.reading.pageSwipe = null;
  state.reading.promptPosition = null;
  state.reading.promptCollapsed = false;
  state.reading.promptDrag = null;
  state.reading.selectionDraft = null;
  window.clearTimeout(state.reading.selectionCaptureTimer);
  state.reading.selectionCaptureTimer = 0;
  state.reading.annotationComposer = null;
  state.reading.responseOpen = false;
  state.reading.stageResponseOpen = false;
  state.reading.stageResponseDraft = null;
  state.reading.stageFeedback = null;
  state.reading.stageResponseAnimate = false;
  state.reading.visibleHighlightIDs = new Set();
  state.tutor.open = false;
}

async function openDebug() {
  const screen = currentScreen();
  const work = state.course.work;
  const course = state.course.active;
  if (!state.debug.enabled || !screen || !work || !course || state.debug.pending) {
    return;
  }
  state.tutor.open = false;
  state.report.open = false;
  state.debug.open = true;
  state.debug.pending = true;
  state.debug.data = null;
  state.debug.error = "";
  render();
  try {
    const response = await api.debugNode(course.id, work.item.node_id);
    state.debug.data = {
      course_id: course.id,
      page_kind: screen.kind,
      screen_index: state.course.screenIndex,
      current: {
        knowledge_point_id: screen.knowledgePoint?.id || "",
        example_index: screen.kind === "example" ? screen.exampleIndex : null,
        problem_id: screen.kind === "problem" ? (screen.problem?.id || "") : null,
      },
      media_assets: response?.media_assets || [],
      node: response?.node || null,
    };
  } catch (error) {
    state.debug.error = errorMessage(error);
  } finally {
    state.debug.pending = false;
    render();
  }
}

async function openReference() {
  const work = state.course.work;
  const course = state.course.active;
  const screen = currentScreen();
  if (!work || !course || !screen || state.course.pendingAction) {
    return;
  }
  state.course.pendingAction = "reference";
  state.course.problemSupportError = "";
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
    state.course.lookedUp = true;
    state.course.referenceOpen = true;
    state.course.attemptSupported = true;
  } catch (error) {
    state.course.problemSupportError = errorMessage(error);
  } finally {
    state.course.pendingAction = "";
    render();
  }
}

async function openProblemSupport() {
  const work = state.course.work;
  const course = state.course.active;
  const screen = currentScreen();
  if (!work || !course || screen?.kind !== "problem" || work.lesson_bet || state.course.pendingAction) return;
  const key = problemKey(screen);
  state.course.problemSupportError = "";
  state.course.pendingAction = "problem-support";
  render();
  try {
    const diagnostic = work.item?.type === "diagnostic";
    if (diagnostic) {
      await api.recordAssistance(learnerID, course.id, {
        session_id: work.queue.session_id,
        queue_id: work.queue.id,
        node_id: work.item.node_id,
        knowledge_point_id: screen.knowledgePoint.id,
        problem_id: screen.problem.id,
        kind: "self_explanation_prompt",
        level: 1,
        target: "acknowledge the placement boundary without revealing instruction",
        content_revealed: false,
      });
    } else {
      const result = await api.scaffoldProblem(learnerID, course.id, {
        session_id: work.queue.session_id,
        queue_id: work.queue.id,
        node_id: work.item.node_id,
        knowledge_point_id: screen.knowledgePoint.id,
        problem_id: screen.problem.id,
      });
      state.course.problemScaffolds.set(key, result?.scaffold || "A smaller step could not be formed.");
    }
    state.course.problemSupportOpen.add(key);
    state.course.attemptSupported = true;
  } catch (error) {
    state.course.problemSupportError = `The scaffold could not be generated. Try again: ${errorMessage(error)}`;
  } finally {
    state.course.pendingAction = "";
    render();
  }
}

async function deferCurrentProblem() {
  const work = state.course.work;
  const course = state.course.active;
  const screen = currentScreen();
  if (!work || !course || screen?.kind !== "problem" || state.course.pendingAction) return;
  const key = problemKey(screen);
  const alternativeIndex = work.lesson_bet ? -1 : nextAlternativeProblemIndex(screen);
  state.course.problemSupportOpen.add(key);
  state.course.problemSupportError = "";
  state.course.pendingAction = "defer-problem";
  render();
  try {
    const evaluation = await api.answer(learnerID, course.id, {
      session_id: work.queue.session_id,
      queue_id: work.queue.id,
      node_id: work.item.node_id,
      knowledge_point_id: screen.knowledgePoint.id,
      problem_id: screen.problem.id,
      answer: "",
      deferred: true,
      duration_ms: Math.max(1, Date.now() - state.course.screenStartedAt),
    });
    work.can_bet = false;
    if (evaluation?.lesson_bet_failed) {
      const restoredWork = await api.next(learnerID, course.id);
      setWork(restoredWork);
      state.course.betNotice = "The optional bet ended without a guess. Continue from the page you saved.";
      state.course.betNoticeTitle = "Back to the lesson.";
      window.scrollTo({ top: 0, behavior: "smooth" });
      return;
    }
    state.course.evaluations.set(key, evaluation);
    state.course.deferredProblems.add(key);
    if (evaluation?.hint) state.course.attemptSupported = true;
    state.course.pendingAction = "";
    if (alternativeIndex >= 0) {
      await moveToScreen(alternativeIndex);
    } else if (state.course.screenIndex === state.course.screens.length - 1) {
      await finishCurrentWork();
    } else {
      await moveToScreen(state.course.screenIndex + 1);
    }
  } catch (error) {
    state.course.problemSupportError = errorMessage(error);
  } finally {
    if (state.course.pendingAction === "defer-problem") state.course.pendingAction = "";
    render();
  }
}

function nextAlternativeProblemIndex(screen) {
  if (screen?.kind !== "problem") return -1;
  for (let index = state.course.screenIndex + 1; index < state.course.screens.length; index += 1) {
    const candidate = state.course.screens[index];
    if (candidate?.knowledgePoint?.id !== screen.knowledgePoint.id) break;
    if (candidate.kind !== "problem") continue;
    const key = problemKey(candidate);
    if (!problemIsCompleted(state.course.work?.position, candidate.knowledgePoint.id, candidate.problem.id) && !state.course.deferredProblems.has(key)) {
      return index;
    }
  }
  return -1;
}

function closeDebug() {
  state.debug.open = false;
  state.debug.pending = false;
  state.debug.data = null;
  state.debug.error = "";
  render();
}

async function copyDebugData(button) {
  if (!state.debug.data) {
    return;
  }
  try {
    await navigator.clipboard.writeText(JSON.stringify(state.debug.data, null, 2));
    if (button instanceof HTMLButtonElement) {
      button.textContent = "Copied";
    }
  } catch (error) {
    state.debug.error = errorMessage(error);
    render();
  }
}

async function startDebugReviewNow(courseID, nodeID) {
  if (!state.debug.enabled || !courseID || !nodeID || state.debug.reviewPending) {
    return;
  }
  const key = `${courseID}:${nodeID}`;
  state.debug.reviewPending = key;
  state.debug.reviewError = "";
  render();
  try {
    await api.startDebugReview(learnerID, courseID, nodeID);
    state.product.profile = await api.learner(learnerID);
    state.debug.reviewPending = "";
    await openCourse(courseID);
  } catch (error) {
    state.debug.reviewError = errorMessage(error);
  } finally {
    state.debug.reviewPending = "";
    render();
  }
}

async function handleSubmit(event) {
  const form = event.target;
  if (!(form instanceof HTMLFormElement)) {
    return;
  }
  if (form.matches("[data-login-form]")) {
    event.preventDefault();
    await submitLogin(form);
    return;
  }
  if (form.matches("[data-onboarding-form]")) {
    event.preventDefault();
    await completeOnboarding(form);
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
  if (form.matches("[data-enrollment-form]")) {
    event.preventDefault();
    await saveEnrollment(form);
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
  if (!question || state.tutor.pending.has(context)) {
    return;
  }

  const messages = tutorMessages(context);
  messages.push({ role: "learner", text: question });
  state.tutor.pending.add(context);
  render();

  const priorLearningContract = cloneLearningContract(state.product.learningContract);
  try {
    let result;
    if (isGeneralTutorContext(context)) {
      result = await api.askGeneralTutor(learnerID, generalTutorQuestion(context, question, messages));
    } else if (context.startsWith("reading:")) {
      const location = readingTutorLocation();
      if (!state.workspace.attempt || !location || !readingTutorAvailable()) {
        throw new Error("The reading page is no longer open for tutoring.");
      }
      result = await api.askReadingTutor(learnerID, state.workspace.attempt.id, {
        stage_id: location.stage.id,
        segment_id: location.page?.id || "",
        page_index: location.pageIndex,
        request_kind: "question",
        question,
        conversation: tutorConversation(messages),
      });
    } else {
      const work = state.course.work;
      if (!work) {
        throw new Error("The lesson context is no longer open.");
      }
      const screen = currentScreen();
      result = await api.askCourseTutor(learnerID, state.course.active.id, {
        session_id: work.queue.id ? work.queue.session_id : "",
        queue_id: work.queue.id,
        node_id: work.item.node_id,
        knowledge_point_id: screen?.knowledgePoint?.id || "",
        problem_id: screen?.kind === "problem" ? (screen.problem?.id || "") : "",
        screen_index: state.course.screenIndex,
        question,
        conversation: tutorConversation(messages),
      });
      state.course.attemptSupported = true;
    }
    const goalUpdateLabel = learningContractUpdateLabel(priorLearningContract, result?.learning_contract);
    if (result?.learning_contract) {
      state.product.learningContract = result.learning_contract;
      if (state.product.profile) state.product.profile.learning_contract = result.learning_contract;
      invalidateTutorGoalUndos();
    }
    messages.push({
      role: "tutor",
      text: result?.answer || "I could not form an answer.",
      goalUpdated: Boolean(result?.learning_contract),
      goalUpdateLabel,
      goalUndoAvailable: Boolean(result?.learning_contract && priorLearningContract),
      goalUndoContract: result?.learning_contract && priorLearningContract,
      goalAppliedContract: cloneLearningContract(result?.learning_contract),
    });
    form.removeAttribute("data-tutor-form");
    setTutorDraft(context, "");
    if (result?.learning_contract) await refreshProductSurfaces();
  } catch (error) {
    messages.push({ role: "tutor", text: errorMessage(error), error: true });
  } finally {
    state.tutor.pending.delete(context);
    render();
    requestAnimationFrame(() => {
      root.querySelector(`[data-context="${CSS.escape(context)}"] textarea`)?.focus();
    });
  }
}

async function completeOnboarding(form) {
  if (state.onboarding.pending || !onboardingIsOpen()) return;
  const data = new FormData(form);
  const goal = String(data.get("goal") || "").trim();
  if (!goal) {
    form.reportValidity();
    return;
  }
  const courseIDs = data.getAll("course_ids").map(String).filter(Boolean);
  const requestedCoursesText = String(data.get("requested_courses") || "");
  state.onboarding.draft.goal = goal;
  state.onboarding.draft.courseIDs = new Set(courseIDs);
  state.onboarding.draft.requestedCourses = requestedCoursesText;
  state.onboarding.pending = true;
  state.onboarding.error = "";
  showOnboardingPending(form);

  try {
    const result = await api.completeOnboarding(learnerID, {
      goal,
      course_ids: courseIDs,
      requested_courses: requestedCourseValues(requestedCoursesText),
    });
    state.product.learningContract = result.learning_contract;
    state.product.profile = {
      ...(state.product.profile || emptyProfile()),
      onboarding: result.onboarding,
      learning_contract: result.learning_contract,
      interests: result.interests || [],
    };
    state.route.view = "dashboard";
    state.product.today = null;
    state.onboarding.error = "";
    setCourseLocation("");
    window.scrollTo({ top: 0, behavior: "auto" });
    await refreshProductSurfaces();
  } catch (error) {
    state.onboarding.error = errorMessage(error);
  } finally {
    state.onboarding.pending = false;
    render();
  }
}

function showOnboardingPending(form) {
  form.setAttribute("aria-busy", "true");
  form.querySelectorAll("button, input, textarea, select, fieldset").forEach((control) => {
    if ("disabled" in control) control.disabled = true;
  });
  const submit = form.querySelector("[data-onboarding-submit]");
  if (submit instanceof HTMLButtonElement) {
    submit.innerHTML = `Saving your plan…<span aria-hidden="true">→</span>`;
  }
}

async function submitLogin(form) {
  if (state.auth.loginPending) return;
  const data = new FormData(form);
  const username = String(data.get("username") || "").trim();
  const passwordInput = form.elements.namedItem("password");
  let password = String(data.get("password") || "");
  if (!username || !password) return;
  state.auth.loginUsername = username;
  state.auth.loginPending = true;
  state.auth.loginError = "";
  render();
  try {
    const passwordHash = await hashPasswordForLogin(password);
    password = "";
    if (passwordInput instanceof HTMLInputElement) passwordInput.value = "";
    await api.login(username, passwordHash);
    window.location.reload();
  } catch (error) {
    password = "";
    state.auth.loginError = errorMessage(error);
    state.auth.loginPending = false;
    render();
    requestAnimationFrame(() => root.querySelector("#login-password")?.focus());
  }
}

async function startActivity(activityID, activityVersion) {
  if (!activityID || state.workspace.pending) return;
  const originView = state.route.view;
  const requestGeneration = state.requests.workspace.begin();
  state.requests.course.invalidate();
  state.workspace.pending = `start:${activityID}`;
  state.workspace.error = "";
  render();
  try {
    const attempt = await api.startActivityAttempt(learnerID, {
      activity_id: activityID,
      activity_version: activityVersion,
    });
    if (!state.requests.workspace.isCurrent(requestGeneration) || state.route.view !== originView) return;
    state.product.activityAttempts = [attempt, ...state.product.activityAttempts.filter((item) => item.id !== attempt.id)];
    state.workspace.pending = "";
    await openActivityAttempt(attempt.id, requestGeneration);
  } catch (error) {
    if (state.requests.workspace.isCurrent(requestGeneration) && state.route.view === originView) {
      state.workspace.error = errorMessage(error);
    }
  } finally {
    if (state.requests.workspace.isCurrent(requestGeneration) && state.workspace.pending === `start:${activityID}`) {
      state.workspace.pending = "";
      render();
    }
  }
}

async function searchCatalog(form) {
  if (state.product.searchPending) return;
  const query = String(new FormData(form).get("query") || "").trim();
  if (query.length < 2) return;
  state.product.searchQuery = query;
  state.product.searchOpen = true;
  state.product.searchPending = true;
  state.product.error = "";
  render();
  try {
    state.product.search = await api.search(learnerID, query);
  } catch (error) {
    state.product.error = errorMessage(error);
  } finally {
    state.product.searchPending = false;
    render();
    requestAnimationFrame(focusCatalogSearchInput);
  }
}

function closeCatalogSearch() {
  state.product.searchOpen = false;
  state.product.search = null;
  state.product.searchQuery = "";
  state.product.searchPending = false;
  state.product.error = "";
  render();
  requestAnimationFrame(() => visibleElement("[data-action='toggle-catalog-search']")?.focus());
}

function focusCatalogSearchInput() {
  visibleElement("[data-catalog-search-input]")?.focus();
}

function visibleElement(selector) {
  return [...root.querySelectorAll(selector)].find((element) => element instanceof HTMLElement && element.getClientRects().length) || null;
}

async function openActivityAttempt(attemptID, existingGeneration = null) {
  if (!attemptID) return;
  captureVisibleDrafts();
  const requestGeneration = existingGeneration ?? state.requests.workspace.begin();
  state.requests.course.invalidate();
  state.route.view = "activity";
  state.workspace.loadAttemptID = attemptID;
  state.workspace.attempt = null;
  state.workspace.packet = null;
  state.workspace.artifact = null;
  state.workspace.dialogue = null;
  state.workspace.assessment = null;
  state.workspace.guidance = null;
  state.workspace.annotations = [];
  state.workspace.responseDraft = null;
  state.tutor.open = false;
  state.reading.stageFeedback = null;
  state.reading.stageResponseAnimate = false;
  state.reading.visibleHighlightIDs = new Set();
  state.workspace.pending = "load-workspace";
  state.workspace.error = "";
  renderAndTop();
  try {
    const response = await api.activityAttempt(learnerID, attemptID);
    if (!workspaceRequestIsCurrent(requestGeneration, attemptID)) return;
    const attempt = response?.attempt || null;
    if (!attempt) throw new Error("The activity attempt was not found.");
    const [artifactResponse, assessmentResponse, packet, annotationResponse] = await Promise.all([
      api.artifacts(learnerID),
      api.assessments(learnerID),
      loadActivityPacket(attempt),
      attempt.definition?.kind === "reading"
        ? api.readingAnnotations(learnerID, attemptID)
        : Promise.resolve({ annotations: [] }),
    ]);
    if (!workspaceRequestIsCurrent(requestGeneration, attemptID)) return;
    const artifactSummaries = (artifactResponse?.artifacts || []).filter((item) => item.attempt_id === attemptID);
    const artifactDetails = await Promise.all(artifactSummaries.map((item) => api.artifact(learnerID, item.id)));
    if (!workspaceRequestIsCurrent(requestGeneration, attemptID)) return;
    const activeArtifact = activityArtifactForStage(attempt, artifactDetails);
    const activeAssessment = assessmentForActivityStage(
      attempt,
      (assessmentResponse?.assessments || []).filter((item) => item.attempt_id === attemptID),
    );
    state.workspace.attempt = attempt;
    state.workspace.packet = packet;
    state.workspace.artifact = activeArtifact;
    state.workspace.annotations = annotationResponse?.annotations || [];
    state.workspace.assessment = activeAssessment;
    state.workspace.stageStartedAt = Date.now();
    synchronizeReadingUIStage();
    restoreWorkspaceDraft(attempt);
  } catch (error) {
    if (workspaceRequestIsCurrent(requestGeneration, attemptID)) {
      state.workspace.error = errorMessage(error);
    }
  } finally {
    if (workspaceRequestIsCurrent(requestGeneration, attemptID)) {
      state.workspace.pending = "";
      render();
    }
  }
}

function workspaceRequestIsCurrent(generation, attemptID) {
  return state.requests.workspace.isCurrent(generation)
    && state.route.view === "activity"
    && state.workspace.loadAttemptID === attemptID;
}

async function submitWorkspaceResponse(form) {
  const attempt = state.workspace.attempt;
  const stage = activityStageState(attempt).stage;
  if (!attempt || !stage || state.workspace.pending) return;
  const data = new FormData(form);
  const response = String(data.get("response") || "").trim();
  const assistanceCost = Number(data.get("assistance_cost") || 0);
  const selectedSegments = data.getAll("citation_segment").map(String);
  const selectedCitationKeys = data.getAll("citation_reference").map(String);
  const readingResponse = attempt.definition?.kind === "reading";
  const citations = readingResponse
    ? selectedReadingCitations(state.workspace.packet, state.workspace.annotations, selectedCitationKeys)
    : selectedPacketCitations(state.workspace.packet, selectedSegments);
  const readingFeedbackResponse = form.matches("[data-reading-stage-response-form], [data-reading-feedback-form]");
  if (readingFeedbackResponse) {
    state.reading.stageResponseDraft = { stageID: stage.id, response, citationKeys: selectedCitationKeys };
    const feedbackReviewed = state.reading.stageFeedback?.stageID === stage.id && !state.reading.stageFeedback.revising;
    if (!feedbackReviewed) {
      await requestReadingCheckpointFeedback(attempt, stage, response, citations);
      return;
    }
  }
  const durationMS = Math.max(0, Math.min(14_400_000, Date.now() - state.workspace.stageStartedAt));
  state.workspace.pending = "submit-stage";
  state.workspace.error = "";
  render();
  try {
    const isStudioIntervention = attempt.definition?.kind === "studio" && ["coach", "reflect"].includes(stage.kind);
    if (isStudioIntervention) {
      const result = await api.studioIntervention(learnerID, attempt.id, { message: response, duration_ms: durationMS });
      form.removeAttribute("data-workspace-response-form");
      clearWorkspaceStageDraft(attempt, stage);
      state.workspace.attempt = result.attempt;
      state.workspace.dialogue = result.dialogue;
      state.workspace.guidance = result.guidance;
      state.workspace.packet = await loadActivityPacket(state.workspace.attempt);
      state.product.activityAttempts = [
        state.workspace.attempt,
        ...state.product.activityAttempts.filter((item) => item.id !== state.workspace.attempt.id),
      ];
      state.workspace.stageStartedAt = Date.now();
      return;
    }
    let artifactRevisionID = "";
    let dialogueID = "";
    if (stage.requires_artifact) {
      const current = currentArtifactRevision(state.workspace.artifact);
      if (state.workspace.artifact && current) {
        state.workspace.artifact = await api.reviseArtifact(
          learnerID,
          state.workspace.artifact.artifact.id,
          {
            parent_revision_id: current.id,
            stage_id: stage.id,
            body: response,
            citations,
          },
        );
      } else {
        state.workspace.artifact = await api.createArtifact(learnerID, {
          attempt_id: attempt.id,
          kind: attempt.definition?.kind || "response",
          title: attempt.definition?.title || "Learning artifact",
          stage_id: stage.id,
          body: response,
          citations,
        });
      }
      artifactRevisionID = state.workspace.artifact?.artifact?.current_revision_id || "";
    }
    if (stage.requires_dialogue) {
      if (!state.workspace.dialogue) {
        state.workspace.dialogue = await api.startDialogue(learnerID, {
          attempt_id: attempt.id,
          mode: "socratic",
        });
      }
      state.workspace.dialogue = await api.addDialogueTurn(learnerID, state.workspace.dialogue.id, {
        role: "learner",
        content: response,
        citations,
      });
      dialogueID = state.workspace.dialogue.id;
    }
    const submittedAttempt = await api.submitActivityStage(learnerID, attempt.id, {
      stage_id: stage.id,
      response: stage.requires_artifact ? "" : response,
      artifact_revision_id: artifactRevisionID,
      dialogue_id: dialogueID,
      assistance_cost: assistanceCost,
      duration_ms: durationMS,
      citations,
    });
    form.removeAttribute("data-workspace-response-form");
    clearWorkspaceStageDraft(attempt, stage);
    state.workspace.attempt = submittedAttempt;
    if (readingFeedbackResponse) {
      state.reading.stageResponseOpen = false;
      state.reading.responseOpen = false;
      state.reading.stageResponseDraft = null;
    }
    if (attempt.definition?.kind === "studio" && stage.kind === "revise") {
      state.workspace.assessment = await api.queueAssessment(learnerID, {
        attempt_id: attempt.id,
        artifact_revision_id: artifactRevisionID,
      });
    }
    if (attempt.definition?.kind === "reading" && stage.kind === "reflect") {
      state.workspace.assessment = await api.queueAssessment(learnerID, {
        attempt_id: attempt.id,
        artifact_revision_id: artifactRevisionID,
      });
    }
    if (activityStageState(state.workspace.attempt).readyToFinalize) {
      state.workspace.attempt = await api.completeActivityAttempt(learnerID, attempt.id);
      const assessmentResponse = await api.assessments(learnerID);
      state.workspace.assessment = assessmentForActivityStage(
        state.workspace.attempt,
        (assessmentResponse?.assessments || []).filter((item) => item.attempt_id === attempt.id),
      );
    }
    state.workspace.packet = await loadActivityPacket(state.workspace.attempt);
    state.workspace.artifact = activityArtifactForStage(state.workspace.attempt, state.workspace.artifact ? [state.workspace.artifact] : []);
    state.product.activityAttempts = [
      state.workspace.attempt,
      ...state.product.activityAttempts.filter((item) => item.id !== state.workspace.attempt.id),
    ];
    state.workspace.stageStartedAt = Date.now();
  } catch (error) {
    state.workspace.error = errorMessage(error);
  } finally {
    state.workspace.pending = "";
    render();
    requestAnimationFrame(() => {
      const selector = state.reading.stageResponseOpen ? "#reading-stage-explanation" : "#workspace-response";
      root.querySelector(selector)?.focus();
    });
  }
}

async function requestReadingCheckpointFeedback(attempt, stage, response, citations = []) {
  const location = readingTutorLocation();
  if (!location) {
    state.reading.stageFeedback = { stageID: stage.id, error: "The reading page context is no longer available." };
    render();
    return;
  }
  const priorFeedback = state.reading.stageFeedback?.stageID === stage.id ? state.reading.stageFeedback : null;
  const conversation = [...(priorFeedback?.history || [])];
  state.workspace.pending = "reading-feedback";
  state.workspace.error = "";
  state.reading.stageResponseAnimate = false;
  render();
  try {
    const result = await api.askReadingTutor(learnerID, attempt.id, {
      stage_id: stage.id,
      segment_id: location.page?.id || "",
      page_index: location.pageIndex,
      request_kind: "feedback",
      response,
      citations,
      conversation,
      question: stage.kind === "reflect"
        ? "Give me concise formative feedback on this final reading response before I continue."
        : "Give me concise formative feedback on this checkpoint explanation before I continue.",
    });
    const feedback = result?.answer || "Your explanation was saved, but no written feedback was returned.";
    state.reading.stageFeedback = {
      stageID: stage.id,
      feedback,
      revising: false,
      assistanceUsed: Boolean(priorFeedback?.assistanceUsed),
      history: [...conversation, { role: "learner", content: response }, { role: "tutor", content: feedback }],
    };
  } catch (error) {
    state.reading.stageFeedback = {
      stageID: stage.id,
      error: errorMessage(error),
      feedback: priorFeedback?.feedback || "",
      history: conversation,
      assistanceUsed: Boolean(priorFeedback?.assistanceUsed),
      revising: false,
    };
  } finally {
    state.workspace.pending = "";
    render();
    requestAnimationFrame(() => root.querySelector(".reading-stage-response-actions .primary-button")?.focus());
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

async function submitReadingAnnotation(form) {
  const attempt = state.workspace.attempt;
  if (!attempt || attempt.definition?.kind !== "reading" || state.workspace.pending) return;
  const data = new FormData(form);
  const startOffset = Number(data.get("start_offset"));
  const endOffset = Number(data.get("end_offset"));
  const body = String(data.get("body") || "").trim();
  if (!Number.isInteger(startOffset) || !Number.isInteger(endOffset) || endOffset <= startOffset) {
    state.workspace.error = "Highlight source text and use the selection before adding an annotation.";
    render();
    return;
  }
  if (state.reading.annotationComposer) state.reading.annotationComposer.body = body;
  state.workspace.pending = "add-annotation";
  state.workspace.error = "";
  render();
  try {
    const annotation = await api.addReadingAnnotation(learnerID, attempt.id, {
      segment_id: String(data.get("segment_id") || form.dataset.segmentId || ""),
      start_offset: startOffset,
      end_offset: endOffset,
      kind: "marginalia",
      body,
    });
    state.workspace.annotations = [...state.workspace.annotations, annotation];
    clearReadingAnnotationDraft(attempt, activityStageState(attempt).stage);
    state.reading.annotationComposer = null;
  } catch (error) {
    state.workspace.error = errorMessage(error);
  } finally {
    state.workspace.pending = "";
    render();
  }
}

function assessmentForActivityStage(attempt, assessments) {
  const jobs = assessments || [];
  if (attempt?.definition?.kind !== "reading") return jobs[0] || null;
  const stageState = activityStageState(attempt);
  if (stageState.terminal) {
    return jobs.find((job) => job.kind === "reading_delayed") || jobs.find((job) => job.kind === "reading_after") || null;
  }
  if (stageState.stage?.kind === "transfer") {
    return jobs.find((job) => job.kind === "reading_after") || null;
  }
  return null;
}

async function finalizeActivityAttempt() {
  const attempt = state.workspace.attempt;
  if (!attempt || !activityStageState(attempt).readyToFinalize || state.workspace.pending) return;
  state.workspace.pending = "finalize-activity";
  state.workspace.error = "";
  render();
  try {
    state.workspace.attempt = await api.completeActivityAttempt(learnerID, attempt.id);
    const assessmentResponse = await api.assessments(learnerID);
    state.workspace.assessment = assessmentForActivityStage(
      state.workspace.attempt,
      (assessmentResponse?.assessments || []).filter((item) => item.attempt_id === attempt.id),
    );
    state.workspace.packet = await loadActivityPacket(state.workspace.attempt);
    state.product.activityAttempts = [
      state.workspace.attempt,
      ...state.product.activityAttempts.filter((item) => item.id !== state.workspace.attempt.id),
    ];
  } catch (error) {
    state.workspace.error = errorMessage(error);
  } finally {
    state.workspace.pending = "";
    render();
  }
}

async function queueWorkspaceAssessment() {
  const attempt = state.workspace.attempt;
  const revision = currentArtifactRevision(state.workspace.artifact);
  if (!attempt || !revision || state.workspace.pending) return;
  state.workspace.pending = "queue-assessment";
  state.workspace.error = "";
  render();
  try {
    state.workspace.assessment = await api.queueAssessment(learnerID, {
      attempt_id: attempt.id,
      artifact_revision_id: revision.id,
    });
  } catch (error) {
    state.workspace.error = errorMessage(error);
  } finally {
    state.workspace.pending = "";
    render();
  }
}

async function refreshWorkspaceAssessment() {
  const attempt = state.workspace.attempt;
  if (!attempt || state.workspace.pending) return;
  state.workspace.pending = "refresh-assessment";
  state.workspace.error = "";
  render();
  try {
    const response = await api.assessments(learnerID);
    state.workspace.assessment = assessmentForActivityStage(
      attempt,
      (response?.assessments || []).filter((item) => item.attempt_id === attempt.id),
    );
  } catch (error) {
    state.workspace.error = errorMessage(error);
  } finally {
    state.workspace.pending = "";
    render();
  }
}

async function advanceAssessedStage() {
  const attempt = state.workspace.attempt;
  const stage = activityStageState(attempt).stage;
  const revision = currentArtifactRevision(state.workspace.artifact);
  if (!attempt || stage?.kind !== "assess" || !revision || state.workspace.assessment?.status !== "completed" || state.workspace.pending) return;
  state.workspace.pending = "submit-stage";
  state.workspace.error = "";
  render();
  try {
    state.workspace.attempt = await api.submitActivityStage(learnerID, attempt.id, {
      stage_id: stage.id,
      artifact_revision_id: revision.id,
      assistance_cost: 0,
      duration_ms: Math.max(0, Math.min(14_400_000, Date.now() - state.workspace.stageStartedAt)),
    });
    state.workspace.packet = await loadActivityPacket(state.workspace.attempt);
    state.product.activityAttempts = [
      state.workspace.attempt,
      ...state.product.activityAttempts.filter((item) => item.id !== state.workspace.attempt.id),
    ];
    state.workspace.stageStartedAt = Date.now();
  } catch (error) {
    state.workspace.error = errorMessage(error);
  } finally {
    state.workspace.pending = "";
    render();
  }
}

async function saveLearningContract(form) {
  if (state.product.pending) return;
  const data = new FormData(form);
  const weeklyMinutes = Number(data.get("weekly_minutes"));
  const sessionMinutes = Number(data.get("session_minutes"));
  const title = String(data.get("goal_title") || "").trim();
  const courseID = String(data.get("goal_course") || "").trim();
  const goals = [...(state.product.learningContract?.goals || [])];
  if ((title && !courseID) || (!title && courseID)) {
    state.product.error = "A new goal needs both a title and a course.";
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
  state.product.pending = "contract";
  state.product.error = "";
  render();
  try {
    state.product.learningContract = await api.updateLearningContract(learnerID, payload);
    state.product.profile = await api.learner(learnerID);
    await refreshProductSurfaces();
  } catch (error) {
    state.product.error = errorMessage(error);
  } finally {
    state.product.pending = "";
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

function cloneLearningContract(contract) {
  return contract ? JSON.parse(JSON.stringify(contract)) : null;
}

function learningContractsMatch(left, right) {
  if (!left || !right) return false;
  if (left.version != null && right.version != null) {
    return left.version === right.version;
  }
  return JSON.stringify(contractUpdatePayload(left, left.goals || []))
    === JSON.stringify(contractUpdatePayload(right, right.goals || []));
}

function invalidateTutorGoalUndos() {
  for (const messages of state.tutor.messages.values()) {
    for (const message of messages) {
      if (message.goalUndoAvailable) message.goalUndoAvailable = false;
    }
  }
}

function commaSeparatedValues(value) {
  return String(value || "").split(",").map((item) => item.trim()).filter(Boolean);
}

async function submitPageReport(form) {
  const message = String(new FormData(form).get("message") || "").trim();
  const screen = currentScreen();
  const work = state.course.work;
  if (!message || !screen || !work || state.report.pending) {
    return;
  }
  state.report.draft = message;
  state.report.pending = true;
  state.report.error = "";
  render();
  try {
    await api.reportPage(learnerID, state.course.active.id, {
      session_id: work.queue.session_id,
      queue_id: work.queue.id,
      node_id: work.item.node_id,
      knowledge_point_id: screen.knowledgePoint?.id || "",
      problem_id: screen.kind === "problem" ? (screen.problem?.id || "") : "",
      screen_index: state.course.screenIndex,
      page_kind: screen.kind,
      message,
    });
    state.report.sent = true;
  } catch (error) {
    state.report.error = errorMessage(error);
  } finally {
    state.report.pending = false;
    render();
  }
}

function closeReport() {
  state.report.open = false;
  state.report.draft = "";
  state.report.pending = false;
  state.report.sent = false;
  state.report.error = "";
  render();
}

function handleAnswerInput(event) {
  const target = event.target;
  if (!(target instanceof HTMLInputElement || target instanceof HTMLTextAreaElement || target instanceof HTMLSelectElement)) {
    return;
  }
  const onboardingForm = target.closest("[data-onboarding-form]");
  if (onboardingForm instanceof HTMLFormElement) {
    if (target.name === "goal") state.onboarding.draft.goal = target.value;
    if (target.name === "requested_courses") state.onboarding.draft.requestedCourses = target.value;
    if (target.name === "course_ids" && target instanceof HTMLInputElement) {
      if (target.checked) state.onboarding.draft.courseIDs.add(target.value);
      else state.onboarding.draft.courseIDs.delete(target.value);
    }
    const submit = onboardingForm.querySelector("[data-onboarding-submit]");
    if (submit instanceof HTMLButtonElement) {
      submit.disabled = state.onboarding.pending || !state.onboarding.draft.goal.trim();
    }
    return;
  }
  const tutorForm = target.closest("[data-tutor-form]");
  if (tutorForm instanceof HTMLFormElement && target.name === "question") {
    setTutorDraft(tutorForm.dataset.context || "general", target.value);
    return;
  }
  const reportForm = target.closest("[data-report-form]");
  if (reportForm instanceof HTMLFormElement && target.name === "message") {
    state.report.draft = target.value;
    return;
  }
  const annotationForm = target.closest("[data-reading-annotation-form]");
  if (annotationForm instanceof HTMLFormElement && target.name === "body") {
    if (state.reading.annotationComposer) state.reading.annotationComposer.body = target.value;
    persistReadingAnnotationDraft();
    return;
  }
  const workspaceForm = target.closest("[data-workspace-response-form]");
  if (workspaceForm instanceof HTMLFormElement) {
    captureWorkspaceDraft(workspaceForm);
    return;
  }
  if (!(target instanceof HTMLInputElement || target instanceof HTMLTextAreaElement) || !target.matches("[data-answer-input]")) {
    return;
  }
  const screen = currentScreen();
  if (!screen || screen.kind !== "problem") {
    return;
  }
  const key = problemKey(screen);
  const wasDeferred = state.course.deferredProblems.delete(key);
  state.course.answers.set(key, target.value);
  writeStoredAnswer(browserStorage(), answerStorageScope(state.course.work), key, target.value);
  if (target instanceof HTMLInputElement) {
    root.querySelectorAll(".choice").forEach((choice) => choice.classList.remove("is-selected"));
    target.closest(".choice")?.classList.add("is-selected");
  }
  const next = root.querySelector("[data-action='next-screen']");
  if (next instanceof HTMLButtonElement && !state.course.pendingAction) {
    next.disabled = !target.value.trim();
    if (wasDeferred) {
      const label = next.querySelector(".next-label");
      if (label instanceof HTMLElement) label.innerHTML = "Next<small>checks answer</small>";
    }
  }
}

function showDashboard() {
  invalidateRouteLoads();
  setCourseLocation("");
  state.route.view = "dashboard";
  state.route.progressCourseID = "";
  if (state.chrome.mobileNavCloseTimer) window.clearTimeout(state.chrome.mobileNavCloseTimer);
  state.chrome.mobileNavOpen = false;
  state.chrome.mobileNavClosing = false;
  state.chrome.mobileNavCloseTimer = 0;
  state.chrome.mobileNavGesture = null;
  state.tutor.open = false;
  state.report.open = false;
  state.debug.open = false;
  state.course.pendingAction = "";
  state.product.searchOpen = false;
  renderAndTop();
  refreshProfile();
  refreshProductSurfaces();
}

function invalidateRouteLoads() {
  captureVisibleDrafts();
  state.requests.course.invalidate();
  state.requests.workspace.invalidate();
  state.workspace.loadAttemptID = "";
  if (state.course.pendingAction === "load-course") state.course.pendingAction = "";
  if (state.workspace.pending === "load-workspace" || state.workspace.pending.startsWith("start:")) {
    state.workspace.pending = "";
  }
}

async function openKnowledgeMap() {
  invalidateRouteLoads();
  state.route.view = "map";
  state.product.pending = "map";
  state.product.error = "";
  renderAndTop();
  try {
    state.product.knowledgeMap = await api.knowledgeMap(learnerID);
  } catch (error) {
    state.product.error = errorMessage(error);
  } finally {
    state.product.pending = "";
    render();
  }
}

async function openPlacementReport(courseID) {
  if (!courseID) return;
  invalidateRouteLoads();
  state.route.view = "placement";
  state.product.placementReport = null;
  state.product.pending = "placement";
  state.product.error = "";
  renderAndTop();
  try {
    state.product.placementReport = await api.placementReport(learnerID, courseID);
  } catch (error) {
    state.product.error = errorMessage(error);
  } finally {
    state.product.pending = "";
    render();
  }
}

async function startTodayCandidate(candidateID) {
  if (!candidateID || state.product.pending) return;
  const fromDebrief = state.route.view === "debrief" && state.product.debrief?.next?.id === candidateID;
  const firstID = fromDebrief ? candidateID : state.product.today?.items?.[0]?.id || "";
  const candidate = fromDebrief
    ? state.product.debrief.next
    : [...(state.product.today?.items || []), ...(state.product.today?.alternatives || [])]
      .find((item) => item.id === candidateID);
  if (!candidate) return;
  state.product.pending = `today:${candidateID}`;
  state.product.error = "";
  render();
  try {
    const result = await api.startToday(learnerID, {
      candidate_id: candidateID,
      plan_minutes: fromDebrief ? 0 : state.product.today?.requested_minutes || state.product.learningContract?.default_session_minutes || 20,
      override_reason: fromDebrief
        ? "Learner followed the post-lesson debrief recommendation."
        : candidateID === firstID ? "" : "Learner selected a valid alternative from Today.",
    });
    state.product.pending = "";
    await refreshProfile();
    if (result?.activity_attempt?.id || candidate.surface === "activity") {
      const attemptID = result?.activity_attempt?.id || candidate.attempt_id;
      if (result?.activity_attempt) {
        state.product.activityAttempts = [result.activity_attempt, ...state.product.activityAttempts.filter((item) => item.id !== result.activity_attempt.id)];
      }
      await openActivityAttempt(attemptID);
    } else {
      await openCourse(candidate.course_id);
    }
  } catch (error) {
    state.product.error = errorMessage(error);
  } finally {
    state.product.pending = "";
    render();
  }
}

async function removeLearningGoal(goalID) {
  if (!goalID || state.product.pending || !state.product.learningContract) return;
  const contract = state.product.learningContract;
  state.product.pending = "contract";
  state.product.error = "";
  render();
  try {
    state.product.learningContract = await api.updateLearningContract(learnerID, contractUpdatePayload(contract, (contract.goals || []).filter((goal) => goal.id !== goalID)));
    await refreshProductSurfaces();
  } catch (error) {
    state.product.error = errorMessage(error);
  } finally {
    state.product.pending = "";
    render();
  }
}

async function undoTutorGoalUpdate(context, messageIndex) {
  const messages = state.tutor.messages.get(context);
  const message = Number.isInteger(messageIndex) ? messages?.[messageIndex] : null;
  if (!message?.goalUndoAvailable || !message.goalUndoContract || message.goalUndoPending || state.product.pending) return;
  if (!learningContractsMatch(state.product.learningContract, message.goalAppliedContract)) {
    message.goalUndoAvailable = false;
    message.goalUndoError = "Your learning plan has changed since this update, so it can’t be undone here.";
    render();
    return;
  }

  message.goalUndoPending = true;
  message.goalUndoError = "";
  state.product.pending = "goal-undo";
  render();
  try {
    const previous = message.goalUndoContract;
    const restored = await api.updateLearningContract(
      learnerID,
      contractUpdatePayload(previous, previous.goals || []),
    );
    state.product.learningContract = restored;
    if (state.product.profile) state.product.profile.learning_contract = restored;
    message.goalUndoAvailable = false;
    message.goalUpdateLabel = "Goal change undone";
    await refreshProductSurfaces();
  } catch (error) {
    message.goalUndoError = errorMessage(error);
  } finally {
    message.goalUndoPending = false;
    state.product.pending = "";
    render();
  }
}

function openEnrollment(courseID) {
  if (!state.product.courses.some((course) => course.id === courseID)) return;
  invalidateRouteLoads();
  state.route.enrollmentCourseID = courseID;
  state.route.view = "enroll";
  state.product.error = "";
  state.product.searchOpen = false;
  renderAndTop();
}

async function saveEnrollment(form) {
  if (state.product.pending) return;
  const courseID = form.dataset.courseId || "";
  const data = new FormData(form);
  const title = String(data.get("goal_title") || "").trim();
  const sessionMinutes = Number(data.get("session_minutes"));
  const contract = state.product.learningContract || { weekly_minutes: 120, default_session_minutes: 20, goals: [] };
  if (!courseID || !title) return;
  const goals = [...(contract.goals || [])];
  const existingIndex = goals.findIndex((goal) => (goal.course_ids || []).includes(courseID));
  const existingGoal = existingIndex >= 0 ? goals[existingIndex] : null;
  const goal = existingIndex >= 0
    ? { ...goals[existingIndex], title }
    : { id: `goal-${Date.now()}`, title, course_ids: [courseID], target_capabilities: [], priority: 3 };
  if (existingIndex >= 0) goals[existingIndex] = goal;
  else goals.push(goal);
  state.product.pending = "enrollment";
  state.product.error = "";
  render();
  try {
    const savedGoalCanBeUsedAsIs = existingGoal?.title === title
      && Number(contract.default_session_minutes || 20) === sessionMinutes;
    if (!savedGoalCanBeUsedAsIs) {
      state.product.learningContract = await api.updateLearningContract(learnerID, {
        weekly_minutes: Number(contract.weekly_minutes || 120),
        default_session_minutes: sessionMinutes,
        goals,
        preferred_modalities: contract.preferred_modalities || [],
        constraints: contract.constraints || [],
      });
    }
    state.product.profile = await api.learner(learnerID);
    state.product.pending = "";
    await openCourse(courseID, { skipEnrollment: true });
  } catch (error) {
    state.product.error = errorMessage(error);
  } finally {
    state.product.pending = "";
    render();
  }
}

function courseLearningGoal(courseID) {
  return (state.product.learningContract?.goals || []).find((goal) => (goal.course_ids || []).includes(courseID)) || null;
}

function learningContractUpdateLabel(previous, next) {
  if (!next) return "";
  const previousGoals = Array.isArray(previous?.goals) ? previous.goals : [];
  const nextGoals = Array.isArray(next?.goals) ? next.goals : [];
  if (nextGoals.length < previousGoals.length) return "Goal removed";
  const previousByID = new Map(previousGoals.map((goal) => [goal.id, goal]));
  if (nextGoals.some((goal) => !previousByID.has(goal.id))) return "Goal saved";
  if (nextGoals.some((goal) => JSON.stringify(goal) !== JSON.stringify(previousByID.get(goal.id)))) return "Goal updated";
  return "Learning plan updated";
}

function courseNeedsEnrollment(courseID) {
  return !state.product.profile?.queues?.[courseID] && state.product.profile?.diagnostics?.[courseID]?.status !== "active" && !courseLearningGoal(courseID);
}

async function openCourse(courseID, { skipEnrollment = false } = {}) {
  const course = state.product.courses.find((candidate) => candidate.id === courseID);
  if (!course) {
    return;
  }
  if (!skipEnrollment && courseNeedsEnrollment(courseID)) {
    openEnrollment(courseID);
    return;
  }
  captureVisibleDrafts();
  const requestGeneration = state.requests.course.begin();
  state.requests.workspace.invalidate();
  state.workspace.loadAttemptID = "";
  state.workspace.pending = "";
  state.course.pendingAction = "";
  setCourseLocation(course.id);
  state.course.active = course;
  state.route.progressCourseID = "";
  state.route.view = "course";
  state.course.work = null;
  state.course.screens = [];
  state.course.finished = false;
  state.course.error = "";
  state.tutor.open = false;
  state.report.open = false;
  state.debug.open = false;
  state.course.resetLessonScroll = true;
  renderAndTop();
  await loadCourseWork(true, requestGeneration);
}

async function startDiagnostic(courseID) {
  const course = state.product.courses.find((candidate) => candidate.id === courseID);
  if (!course || state.course.pendingAction) return;
  setCourseLocation(course.id);
  state.course.active = course;
  state.route.view = "course";
  state.course.work = null;
  state.course.screens = [];
  state.course.finished = false;
  state.course.error = "";
  state.course.message = "Preparing your placement check…";
  state.course.pendingAction = "start-diagnostic";
  renderAndTop();
  try {
    await api.startDiagnostic(learnerID, courseID);
    state.product.profile = await api.learner(learnerID);
    setWork(await api.next(learnerID, courseID));
  } catch (error) {
    state.course.error = errorMessage(error);
  } finally {
    state.course.pendingAction = "";
    render();
  }
}

async function exitDiagnostic() {
  const course = state.course.active;
  if (!course || state.course.pendingAction) {
    return;
  }
  state.course.pendingAction = "cancel-diagnostic";
  render();
  try {
    state.product.profile = await api.cancelDiagnostic(learnerID, course.id);
    state.course.pendingAction = "";
    setCourseLocation("");
    state.route.view = "dashboard";
    state.course.active = null;
    state.course.work = null;
    state.course.screens = [];
    state.course.screenIndex = 0;
    state.course.message = "";
    state.course.error = "";
    state.course.finished = false;
    state.tutor.open = false;
    state.report.open = false;
    state.debug.open = false;
    renderAndTop();
  } catch (error) {
    state.course.pendingAction = "";
    state.course.error = errorMessage(error);
    render();
  }
}

async function loadCourseWork(allowGeneration, existingGeneration = null) {
  const course = state.course.active;
  if (!course || (existingGeneration === null && state.course.pendingAction)) {
    return;
  }
  const requestGeneration = existingGeneration ?? state.requests.course.begin();
  const isCurrent = () => courseRequestIsCurrent(requestGeneration, course.id);
  state.course.pendingAction = "load-course";
  state.course.error = "";
  state.course.finished = false;
  state.course.work = null;
  state.course.screens = [];
  state.course.message = "Finding your place…";
  render();

  try {
    let work;
    try {
      work = await api.next(learnerID, course.id);
      if (!isCurrent()) return;
    } catch (error) {
      if (!isCurrent()) return;
      if (!allowGeneration || !isUnavailableQueue(error)) {
        throw error;
      }
      const progress = courseProgress(course, state.product.profile);
      if (progress.total > 0 && progress.ready === progress.total) {
        state.course.finished = true;
        state.course.message = "";
        return;
      }
      if (nextPendingRecoveryReview(course, state.product.profile)) {
        state.course.finished = true;
        state.course.message = "";
        return;
      }
      state.course.message = "Preparing your next lesson…";
      render();
      await api.generateQueue(learnerID, course.id);
      if (!isCurrent()) return;
      work = await api.next(learnerID, course.id);
      if (!isCurrent()) return;
    }
    if (isCurrent()) setWork(work);
  } catch (error) {
    if (isCurrent()) state.course.error = errorMessage(error);
  } finally {
    if (isCurrent()) {
      state.course.pendingAction = "";
      render();
    }
  }
}

function courseRequestIsCurrent(generation, courseID) {
  return state.requests.course.isCurrent(generation)
    && state.route.view === "course"
    && state.course.active?.id === courseID;
}

function setWork(work) {
  state.course.work = work;
  state.course.screens = buildWorkScreens(work?.node, { retrievalOnly: work?.item?.type !== "lesson" || Boolean(work?.lesson_bet) });
  state.course.screenIndex = state.course.screens.length
    ? clamp(Number(work?.position?.screen_index || 0), 0, state.course.screens.length - 1)
    : 0;
  const problemKeys = new Set(
    state.course.screens
      .filter((screen) => screen.kind === "problem")
      .map(problemKey),
  );
  state.course.answers = new Map(
    [...readStoredAnswers(browserStorage(), answerStorageScope(work))]
      .filter(([key]) => problemKeys.has(key)),
  );
  state.course.evaluations = new Map();
  state.course.deferredProblems = new Set();
  state.course.problemSupportOpen = new Set();
  state.course.problemScaffolds = new Map();
  state.course.problemSupportError = "";
  state.course.finished = false;
  state.course.error = "";
  state.report.open = false;
  state.debug.open = false;
  state.course.lookedUp = Boolean(work?.looked_up);
  state.course.referenceOpen = false;
  state.course.attemptSupported = Number(work?.assistance_cost || 0) > 0;
  state.course.betNotice = "";
  state.course.betNoticeTitle = "";
  state.course.resetLessonScroll = true;
  state.course.screenStartedAt = Date.now();
}

async function startLessonBet() {
  const work = state.course.work;
  const screen = currentScreen();
  if (!work?.can_bet || work.lesson_bet || !screen || screen.kind === "problem" || state.course.pendingAction) {
    return;
  }
  dismissLessonBetTip(false);
  state.course.pendingAction = "start-lesson-bet";
  state.course.betNotice = "";
  state.course.betNoticeTitle = "";
  render();
  try {
    const betWork = await api.startLessonBet(learnerID, state.course.active.id, {
      session_id: work.queue.session_id,
      queue_id: work.queue.id,
      node_id: work.item.node_id,
      screen_index: state.course.screenIndex,
    });
    setWork(betWork);
    window.scrollTo({ top: 0, behavior: "smooth" });
  } catch (error) {
    state.course.betNotice = errorMessage(error);
    state.course.betNoticeTitle = "Could not place the bet.";
  } finally {
    state.course.pendingAction = "";
    render();
  }
}

async function moveToScreen(nextIndex) {
  if (!state.course.work || state.course.pendingAction || nextIndex < 0 || nextIndex >= state.course.screens.length) {
    return;
  }
  if (state.course.work.lesson_bet) {
    state.course.screenIndex = nextIndex;
    state.course.screenStartedAt = Date.now();
    state.course.problemSupportError = "";
    state.report.open = false;
    state.debug.open = false;
    state.tutor.open = false;
    render();
    return;
  }
  state.course.pendingAction = "save-progress";
  render();
  try {
    await api.progress(learnerID, state.course.active.id, {
      session_id: state.course.work.queue.session_id,
      queue_id: state.course.work.queue.id,
      node_id: state.course.work.item.node_id,
      screen_index: nextIndex,
    });
    state.course.screenIndex = nextIndex;
    state.course.screenStartedAt = Date.now();
    state.course.problemSupportError = "";
    state.report.open = false;
    state.debug.open = false;
    if (currentScreen()?.kind === "problem") {
      state.tutor.open = false;
    }
  } catch (error) {
    state.course.error = errorMessage(error);
  } finally {
    state.course.pendingAction = "";
    render();
  }
}

async function handleNextScreen() {
  const screen = currentScreen();
  if (!screen || !state.course.work || state.course.pendingAction) {
    return;
  }
  state.course.betNotice = "";
  state.course.betNoticeTitle = "";

  if (screen.kind === "problem") {
    const completed = problemIsCompleted(
      state.course.work.position,
      screen.knowledgePoint.id,
      screen.problem.id,
    );
    const deferred = state.course.deferredProblems.has(problemKey(screen));
    if (!completed && !deferred) {
      await submitCurrentAnswer(screen);
      return;
    }
  }

  if (state.course.screenIndex === state.course.screens.length - 1) {
    await finishCurrentWork();
    return;
  }
  await moveToScreen(state.course.screenIndex + 1);
}

async function submitCurrentAnswer(screen) {
  const answer = (state.course.answers.get(problemKey(screen)) || "").trim();
  if (!answer || state.course.pendingAction) {
    return;
  }
  state.course.pendingAction = "submit-answer";
  render();
  try {
    const work = state.course.work;
    const evaluation = await api.answer(learnerID, state.course.active.id, {
      session_id: work.queue.session_id,
      queue_id: work.queue.id,
      node_id: work.item.node_id,
      knowledge_point_id: screen.knowledgePoint.id,
      problem_id: screen.problem.id,
      answer,
      duration_ms: Math.max(1, Date.now() - state.course.screenStartedAt),
    });
    work.can_bet = false;
    const key = problemKey(screen);
    state.course.evaluations.set(key, evaluation);
    state.course.problemSupportError = "";
    if (evaluation?.hint) state.course.attemptSupported = true;
    if (evaluation?.satisfactory) {
      state.course.deferredProblems.delete(key);
      markProblemCompleted(work, screen);
    } else if (evaluation?.lesson_bet_failed) {
      const feedback = evaluation.feedback || "The check found something worth reviewing before you move on.";
      const restoredWork = await api.next(learnerID, state.course.active.id);
      setWork(restoredWork);
      state.course.betNotice = `${feedback} Continue from the page you saved.`;
      state.course.betNoticeTitle = "Back to the lesson.";
      window.scrollTo({ top: 0, behavior: "smooth" });
    } else {
      state.course.problemSupportOpen.add(key);
    }
  } catch (error) {
    state.course.evaluations.set(problemKey(screen), {
      satisfactory: false,
      feedback: errorMessage(error),
    });
  } finally {
    state.course.screenStartedAt = Date.now();
    state.course.pendingAction = "";
    render();
  }
}

async function debugSkipCurrentProblem() {
  const screen = currentScreen();
  const work = state.course.work;
  if (!state.debug.enabled || !work || screen?.kind !== "problem" || state.course.pendingAction) {
    return;
  }
  state.course.pendingAction = "debug-skip-problem";
  render();
  try {
    const evaluation = await api.debugSkipProblem(learnerID, state.course.active.id, {
      session_id: work.queue.session_id,
      queue_id: work.queue.id,
      node_id: work.item.node_id,
      knowledge_point_id: screen.knowledgePoint.id,
      problem_id: screen.problem.id,
    });
    work.can_bet = false;
    state.course.evaluations.set(problemKey(screen), evaluation);
    markProblemCompleted(work, screen);
    state.course.pendingAction = "";
    if (state.course.screenIndex === state.course.screens.length - 1) {
      await finishCurrentWork();
    } else {
      await moveToScreen(state.course.screenIndex + 1);
    }
  } catch (error) {
    state.course.evaluations.set(problemKey(screen), {
      satisfactory: false,
      feedback: errorMessage(error),
    });
  } finally {
    if (state.course.pendingAction === "debug-skip-problem") {
      state.course.pendingAction = "";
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
  const work = state.course.work;
  if (!work || state.course.pendingAction) {
    return;
  }
  state.course.pendingAction = "finish-work";
  render();
  try {
    const total = state.course.screens.filter((screen) => screen.kind === "problem").length;
    const correct = state.course.screens.filter((screen) =>
      screen.kind === "problem" &&
      problemIsCompleted(work.position, screen.knowledgePoint.id, screen.problem.id),
    ).length;
    state.product.profile = await api.finish(learnerID, state.course.active.id, {
      session_id: work.queue.session_id,
      item: work.item,
      correct,
      total,
    });
    clearStoredAnswers(browserStorage(), answerStorageScope(work));

    let hasNextWork = false;
    try {
      const nextWork = await api.next(learnerID, state.course.active.id);
      setWork(nextWork);
      hasNextWork = true;
    } catch (error) {
      if (!isUnavailableQueue(error)) {
        throw error;
      }
      state.course.work = null;
      state.course.screens = [];
      state.course.finished = true;
    }
    if (!hasNextWork) {
      try {
        state.product.debrief = await api.debrief(learnerID, work.queue.session_id);
      } catch {
        state.product.debrief = null;
      }
      if (state.product.debrief) {
        state.route.view = "debrief";
        window.scrollTo({ top: 0, behavior: "smooth" });
      }
    }
    refreshProductSurfaces();
  } catch (error) {
    state.course.error = errorMessage(error);
  } finally {
    state.course.pendingAction = "";
    render();
  }
}

async function refreshProfile() {
  try {
    state.product.profile = await api.learner(learnerID);
    if (state.route.view === "dashboard" || state.route.view === "profile" || state.route.view === "courses") {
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
    state.product.today = today;
    state.product.weeklyOutlook = weeklyOutlook;
    state.product.learningContract = learningContract;
    state.product.readingRecommendations = readingRecommendations;
    if (["dashboard", "profile", "plan", "debrief"].includes(state.route.view)) {
      render();
    }
  } catch {
    // Foreground product actions surface errors; a stale summary remains safe.
  }
}

function recentCourses() {
  const queues = state.product.profile?.queues || {};
  return Object.entries(queues)
    .map(([courseID, queue]) => ({
      course: state.product.courses.find((course) => course.id === courseID),
      queue,
    }))
    .filter((entry) => entry.course)
    .sort((left, right) => Date.parse(right.queue?.created_at || "") - Date.parse(left.queue?.created_at || ""));
}

function tutorMessages(context) {
  if (!state.tutor.messages.has(context)) {
    const text = context.startsWith("enroll:")
      ? "Tell me what you hope this course will help you do. When you’re ready, ask me to set that as your learning goal."
      : context.startsWith("reading:")
        ? "What would you like to explore on this reading page? I can define a word, unpack a passage, or help you test an interpretation without previewing later pages."
      : isGeneralTutorContext(context)
        ? "Ask me to set or revise a course goal, or talk through what you want your learning to serve."
      : "What would you like clarified on this lesson page? I can explain the idea or give another small example.";
    state.tutor.messages.set(context, [{ role: "tutor", text }]);
  }
  return state.tutor.messages.get(context);
}

function isGeneralTutorContext(context) {
  return context === "general" || context.startsWith("general:") || context.startsWith("enroll:");
}

function generalTutorQuestion(context, question, messages = []) {
  const courseID = context.startsWith("enroll:") ? context.slice("enroll:".length) : "";
  return {
    question,
    conversation: tutorConversation(messages),
    ...(courseID ? { goal_course_id: courseID } : {}),
  };
}

function courseTutorContext() {
  return state.course.work ? `course:${state.course.active?.id}:${state.course.work.item?.node_id}:${state.course.screenIndex}` : "course";
}

function readingTutorLocation() {
  if (state.route.view !== "activity" || state.workspace.attempt?.definition?.kind !== "reading") return null;
  const stage = activityStageState(state.workspace.attempt).stage;
  if (!stage) return null;
  const guide = state.product.readingGuides.find((candidate) => candidate.activity_id === state.workspace.attempt.activity_id && candidate.activity_version === state.workspace.attempt.activity_version);
  const step = (guide?.steps || []).find((candidate) => candidate.id === stage.id) || null;
  const pages = readingPageState(state.workspace.packet, step, state.reading.pageIndex);
  return { stage, step, page: pages.page, pageIndex: pages.index };
}

function readingTutorContext(location = readingTutorLocation()) {
  if (!location || !state.workspace.attempt) return "reading";
  return `reading:${state.workspace.attempt.id}:${location.stage.id}:${location.page?.id || "prompt"}:${location.pageIndex}`;
}

function tutorConversation(messages = []) {
  return messages
    .slice(0, -1)
    .filter((message) => !message.error && ["learner", "tutor"].includes(message.role))
    .map((message) => ({ role: message.role, content: message.text }));
}

function currentScreen() {
  return state.course.screens[state.course.screenIndex] || null;
}

function problemKey(screen) {
  return `${screen.knowledgePoint.id}:${screen.problem.id}`;
}

function answerStorageScope(work) {
  return {
    learnerID,
    courseID: state.course.active?.id || "",
    sessionID: work?.queue?.session_id || "",
    queueID: work?.queue?.id || "",
    nodeID: work?.item?.node_id || "",
    itemType: work?.item?.type || "",
    remediationID: work?.item?.remediation_id || "",
  };
}

function tutorDraftScope(context) {
  return { learnerID, surface: "tutor", context };
}

function tutorDraft(context) {
  if (!state.tutor.drafts.has(context)) {
    const stored = readStoredDraft(browserStorage(), tutorDraftScope(context));
    state.tutor.drafts.set(context, typeof stored?.question === "string" ? stored.question : "");
  }
  return state.tutor.drafts.get(context) || "";
}

function setTutorDraft(context, question) {
  const value = String(question || "");
  state.tutor.drafts.set(context, value);
  if (value) {
    writeStoredDraft(browserStorage(), tutorDraftScope(context), { question: value });
  } else {
    clearStoredDraft(browserStorage(), tutorDraftScope(context));
  }
}

function workspaceDraftScope(attemptID, stageID) {
  return { learnerID, surface: "workspace", attemptID, stageID };
}

function captureWorkspaceDraft(form) {
  if (!(form instanceof HTMLFormElement)) return null;
  const activeStage = activityStageState(state.workspace.attempt).stage;
  const attemptID = form.dataset.attemptId || state.workspace.attempt?.id || "";
  const stageID = form.dataset.stageId || activeStage?.id || "";
  if (!attemptID || !stageID) return null;
  const data = new FormData(form);
  const prior = state.workspace.responseDraft?.attemptID === attemptID && state.workspace.responseDraft?.stageID === stageID
    ? state.workspace.responseDraft
    : readStoredDraft(browserStorage(), workspaceDraftScope(attemptID, stageID));
  const draft = {
    ...(prior || {}),
    attemptID,
    stageID,
    response: String(data.get("response") || ""),
    citationKeys: data.getAll("citation_reference").map(String),
    citationSegments: data.getAll("citation_segment").map(String),
    assistanceCost: Number(data.get("assistance_cost") || 0),
    formKind: form.matches("[data-reading-stage-response-form]")
      ? "reading-stage"
      : form.matches("[data-reading-feedback-form]")
        ? "reading-feedback"
        : state.workspace.attempt?.definition?.kind === "reading"
          ? "reading"
          : "workspace",
  };
  state.workspace.responseDraft = draft;
  if (state.workspace.attempt?.id === attemptID && state.workspace.attempt?.definition?.kind === "reading") {
    state.reading.stageResponseDraft = {
      stageID,
      response: draft.response,
      citationKeys: draft.citationKeys,
    };
  }
  writeStoredDraft(browserStorage(), workspaceDraftScope(attemptID, stageID), draft);
  return draft;
}

function persistReadingAnnotationDraft() {
  const attempt = state.workspace.attempt;
  const stage = activityStageState(attempt).stage;
  const composer = state.reading.annotationComposer;
  if (!attempt || !stage || !composer) return;
  const scope = workspaceDraftScope(attempt.id, stage.id);
  const prior = state.workspace.responseDraft?.attemptID === attempt.id && state.workspace.responseDraft?.stageID === stage.id
    ? state.workspace.responseDraft
    : readStoredDraft(browserStorage(), scope) || {};
  const draft = {
    ...prior,
    attemptID: attempt.id,
    stageID: stage.id,
    annotation: { ...composer },
  };
  state.workspace.responseDraft = draft;
  writeStoredDraft(browserStorage(), scope, draft);
}

function clearReadingAnnotationDraft(attempt = state.workspace.attempt, stage = activityStageState(attempt).stage) {
  if (!attempt || !stage) return;
  const scope = workspaceDraftScope(attempt.id, stage.id);
  const prior = state.workspace.responseDraft?.attemptID === attempt.id && state.workspace.responseDraft?.stageID === stage.id
    ? state.workspace.responseDraft
    : readStoredDraft(browserStorage(), scope);
  if (!prior) return;
  const { annotation: _discarded, ...draft } = prior;
  if (draft.response || draft.citationKeys?.length || draft.citationSegments?.length || Number(draft.assistanceCost || 0) > 0) {
    state.workspace.responseDraft = draft;
    writeStoredDraft(browserStorage(), scope, draft);
  } else {
    if (state.workspace.responseDraft?.attemptID === attempt.id && state.workspace.responseDraft?.stageID === stage.id) {
      state.workspace.responseDraft = null;
    }
    clearStoredDraft(browserStorage(), scope);
  }
}

function clearWorkspaceStageDraft(attempt, stage) {
  const attemptID = typeof attempt === "string" ? attempt : attempt?.id || "";
  const stageID = typeof stage === "string" ? stage : stage?.id || "";
  if (!attemptID || !stageID) return;
  clearStoredDraft(browserStorage(), workspaceDraftScope(attemptID, stageID));
  if (state.workspace.responseDraft?.attemptID === attemptID && state.workspace.responseDraft?.stageID === stageID) {
    state.workspace.responseDraft = null;
  }
}

function restoreWorkspaceDraft(attempt) {
  const stage = activityStageState(attempt).stage;
  if (!attempt || !stage) {
    state.workspace.responseDraft = null;
    return;
  }
  const stored = readStoredDraft(browserStorage(), workspaceDraftScope(attempt.id, stage.id));
  if (!stored) {
    state.workspace.responseDraft = null;
    return;
  }
  const draft = { ...stored, attemptID: attempt.id, stageID: stage.id };
  state.workspace.responseDraft = draft;
  if (attempt.definition?.kind !== "reading") return;
  if (typeof draft.response === "string") {
    state.reading.stageResponseDraft = {
      stageID: stage.id,
      response: draft.response,
      citationKeys: Array.isArray(draft.citationKeys) ? draft.citationKeys.map(String) : [],
    };
    if (draft.formKind === "reading-stage") state.reading.stageResponseOpen = true;
    if (["reading", "reading-feedback"].includes(draft.formKind)) state.reading.responseOpen = true;
  }
  if (draft.annotation && typeof draft.annotation === "object" && !Array.isArray(draft.annotation)) {
    state.reading.annotationComposer = { ...draft.annotation };
  }
}

function captureVisibleDrafts() {
  root.querySelectorAll("[data-tutor-form]").forEach((form) => {
    if (!(form instanceof HTMLFormElement)) return;
    const input = form.elements.namedItem("question");
    if (input instanceof HTMLTextAreaElement) setTutorDraft(form.dataset.context || "general", input.value);
  });
  root.querySelectorAll("[data-workspace-response-form]").forEach((form) => captureWorkspaceDraft(form));
  const annotationForm = root.querySelector("[data-reading-annotation-form]");
  if (annotationForm instanceof HTMLFormElement) {
    const body = annotationForm.elements.namedItem("body");
    if (body instanceof HTMLTextAreaElement && state.reading.annotationComposer) {
      state.reading.annotationComposer.body = body.value;
      persistReadingAnnotationDraft();
    }
  }
  const report = root.querySelector("[data-report-form] textarea[name='message']");
  if (report instanceof HTMLTextAreaElement) state.report.draft = report.value;
}

function browserStorage() {
  try {
    return window.localStorage;
  } catch {
    return null;
  }
}

function readBooleanPreference(key) {
  try {
    return window.localStorage.getItem(key) === "true";
  } catch {
    return false;
  }
}

function dismissLessonBetTip(renderPage = true) {
  state.course.betTipVisible = false;
  try {
    window.localStorage.setItem(lessonBetTipStorageKey, "true");
  } catch {
    // The tip still stays dismissed for this page when storage is unavailable.
  }
  if (renderPage) render();
}

function isUnavailableQueue(error) {
  return error instanceof APIError &&
    (error.code === "queue_unavailable" || error.code === "course_release_changed");
}

function errorMessage(error) {
  if (error instanceof APIError || error instanceof Error) {
    return error.message;
  }
  return "An unexpected error occurred.";
}

function setCourseLocation(courseID) {
  const href = learnerCourseURL(window.location.href, learnerID, courseID);
  window.history.replaceState(null, "", href);
}

function renderAndTop() {
  state.course.resetLessonScroll = true;
  render();
  window.scrollTo({ top: 0, behavior: "auto" });
}

function emptyProfile() {
  return { learner_id: learnerID, capability_state: {}, placement_hypotheses: {}, activity_progress: {}, queues: {}, remediations: {}, rewards: {}, metadata: {} };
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

function truncateText(value, maximum) {
  const characters = Array.from(String(value || ""));
  return characters.length > maximum ? `${characters.slice(0, maximum).join("")}…` : characters.join("");
}

function safeID(value) {
  return String(value).replace(/[^a-zA-Z0-9_-]/g, "-");
}

function roman(value) {
  const numerals = ["I", "II", "III", "IV", "V", "VI", "VII", "VIII", "IX", "X"];
  return numerals[value - 1] || String(value);
}
