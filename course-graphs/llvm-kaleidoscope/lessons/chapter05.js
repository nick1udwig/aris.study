'use strict';

const { mc, written, prerequisite, source } = require('./helpers');

module.exports = [
  {
    id: 'llvm-kaleidoscope-extension-slice',
    title: 'Language Extension Slice',
    summary: 'Propagate one new expression construct through lexical recognition, AST storage, parser entry, and LLVM emission.',
    knowledgePointTitle: 'End-to-end construct propagation',
    exposition: 'A new Kaleidoscope expression is usable only when every frontend contract recognizes it. Reserved words need token codes and lexer matches; behavior-bearing parts need an AST node; a grammar routine must consume the syntax and be reachable from expression dispatch; the AST needs codegen that produces the promised double value and valid control flow. Extending only one layer creates a locally plausible but unreachable or ungeneratable feature. Chapters 5 and 7 repeatedly apply this vertical-slice method.',
    examples: [
      'Adding token `tok_if` without a `ParsePrimary` case makes `if` lex correctly yet still fail as an expression start; the feature stops at the parser boundary.',
      'Adding a `ForExprAST` and parser but no `codegen()` implementation lets source build a tree, then fails when a function body asks that node for an LLVM value.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-primary-dispatch', 'A new expression-leading keyword must be connected to the existing primary-expression entry point.'),
      prerequisite('llvm-kaleidoscope-codegen-state', 'A completed extension must lower its new AST node through the existing context, builder, module, and symbol-table contracts.'),
    ],
    tags: ['llvm', 'language-design', 'frontend'],
    sources: [
      source(
        'LangImpl05.rst lines 21-28 plus lines 60-168 and 456-585, incremental language growth',
        'Control-flow constructs are added by coordinating lexer tokens, AST representation, parser grammar/dispatch, and LLVM code emission.',
        'Audit a proposed language feature across every required frontend layer.',
        'synthesis',
      ),
    ],
    problems: [
      mc(
        'localize',
        'A new keyword `unless` appears as `tok_unless` in a token dump. An `UnlessExprAST` class exists, but parsing reports “unknown token when expecting an expression.” Which integration point is most likely missing?',
        [
          ['A', 'A `ParsePrimary` case that calls the new grammar routine'],
          ['B', 'A target data layout'],
          ['C', 'A host dynamic symbol export'],
          ['D', 'A numeric constant uniquing table'],
        ],
        'A',
        'Lexing and AST declaration already succeeded; the error comes from expression dispatch not reaching the parser.',
      ),
      written(
        'audit',
        'A patch adds syntax `repeat count in body`. List the four implementation contracts that must be checked before calling the feature complete.',
        'The response must cover lexical tokens/keywords, an AST representation of count and body, grammar parsing plus expression dispatch, and codegen producing valid LLVM control flow and a double result.',
        'Check lexer recognition; a `RepeatExprAST` that owns count and body; a consuming parser reachable from primary dispatch; and `codegen()` that emits valid blocks/branches and returns the construct\'s defined double value.',
      ),
      written(
        'diagnose',
        'Source `choose a then b else c` parses and prints a correct AST, but function codegen returns null only when that node is reached. Narrow the defect and state one piece of evidence already established.',
        'The answer must locate the failure at AST codegen or its LLVM dependencies, while recognizing lexer/parser/AST construction are already evidenced by the correct tree.',
        'The front half is working: tokens were recognized and the grammar built the expected node. Inspect `ChooseExprAST::codegen()` and its block/value construction; the failure is not primary dispatch.',
      ),
      written(
        'boundary',
        'A feature reuses punctuation `?` that the lexer already returns by ASCII value. Must the lexer gain a new enum token solely because the parser now assigns it syntax? Explain.',
        'The answer must say not necessarily: single-character punctuation can retain its ASCII token if that is unambiguous. Lexer changes are needed only when recognition/payload differs, while parser/AST/codegen still need integration.',
        'No dedicated enum is required just for one-character `?`; the existing ASCII token can drive the grammar. The extension still needs its parser path, AST semantics, and codegen.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-if-semantics',
    title: 'Conditional Expression Semantics',
    summary: 'Evaluate one branch from a numeric condition and return that branch value as the expression result.',
    knowledgePointTitle: 'Value-producing conditional choice',
    exposition: 'Kaleidoscope has expressions rather than a separate statement category, so `if condition then A else B` must produce a double. The condition is false when equal to 0.0 and true for ordinary nonzero values under the stated language rule. Only the selected branch expression is evaluated; its value becomes the result. This selective evaluation matters because calls can have side effects and because evaluating both recursive branches can change termination or cost.',
    examples: [
      '`if 0 then putchard(65) else 7` does not call `putchard`; it evaluates and returns 7.0 from the else branch.',
      '`if x<3 then 1 else fib(x-1)+fib(x-2)` returns 1.0 for a true condition and otherwise evaluates the recursive sum; the unchosen path contributes no value or side effect.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-value-model', 'The conditional contract relies on every condition and branch being a double-valued expression.'),
    ],
    tags: ['llvm', 'kaleidoscope', 'conditionals'],
    sources: [
      source(
        'LangImpl05.rst lines 30-55, conditional expression contract',
        'A conditional is a value-producing expression: 0.0 selects else, ordinary nonzero selects then, and only the selected branch is evaluated.',
        'Predict value and side effects for a fresh conditional expression.',
      ),
    ],
    problems: [
      mc(
        'predict',
        'Assume `mark(v)` records its argument and returns it. What happens for `if 0 then mark(4) else mark(9)`?',
        [
          ['A', 'Both 4 and 9 are recorded, then 9 is returned.'],
          ['B', 'Only 4 is recorded and returned.'],
          ['C', 'Only 9 is recorded and 9.0 is returned.'],
          ['D', 'Neither branch runs because 0 is not a boolean type.'],
        ],
        'C',
        'Zero selects exactly the else expression. The language uses numeric conditions and does not eagerly evaluate both branches.',
      ),
      written(
        'trace',
        'Evaluate `if 2.5 then 8-3 else 100` under the stated truth rule. Name the branch evaluated and the resulting value.',
        'The response must treat 2.5 as true, evaluate only `8-3`, and return 5.0.',
        '2.5 is nonzero, so the then branch runs. `8-3` yields 5.0; the else constant is not evaluated.',
      ),
      written(
        'diagnose',
        'An implementation evaluates both branch calls before selecting one result. Give a concrete behavioral defect for `if 1 then printd(1) else printd(2)`.',
        'The answer must say the eager implementation prints both values, while correct semantics call only `printd(1)`. It must tie the defect to branch side effects, not only performance.',
        'Eager evaluation prints 1 and 2. Correct conditional control evaluates only the true branch, so the only output is 1 and that call\'s result is returned.',
      ),
      written(
        'boundary',
        'A branch expression returns 42.0. Should the complete conditional always normalize its result to 0.0 or 1.0? Distinguish condition conversion from branch value selection.',
        'The answer must say no: only the condition is converted to a boolean decision. The selected branch\'s full double value, such as 42.0, is the conditional result.',
        'No. Truth conversion chooses a path; it does not replace the branch result. If the selected expression returns 42.0, the whole conditional returns 42.0.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-if-front-end',
    title: 'Conditional Frontend Extension',
    summary: 'Recognize conditional keywords and construct one three-child expression node from the complete grammar.',
    knowledgePointTitle: 'Conditional syntax propagation',
    exposition: 'The frontend reserves `if`, `then`, and `else` as `tok_if`, `tok_then`, and `tok_else`. `IfExprAST` owns condition, then-value, and else-value expressions. `ParseIfExpr` consumes `if`, parses a condition, requires `then`, parses its expression, requires `else`, parses the final expression, and returns the node; any missing piece propagates null. Adding `tok_if` to primary dispatch makes the construct usable wherever a primary expression can begin.',
    examples: [
      '`if x then y else z` produces `IfExprAST(Variable("x"), Variable("y"), Variable("z"))` with the token after `z` left current.',
      '`if x y else z` parses the condition `x` but finds identifier `y` where `then` is required, so it reports `expected then` rather than interpreting adjacency as a branch.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-extension-slice', 'The conditional patch applies the general requirement to connect lexer, AST, grammar, dispatch, and later codegen.'),
      prerequisite('llvm-kaleidoscope-if-semantics', 'The node fields and grammar positions must reflect the condition and two selectively evaluated result expressions.'),
    ],
    tags: ['llvm', 'lexer', 'parser', 'ast', 'conditionals'],
    sources: [
      source(
        'LangImpl05.rst lines 60-168, conditional lexer AST and parser extensions',
        'Three reserved tokens, a three-expression AST node, a delimiter-checking parser routine, and primary dispatch implement conditional syntax.',
        'Trace or repair a conditional from tokens through its AST result.',
      ),
    ],
    problems: [
      mc(
        'localize',
        'Tokenization yields `tok_if`, the parser enters `ParsePrimary`, and the default error fires immediately. Which edit is missing?',
        [
          ['A', 'Add `case tok_if: return ParseIfExpr();` to primary dispatch.'],
          ['B', 'Add `if` to the binary precedence map.'],
          ['C', 'Rename `IfExprAST` to `BinaryExprAST`.'],
          ['D', 'Convert the condition to `i1` in the lexer.'],
        ],
        'A',
        'The token already exists; primary dispatch must route that token to the grammar routine.',
      ),
      written(
        'trace',
        'Give the AST outline for `if a<1 then f(a) else 0`, naming all three direct children of the conditional node.',
        'The response must make condition `Binary(<,a,1)`, then child `Call(f,[a])`, and else child `Number(0)` in that order.',
        '`IfExprAST(Cond=BinaryExprAST(\'<\', Variable("a"), Number(1)), Then=CallExprAST("f", [Variable("a")]), Else=NumberExprAST(0))`.',
      ),
      written(
        'diagnose',
        'A parser accepts `if x then 1` at end-of-file and creates an if node with a null else child. State the correct failure point and why a partial node is unsafe.',
        'The answer must require `tok_else` after the then expression and a successfully parsed else expression; otherwise return null. It should note codegen cannot implement the promised two-way value without the child.',
        'After parsing 1, EOF is not `tok_else`, so report `expected else` and return null. A missing else violates both grammar and the value-producing two-branch contract.',
      ),
      written(
        'boundary',
        'The identifier spelling is `ifelse`. Should the lexer split it into `tok_if` and `tok_else` for this grammar? Explain.',
        'The answer must say no because identifier scanning captures the maximal alphanumeric run and keyword matches are exact; it remains one identifier.',
        '`ifelse` is one `tok_identifier` with that payload. Only exact runs `if` and `else` receive the reserved token codes.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-if-cfg-phi',
    title: 'Conditional CFG Merge',
    summary: 'Read the branch graph and choose the conditional result with predecessor-keyed PHI inputs.',
    knowledgePointTitle: 'Predecessor-keyed result merge',
    exposition: 'Conditional IR compares the double condition with 0.0 to obtain an `i1`, then branches from the entry block to separate `then` or `else` blocks. Both selected paths branch to `ifcont`. A PHI in `ifcont` has one `[value, predecessor block]` pair for each incoming edge; it chooses the value corresponding to the block that actually transferred control. The PHI represents a value implicit in AST control structure, so the frontend can construct it directly without a general mutable-variable SSA algorithm.',
    examples: [
      'If entry branches to `then`, `%tv` is computed there, and `then` branches to merge, `phi double [%tv,%then], [%ev,%else]` yields `%tv`.',
      'Swapping the value labels while keeping predecessor names would return the else value after the then path, even though the CFG edges themselves remain valid.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-ssa-values', 'A PHI defines one new immutable SSA result rather than reassigning a prior value.'),
      prerequisite('llvm-kaleidoscope-if-semantics', 'The CFG and PHI must implement exactly one selected branch whose value becomes the conditional result.'),
    ],
    tags: ['llvm', 'ir', 'cfg', 'phi'],
    sources: [
      source(
        'LangImpl05.rst lines 170-277, conditional LLVM IR and PHI motivation',
        'Conditional IR branches to then/else blocks and rejoins at a PHI whose incoming value is selected by predecessor control flow; structural PHIs can be emitted directly.',
        'Trace a conditional CFG and verify every PHI value/predecessor pairing.',
      ),
    ],
    problems: [
      mc(
        'trace',
        'Control reaches `ifcont` from block `%else`, where `%e = call @fallback()` was computed. Which PHI input is selected?',
        [
          ['A', 'Whichever value was computed first in source order'],
          ['B', 'The input paired with `%else`, such as `[%e, %else]`'],
          ['C', 'Always the first listed PHI input'],
          ['D', 'Both values are averaged because the language uses doubles'],
        ],
        'B',
        'A PHI selects by incoming predecessor edge, not list order or evaluation timing.',
      ),
      written(
        'construct',
        'Sketch the four-block CFG for `if x then foo() else bar()`, including terminators and the merge result. Expression instructions may be abbreviated.',
        'The response must include condition/conditional branch, then block calling foo and branching to merge, else block calling bar and branching to merge, and merge PHI pairing each call result with its block.',
        '`entry: %c=fcmp one %x,0; br %c, then, else`; `then: %t=call @foo; br ifcont`; `else: %e=call @bar; br ifcont`; `ifcont: %r=phi [%t,then],[%e,else]`.',
      ),
      written(
        'diagnose',
        'The merge block has two predecessors but its PHI contains only `[%thenValue, %then]`. Explain the missing invariant and result hazard.',
        'The answer must require one incoming pair per predecessor and add the else value paired with the actual else predecessor. Otherwise the PHI is structurally invalid/incomplete for the else edge.',
        'Since `%else` can branch to the merge, the PHI needs `[%elseValue, %else]` as well. Every incoming CFG edge must have a value mapping.',
      ),
      written(
        'boundary',
        'Why does generating this PHI not imply the frontend has implemented a general SSA-construction algorithm for arbitrary source assignments?',
        'The answer must say the AST itself identifies the two branch values and merge predecessors, so this local structural merge is explicit. Mutable variables can require PHIs at many dominance frontiers not directly represented by one AST node.',
        'The if node supplies a known merge and exactly two incoming expression values, so codegen can create that PHI locally. General assignment SSA requires dataflow placement beyond one syntax node.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-if-codegen-blocks',
    title: 'Conditional Block Emission',
    summary: 'Manage insertion points, explicit terminators, forward blocks, and nested-codegen block updates while emitting a conditional.',
    knowledgePointTitle: 'Nested block insertion discipline',
    exposition: 'Conditional codegen emits the condition, gets the current function, creates `then`, `else`, and merge blocks, and inserts a conditional branch while the builder still points at the original block. LLVM permits branches to blocks not yet inserted, supporting forward references. Codegen selects each branch block, emits its expression, adds an explicit branch to merge, then refreshes the branch-block variable from `Builder->GetInsertBlock()` because nested expressions may have changed it. After inserting/selecting merge, it creates the PHI from the refreshed predecessors. Every basic block must end in a terminator; fallthrough is explicit.',
    examples: [
      'A simple then expression leaves the builder in `ThenBB`; adding `br MergeBB` terminates it, and the PHI predecessor is that same block.',
      'If the then expression contains another conditional, recursive codegen ends in the inner merge block. The outer PHI must pair `ThenV` with that inner merge, not the stale original outer `ThenBB`.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-if-front-end', 'Block codegen operates on the condition, then, and else children stored by the parsed conditional AST.'),
      prerequisite('llvm-kaleidoscope-if-cfg-phi', 'Insertion-point steps must ultimately produce the predecessor graph and PHI mapping specified by conditional IR.'),
    ],
    tags: ['llvm', 'codegen', 'cfg', 'blocks'],
    sources: [
      source(
        'LangImpl05.rst lines 281-420, conditional codegen',
        'Codegen creates forward-referenced blocks, explicitly terminates every path, updates insertion state after nested codegen, inserts the merge, and builds a PHI from actual predecessor blocks.',
        'Order block emission or diagnose stale insertion and predecessor state.',
      ),
    ],
    problems: [
      mc(
        'diagnose',
        'An outer then branch contains a nested conditional. The outer PHI uses the originally created `ThenBB`, but nested codegen actually branches to the outer merge from `%innercont`. What repair is required?',
        [
          ['A', 'Pair the outer PHI with `%innercont` obtained from the current builder block after recursive codegen.'],
          ['B', 'Delete the inner conditional.'],
          ['C', 'Make the PHI ignore predecessor blocks.'],
          ['D', 'Move the then value into `NamedValues`.'],
        ],
        'A',
        'The actual predecessor is the block active after nested generation; PHI labels must match real CFG edges.',
      ),
      written(
        'sequence',
        'Order these then-path actions: emit then expression, select ThenBB, branch to MergeBB, refresh ThenBB. Explain why the refresh is last.',
        'The response must order select → emit → branch → refresh, and explain recursive emission can alter the current block, so refresh captures the block containing the branch to merge.',
        'Select `ThenBB`; recursively emit `Then`; create `br MergeBB`; set `ThenBB = Builder->GetInsertBlock()`. The final read records the true predecessor after any nested blocks.',
      ),
      written(
        'repair',
        'A generated else block ends with its value instruction and relies on textual fallthrough into the following merge block. State the LLVM rule and repaired instruction.',
        'The answer must state every basic block needs a terminator and add an unconditional branch from the else end block to merge.',
        'LLVM IR has no implicit fallthrough between basic blocks. Emit `Builder->CreateBr(MergeBB)` after the else value, then use that block as the PHI predecessor.',
      ),
      written(
        'boundary',
        'ElseBB is created without inserting it into the function, yet the entry conditional branch names it. Is that reference itself invalid? Explain when insertion must occur.',
        'The answer must say LLVM permits the forward reference. ElseBB must be inserted into the same function before final verification/emission, which the code does before selecting and filling it.',
        'The branch may refer to the unattached block temporarily. Insert `ElseBB` into `TheFunction` before generating its contents and before verifying the completed function.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-for-semantics',
    title: 'Loop Expression Semantics',
    summary: 'Execute the tutorial loop with a scoped induction variable, optional step, post-body condition, and fixed result.',
    knowledgePointTitle: 'Tutorial loop execution contract',
    exposition: 'The form `for i = start, end, step in body` evaluates `start` before `i` enters scope, binds `i`, executes the body, computes the next value using `step`, evaluates `end` as a numeric continuation condition, and either repeats or exits. The step expression is optional and defaults to 1.0. The body result is ignored, and the loop expression itself always returns 0.0. Because the condition is tested after the body in this lowering, the body executes at least once when start evaluation succeeds.',
    examples: [
      '`for i = 1, i < 3, 1 in printd(i)` executes the body for current values 1, 2, and 3 under the tutorial order: each end test uses the current `i` after the body, so the false test at 3 exits afterward.',
      '`for j = 5, 0 in putchard(65)` still executes its body once, then the constant-zero continuation condition exits; the complete expression returns 0.0, not the helper result.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-value-model', 'The loop\'s start, step, condition, body, and fixed result are all expressions in the uniform double model.'),
    ],
    tags: ['llvm', 'kaleidoscope', 'loops'],
    sources: [
      source(
        'LangImpl05.rst lines 428-451 and 587-623, loop contract and target IR',
        'A loop binds a variable from a start value, runs its body before each continuation test, uses an optional step defaulting to 1.0, and returns 0.0.',
        'Trace loop variable values, body executions, and final expression result.',
      ),
    ],
    problems: [
      mc(
        'predict',
        'Assume `mark(x)` records x and returns x. Under the tutorial order, what is recorded by `for i = 2, i < 2 in mark(i)`?',
        [
          ['A', 'Nothing, because the initial condition is false.'],
          ['B', 'Only 2, because the body runs before the first end test.'],
          ['C', '2 and 3, because the default step forces two iterations.'],
          ['D', 'Only 0, because every loop returns zero.'],
        ],
        'B',
        'The body observes initial i=2 before `i<2` is evaluated. Returning 0.0 does not replace body side effects.',
      ),
      written(
        'trace',
        'Trace the current `i` seen by the body for `for i = 1, i < 2, 0.5 in printd(i)`, then state the loop expression result.',
        'The response must list body values 1.0, 1.5, and 2.0 under the post-body test, then return 0.0. It should not include 2.5.',
        'The body sees 1.0, then 1.5, then 2.0. The test at current i=2.0 is false, so the loop exits and the expression yields 0.0.',
      ),
      written(
        'default',
        'Rewrite the omitted-step form `for k = 3, k < 5 in body` as an equivalent explicit-step form under this language contract.',
        'The response must insert a third header expression of 1.0 without changing start, condition, or body.',
        '`for k = 3, k < 5, 1.0 in body`.',
      ),
      written(
        'boundary',
        'A learner expects the loop to return the last body value 17.0. Correct the expectation while preserving the difference between returned value and side effects.',
        'The answer must state the body value is discarded and loop result is defined as 0.0, while any side effects produced by the body remain observable.',
        'The body may compute 17.0 and perform calls, but its value is ignored. After exit the loop expression returns the double constant 0.0.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-for-front-end',
    title: 'Loop Frontend Extension',
    summary: 'Parse the loop header, optional step, scoped body, and corresponding five-field AST node.',
    knowledgePointTitle: 'Loop syntax propagation',
    exposition: 'The lexer reserves `for` and `in`. `ForExprAST` stores the variable name plus start, end-condition, optional step, and body expressions. The grammar is `for identifier = expr , expr (, expr)? in expression`: the second comma signals an explicit step; otherwise the AST step pointer remains null. The parser checks each required delimiter or keyword, then primary dispatch routes `tok_for` to it.',
    examples: [
      '`for n = 0, n < 4, 2 in f(n)` stores name n, start 0, condition `n<4`, step 2, and call body `f(n)`.',
      '`for n = 0, n < 4 in f(n)` reaches `in` immediately after the condition, so step is null and later codegen supplies 1.0.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-extension-slice', 'The loop must connect reserved words, AST fields, grammar consumption, primary dispatch, and later codegen.'),
      prerequisite('llvm-kaleidoscope-for-semantics', 'The parser fields and optional-step representation must preserve the loop execution contract.'),
    ],
    tags: ['llvm', 'lexer', 'parser', 'ast', 'loops'],
    sources: [
      source(
        'LangImpl05.rst lines 456-585, loop lexer AST and parser extensions',
        'Reserved `for`/`in` tokens, a variable plus four expression fields, delimiter checks, optional step detection, and primary dispatch implement loop syntax.',
        'Parse or repair a loop header and derive its AST fields.',
      ),
    ],
    problems: [
      mc(
        'parse',
        'After parsing the end expression, `CurTok` is `tok_in`. What should `ParseForExpr` record for `Step`?',
        [
          ['A', 'A numeric AST containing 0.0'],
          ['B', 'A numeric AST containing 1.0'],
          ['C', 'Null; codegen supplies the default later'],
          ['D', 'The end expression reused as the step'],
        ],
        'C',
        'The parser represents omission as null. The semantic default is introduced by codegen, not invented as a parsed source node.',
      ),
      written(
        'outline',
        'Give the `ForExprAST` field outline for `for t = start(), t < limit, delta in use(t)`.',
        'The response must map name t, call start, comparison condition, variable delta as step, and call use(t) as body.',
        '`ForExprAST(VarName="t", Start=Call("start",[]), End=Binary(\'<\',t,limit), Step=Variable("delta"), Body=Call("use",[t]))`.',
      ),
      written(
        'diagnose',
        'The source is `for i 0, i<4 in f(i)`. State the first required token that is missing and the parser diagnostic location.',
        'The answer must identify `=` after identifier i, before start-expression parsing. It must not defer the error to the comma or `in` check.',
        'After consuming `i`, `CurTok` is number 0 instead of `=`. Report `expected \'=\' after for` at that boundary.',
      ),
      written(
        'boundary',
        'Compare `for i = 0, i<3, in f(i)` with an omitted-step loop. Explain why the comma makes the first form invalid rather than selecting the default.',
        'The answer must say a second comma commits to parsing a step expression, but `in` cannot start that expression. Omission is represented by no second comma.',
        'The comma enters the optional-step branch, so an expression must follow; `tok_in` causes expression failure. To use the default, write `for i = 0, i<3 in f(i)` with no second comma.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-loop-phi',
    title: 'Loop Induction PHI',
    summary: 'Construct a loop header PHI from preheader start value and backedge next value.',
    knowledgePointTitle: 'Induction value recurrence',
    exposition: 'Loop codegen evaluates `Start` outside the new variable scope, remembers the current preheader block, creates the loop block, and branches into it. At the loop header, a double PHI initially receives `[StartVal, PreheaderBB]`. After the body and step are emitted, `NextVar = Variable + StepVal` is paired with the actual loop-end block on the backedge. The PHI therefore yields the start value on first entry and each computed next value on later entries. The exit block receives control when the end condition is false.',
    examples: [
      'For start 2 and step 3, the header PHI is `[2,%entry], [%next,%loopend]`; its dynamic values are 2, 5, 8, and so on while the continuation condition holds.',
      'If the body contains a conditional, the backedge may originate from the body\'s merge block. The PHI must name that actual `LoopEndBB`, not the originally created loop header.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-if-cfg-phi', 'Loop recurrence uses the same predecessor/value meaning introduced for a conditional merge PHI.'),
      prerequisite('llvm-kaleidoscope-for-semantics', 'The PHI inputs must implement the start value and per-iteration step specified by loop semantics.'),
    ],
    tags: ['llvm', 'ir', 'loops', 'phi'],
    sources: [
      source(
        'LangImpl05.rst lines 625-679 and 710-779, loop PHI and backedge codegen',
        'A preheader-to-loop branch feeds the induction PHI start value, while the actual loop-end backedge feeds the stepped next value before control moves to loop or exit.',
        'Trace or repair the predecessor/value recurrence for a loop induction variable.',
      ),
    ],
    problems: [
      mc(
        'trace',
        'On the first entry to the loop header from `%entry`, which value does `%i = phi [4,%entry], [%next,%bodyend]` produce?',
        [
          ['A', '4'],
          ['B', '`%next`'],
          ['C', 'The end-condition result'],
          ['D', '0 because PHIs initialize to zero'],
        ],
        'A',
        'The incoming predecessor is `%entry`, so the PHI selects the start value paired with that edge.',
      ),
      written(
        'construct',
        'Construct the PHI incoming pairs for a loop starting at `%start` in `%pre`, with `%next` computed in `%latch` before branching back.',
        'The response must pair start with preheader and next with latch. The pair order is not semantically important, but the block labels must match the corresponding edges.',
        '`%i = phi double [ %start, %pre ], [ %next, %latch ]`.',
      ),
      written(
        'diagnose',
        'A loop PHI pairs `%next` with `%loop`, but a nested body leaves the backedge branch in `%ifcont`. Explain the verifier/dataflow defect and repair.',
        'The answer must say `%loop` is not the actual predecessor carrying `%next`; refresh the end block after body/end codegen and pair `%next` with `%ifcont`.',
        'The PHI names a block that does not supply that incoming edge. Record `LoopEndBB = Builder->GetInsertBlock()` at the latch and add `[%next, %ifcont]`.',
      ),
      written(
        'boundary',
        'Why is the start expression generated before the loop variable is installed in `NamedValues`? Use `for i = i+1, ...` with an outer i.',
        'The answer must say the start expression should see the outer binding, not the new induction variable whose initial value is being defined. Installing first would create a self-reference or hide the outer name.',
        'The new i has no value until StartVal exists. Generating `i+1` first resolves the outer i; only afterward does the PHI become the inner loop binding.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-loop-scope-cleanup',
    title: 'Loop Scope Cleanup',
    summary: 'Bind the loop variable during body generation, preserve shadowed state, finish control flow, and restore the outer scope.',
    knowledgePointTitle: 'Temporary induction binding',
    exposition: 'Before body codegen, the current binding for the loop variable is saved and the induction PHI is installed in `NamedValues`. Body generation may use the variable and may change the builder\'s current block. Codegen then chooses the explicit step or constant 1.0, computes the next value, evaluates the continuation expression, records the actual loop-end block, branches to loop or afterloop, and moves insertion to afterloop. It adds the PHI backedge, restores a shadowed binding or erases the name, and returns double 0.0.',
    examples: [
      'Inside `for x = 1, ... in use(x)`, a function argument also named x is temporarily hidden. After the loop, restoring the saved argument makes a following `x` refer to the parameter again.',
      'For a new name `j`, no prior binding exists; after loop generation the map entry must be removed so `j` is unknown outside its loop scope.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-for-front-end', 'Scope cleanup uses the variable name and optional step encoded by the parsed loop AST.'),
      prerequisite('llvm-kaleidoscope-loop-phi', 'The temporary binding points at the induction PHI and cleanup completes its actual backedge.'),
    ],
    tags: ['llvm', 'codegen', 'loops', 'scope'],
    sources: [
      source(
        'LangImpl05.rst lines 680-786, loop body scope and cleanup',
        'Loop codegen temporarily shadows a symbol-table binding, permits nested body codegen, computes step and condition, restores scope, and returns 0.0.',
        'Trace scope state and insertion state across a complete loop or diagnose a leaked binding.',
      ),
    ],
    problems: [
      mc(
        'scope',
        'A function parameter `i` is shadowed by a loop variable `i`. What must happen after the loop is generated?',
        [
          ['A', 'Leave the PHI binding installed for the rest of the function.'],
          ['B', 'Delete the function parameter from LLVM IR.'],
          ['C', 'Restore the saved parameter binding in `NamedValues`.'],
          ['D', 'Rename every later source occurrence manually.'],
        ],
        'C',
        'The loop binding has lexical scope only; restoration makes later references resolve to the preexisting parameter.',
      ),
      written(
        'trace',
        'Trace `NamedValues["k"]` before, during, and after a loop when no outer k exists. Use the Chapter 5 PHI representation.',
        'The response must identify no prior binding, the loop PHI during body codegen, and absence/erasure after the loop. A lingering null-valued key is not a usable binding.',
        'Before: no `k`. During: `NamedValues["k"] = %k.phi`. After: erase `k`, so an outside variable reference is unknown.',
      ),
      written(
        'diagnose',
        'A loop body is another conditional and leaves the builder in its merge block. The loop code immediately creates its exit branch using a stale block pointer saved before the body. Explain the repair.',
        'The answer must require reading the builder\'s current block after recursive body/end codegen and inserting the latch branch there; nested expressions may change insertion state.',
        'Refresh `LoopEndBB = Builder->GetInsertBlock()` after the nested code is complete. Emit the loop/afterloop conditional branch in that actual latch block.',
      ),
      written(
        'boundary',
        'The optional step AST exists but its codegen returns null. May codegen silently use 1.0 as though the step were omitted? Explain.',
        'The answer must say no: default 1.0 applies only when the AST step pointer is absent. A present but failing expression propagates an error.',
        'No. `Step != null` means the user supplied an expression, so its failure invalidates the loop. Use 1.0 only in the `else` branch for true omission.',
      ),
    ],
  },
];
