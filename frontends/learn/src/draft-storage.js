const DRAFT_STORAGE_PREFIX = "aris.study.drafts.v1";

/** @param {Record<string, unknown>} scope */
export function draftStorageKey(scope) {
  const parts = [
    scope?.learnerID,
    scope?.surface,
    scope?.context,
    scope?.attemptID,
    scope?.stageID,
  ].map((value) => encodeURIComponent(String(value ?? "")));
  return `${DRAFT_STORAGE_PREFIX}:${parts.join(":")}`;
}

/** @param {Storage | null} storage @param {Record<string, unknown>} scope */
export function readStoredDraft(storage, scope) {
  if (!storage) return null;
  try {
    const decoded = JSON.parse(storage.getItem(draftStorageKey(scope)) || "null");
    if (!decoded || Array.isArray(decoded) || typeof decoded !== "object") return null;
    return decoded;
  } catch {
    return null;
  }
}

/** @param {Storage | null} storage @param {Record<string, unknown>} scope @param {Record<string, unknown>} draft */
export function writeStoredDraft(storage, scope, draft) {
  if (!storage || !draft || Array.isArray(draft) || typeof draft !== "object") return;
  try {
    storage.setItem(draftStorageKey(scope), JSON.stringify(draft));
  } catch {
    // Private browsing and full quotas must not make a writing surface unusable.
  }
}

/** @param {Storage | null} storage @param {Record<string, unknown>} scope */
export function clearStoredDraft(storage, scope) {
  if (!storage) return;
  try {
    storage.removeItem(draftStorageKey(scope));
  } catch {
    // Persistence is a progressive enhancement.
  }
}
