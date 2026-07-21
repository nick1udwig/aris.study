function escapeHTML(value) {
  return String(value ?? "").replace(/[&<>'"]/g, (character) => ({
    "&": "&amp;",
    "<": "&lt;",
    ">": "&gt;",
    "'": "&#39;",
    '"': "&quot;",
  })[character]);
}

function backIcon() {
  return `<svg viewBox="0 0 24 24" aria-hidden="true" focusable="false"><path d="M14.5 5.5 8 12l6.5 6.5"></path></svg>`;
}

function menuIcon() {
  return `<span class="app-menu-lines" aria-hidden="true"><i></i><i></i><i></i></span>`;
}

/**
 * The one persistent header used by every learner-facing screen.
 * Page renderers provide only navigation intent and optional course tools.
 */
export function renderAppHeader({
  navigation = { kind: "menu", action: "toggle-mobile-nav", label: "Open navigation" },
  xp = 0,
  xpAction = "profile",
  tutorAction = "open-general-tutor",
  tutorLabel = "Chat with Tutor",
  tutorDisabled = false,
  courseActions = "",
  navigationOpen = false,
} = {}) {
  const isBack = navigation.kind === "back";
  const navAction = navigation.action || (isBack ? "dashboard" : "toggle-mobile-nav");
  const navLabel = navigation.label || (isBack ? "Go back" : "Open navigation");
  const xpValue = Math.max(0, Math.floor(Number(xp) || 0));
  return `<header class="app-header" aria-label="App controls">
    <button class="app-circle-control app-navigation-control" data-action="${escapeHTML(navAction)}" type="button" aria-label="${escapeHTML(navLabel)}"${isBack ? "" : ` aria-expanded="${Boolean(navigationOpen)}" aria-controls="mobile-dashboard-nav"`}>
      ${isBack ? backIcon() : menuIcon()}
    </button>
    <div class="app-header-actions">
      ${courseActions ? `<div class="app-course-actions" aria-label="Course tools">${courseActions}</div>` : ""}
      <button class="app-xp-control" data-action="${escapeHTML(xpAction)}" type="button" aria-label="${xpValue} experience points. Open progress."><span aria-hidden="true">✦</span><strong>${xpValue}</strong><span>XP</span></button><button class="app-circle-control app-tutor-control" data-action="${escapeHTML(tutorAction)}" type="button" aria-label="${escapeHTML(tutorLabel)}" title="${escapeHTML(tutorLabel)}" ${tutorDisabled ? "disabled" : ""}>?</button>
    </div>
  </header>`;
}
