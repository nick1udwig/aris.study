# Interactive Experience Authoring

Use this reference whenever manipulation can make a relationship easier to learn. The goal is not to maximize widgets. The goal is to let the learner take a consequential action, inspect the result, and connect that result to the capability being assessed.

## Contents

- [Choose interaction for the right reason](#choose-interaction-for-the-right-reason)
- [Storyboard before coding](#storyboard-before-coding)
- [Separate renderer from configuration](#separate-renderer-from-configuration)
- [Honor the sandbox](#honor-the-sandbox)
- [Implement intrinsic iframe sizing](#implement-intrinsic-iframe-sizing)
- [Design for expansion](#design-for-expansion)
- [Start with mobile](#start-with-mobile)
- [Make every state accessible](#make-every-state-accessible)
- [Provide a complete fallback](#provide-a-complete-fallback)
- [Verify the experience](#verify-the-experience)

## Choose interaction for the right reason

Prefer a self-contained interactive when the learner benefits from repeatedly changing one thing and seeing what follows:

- vary an input and inspect a quantitative or geometric consequence;
- construct, sort, connect, or rearrange parts under constraints;
- test a prediction against a model;
- compare states, representations, cases, or boundary conditions;
- trace data, control, causality, or a transformation through stages;
- diagnose a mismatch and try a repair.

Keep a plot, diagram, table, code block, KaTeX, or prose when the learner only needs to inspect one fixed state, when interaction adds no decision, or when the static representation is clearer and faster. Record that decision in the representation ledger.

An interaction is instructional only when the lesson tells the learner what to manipulate or inspect and at least one example or problem uses the resulting evidence.

## Storyboard before coding

Record:

1. the learner action;
2. the visible state before the action;
3. the state change and immediate feedback;
4. the inference the learner should make;
5. the named misconception or boundary the interaction exposes;
6. the equivalent keyboard path;
7. the 320–390px composition;
8. the static/text alternative;
9. the example or problem that consumes the evidence.

Keep the first useful action obvious. Avoid welcome screens, hidden gestures, tool palettes, and configuration panels that delay the taught relationship.

## Separate renderer from configuration

Write one tested renderer for one interaction grammar, then instantiate it with explicit configuration. Configuration may supply:

- rule or evaluator;
- domain, range, step, and initial state;
- labels, units, prompts, and accessible name;
- colors that remain redundant with shape or text;
- data or cases;
- feature flags that do not fork the core interaction.

Keep evaluator and formatter functions as authored code, not strings evaluated from learner or network input. Validate every configuration before generating files. Record renderer name, renderer version, generator, arguments, and interaction modes in media metadata.

Reuse is semantic, not merely visual: the same input action must mean the same thing across instances. If two cases need different mental models or controls, use separate renderers.

## Honor the sandbox

Interactive media runs as self-contained HTML in an iframe with scripts allowed, no network, and an opaque sandbox origin.

- Include all CSS, JavaScript, data, fonts fallbacks, and labels in the file.
- Do not fetch, import, navigate, open popups, use storage as a requirement, or depend on CDN assets.
- Do not request `allow-same-origin` or parent DOM access.
- The host sandbox permits scripts but not form submission. For local answer controls, use native inputs plus a `type="button"` control with explicit click and Enter-key handlers. Do not request `allow-forms` merely to make a self-contained widget's submit event work.
- Communicate only through the documented `postMessage` resize protocol.
- Expect the parent to validate `event.source`; the child cannot authenticate itself with an origin because its sandbox origin is opaque.
- Keep the experience useful if the host ignores resize messages: responsive layout and the host's expand control remain the recovery path.

## Implement intrinsic iframe sizing

The host cannot inspect a sandboxed child document. The child must report its natural content height so the parent page scrolls instead of the iframe growing an internal scrollbar.

Send this exact message:

```js
window.parent.postMessage({
  type: "aris-study:interactive-resize",
  version: 1,
  height: Math.ceil(Math.max(
    document.documentElement.scrollHeight,
    document.body.scrollHeight,
  )),
}, "*");
```

Report after initial rendering, when content changes, and when the viewport width changes. Coalesce reports with `requestAnimationFrame`, but also keep one independent timer fallback: animation frames may be delayed for a lazy or sandboxed child before browser painting begins. Do not reset that fallback timer on every observer callback or a busy observer can starve the first message. Use `ResizeObserver` when available:

```js
let resizeFrame = 0;
let resizeTimer = 0;

function sendFrameHeight() {
  cancelAnimationFrame(resizeFrame);
  clearTimeout(resizeTimer);
  resizeFrame = 0;
  resizeTimer = 0;
  const height = Math.ceil(Math.max(
    document.documentElement.scrollHeight,
    document.body.scrollHeight,
  ));
  window.parent.postMessage({
    type: "aris-study:interactive-resize",
    version: 1,
    height,
  }, "*");
}

function reportFrameHeight() {
  cancelAnimationFrame(resizeFrame);
  resizeFrame = requestAnimationFrame(sendFrameHeight);
  if (!resizeTimer) {
    resizeTimer = setTimeout(sendFrameHeight, 80);
  }
}

if ("ResizeObserver" in window) {
  const observer = new ResizeObserver(reportFrameHeight);
  observer.observe(document.documentElement);
  observer.observe(document.body);
}
window.addEventListener("resize", reportFrameHeight);
reportFrameHeight();
```

Do not make document height a function of iframe height with `min-height: 100vh`; that can create a resize feedback loop. Size the content naturally. The parent clamps hostile or accidental values and should apply the reported height exactly, without adding padding: `documentElement.scrollHeight` is never smaller than the iframe viewport, so repeatedly adding even a pixel can ratchet the frame toward its maximum height.

Declare:

```json
{
  "preferred_height": 560,
  "resize_protocol": "aris-study:interactive-resize@1",
  "mobile_ready": true,
  "expandable": true
}
```

`preferred_height` is only the no-message initial height. It does not replace the handshake.

## Design for expansion

The learner frontend owns the expand button and turns the existing iframe shell into a dynamic-viewport overlay. Do not implement a second in-widget fullscreen system or try to escape the sandbox.

Design the child so the same document works in both modes:

- use width-driven responsive layout;
- allow useful whitespace when expansion gives more height;
- avoid fixed page heights;
- keep the primary control reachable near the top;
- allow internal vertical scrolling in expanded mode only when the experience genuinely cannot fit the screen;
- never make horizontal scrolling part of ordinary operation.

The host control and Escape close the expanded view. The child retains its state because the existing iframe is expanded instead of replaced.

## Start with mobile

Design at 320, 360, and 390 CSS-pixel device widths before widening. Also test the iframe's actual `window.innerWidth`: host gutters and media padding make it narrower than the nominal device viewport, especially at 320px.

- Include `<meta name="viewport" content="width=device-width, initial-scale=1">`.
- Use `box-sizing: border-box` and flexible tracks such as `minmax(0, 1fr)`.
- Avoid a positive fixed `min-width` on `html`, `body`, or the widget shell. A seemingly safe 260px floor can still overflow inside a 320px host page after its gutters are applied.
- Prevent horizontal overflow; wrap labels and readouts.
- Give buttons and discrete controls at least a 44×44 CSS-pixel target. Give range inputs at least 44px block size.
- Do not rely on hover. Pair touch/pointer behavior with keyboard operation.
- Use `100dvh` only for an intentionally viewport-filling expanded composition, never for the natural embedded document height.
- Compact secondary prose before shrinking labels or touch targets.
- Test orientation changes and resize again after width changes.

## Make every state accessible

- Give the interactive one concise accessible name that states its rule and available action.
- Expose selected values and consequences in text, not only by position or color.
- Use native buttons, inputs, and outputs where possible.
- Make custom plots or canvases focusable and implement documented arrow/Home/End behavior when it maps naturally.
- Announce meaningful state with a restrained `aria-live` output; do not announce every pointer pixel.
- Preserve visible focus.
- Make color redundant with labels, line style, shape, or position.
- Respect `prefers-reduced-motion`.
- Keep DOM order aligned with visual and interaction order.

## Provide a complete fallback

Attach a static image fallback with meaningful alternative text. It must show the same labels, units, initial state, and relationship, not merely a screenshot-shaped placeholder. Pair it with worked text that lets a learner complete the lesson when scripts or interaction are unavailable.

Do not attach the fallback to an assessment if it reveals the answer. A problem may use a purpose-built static case instead.

## Verify the experience

Inspect the generated HTML itself and test it through the real learner frontend.

At desktop and at 320, 360, and 390px widths, verify:

- `document.documentElement.scrollWidth <= window.innerWidth + 1`;
- after the resize handshake, `document.documentElement.scrollHeight <= window.innerHeight + 1` in the collapsed iframe;
- the expand control fills the dynamic viewport, retains iframe state, and closes by control and Escape;
- no control or label is clipped;
- touch-equivalent pointer input, range/input controls, and the full keyboard path all reach the same meaningful states;
- live text, accessible names, focus, and reduced-motion behavior work;
- the static fallback is reachable and accurate;
- the file makes no network request;
- every configured renderer instance behaves correctly.

Automate the core path in Playwright. Include at least one narrow-viewport expansion assertion and one no-scroll assertion. Treat an unexpected iframe scrollbar, clipped control, unreachable state, or mismatched fallback as a correctness failure.
