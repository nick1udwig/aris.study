export const ONBOARDING_STEP_COUNT = 3;

function escapeHTML(value) {
  return String(value ?? "").replace(/[&<>'"]/g, (character) => ({
    "&": "&amp;",
    "<": "&lt;",
    ">": "&gt;",
    "'": "&#39;",
    '"': "&quot;",
  })[character]);
}

function escapeAttribute(value) {
  return escapeHTML(value);
}

export function onboardingRequired(profile) {
  if (!profile) return false;
  if (profile?.onboarding?.completed === true) return false;
  const completedAt = String(profile?.onboarding?.completed_at || "").trim();
  return !completedAt || completedAt.startsWith("0001-01-01");
}

export function requestedCourseValues(value) {
  const seen = new Set();
  return String(value || "")
    .split(/[\n,]+/)
    .map((item) => item.trim())
    .filter((item) => {
      const key = item.toLowerCase();
      if (!item || seen.has(key)) return false;
      seen.add(key);
      return true;
    });
}

export function renderOnboarding({ step = 0, courses = [], draft = {}, pending = false, error = "" } = {}) {
  const safeStep = Math.max(0, Math.min(ONBOARDING_STEP_COUNT - 1, Number(step) || 0));
  const selected = draft.courseIDs instanceof Set ? draft.courseIDs : new Set(draft.courseIDs || []);
  const stepNumber = safeStep + 1;
  const spotlightLabel = safeStep === 0 ? "Your course library" : safeStep === 1 ? "Ask the tutor here" : "";
  const body = safeStep === 0
    ? renderCoursesIntroduction()
    : safeStep === 1
      ? renderTutorIntroduction()
      : renderOnboardingInterview(courses, draft, selected, pending, error);
  const controls = safeStep < ONBOARDING_STEP_COUNT - 1
    ? `<div class="onboarding-actions">
        ${safeStep > 0 ? `<button class="button" data-action="onboarding-back" type="button">Back</button>` : `<span></span>`}
        <button class="button primary-button" data-action="onboarding-next" type="button">${safeStep === 0 ? "Next: getting help" : "Next: your goals"}<span aria-hidden="true">→</span></button>
      </div>`
    : "";

  return `<section class="onboarding-layer onboarding-step-${stepNumber}" aria-label="Welcome to Aristutor">
    ${safeStep < 2
      ? `<div class="onboarding-spotlight" data-onboarding-spotlight aria-hidden="true"><span>${spotlightLabel}</span></div>`
      : `<div class="onboarding-scrim" aria-hidden="true"></div>`}
    <article class="onboarding-card" data-onboarding-dialog data-step="${stepNumber}" role="dialog" aria-modal="true" aria-labelledby="onboarding-title" tabindex="-1">
      <header class="onboarding-heading">
        <div>
          <p class="kicker">Welcome to Aristutor · under 3 minutes</p>
          <p class="onboarding-step-label">Step ${stepNumber} of ${ONBOARDING_STEP_COUNT}</p>
        </div>
        <ol class="onboarding-progress" aria-label="Onboarding progress">
          ${Array.from({ length: ONBOARDING_STEP_COUNT }, (_, index) => `<li class="${index === safeStep ? "is-current" : index < safeStep ? "is-complete" : ""}"><span class="sr-only">Step ${index + 1}${index === safeStep ? ", current" : index < safeStep ? ", complete" : ""}</span></li>`).join("")}
        </ol>
      </header>
      ${body}
      ${controls}
    </article>
  </section>`;
}

function renderCoursesIntroduction() {
  return `<div class="onboarding-copy">
    <p class="onboarding-eyebrow">Learn a little. Try it. Keep moving.</p>
    <h2 id="onboarding-title">Courses teach one idea at a time.</h2>
    <p>Each course unfolds in short pages, much like this tour. You’ll read a focused explanation, see an example, and try the idea yourself.</p>
    <div class="onboarding-course-rhythm" aria-label="The course rhythm">
      <span><b>1</b> Read</span><i aria-hidden="true">→</i><span><b>2</b> See</span><i aria-hidden="true">→</i><span><b>3</b> Try</span>
    </div>
    <p class="onboarding-note">The real course library is highlighted behind this page.</p>
  </div>`;
}

function renderTutorIntroduction() {
  return `<div class="onboarding-copy">
    <p class="onboarding-eyebrow">Help, without giving away the work</p>
    <h2 id="onboarding-title">The tutor is always one tap away.</h2>
    <p>Use the highlighted <strong>?</strong> for another explanation or a small example whenever you’re learning. The tutor pauses during questions so the answer stays yours.</p>
    <aside class="onboarding-reading-note">
      <span aria-hidden="true">◇</span>
      <div><strong>There’s a reading curriculum, too.</strong><p>Studio &amp; Reading lets you work with source texts, make notes, and write short responses.</p></div>
    </aside>
  </div>`;
}

function renderOnboardingInterview(courses, draft, selected, pending, error) {
  return `<form class="onboarding-interview" data-onboarding-form>
    <div class="onboarding-copy onboarding-interview-intro">
      <p class="onboarding-eyebrow">Make the platform yours</p>
      <h2 id="onboarding-title">What would make learning here worthwhile?</h2>
      <p>Your answer gives Today and the tutor a useful direction. You can change it later.</p>
    </div>
    <label class="onboarding-goal-field" for="onboarding-goal">
      <span>What do you want to learn or be able to do?</span>
      <textarea id="onboarding-goal" name="goal" rows="2" maxlength="160" placeholder="For example: read Latin confidently or understand how compilers work" required ${pending ? "disabled" : ""}>${escapeHTML(draft.goal || "")}</textarea>
    </label>
    <fieldset class="onboarding-course-fieldset" ${pending ? "disabled" : ""}>
      <legend>Which available courses sound interesting?</legend>
      <p>Choose any you might want to try.</p>
      <div class="onboarding-course-options">
        ${courses.length ? courses.map((course, index) => `<label class="onboarding-course-option">
          <input type="checkbox" name="course_ids" value="${escapeAttribute(course.id)}" ${selected.has(course.id) ? "checked" : ""}>
          <span><strong>${escapeHTML(course.title || "Untitled course")}</strong><small>${escapeHTML(index < 3 ? "Suggested · " : "")}${escapeHTML(course.source || "Aristutor course")}</small></span>
        </label>`).join("") : `<p class="onboarding-empty-courses">No courses are on the shelf yet. Tell us what you’d like to see below.</p>`}
      </div>
    </fieldset>
    <label class="onboarding-missing-field" for="onboarding-missing-courses">
      <span>Anything missing that you’d like us to offer?</span>
      <textarea id="onboarding-missing-courses" name="requested_courses" rows="2" maxlength="1000" placeholder="Optional — one idea per line" ${pending ? "disabled" : ""}>${escapeHTML(draft.requestedCourses || "")}</textarea>
    </label>
    ${error ? `<p class="onboarding-error" role="alert">${escapeHTML(error)}</p>` : ""}
    <div class="onboarding-actions">
      <button class="button" data-action="onboarding-back" type="button" ${pending ? "disabled" : ""}>Back</button>
      <button class="button primary-button" data-onboarding-submit type="submit" ${pending || !String(draft.goal || "").trim() ? "disabled" : ""}>${pending ? "Saving your plan…" : "Finish and explore courses"}<span aria-hidden="true">→</span></button>
    </div>
  </form>`;
}
