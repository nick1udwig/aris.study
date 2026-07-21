const ANSWER_STORAGE_PREFIX = "aris.study.answers.v1";

/**
 * Keep answer drafts isolated to one learner and one concrete queue item. A
 * node can appear again in a later queue, so course/node alone is not enough.
 *
 * @param {Record<string, unknown>} scope
 * @returns {string}
 */
export function answerStorageKey(scope) {
  const parts = [
    scope?.learnerID,
    scope?.courseID,
    scope?.sessionID,
    scope?.queueID,
    scope?.nodeID,
    scope?.itemType,
    scope?.remediationID,
  ].map((value) => encodeURIComponent(String(value ?? "")));
  return `${ANSWER_STORAGE_PREFIX}:${parts.join(":")}`;
}

/** @param {Storage | null} storage @param {Record<string, unknown>} scope */
export function readStoredAnswers(storage, scope) {
  if (!storage) {
    return new Map();
  }
  try {
    const decoded = JSON.parse(storage.getItem(answerStorageKey(scope)) || "{}");
    if (!decoded || Array.isArray(decoded) || typeof decoded !== "object") {
      return new Map();
    }
    return new Map(
      Object.entries(decoded).filter(
        ([problemKey, answer]) => problemKey && typeof answer === "string",
      ),
    );
  } catch {
    return new Map();
  }
}

/**
 * @param {Storage | null} storage
 * @param {Record<string, unknown>} scope
 * @param {string} problemKey
 * @param {string} answer
 */
export function writeStoredAnswer(storage, scope, problemKey, answer) {
  if (!storage || !problemKey) {
    return;
  }
  try {
    const answers = readStoredAnswers(storage, scope);
    if (answer) {
      answers.set(problemKey, answer);
    } else {
      answers.delete(problemKey);
    }
    storage.setItem(answerStorageKey(scope), JSON.stringify(Object.fromEntries(answers)));
  } catch {
    // Private browsing and full storage quotas must not make a lesson unusable.
  }
}

/** @param {Storage | null} storage @param {Record<string, unknown>} scope */
export function clearStoredAnswers(storage, scope) {
  if (!storage) {
    return;
  }
  try {
    storage.removeItem(answerStorageKey(scope));
  } catch {
    // See writeStoredAnswer: persistence is a progressive enhancement.
  }
}
