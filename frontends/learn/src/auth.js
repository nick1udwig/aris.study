export async function hashPasswordForLogin(password, cryptoImplementation = globalThis.crypto) {
  if (!cryptoImplementation?.subtle) {
    throw new Error("Secure password hashing is unavailable in this browser.");
  }
  const bytes = new TextEncoder().encode(String(password));
  const digest = await cryptoImplementation.subtle.digest("SHA-256", bytes);
  return [...new Uint8Array(digest)]
    .map((value) => value.toString(16).padStart(2, "0"))
    .join("");
}
