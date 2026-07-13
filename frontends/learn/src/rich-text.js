import DOMPurify from "dompurify";
import { marked } from "marked";
import markedKatex from "marked-katex-extension";

marked.use(markedKatex({
  throwOnError: false,
  strict: "ignore",
  trust: false,
}));
marked.setOptions({
  async: false,
  breaks: false,
  gfm: true,
});

/**
 * Render learner- or model-provided Markdown with $...$ and $$...$$ TeX.
 * DOMPurify is deliberately the final step because tutor output is untrusted.
 *
 * @param {unknown} value
 * @returns {string}
 */
export function renderRichText(value) {
  const source = String(value ?? "").trim();
  if (!source) {
    return "";
  }
  return sanitize(marked.parse(source));
}

/** @param {unknown} value @returns {string} */
export function renderInlineRichText(value) {
  const source = String(value ?? "").trim();
  if (!source) {
    return "";
  }
  return sanitize(marked.parseInline(source));
}

/** @param {string | Promise<string>} html */
function sanitize(html) {
  if (typeof html !== "string") {
    throw new TypeError("Rich-text rendering unexpectedly became asynchronous");
  }
  return DOMPurify.sanitize(html, {
    FORBID_TAGS: ["form", "iframe", "object", "script", "style", "template"],
  });
}
