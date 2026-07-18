export class APIError extends Error {
  /** @param {number} status @param {string} message */
  constructor(status, message) {
    super(message);
    this.name = "APIError";
    this.status = status;
  }
}

const accessToken = resolveAccessToken();

function resolveAccessToken() {
  if (typeof window === "undefined") {
    return "";
  }
  const url = new URL(window.location.href);
  const queryToken = (url.searchParams.get("access_token") || "").trim();
  if (queryToken) {
    window.sessionStorage.setItem("aristutor.access-token", queryToken);
    url.searchParams.delete("access_token");
    window.history.replaceState({}, "", url);
    return queryToken;
  }
  return (window.sessionStorage.getItem("aristutor.access-token") || "").trim();
}

function mutationKey() {
  if (globalThis.crypto?.randomUUID) {
    return globalThis.crypto.randomUUID();
  }
  return `web-${Date.now()}-${Math.random().toString(16).slice(2)}`;
}

/** @param {string} path @param {RequestInit} [options] */
async function request(path, options = {}) {
  const headers = new Headers(options.headers || {});
  if (options.body !== undefined) {
    headers.set("Content-Type", "application/json");
  }
	if (accessToken) {
		headers.set("Authorization", `Bearer ${accessToken}`);
	}
	const method = (options.method || "GET").toUpperCase();
	if (!["GET", "HEAD", "OPTIONS"].includes(method) && !headers.has("Idempotency-Key")) {
		headers.set("Idempotency-Key", mutationKey());
	}
  const response = await fetch(path, { ...options, headers });
  const text = await response.text();
  let body = null;
  if (text) {
    try {
      body = JSON.parse(text);
    } catch {
      body = text;
    }
  }
  if (!response.ok) {
    const message = typeof body === "object" && body?.error ? body.error : text || response.statusText;
    throw new APIError(response.status, message);
  }
  return body;
}

/** @param {string} value */
function segment(value) {
  return encodeURIComponent(value);
}

export function courseMediaURL(courseID, assetID) {
  return `/courses/${segment(courseID)}/media/${segment(assetID)}`;
}

export const api = {
  runtimeConfig: () => request("/runtime-config"),
  courses: () => request("/catalog"),
  course: (courseID) => request(`/courses/${segment(courseID)}`),
  learner: (learnerID) => request(`/learners/${segment(learnerID)}`),
  next: (learnerID, courseID) =>
    request(`/learners/${segment(learnerID)}/courses/${segment(courseID)}/next`),
  generateQueue: (learnerID, courseID) =>
    request(`/learners/${segment(learnerID)}/courses/${segment(courseID)}/generate-queue`, {
      method: "POST",
      body: JSON.stringify({ max_items: 5 }),
    }),
  startDiagnostic: (learnerID, courseID) =>
    request(`/learners/${segment(learnerID)}/courses/${segment(courseID)}/diagnostic`, {
      method: "POST",
      body: JSON.stringify({ max_questions: 6 }),
    }),
  cancelDiagnostic: (learnerID, courseID) =>
    request(`/learners/${segment(learnerID)}/courses/${segment(courseID)}/diagnostic`, {
      method: "DELETE",
    }),
  progress: (learnerID, courseID, update) =>
    request(`/learners/${segment(learnerID)}/courses/${segment(courseID)}/progress`, {
      method: "POST",
      body: JSON.stringify(update),
    }),
  startLessonBet: (learnerID, courseID, requestBody) =>
    request(`/learners/${segment(learnerID)}/courses/${segment(courseID)}/bet`, {
      method: "POST",
      body: JSON.stringify(requestBody),
    }),
  answer: (learnerID, courseID, submission) =>
    request(`/learners/${segment(learnerID)}/courses/${segment(courseID)}/answer`, {
      method: "POST",
      body: JSON.stringify(submission),
    }),
  recordAssistance: (learnerID, courseID, assistance) =>
    request(`/learners/${segment(learnerID)}/courses/${segment(courseID)}/assistance`, {
      method: "POST",
      body: JSON.stringify(assistance),
    }),
  debugSkipProblem: (learnerID, courseID, submission) =>
    request(`/learners/${segment(learnerID)}/courses/${segment(courseID)}/debug-skip-problem`, {
      method: "POST",
      body: JSON.stringify(submission),
    }),
  finish: (learnerID, courseID, payload) =>
    request(`/learners/${segment(learnerID)}/courses/${segment(courseID)}/finish`, {
      method: "POST",
      body: JSON.stringify(payload),
    }),
  askCourseTutor: (learnerID, courseID, question) =>
    request(`/learners/${segment(learnerID)}/courses/${segment(courseID)}/ask`, {
      method: "POST",
      body: JSON.stringify(question),
    }),
  askGeneralTutor: (learnerID, question) =>
    request(`/learners/${segment(learnerID)}/ask`, {
      method: "POST",
      body: JSON.stringify({ question }),
    }),
  reportPage: (learnerID, courseID, report) =>
    request(`/learners/${segment(learnerID)}/courses/${segment(courseID)}/report`, {
      method: "POST",
      body: JSON.stringify(report),
    }),
  debugNode: (courseID, nodeID) =>
    request(`/debug/node?course=${segment(courseID)}&node=${segment(nodeID)}`),
  startDebugReview: (learnerID, courseID, nodeID) =>
    request(`/learners/${segment(learnerID)}/courses/${segment(courseID)}/debug-review`, {
      method: "POST",
      body: JSON.stringify({ node_id: nodeID }),
    }),
};
