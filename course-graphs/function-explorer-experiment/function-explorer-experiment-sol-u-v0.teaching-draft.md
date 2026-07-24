# Function Explorer — teaching draft (frozen 2026-07-23)

## Learner contract

- **Target learner:** An early algebra learner who has seen a coordinate plane and can evaluate simple expressions with signed integers.
- **Reason for learning:** Turn function notation and graphs into something concrete: choose an input, see the corresponding output, and connect both values to one point.
- **Available modalities and tools:** Tutor text, KaTeX, and a touch-, pointer-, and keyboard-operable JavaScript function plot running in a sandboxed iframe. No network access or external library is required.
- **Assumed knowledge:** Signed-integer arithmetic; horizontal and vertical coordinate axes; ordered pairs; substitution into the rules \(x\), \(2x\), and \(x^2\).
- **Scope:** One synthetic lesson on interpreting \((x,f(x))\) as an input-output pair and a point on a graph. It does not teach domain/range notation, graphing procedures, slope, transformations, inverse functions, or function composition.
- **Evidence corpus:** None, by design. This is a fake course built only to exercise arbitrary-JavaScript iframe multimedia. The user's experiment brief determines the examples and interaction behavior, but it is not instructional evidence for the mathematical claims.
- **Promise:** In one lesson, the learner will be able to choose an input for a displayed function and explain why the marked graph point has coordinates \((x,f(x))\).

## Terminal performance and representative case

**Terminal performance:** Given a function rule, an interactive graph, and a selected integer input \(x\), state the output \(f(x)\), report the marked point \((x,f(x))\), and distinguish changing the input from changing the function rule.

**Representative case:** On \(f(x)=2x\), select \(x=-2\), see the marker at \((-2,-4)\), and explain that \(-2\) is the chosen input while \(-4=f(-2)\) is the rule's output.

## Node ladder (backward-chained)

```yaml
- capability: Interpret a selected function value as the graph point (x, f(x))
  representative_task: Given a displayed rule and selected integer x, state f(x) and the marked ordered pair.
  why_now: Function notation can feel like several disconnected symbols; manipulating one point makes input, output, rule, and graph agree in one place.
  error_models:
    - reverses the coordinate order and reports (f(x), x)
    - treats the displayed rule as another coordinate rather than the process that produces y
    - assumes two different inputs may not share an output, so rejects x^2 when x and -x land at the same height
  prerequisite_witnesses:
    - needs: signed-integer arithmetic (assumed)
      step: evaluating the displayed rule at the selected input
    - needs: coordinate-plane and ordered-pair conventions (assumed)
      step: placing input on the horizontal axis and output on the vertical axis
  unlocks: Reading tables and graphs as representations of a function and, later, comparing how function rules change a graph.
```

There is one node and one minimum knowledge point. Splitting input evaluation from point interpretation would create two lessons that this experiment cannot independently exercise: every planned task necessarily evaluates a rule and reports the corresponding point. The node is also the course orientation, so it is first and ungated.

## Orientation and lesson draft: One input, one point

Move the input and watch four things stay synchronized: the selected \(x\)-value, the rule, the output \(f(x)\), and the point on the graph.

A **function** gives one output for each allowed input. We write the output as \(f(x)\). On a function graph, the input goes first along the horizontal axis and the output goes second along the vertical axis, so the selected point is

\[
(x,y)=(x,f(x)).
\]

Use the first explorer with \(f(x)=x\). Select \(x=3\). The rule returns \(f(3)=3\), so the marker belongs at \((3,3)\). Select \(x=-2\); now \(f(-2)=-2\), and the marker moves to \((-2,-2)\). The tempting mistake is to read the marker's height first. Keep the order attached to the axes: horizontal input first, vertical output second.

### Worked example 1: the rule \(f(x)=2x\)

Use the same explorer configured with a new rule, \(f(x)=2x\), and select \(x=-2\).

1. The selected input is \(x=-2\).
2. The rule produces \(f(-2)=2(-2)=-4\).
3. The graph marker is therefore \((-2,-4)\).

Changing the rule changed the output associated with \(-2\); it did not change which coordinate is the input.

### Worked example 2: the rule \(f(x)=x^2\)

Use the explorer configured with \(f(x)=x^2\). Select \(x=-3\), then \(x=3\).

- At \(x=-3\), \(f(-3)=(-3)^2=9\), so the point is \((-3,9)\).
- At \(x=3\), \(f(3)=3^2=9\), so the point is \((3,9)\).

Two different inputs can share an output. This is still a function because each selected input produces one output.

## Practice sketches

All prompts must remain understandable when shown without this lesson. Final authoring will include at least four acquisition cases and two undisclosed review cases.

### Acquisition

1. **Calculate and report:** For \(f(x)=3x\) at \(x=-2\), calculate \(f(-2)\) and write the ordered pair.
2. **Diagnose reversed coordinates:** For \(f(x)=x+4\) at \(x=-1\), decide whether \((3,-1)\) or \((-1,3)\) matches the input-output order and justify the choice.
3. **Translate from a readout:** An explorer reports input \(x=4\) and output \(f(x)=-4\) for \(f(x)=-x\). State the plotted point and identify which coordinate records the input.
4. **Use a shared output correctly:** For \(f(x)=x^2\), compare the points selected by \(x=-4\) and \(x=4\), stating both points and what is shared.

### Reserved for delayed review

5. **Changed representation:** A graph marker is at \((-3,7)\). State the selected input and output, then write the corresponding statement \(f(\_\_)=\_\_\).
6. **Fresh rule and misconception:** For \(g(x)=2-x\) at \(x=5\), calculate the output and explain why \((-3,5)\) reverses the correct point.

## Representation ledger

| Taught relationship | Representation | Learner action | Alternative |
| --- | --- | --- | --- |
| A selected input \(x\) determines an output \(f(x)\) and graph point \((x,f(x))\) | One reusable self-contained function-explorer renderer instantiated with different rule/configuration arguments | Tap or click the plot, drag/use the range control, or use arrow keys; inspect the synchronized input, output, substitution, guides, and marker | Each instance includes a text readout and a non-script fallback that states the rule and explains how to calculate a point. |
| Coordinate order is horizontal input, then vertical output | Labeled axes, dashed guides, marker, and ordered-pair readout | Trace from the selected x-axis position to the marker and across to its output height | Exposition explicitly states \((x,y)=(x,f(x))\). |
| Different inputs can share one output for \(x^2\) | The same renderer with symmetric domain and the \(x^2\) evaluator | Compare selections at \(-3\) and \(3\) | Worked text supplies both calculations and points. |

The renderer should be parameterized rather than copied: rule label, evaluator function, domain, step, initial input, colors, explanatory prompt, and accessible label are configuration inputs. Three media values will call the same renderer with \(x\), \(2x\), and \(x^2\).

## Grounding status

The skill's grounding phase cannot produce honest citation verdicts because the experiment intentionally supplies no instructional corpus. Mathematical claims are therefore `uncited`, not laundered through the user brief or this draft. The implementation may include a protocol-shaped source map that records this exception, but it must not label these claims `cited`.

## Change log

- **2026-07-23 — final protocol labels only:** The final node title is “The Selected Function Point” and the knowledge-point/capability title is “Interpret the selected function point.” This removes a false multi-target warning from the atomic-title audit without changing the capability, node count, lesson order, examples, or edge set.
