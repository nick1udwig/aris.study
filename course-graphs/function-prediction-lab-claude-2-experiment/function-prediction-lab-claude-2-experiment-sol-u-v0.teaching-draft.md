# Function Prediction Lab — teaching draft (frozen 2026-07-23)

## Controlled-experiment note

This is the Claude 2 skill arm of a controlled authoring experiment. The existing Function Explorer course was already familiar before this draft was written, so this draft does not claim an independent blind derivation. It deliberately preserves the same learner, mathematical scope, terminal performance, three configured rules, one-node shape, and assessment coverage. The experimental variable is the authoring skill and the resulting interaction grammar: learners predict an output before the graph reveals and explains the selected point.

Potentially suspicious matches with the first course are intentional controls:

- the rules \(f(x)=x\), \(f(x)=2x\), and \(f(x)=x^2\);
- the representative case \(f(-2)=-4\) for \(f(x)=2x\);
- the misconception that \((f(x),x)\) reverses coordinate order;
- the boundary case that \(-3\) and \(3\) share output \(9\) under \(x^2\);
- four acquisition tasks and two reserved review tasks covering equivalent capabilities.

Identifiers, wording, renderer behavior, and practice values should differ where doing so does not weaken the controlled comparison.

## Learner contract

- **Target learner:** An early algebra learner who has seen a coordinate plane and can evaluate simple expressions with signed integers.
- **Reason for learning:** Make function notation testable: choose an input, predict its output, and use a revealed graph point to check how input, rule, output, and coordinates fit together.
- **Available modalities and tools:** Tutor text, KaTeX, and a self-contained touch-, pointer-, keyboard-, and input/button-operable JavaScript prediction lab in a sandboxed iframe. No network or external library is required.
- **Assumed knowledge:** Signed-integer arithmetic; horizontal and vertical axes; ordered pairs; substitution into \(x\), \(2x\), and \(x^2\).
- **Scope:** One synthetic lesson on predicting and interpreting \((x,f(x))\). It does not teach domain/range notation, graph construction, slope, transformations, inverse functions, or composition.
- **Evidence corpus:** None, by design. The fake course exists to exercise arbitrary-JavaScript iframe multimedia and the new skill. The experiment brief is a product requirement, not instructional evidence.
- **Promise:** In one lesson, the learner will predict a displayed function's output at an integer input, check that prediction against the graph, and explain why the revealed point is \((x,f(x))\).

## Terminal performance and representative case

**Terminal performance:** Given a displayed function rule and integer input \(x\), predict \(f(x)\), check the prediction against a plotted point, report \((x,f(x))\), and distinguish changing the input from changing the rule.

**Representative case:** On \(f(x)=2x\), choose \(x=-2\), predict \(-4\), reveal \((-2,-4)\), and explain that the horizontal coordinate is the chosen input while the vertical coordinate is the rule's output.

## Node ladder (backward-chained)

```yaml
- capability: Predict and interpret a selected function point
  representative_task: Given a displayed rule and integer input, predict f(x), check it, and report (x, f(x)).
  why_now: Prediction turns a graph from an answer display into evidence the learner can use to test the meaning of function notation.
  error_models:
    - reverses coordinate order and reports (f(x), x)
    - changes the input to make a prediction correct instead of reevaluating the rule
    - assumes different inputs must have different outputs, rejecting the symmetry of x^2
  prerequisite_witnesses:
    - needs: signed-integer arithmetic (assumed)
      step: predicting the rule's output before reveal
    - needs: ordered-pair and coordinate-axis conventions (assumed)
      step: interpreting the revealed horizontal and vertical guides
  unlocks: Reading function tables and graphs as evidence, then comparing families of function rules.
```

There is one node and one minimum knowledge point. Prediction, evaluation, and point interpretation form one observable performance here: every meaningful case uses all three. The node is the course orientation and is therefore first and ungated.

## Orientation and lesson draft: Predict, reveal, explain

A **function** gives one output for each allowed input. We write the output as \(f(x)\). A point on its graph records input first and output second:

\[
(x,y)=(x,f(x)).
\]

Use the lab configured with \(f(x)=x\):

1. Choose \(x=3\).
2. Before revealing the point, predict \(f(3)\).
3. Check the prediction. The lab reveals \(f(3)=3\), guides from both axes, and \((3,3)\).
4. Choose \(x=-2\). The old result clears because a new input needs a new prediction.

The horizontal coordinate records the input you chose. The rule produces the vertical coordinate. If a prediction misses, keep the selected input fixed and reevaluate the rule; changing the input would answer a different question.

### Worked example 1: a steeper rule, \(f(x)=2x\)

Choose \(x=-2\) in the same lab renderer configured with \(f(x)=2x\). Predict \(-4\), then check:

\[
f(-2)=2(-2)=-4.
\]

The revealed point is \((-2,-4)\). A prediction of \(2\) would treat the coefficient or sign incorrectly; a point of \((-4,-2)\) would reverse output and input.

### Worked example 2: a nonlinear rule, \(f(x)=x^2\)

Choose \(x=-3\), predict \(9\), and check. Then choose \(x=3\), predict \(9\), and check again.

- \(f(-3)=(-3)^2=9\), giving \((-3,9)\).
- \(f(3)=3^2=9\), giving \((3,9)\).

Different inputs can share an output. That does not violate the function rule: each individual input still produces exactly one output.

## Interaction storyboard

### Learner action

Choose an integer input by touching/clicking the plot, using the range control, or using Arrow/Home/End on the plot. Enter a predicted output and activate **Check prediction**.

### Before action

The function curve, axes, selected input, and rule are visible. Output, calculation, guides, marker, and ordered pair are deliberately hidden behind question marks. The prediction field is empty.

### State change and feedback

Checking reveals the calculated output, substitution, guides, marker, and ordered pair without changing the selected input. Text feedback says whether the prediction matches and, when it misses, reports both the prediction and actual output. Selecting another input resets the revealed state.

### Intended inference

The rule—not the marker—determines the output. The revealed marker is evidence that the graph's horizontal input and vertical output encode the same evaluation as \(f(x)\).

### Named misconception or boundary

- coordinate reversal;
- sign/coefficient error under \(2x\);
- two inputs sharing one output under \(x^2\);
- changing the question's input after a missed prediction.

### Equivalent keyboard path

Tab to the plot and use Arrow/Home/End, or Tab to the native range input and use its keys. Tab to the numeric prediction field, type a value, then press Enter or activate the native button.

### 320–390px composition

One vertical flow: compact heading, three-cell readout, responsive plot, input slider, then prediction controls whose field and button stack when necessary. Every interactive control is at least 44 CSS pixels tall; no horizontal scrolling or hover-only state is allowed.

### Static/text alternative

Each configured instance has a generated SVG showing its initial input, completed substitution, guides, and marked point. The surrounding exposition and examples supply the same calculations, so a learner can complete the lesson without scripts.

### Evidence consumed later

The acquisition problems require fresh evaluation and coordinate-order reasoning; reserved review changes representation to a pre-marked point and uses a fresh rule.

## Renderer/configuration plan

Create one `functionPredictionLabHTML` renderer and one `functionPredictionLabFallbackSVG` renderer. Instantiate both from validated configuration:

- authored evaluator and formatter functions;
- rule/formula labels;
- integer domain, graph range, ticks, and initial input;
- prompt and accessible label;
- curve and marker colors.

The three configurations are \(x\), \(2x\), and \(x^2\). The action semantics must remain identical across all instances. Metadata records renderer/version, evaluator source, arguments, `predict-then-reveal`, resize protocol, mobile readiness, expansion support, and network independence.

The child reports its intrinsic document height after initial render, input changes, prediction feedback changes, and viewport-width changes using `aris-study:interactive-resize@1`. The learner host owns expansion and preserves the existing iframe state.

## Practice sketches

### Acquisition

1. **Predict and report:** For \(f(x)=4x\) at \(x=-2\), predict the output and write the point.
2. **Repair coordinate order:** For \(f(x)=x-3\) at \(x=5\), decide whether \((2,5)\) or \((5,2)\) is correct and explain.
3. **Interpret a checked result:** A lab reveals \(g(-4)=4\). State the point and identify the input coordinate.
4. **Compare a shared output:** For \(h(x)=x^2\), compare \(x=-5\) and \(x=5\).

### Reserved for delayed review

5. **Changed representation:** A graph marker is at \((6,-1)\). State input, output, and \(f(6)\).
6. **Fresh rule and misconception:** For \(p(x)=3-x\) at \(x=7\), calculate the point and repair the reversed proposal \((-4,7)\).

## Representation ledger

| Taught relationship | Representation | Learner action | Alternative |
| --- | --- | --- | --- |
| A selected input and rule determine \(f(x)\) before a graph reveals it | Reusable predict-then-reveal function lab | Choose \(x\), enter a prediction, check, and compare | Worked substitution and a generated static SVG show the completed state. |
| A graph point is ordered \((x,f(x))\) | Labeled axes, dashed guides, marked point, and text readout | Trace horizontal input to marker and vertical output after reveal | Exposition states \((x,y)=(x,f(x))\); fallback repeats labels and values. |
| Opposite inputs share an output for \(x^2\) | Same lab configured with the square evaluator | Predict and reveal at \(-3\), then at \(3\) | Worked example gives both calculations and points. |

## Grounding status

No instructional corpus exists for this synthetic experiment. All mathematical claims remain `uncited`; neither the user brief, the first experiment course, this teaching draft, nor the authoring skill is an evidence source. Production acceptance is rejected until an algebra source supports the function definition, graph-coordinate convention, and many-to-one boundary.

## Change log

- **2026-07-23 — frozen baseline:** Controlled scope and three rules retained; predict-then-reveal interaction, mobile composition, resize handshake, accessibility path, and fallback acceptance criteria added under the Agent-First Course Graph Builder (Claude 2) skill.
