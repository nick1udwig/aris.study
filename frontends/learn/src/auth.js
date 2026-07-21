import { sha256 } from "@noble/hashes/sha2.js";

export async function hashPasswordForLogin(password, cryptoImplementation = globalThis.crypto) {
  const bytes = new TextEncoder().encode(String(password));
  // SubtleCrypto is secure-context-only. The audited JS fallback keeps the
  // required client prehash available for HTTP LAN development; deployments
  // still require HTTPS.
  const digest = cryptoImplementation?.subtle
    ? new Uint8Array(await cryptoImplementation.subtle.digest("SHA-256", bytes))
    : sha256(bytes);
  return [...digest]
    .map((value) => value.toString(16).padStart(2, "0"))
    .join("");
}
