'use strict';

const { mc, written, prerequisite, source } = require('./helpers');

module.exports = [
  {
    id: 'llvm-kaleidoscope-dynamic-operators',
    title: 'Dynamic Operator Grammar',
    summary: 'Treat user-defined operator declarations as runtime extensions to the parser grammar rather than fixed overloads.',
    knowledgePointTitle: 'Runtime-extensible operator syntax',
    exposition: 'Kaleidoscope permits users to introduce new unary or binary operator characters, not merely replace implementations of a fixed operator set. The hand-written precedence parser makes binary grammar extensible by adding a positive precedence entry while the JIT makes the corresponding function available. This is more general than C++ operator overloading. It is a language-design choice with substantial power: library code can define logical, comparison, sequencing, or domain operators, but grammar readability and semantics become the language author\'s responsibility.',
    examples: [
      '`def binary> 10 (lhs rhs) rhs < lhs;` introduces `>` into the binary grammar at the same binding strength as `<` and supplies its behavior as a function body.',
      '`def unary!(v) if v then 0 else 1;` introduces a prefix operator not previously recognized as a primary; later `!!x` composes two calls to that operator.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-precedence-climbing', 'Dynamic binary syntax works by extending the operator table already consumed by the precedence-climbing algorithm.'),
    ],
    tags: ['llvm', 'parser', 'operators', 'language-design'],
    sources: [
      source(
        'LangImpl06.rst lines 8-85, operator-extension idea',
        'Kaleidoscope adds new unary and binary grammar operators at runtime, using hand-written precedence parsing so significant language behavior can live in libraries.',
        'Compare fixed overloading with grammar extension and predict the parse impact of a declared operator.',
      ),
    ],
    problems: [
      mc(
        'discriminate',
        'Which capability makes this feature more general than conventional fixed-set operator overloading?',
        [
          ['A', 'It can introduce a previously unused operator character with a chosen precedence.'],
          ['B', 'It can call an existing `+` implementation with doubles.'],
          ['C', 'It stores functions in an LLVM module.'],
          ['D', 'It lets a lexer skip whitespace.'],
        ],
        'A',
        'A changes the accepted grammar itself. Reimplementing an already fixed operator does not establish dynamic syntax.',
      ),
      written(
        'predict',
        'Suppose `@` is registered at precedence 35 while `+` is 20 and `*` is 40. Give the parse tree for `a+b@c*d`.',
        'The response must group multiplication first, then @, then +: `+(a, @(b, *(c,d)))`.',
        'The tree is `+(a, @(b, *(c,d)))`: `*` at 40 binds inside `@` at 35, and that result binds inside `+` at 20.',
      ),
      written(
        'compare',
        'A language permits redefining only the behavior of existing `+`, `-`, and `*`. Another permits defining `@` at precedence 17. Classify which one changes grammar and justify from parser state.',
        'The answer must identify the second language as grammar-extensible because the precedence table gains a token previously classified as non-operator. The first changes implementation only.',
        'The `@` language changes grammar: lookup moves `@` from precedence -1 to 17, so the parser consumes new expression forms. Replacing `+` behavior leaves the existing parse table unchanged.',
      ),
      written(
        'boundary',
        'A declaration defines a function named `binary@` but never inserts `@` into `BinopPrecedence`. Can later source `x@y` be parsed solely because the function exists? Explain.',
        'The answer must say no: parser recognition uses the precedence table, while function existence matters at codegen/runtime. Both grammar registration and callable implementation are required.',
        'No. `GetTokPrecedence` still returns -1 for `@`, so parsing stops after `x`. Register a positive precedence as well as making `binary@` resolvable.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-binary-operator-prototypes',
    title: 'Binary Operator Prototypes',
    summary: 'Parse an operator definition into a two-argument prototype with a validated optional precedence.',
    knowledgePointTitle: 'Binary prototype validation',
    exposition: 'The lexer reserves `binary` and `unary`. `PrototypeAST` gains an operator flag and a precedence field; arity identifies unary versus binary. Parsing `binary` requires an ASCII operator character, constructs a symbol name such as `binary@`, accepts an optional numeric precedence defaulting to 30, and requires the supplied value to be from 1 through 100. The parenthesized parameter list must contain exactly two names for a binary operator. Precedence is meaningful only for binary operators.',
    examples: [
      '`binary% 25 (left right)` becomes prototype name `binary%`, arguments `[left,right]`, operator flag true, and precedence 25.',
      '`binary$ (x y)` omits the number and therefore stores default precedence 30; `binary$ 0 (x y)` is rejected before the parameter list because 0 is outside 1..100.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-function-form-parsing', 'Operator syntax extends the existing prototype production and must still produce a valid callable interface.'),
      prerequisite('llvm-kaleidoscope-dynamic-operators', 'The extra prototype fields exist to connect a function definition to dynamic grammar behavior.'),
    ],
    tags: ['llvm', 'parser', 'operators', 'prototypes'],
    sources: [
      source(
        'LangImpl06.rst lines 87-231, binary operator lexer AST and prototype parser',
        'Binary operator prototypes encode operator status, internal symbol name, exactly two operands, and optional validated precedence with default 30.',
        'Parse or reject a fresh binary operator prototype and derive all stored fields.',
      ),
    ],
    problems: [
      mc(
        'validate',
        'Which prototype is accepted with precedence 30 by default?',
        [
          ['A', '`binary@ (a b)`'],
          ['B', '`binary@ 0 (a b)`'],
          ['C', '`binary@ 30 (a)`'],
          ['D', '`binary name 30 (a b)`'],
        ],
        'A',
        'A has an ASCII operator and exactly two operands; omission selects 30. B has invalid range, C wrong arity, and D does not put an operator character after the keyword.',
      ),
      written(
        'derive',
        'Derive `PrototypeAST` fields for `binary? 7 (condition alternate)`.',
        'The response must give name `binary?`, arguments in order, operator true, binary classification, operator character `?`, and precedence 7.',
        'Name `binary?`; Args `["condition", "alternate"]`; IsOperator true; binary arity 2; operator name `?`; precedence 7.',
      ),
      written(
        'diagnose',
        'The parser accepts `binary^ 120 (x y)`. State the missed validation and why merely storing an unsigned value is insufficient.',
        'The answer must enforce the source range 1..100 before conversion/storage. Unsigned representation prevents negatives after conversion but does not impose the language range or stop values above 100.',
        'Reject while `NumVal > 100`; valid precedence is 1 through 100. The C++ field type does not define the grammar\'s allowed binding strengths.',
      ),
      written(
        'boundary',
        'A prototype `binary& 6 (only)` has a valid character and precedence. Explain why it must still fail and name the arity check.',
        'The answer must say a binary operator requires exactly two argument names, so `ArgNames.size() != 2` triggers invalid-number-of-operands error.',
        'It supplies only one operand name. Since Kind is 2 for `binary`, require `ArgNames.size() == 2` and reject the prototype otherwise.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-binary-operator-codegen',
    title: 'Binary Operator Codegen',
    summary: 'Lower non-builtin binary nodes to calls and install a successful definition in the parser precedence table.',
    knowledgePointTitle: 'Operator call registration',
    exposition: 'Builtin `+`, `-`, `*`, and `<` retain direct instruction lowering. The default binary case resolves function name `binary` plus the operator character, then emits a two-argument call using generated LHS and RHS values. Before generating a binary operator function body, `FunctionAST::codegen()` installs its declared precedence in `BinopPrecedence`, connecting the completed prototype to future parsing. Because the implementation is an ordinary function, module lookup, ABI, optimization, and JIT behavior are reused.',
    examples: [
      'After defining `binary% 40 (a b) ...`, AST `x%y` generates x and y, resolves `binary%`, and emits `call double @"binary%"(double %x, double %y)` rather than a builtin remainder instruction.',
      'Defining `binary@ 15 ...` updates the table before later input is parsed, so `p+q@r` groups according to `+` at 20 and `@` at 15 as `@(+(p,q),r)`.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-cross-module-prototypes', 'A user-defined operator call in a fresh JIT module needs `getFunction` and saved prototypes to recreate its declaration.'),
      prerequisite('llvm-kaleidoscope-binary-operator-prototypes', 'Codegen needs the validated internal symbol name, binary arity, operator character, and precedence stored in the prototype.'),
    ],
    tags: ['llvm', 'codegen', 'operators'],
    sources: [
      source(
        'LangImpl06.rst lines 233-301, binary operator codegen and installation',
        'Non-builtin binary expressions become calls to `binary<op>`, while successful operator definitions register their precedence for future parser input.',
        'Trace an operator from definition codegen to later call emission and grouping.',
      ),
    ],
    problems: [
      mc(
        'select',
        'AST operator `#` is not one of the four builtins. Which callee name should default binary codegen request?',
        [
          ['A', '`#binary`'],
          ['B', '`operator#`'],
          ['C', '`binary#`'],
          ['D', 'The source operand names concatenated with `#`'],
        ],
        'C',
        'The prototype parser and codegen share the `binary` plus character naming convention.',
      ),
      written(
        'trace',
        'After defining `binary~ 12 (l r) r-l`, outline codegen for later expression `a~3`.',
        'The response must generate a and constant 3, resolve function `binary~` with two doubles, and create a call in the same operand order. It must not inline the definition solely because it is an operator.',
        'Resolve `%a`; obtain constant 3.0; get declaration `@"binary~"(double,double)`; emit `call double @"binary~"(double %a, double 3.0)`.',
      ),
      written(
        'predict',
        'Register `@` at precedence 15. Using `+` at 20, give the tree for `a@b+c` and explain the outer operator.',
        'The response must group `b+c` first because 20 exceeds 15, producing `@(a, +(b,c))` with @ at the root.',
        '`@(a, +(b,c))`. While parsing @, lookahead + is tighter, so recursion forms the entire addition as @\'s RHS.',
      ),
      written(
        'boundary',
        'A user writes a definition named `binary+`, but `+` remains in the builtin switch. Which implementation does an AST `x+y` use under this code?',
        'The answer must say the direct `CreateFAdd` builtin case wins; the default user-function lookup is reached only for operators absent from the switch.',
        '`x+y` still emits `fadd`. The user function named `binary+` is not called unless the compiler removes or changes the builtin `+` case.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-unary-parsing',
    title: 'Unary Operator Parsing',
    summary: 'Parse prefix operator chains recursively before binary precedence processing.',
    knowledgePointTitle: 'Recursive prefix grouping',
    exposition: '`UnaryExprAST` stores one operator character and one owned operand. `ParseUnary` delegates to `ParsePrimary` when the current token is not an ASCII operator or is `(` or comma. Otherwise it consumes the prefix operator and recursively parses another unary expression, allowing chains such as `!!x`. Unary syntax has no binary-style ambiguity, so it needs no precedence number. Expression parsing and each binary RHS operand call `ParseUnary` instead of `ParsePrimary`, making prefix operators bind before binary combinations.',
    examples: [
      '`!!x` becomes `Unary(\'!\', Unary(\'!\', Variable("x")))`; recursion makes the rightmost prefix apply directly to x.',
      '`!x*y` first parses `Unary(!,x)` as the LHS unary expression, then binary parsing combines it with y as `*(Unary(!,x),y)`.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-dynamic-operators', 'Unary parsing is the prefix half of the runtime-extensible operator design and reuses operator characters as grammar.'),
    ],
    tags: ['llvm', 'parser', 'operators', 'unary'],
    sources: [
      source(
        'LangImpl06.rst lines 308-390, unary AST and parser',
        'A unary AST owns one operand; recursive prefix parsing handles chains without precedence and replaces primary parsing at expression and binary-RHS entry points.',
        'Derive or repair the AST grouping of prefix operators mixed with binary expressions.',
      ),
    ],
    problems: [
      mc(
        'group',
        'Which tree is produced for `!-x+2` once `!` and unary `-` are defined?',
        [
          ['A', '`Unary(!, Binary(+, Unary(-,x), 2))`'],
          ['B', '`Binary(+, Unary(!, Unary(-,x)), 2)`'],
          ['C', '`Unary(-, Binary(+, Unary(!,x), 2))`'],
          ['D', '`Binary(-, Unary(!,x), 2)`'],
        ],
        'B',
        'Recursive unary parsing groups both prefixes around x before the binary `+` parser runs.',
      ),
      written(
        'trace',
        'Trace parser calls for `@@value` until the variable primary is reached, then give the AST outline.',
        'The response must show ParseUnary consuming first @, recursively consuming second @, then delegating to primary for value; the AST is nested in the same prefix order.',
        '`ParseUnary(@) → ParseUnary(@) → ParseUnary(value) → ParsePrimary`; result `Unary(@, Unary(@, Variable("value")))`.',
      ),
      written(
        'repair',
        'Expression parsing still begins with `ParsePrimary` after `ParseUnary` is added. Predict the failure for `!x` and state both caller replacements from the source.',
        'The answer must say primary rejects leading !. `ParseExpression` must parse its LHS with ParseUnary, and `ParseBinOpRHS` must parse each post-operator RHS with ParseUnary.',
        'The new routine is unreachable, so `!` triggers the primary default error. Replace the leading and post-binop `ParsePrimary` calls with `ParseUnary`.',
      ),
      written(
        'boundary',
        'Why does `ParseUnary` treat `(` and comma as non-operators even though both are ASCII characters?',
        'The answer must identify their grammar roles: `(` starts a parenthesized primary/call context and comma separates call arguments; consuming them as prefixes would steal structural delimiters.',
        '`(` must be delegated to `ParsePrimary`, while comma must remain for an enclosing argument parser. Neither character denotes a prefix operation in this grammar.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-unary-codegen',
    title: 'Unary Operator Codegen',
    summary: 'Validate a one-operand operator prototype and lower each unary AST node to its named function call.',
    knowledgePointTitle: 'Unary function lowering',
    exposition: 'Parsing a `unary` prototype requires one ASCII operator and exactly one parameter; its internal function name is `unary` plus the character. Unlike binary prototypes, no precedence is stored. Unary expression codegen first generates the operand, resolves that internal function name with `getFunction`, reports `Unknown unary operator` if absent, and emits a one-argument call. There are no builtin unary cases in this chapter, so every accepted unary AST depends on a definition or declaration.',
    examples: [
      '`def unary-(v) 0-v;` creates function `unary-`. Later AST `Unary(-,x)` resolves that function and emits `call @"unary-"(%x)`.',
      '`def unary! (a b) ...` is rejected at prototype parsing because a unary operator must have exactly one argument even though the name and punctuation are otherwise valid.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-binary-operator-codegen', 'Unary lowering reuses the same named-function and cross-module call machinery established for user-defined binary operators.'),
      prerequisite('llvm-kaleidoscope-unary-parsing', 'Codegen requires a correctly nested UnaryExprAST carrying one operator and one operand.'),
    ],
    tags: ['llvm', 'codegen', 'operators', 'unary'],
    sources: [
      source(
        'LangImpl06.rst lines 391-446, unary prototype parser and codegen',
        'Unary prototypes use one operand and `unary<op>` names; expression codegen resolves that function and emits a one-argument call with no builtin fallback.',
        'Validate or lower a fresh unary operator use.',
      ),
    ],
    problems: [
      mc(
        'resolve',
        'Codegen reaches `UnaryExprAST(\'~\', operand)` but no `unary~` prototype or function is known. What should happen?',
        [
          ['A', 'Treat `~` as numeric identity.'],
          ['B', 'Emit a two-argument call with zero as the second argument.'],
          ['C', 'Report `Unknown unary operator` and return null.'],
          ['D', 'Insert precedence 30 and continue without a function.'],
        ],
        'C',
        'This implementation has no built-in unary semantics; a missing named function is a codegen error.',
      ),
      written(
        'derive',
        'Derive the stored prototype fields and emitted call for `def unary?(flag) ...` followed by `?x`.',
        'The response must give internal name unary?, one argument flag, operator classification unary/no precedence, and a one-argument call using generated x.',
        'Prototype name `unary?`, Args `["flag"]`, IsOperator true, unary arity 1. `?x` emits `call double @"unary?"(double %x)`.',
      ),
      written(
        'diagnose',
        'A unary codegen routine looks up only the raw character name `!`. Explain why a valid `def unary!(v)` is not found and repair the key.',
        'The answer must use the shared internal naming convention `std::string("unary") + Opcode` so lookup matches the generated prototype symbol.',
        'The module symbol is `unary!`, not `!`. Resolve `getFunction(std::string("unary") + Opcode)` before emitting the call.',
      ),
      written(
        'boundary',
        'Can a unary operator declaration specify precedence 80 to bind more tightly? Explain why the parser does not consume such a field.',
        'The answer must say unary prefixes are recursively grouped before binary parsing and have no ambiguous binary association, so the grammar defines no unary precedence number.',
        'No precedence field is accepted for unary prototypes. Prefix recursion already binds the operand before binary operators, so a binary-style numeric strength is unnecessary.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-operator-library-semantics',
    title: 'Operator Library Semantics',
    summary: 'Analyze user-defined logical and sequencing operators as ordinary eager function calls.',
    knowledgePointTitle: 'Eager operator function behavior',
    exposition: 'User-defined operators are ordinary functions, so both operand expressions are generated and evaluated before a binary operator call. A library-defined `|` or `&` therefore does not short-circuit merely because its function body contains conditionals. Low precedence can make an operator useful for sequencing: `binary: 1 (x y) y` evaluates the left operand for side effects, evaluates the right operand, and returns the right value. Unary not, negation, comparisons, equality, and character-density output can all be composed from earlier language features.',
    examples: [
      'With eager `binary|`, expression `1 | printd(9)` still calls `printd(9)` before `binary|` receives its two argument values, even though its function body can decide the left value is true.',
      'After `binary: 1 (x y) y`, `printd(4) : printd(5)` evaluates both calls in generated operand order and the operator function returns the second call\'s value.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-if-semantics', 'Logical operator bodies use value-producing conditional semantics to normalize or select their return values.'),
      prerequisite('llvm-kaleidoscope-unary-codegen', 'The library examples compose unary not with user-defined binary calls and depend on both being callable functions.'),
    ],
    tags: ['llvm', 'operators', 'evaluation', 'libraries'],
    sources: [
      source(
        'LangImpl06.rst lines 451-539, primitive operator library and density output',
        'Library-defined logical operators are eager function calls, while a low-precedence colon operator sequences side effects and returns its RHS; these primitives compose into numeric output helpers.',
        'Predict evaluation, side effects, grouping, and return values for composed user operators.',
      ),
    ],
    problems: [
      mc(
        'predict',
        'Assume `binary|` is the eager function from the source and `mark(7)` records 7 then returns 0. What is recorded by `1 | mark(7)`?',
        [
          ['A', 'Nothing, because logical OR always short-circuits.'],
          ['B', '7, because the RHS is evaluated before the operator function is called.'],
          ['C', '1, because the operator records its LHS.'],
          ['D', 'Both 1 and 7 only if precedence is above 10.'],
        ],
        'B',
        'Operator call arguments are evaluated eagerly; the conditional inside the callee cannot undo the RHS side effect.',
      ),
      written(
        'trace',
        'With `binary: 1 (x y) y`, trace values and output for `printd(2) : printd(3) : 8` using left association at equal precedence.',
        'The response must group `(printd(2):printd(3)):8`, execute the first two calls in operand order, and return 8 from the outer colon. It may treat printd\'s own numeric return as irrelevant.',
        'The first colon evaluates and prints 2, then prints 3 and returns its RHS value. The outer colon evaluates that result, then 8, and returns 8; visible output is 2 then 3.',
      ),
      written(
        'diagnose',
        'A user defines `binary&` with an if expression and expects `0 & dangerous()` not to call `dangerous`. Explain why changing only the function body cannot provide short-circuiting.',
        'The answer must say ordinary call semantics evaluate both arguments before entering the function. True short-circuiting requires special parser/codegen control flow or another lazy representation, not only a different body.',
        'By the time `binary&` executes, `dangerous()` has already produced its argument value. Implement `&` as special conditional codegen, or introduce lazy operands, if evaluation must be skipped.',
      ),
      written(
        'boundary',
        'Why is precedence 1 useful for the sequencing operator compared with multiplication precedence 40? Use `a+b:c*d` as evidence.',
        'The answer must group each ordinary arithmetic side before colon, yielding `:(+(a,b),*(c,d))`; low precedence makes colon coordinate completed subexpressions rather than capture a single nearby operand.',
        'Both + at 20 and * at 40 bind before colon at 1, so the parse is `(a+b) : (c*d)`. Colon can sequence two complete computations.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-composed-programs',
    title: 'Composed Kaleidoscope Programs',
    summary: 'Trace a larger program that combines recursion, loops, operator libraries, conditionals, and host output.',
    knowledgePointTitle: 'Feature-composition trace',
    exposition: 'The Mandelbrot example demonstrates that the small features compose. `mandelconverger` recursively updates a complex-plane recurrence until its iteration cap or escape test is true. `mandelconverge` seeds that helper. `printdensity` maps numeric ranges to host `putchard` calls. Nested loops sweep y and x coordinates; the low-precedence sequencing operator emits a newline after each completed row. The instructional capability is to trace how language constructs divide responsibilities, not to reproduce the displayed art or assume a general graphics runtime.',
    examples: [
      'Within one x-loop iteration, `mandelconverge(x,y)` computes an iteration count and `printdensity` chooses one character; the enclosing y-loop sequences a newline after the whole row.',
      'The recursive helper returns immediately when `iters > 255` or magnitude squared exceeds 4; otherwise it calls itself with updated real, imaginary, and iteration values.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-host-symbol-resolution', 'The composed program depends on declared host output helpers being discoverable by the JIT.'),
      prerequisite('llvm-kaleidoscope-loop-scope-cleanup', 'Nested x/y sweeps require scoped induction variables and completed loop control flow.'),
      prerequisite('llvm-kaleidoscope-operator-library-semantics', 'The program uses library-defined comparisons, logical operators, unary operations, and low-precedence sequencing.'),
    ],
    tags: ['llvm', 'kaleidoscope', 'synthesis', 'mandelbrot'],
    sources: [
      source(
        'LangImpl06.rst lines 540-739, Mandelbrot application and chapter conclusion',
        'Recursive escape computation, density classification, nested coordinate loops, sequencing, and host character output compose into an ASCII Mandelbrot renderer.',
        'Trace or repair responsibility boundaries in a multi-feature Kaleidoscope program.',
        'synthesis',
      ),
    ],
    problems: [
      mc(
        'localize',
        'The renderer prints all density characters for one row but never starts the next line. Which component should be inspected first?',
        [
          ['A', 'The recursive complex recurrence only'],
          ['B', 'The row-level sequencing of `putchard(10)` after the inner x loop'],
          ['C', 'The numeric lexer\'s handling of periods'],
          ['D', 'The function prototype argument names for `sin`'],
        ],
        'B',
        'Characters within the row already work; newline output is the separate side effect sequenced after each completed x sweep.',
      ),
      written(
        'trace',
        'For one fixed `(x,y)`, order these operations: map count to a character, update the recurrence, emit the character, test escape/cap, seed the recurrence.',
        'The response must seed first; each recursive step tests escape/cap before either returning or updating/recur; after a count returns, density mapping chooses and emits a character. Equivalent wording may combine mapping with its output call.',
        'seed recurrence → test escape/cap → if needed update and recurse until a count returns → map count to density character → call `putchard` for that character.',
      ),
      written(
        'diagnose',
        'A modified `mandelhelp` emits `putchard(10)` inside the x-loop body after every density character. Predict the output-shape defect and repair placement.',
        'The answer must say every character appears on its own line or rows break after each column. Move newline sequencing outside the inner x loop but inside the outer y loop.',
        'The output becomes one character per line instead of a rectangular row. Sequence `putchard(10)` after the complete x-loop expression for each y iteration.',
      ),
      written(
        'boundary',
        'The escape helper reaches `iters = 256` before magnitude exceeds 4. Under the shown base test, does it recurse again? State the returned value and decisive clause.',
        'The response must say it returns 256 immediately because `iters > 255` is true; the OR base condition does not require both clauses.',
        'It stops and returns 256. The iteration-cap side of `iters > 255 | magnitude > 4` is already true, so the else recursion is not selected.',
      ),
    ],
  },
];
