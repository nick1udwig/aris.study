import { sha256 } from "@noble/hashes/sha2.js";

export class APIError extends Error {
  /** @param {number} status @param {string} message @param {string} [code] */
  constructor(status, message, code = "") {
    super(message);
    this.name = "APIError";
    this.status = status;
    this.code = code;
  }
}

const uncertainMutationKeys = new Map();

const definitiveConflictCodes = new Set([
  "account_exists",
  "aggregate_conflict",
  "course_release_changed",
  "idempotency_key_conflict",
  "queue_unavailable",
  "workspace_conflict",
]);

function mutationKey() {
  if (globalThis.crypto?.randomUUID) {
    return globalThis.crypto.randomUUID();
  }
  return `web-${Date.now()}-${Math.random().toString(16).slice(2)}`;
}

function mutationFingerprint(method, path, body) {
  const bytes = new TextEncoder().encode(`${method}\n${path}\n${typeof body === "string" ? body : ""}`);
  return [...sha256(bytes)].map((value) => value.toString(16).padStart(2, "0")).join("");
}

function keyForMutation(method, path, body) {
  const fingerprint = mutationFingerprint(method, path, body);
  let key = uncertainMutationKeys.get(fingerprint);
  if (!key) {
    if (uncertainMutationKeys.size >= 100) {
      uncertainMutationKeys.delete(uncertainMutationKeys.keys().next().value);
    }
    key = mutationKey();
    uncertainMutationKeys.set(fingerprint, key);
  }
  return { fingerprint, key };
}

/** @param {string} path @param {RequestInit} [options] */
async function request(path, options = {}) {
  const headers = new Headers(options.headers || {});
  if (options.body !== undefined) {
    headers.set("Content-Type", "application/json");
  }
  const method = (options.method || "GET").toUpperCase();
  let generatedMutation = null;
  if (!["GET", "HEAD", "OPTIONS"].includes(method) && !headers.has("Idempotency-Key")) {
    generatedMutation = keyForMutation(method, path, options.body);
    headers.set("Idempotency-Key", generatedMutation.key);
  }
  const response = await fetch(path, { ...options, headers, credentials: "same-origin" });
  const text = await response.text();
  let body = null;
  if (text) {
    try {
      body = JSON.parse(text);
    } catch {
      body = text;
    }
  }
  const errorCode = typeof body === "object" && typeof body?.code === "string" ? body.code : "";
  const definitiveClientResponse = response.status >= 400
    && response.status < 500
    && (response.status !== 409 || definitiveConflictCodes.has(errorCode));
  const retryableBillingRedirectFailure = response.status >= 500
    && (path === "/billing/checkout" || path === "/billing/portal");
  if (generatedMutation && (response.ok || definitiveClientResponse || retryableBillingRedirectFailure)) {
    uncertainMutationKeys.delete(generatedMutation.fingerprint);
  }
  if (!response.ok) {
    if (response.status === 402 && errorCode === "subscription_required" && !path.startsWith("/billing/") && typeof window !== "undefined") {
      window.dispatchEvent(new Event("aris-study:billing-required"));
    }
    if (response.status === 401 && !path.startsWith("/auth/") && typeof window !== "undefined") {
      window.dispatchEvent(new Event("aris-study:session-expired"));
    }
    const message = typeof body === "object" && body?.error ? body.error : text || response.statusText;
    throw new APIError(response.status, message, errorCode);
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
  session: () => request("/auth/session"),
  login: (username, passwordHash) => request("/auth/login", {
    method: "POST",
    body: JSON.stringify({ username, password_hash: passwordHash }),
  }),
  register: (username, passwordHash) => request("/auth/register", {
    method: "POST",
    body: JSON.stringify({ username, password_hash: passwordHash }),
  }),
  logout: () => request("/auth/logout", { method: "POST" }),
  billingStatus: () => request("/billing/status"),
  createCheckout: () => request("/billing/checkout", { method: "POST" }),
  createBillingPortal: () => request("/billing/portal", { method: "POST" }),
  runtimeConfig: () => request("/runtime-config"),
  courses: () => request("/catalog"),
  course: (courseID) => request(`/courses/${segment(courseID)}`),
  learner: (learnerID) => request(`/learners/${segment(learnerID)}`),
  learningContract: (learnerID) => request(`/learners/${segment(learnerID)}/learning-contract`),
  updateLearningContract: (learnerID, contract) =>
    request(`/learners/${segment(learnerID)}/learning-contract`, {
      method: "PUT",
      body: JSON.stringify(contract),
    }),
  completeOnboarding: (learnerID, onboarding) =>
    request(`/learners/${segment(learnerID)}/onboarding`, {
      method: "PUT",
      body: JSON.stringify(onboarding),
    }),
  today: (learnerID, minutes = 0) =>
    request(`/learners/${segment(learnerID)}/today${minutes ? `?minutes=${encodeURIComponent(minutes)}` : ""}`),
  startToday: (learnerID, selection) =>
    request(`/learners/${segment(learnerID)}/today/start`, {
      method: "POST",
      body: JSON.stringify(selection),
    }),
  knowledgeMap: (learnerID) => request(`/learners/${segment(learnerID)}/knowledge-map`),
  debrief: (learnerID, sessionID = "") =>
    request(`/learners/${segment(learnerID)}/debrief${sessionID ? `?session=${segment(sessionID)}` : ""}`),
  weeklyOutlook: (learnerID) => request(`/learners/${segment(learnerID)}/weekly-outlook`),
  placementReport: (learnerID, courseID) =>
    request(`/learners/${segment(learnerID)}/courses/${segment(courseID)}/placement-report`),
  works: () => request("/works"),
  sourcePacket: (packetID) => request(`/source-packets/${segment(packetID)}`),
  activities: () => request("/activities"),
  readingGuides: () => request("/reading-guides"),
  readingRecommendations: (learnerID) =>
    request(`/learners/${segment(learnerID)}/reading-recommendations`),
  search: (learnerID, query) =>
    request(`/learners/${segment(learnerID)}/search?q=${encodeURIComponent(query)}`),
  activityAttempts: (learnerID) => request(`/learners/${segment(learnerID)}/activity-attempts`),
  activityAttempt: (learnerID, attemptID) =>
    request(`/learners/${segment(learnerID)}/activity-attempts/${segment(attemptID)}`),
  activitySourcePacket: (learnerID, attemptID) =>
    request(`/learners/${segment(learnerID)}/activity-attempts/${segment(attemptID)}/source-packet`),
  readingAnnotations: (learnerID, attemptID) =>
    request(`/learners/${segment(learnerID)}/activity-attempts/${segment(attemptID)}/annotations`),
  addReadingAnnotation: (learnerID, attemptID, annotation) =>
    request(`/learners/${segment(learnerID)}/activity-attempts/${segment(attemptID)}/annotations`, {
      method: "POST",
      body: JSON.stringify(annotation),
    }),
  askReadingTutor: (learnerID, attemptID, question) =>
    request(`/learners/${segment(learnerID)}/activity-attempts/${segment(attemptID)}/ask`, {
      method: "POST",
      body: JSON.stringify(question),
    }),
  startActivityAttempt: (learnerID, activity) =>
    request(`/learners/${segment(learnerID)}/activity-attempts`, {
      method: "POST",
      body: JSON.stringify(activity),
    }),
  submitActivityStage: (learnerID, attemptID, submission) =>
    request(`/learners/${segment(learnerID)}/activity-attempts/${segment(attemptID)}/stages`, {
      method: "POST",
      body: JSON.stringify(submission),
    }),
  studioIntervention: (learnerID, attemptID, requestBody) =>
    request(`/learners/${segment(learnerID)}/studio/${segment(attemptID)}/intervene`, {
      method: "POST",
      body: JSON.stringify(requestBody),
    }),
  completeActivityAttempt: (learnerID, attemptID) =>
    request(`/learners/${segment(learnerID)}/activity-attempts/${segment(attemptID)}/complete`, {
      method: "POST",
      body: JSON.stringify({}),
    }),
  artifacts: (learnerID) => request(`/learners/${segment(learnerID)}/artifacts`),
  artifact: (learnerID, artifactID) =>
    request(`/learners/${segment(learnerID)}/artifacts/${segment(artifactID)}`),
  createArtifact: (learnerID, artifact) =>
    request(`/learners/${segment(learnerID)}/artifacts`, {
      method: "POST",
      body: JSON.stringify(artifact),
    }),
  reviseArtifact: (learnerID, artifactID, revision) =>
    request(`/learners/${segment(learnerID)}/artifacts/${segment(artifactID)}/revisions`, {
      method: "POST",
      body: JSON.stringify(revision),
    }),
  startDialogue: (learnerID, dialogue) =>
    request(`/learners/${segment(learnerID)}/dialogues`, {
      method: "POST",
      body: JSON.stringify(dialogue),
    }),
  addDialogueTurn: (learnerID, dialogueID, turn) =>
    request(`/learners/${segment(learnerID)}/dialogues/${segment(dialogueID)}/turns`, {
      method: "POST",
      body: JSON.stringify(turn),
    }),
  assessments: (learnerID) => request(`/learners/${segment(learnerID)}/assessments`),
  assessment: (learnerID, assessmentID) =>
    request(`/learners/${segment(learnerID)}/assessments/${segment(assessmentID)}`),
  queueAssessment: (learnerID, assessment) =>
    request(`/learners/${segment(learnerID)}/assessments`, {
      method: "POST",
      body: JSON.stringify(assessment),
    }),
  next: (learnerID, courseID) =>
    request(`/learners/${segment(learnerID)}/courses/${segment(courseID)}/next`, {
      method: "POST",
    }),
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
  scaffoldProblem: (learnerID, courseID, scaffold) =>
    request(`/learners/${segment(learnerID)}/courses/${segment(courseID)}/scaffold`, {
      method: "POST",
      body: JSON.stringify(scaffold),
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
      body: JSON.stringify(question),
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
