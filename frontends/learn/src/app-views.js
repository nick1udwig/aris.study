import { courseMediaURL } from "./api.js";
import { renderAppHeader } from "./app-chrome.js";
import { graphViewerCourseURL } from "./dev-navigation.js";
import {
  clamp,
  courseProgress,
  dueReviewCount,
  mediaReferencesForScreen,
  nextPendingRecoveryReview,
  nodeReadyToLayer,
  problemIsCompleted,
  queueItemIsFinished,
  readyCapabilityCount,
} from "./model.js";
import { renderInlineRichText, renderRichText } from "./rich-text.js";
import { activityStageState } from "./workspace-model.js";

const menuNavigationViews = new Set([
  "dashboard",
  "courses",
  "profile",
  "tutor",
  "map",
  "plan",
  "placement",
  "debrief",
  "activities",
]);

export function createAppViews({
  state,
  getLearnerID,
  helpers: {
    capitalize,
    courseLearningGoal,
    courseNeedsEnrollment,
    courseTutorContext,
    currentScreen,
    emptyProfile,
    escapeAttribute,
    escapeHTML,
    experiencePoints,
    isGeneralTutorContext,
    nextAlternativeProblemIndex,
    onboardingIsOpen,
    problemKey,
    readingTutorContext,
    readingTutorLocation,
    recentCourses,
    renderProse,
    roman,
    safeID,
    tutorDraft,
    tutorMessages,
  },
}) {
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
    const signup = state.auth.entryMode === "signup";
    const testMode = state.billing.mode === "test";
    const bypassMode = state.billing.mode === "bypass";
    return `
      <main class="login-page access-page">
        <section class="access-offer" aria-labelledby="access-offer-title">
          <div class="book-mark" aria-hidden="true">A</div>
          <p class="kicker">aris.study</p>
          <h1 id="access-offer-title">An Aristotle-level tutor, built around you.</h1>
          <p class="access-offer-copy">Learn from a system that remembers what you know, chooses the next useful step, and returns at the right moment for retrieval.</p>
          <div class="introductory-price" aria-label="Introductory price, 10 dollars per month">
            <span>Introductory price</span><strong><small>$</small>10</strong><span>per month</span>
          </div>
          <p class="access-offer-note">Cancel anytime. Learning content unlocks after payment.</p>
        </section>
        <section class="login-card" aria-labelledby="login-title">
          <div class="auth-mode-switch" role="group" aria-label="Account access">
            <button data-action="show-signup" type="button" aria-label="Show account creation" aria-pressed="${signup}">Create account</button>
            <button data-action="show-login" type="button" aria-label="Show sign in" aria-pressed="${!signup}">Sign in</button>
          </div>
          <p class="kicker">${signup ? "Begin learning" : "Welcome back"}</p>
          <h2 id="login-title">${signup ? "Create your learning desk." : "Open your learning desk."}</h2>
          <p class="lede">${signup
            ? bypassMode
              ? "Create an account and enter the development workspace. Billing is bypassed in this environment."
              : "Create your account first. You’ll pay securely through Stripe before any learning content unlocks."
            : "Sign in to continue where you left off."}</p>
          ${state.auth.sessionExpired ? `<p class="login-error" role="status">Your session expired. Sign in again to continue. Drafts from this device have been preserved.</p>` : ""}
          ${testMode ? `<p class="billing-mode-note" role="note"><strong>Stripe test mode.</strong> Checkout uses sandbox payments and fake card details.</p>` : ""}
          ${signup ? `<form class="login-form" data-register-form>
            <label for="register-username">Username</label>
            <input id="register-username" name="username" type="text" autocomplete="username" autocapitalize="none" spellcheck="false" maxlength="80" value="${escapeAttribute(state.auth.loginUsername)}" required autofocus>
            <label for="register-password">Password</label>
            <input id="register-password" name="password" type="password" autocomplete="new-password" minlength="12" maxlength="128" required>
            <label for="register-password-confirmation">Confirm password</label>
            <input id="register-password-confirmation" name="password_confirmation" type="password" autocomplete="new-password" minlength="12" maxlength="128" required>
            ${state.auth.registerError ? `<p class="login-error" role="alert">${escapeHTML(state.auth.registerError)}</p>` : ""}
            <button class="button primary-button login-button" type="submit" ${state.auth.registerPending ? "disabled" : ""}>${state.auth.registerPending ? "Creating your desk…" : bypassMode ? "Create account & start learning" : "Create account"}</button>
            <p class="auth-fine-print">Payment is handled by Stripe. aris.study never receives your card details.</p>
          </form>` : `<form class="login-form" data-login-form>
            <label for="login-username">Username</label>
            <input id="login-username" name="username" type="text" autocomplete="username" autocapitalize="none" spellcheck="false" maxlength="80" value="${escapeAttribute(state.auth.loginUsername)}" required autofocus>
            <label for="login-password">Password</label>
            <input id="login-password" name="password" type="password" autocomplete="current-password" required>
            ${state.auth.loginError ? `<p class="login-error" role="alert">${escapeHTML(state.auth.loginError)}</p>` : ""}
            <button class="button primary-button login-button" type="submit" ${state.auth.loginPending ? "disabled" : ""}>${state.auth.loginPending ? "Signing in…" : "Sign in"}</button>
          </form>`}
        </section>
      </main>
    `;
  }

  function renderBillingPage() {
    const status = String(state.billing.subscriptionStatus || "unpaid").replaceAll("_", " ");
    const pending = Boolean(state.billing.pending);
    const testMode = state.billing.mode === "test";
    return `
      <main class="login-page billing-page">
        <section class="billing-card" aria-labelledby="billing-title">
          <div class="book-mark" aria-hidden="true">A</div>
          <p class="kicker">Your account is ready</p>
          <h1 id="billing-title">Unlock your learning desk.</h1>
          <p class="lede">Your courses, tutor, reading, and learner record unlock with an active aris.study membership.</p>
          <div class="billing-price-lockup">
            <div><span>Introductory price</span><strong>$10</strong><small>USD / month</small></div>
            <p>Secure hosted checkout<br>Cancel anytime</p>
          </div>
          ${testMode ? `<p class="billing-mode-note"><strong>Sandbox checkout is enabled.</strong> Use Stripe test card <code>4242 4242 4242 4242</code>, any future expiry, and any CVC.</p>` : ""}
          ${state.billing.notice ? `<p class="billing-notice" role="status">${escapeHTML(state.billing.notice)}</p>` : ""}
          ${state.billing.error ? `<p class="login-error" role="alert">${escapeHTML(state.billing.error)}</p>` : ""}
          <div class="billing-actions">
            ${state.billing.canCheckout ? `<button class="button primary-button" data-action="start-checkout" type="button" ${pending ? "disabled" : ""}>${state.billing.pending === "checkout" ? "Opening Stripe…" : "Subscribe for $10/month"}</button>` : ""}
            ${state.billing.canManage ? `<button class="button ${state.billing.canCheckout ? "" : "primary-button"}" data-action="manage-billing" type="button" ${pending ? "disabled" : ""}>${state.billing.pending === "portal" ? "Opening billing…" : "Manage billing"}</button>` : ""}
            <button class="underlined-button" data-action="refresh-billing" type="button" ${pending ? "disabled" : ""}>${state.billing.pending === "refresh" ? "Checking…" : "Check payment status"}</button>
          </div>
          <p class="billing-status-line">Stripe status: <strong>${escapeHTML(status)}</strong></p>
          <button class="billing-signout" data-action="logout" type="button">Sign out and use another account</button>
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
      <a class="app-circle-control app-course-tool" href="${escapeAttribute(graphViewerCourseURL(state.debug.graphViewerURL, window.location.href, getLearnerID(), course.id))}" aria-label="View course graph" title="View course graph">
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
          ${state.billing.mode !== "bypass" ? `<button data-action="manage-billing" type="button"><span><b aria-hidden="true">$</b><strong>Manage billing</strong></span><span aria-hidden="true">→</span></button>` : ""}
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
            <p class="kicker">Profile · ${escapeHTML(getLearnerID())}</p>
            <h1>Your learning record</h1>
            <p>These facts come from aris.study’s event-sourced learner state, including review timing and tracked recovery work.</p>
          </section>
          ${state.product.error ? `<p class="report-error" role="alert">${escapeHTML(state.product.error)}</p>` : ""}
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
            ${state.billing.mode !== "bypass" ? `<button class="button" data-action="manage-billing" type="button">Manage billing</button>` : ""}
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

  return {
    contextualTutorAvailable,
    mobileNavigationEnabled,
    readingTutorAvailable,
    renderAppChrome,
    renderBillingPage,
    renderBootPage,
    renderCoursePage,
    renderCoursesPage,
    renderDashboard,
    renderDebriefPage,
    renderEnrollmentPage,
    renderKnowledgeMapPage,
    renderLearningPlanPage,
    renderLoadError,
    renderLoginPage,
    renderPlacementReportPage,
    renderProfilePage,
    renderTutorOverlay,
    renderTutorPage,
  };
}
