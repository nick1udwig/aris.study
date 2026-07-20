'use strict';

const { mc, written, prerequisite, source } = require('./helpers');

module.exports = [
  {
    id: 'llvm-kaleidoscope-ast-abstraction',
    title: 'AST Semantic Abstraction',
    summary: 'Separate source spelling from the behavior-preserving structure needed by later compiler stages.',
    knowledgePointTitle: 'Syntax-free behavioral structure',
    exposition: 'An abstract syntax tree gives later stages one object for each language construct while discarding spelling that served only to parse it. The tree records behavior-bearing distinctions such as a numeric value, referenced name, operator, call, prototype, or function body. It does not need lexer rules, punctuation tokens, or a stored precedence table once grouping has been resolved. Parentheses can change the constructed tree yet do not need their own AST node in this tutorial.',
    examples: [
      'The source `(a+b)` and `a+b` produce the same binary `+` tree when surrounding context gives both the same grouping. The parentheses guide parsing but add no runtime operation.',
      'The strings `a+b*c` and `(a+b)*c` use the same names and operators but produce different trees: the first has `+` at the root with a right `*` child; the second has `*` at the root with a left `+` child.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-value-model', 'Choosing behavior-bearing AST structure requires recognizing Kaleidoscope expressions, calls, prototypes, and function bodies first.'),
    ],
    tags: ['llvm', 'parser', 'ast'],
    sources: [
      source(
        'LangImpl02.rst lines 8-34 and 96-106, parser strategy and AST purpose',
        'The parser combines recursive descent with operator-precedence parsing and produces an AST that models language behavior without preserving lexical or precedence syntax.',
        'Compare source spellings and determine whether they should produce the same or different behavioral tree.',
        'synthesis',
      ),
    ],
    problems: [
      mc(
        'discriminate',
        'Which source pair must produce different AST structure in the basic language?',
        [
          ['A', '`q` and `(q)`'],
          ['B', '`4` and `(4)`'],
          ['C', '`x*(y+z)` and `x*y+z`'],
          ['D', '`call(1)` and `(call(1))`'],
        ],
        'C',
        'C changes which operator owns the other expression. The other pairs differ only by grouping punctuation around one already-complete expression.',
      ),
      written(
        'compare',
        'Describe the root operator and immediate children for `m+n*p` and `(m+n)*p`. A tree outline is sufficient.',
        'The first outline must root at `+` with left `m` and right subtree `*(n,p)`. The second must root at `*` with left subtree `+(m,n)` and right `p`.',
        '`m+n*p` becomes `+(m, *(n, p))`. `(m+n)*p` becomes `*(+(m, n), p)`.',
      ),
      written(
        'diagnose',
        'An AST printer emits a `ParenthesisExprAST` node for every pair of source parentheses. Explain why the tutorial can remove those nodes after parsing, using `((v))` as the case.',
        'The answer must explain that the parentheses only force grouping and `v` already identifies the resulting expression; removing both wrapper nodes preserves the behavior. It may acknowledge that a tool preserving exact source syntax could choose a concrete syntax tree instead.',
        'Both pairs merely force `v` to be read as one primary expression. The behavioral AST can contain only `VariableExprAST("v")`; exact punctuation preservation belongs to a different representation if needed.',
      ),
      written(
        'boundary',
        'A formatter must reproduce every comment and parenthesis exactly. Decide whether the tutorial AST alone is a sufficient representation and name the missing kind of information.',
        'The response must say no because the AST intentionally drops lexical trivia and redundant grouping. It should require source ranges, tokens, or a concrete syntax tree rather than changing the behavioral meaning of AST nodes.',
        'No. The AST preserves executable structure, not exact spelling; the formatter also needs token/trivia data or a concrete syntax tree that retains comments and redundant parentheses.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-expression-ast',
    title: 'Expression AST Schema',
    summary: 'Choose the expression-node shape that preserves each basic Kaleidoscope construct.',
    knowledgePointTitle: 'Construct-specific expression nodes',
    exposition: 'All expression nodes derive from `ExprAST`. `NumberExprAST` stores one double value; `VariableExprAST` stores the referenced name; `BinaryExprAST` stores an operator plus owned left and right expressions; `CallExprAST` stores a callee name plus an ordered vector of argument expressions. Ownership through `unique_ptr` mirrors the tree: a parent expression owns its child expressions. The node fields preserve semantics rather than source delimiters.',
    examples: [
      'The expression `rate*2` maps to `BinaryExprAST(\'*\', VariableExprAST("rate"), NumberExprAST(2.0))`; the multiplication node owns both operands.',
      '`blend(x, 0.5)` maps to `CallExprAST("blend", [VariableExprAST("x"), NumberExprAST(0.5)])`. Argument order is part of the call semantics and must match the source.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-ast-abstraction', 'Selecting expression fields requires distinguishing behavior-bearing structure from discarded surface syntax.'),
    ],
    tags: ['llvm', 'ast', 'expressions'],
    sources: [
      source(
        'LangImpl02.rst lines 36-102, expression AST definitions',
        'The basic AST uses distinct numeric, variable, binary, and call nodes whose fields retain the value, name, operator operands, or ordered arguments needed later.',
        'Build or inspect the correct expression-node schema for a fresh Kaleidoscope expression.',
      ),
    ],
    problems: [
      mc(
        'classify',
        'Which node outline correctly represents `f(a+1, b)`?',
        [
          ['A', '`Call("f", [Binary(\'+\', Variable("a"), Number(1)), Variable("b")])`'],
          ['B', '`Binary(\'+\', Call("f", [Variable("a")]), Call("f", [Number(1), Variable("b")]))`'],
          ['C', '`Call("f", [Variable("a"), Number(1), Variable("b")])`'],
          ['D', '`Variable("f(a+1,b)")`'],
        ],
        'A',
        'A preserves one call with two ordered arguments, the first of which is an owned binary-expression subtree.',
      ),
      written(
        'construct',
        'Give an AST outline for `left-(right*3)` using the four basic expression node classes.',
        'The root must be a binary `-` node with variable `left` as LHS and a binary `*` node as RHS; the nested operands must be variable `right` and number 3.',
        '`BinaryExprAST(\'-\', VariableExprAST("left"), BinaryExprAST(\'*\', VariableExprAST("right"), NumberExprAST(3.0)))`.',
      ),
      written(
        'diagnose',
        'A candidate call node for `pow(base, exponent)` stores the two arguments in a set. Identify the semantic defect and repair the field choice.',
        'The answer must identify loss of argument order and require an ordered sequence such as `vector<unique_ptr<ExprAST>>`; it must preserve `base` before `exponent`.',
        'A set can reorder or merge entries, but the callee assigns meaning by position. Store an ordered vector `[Variable("base"), Variable("exponent")]`.',
      ),
      written(
        'boundary',
        'The source contains the bare name `total`, while another fragment contains `total()`. State the node type for each and the decisive evidence.',
        'The answer must map the bare name to `VariableExprAST` and the name followed by parentheses to a zero-argument `CallExprAST`; identical spelling alone is not enough to choose the node.',
        '`total` is `VariableExprAST("total")`. `total()` is `CallExprAST("total", [])` because the following `(` changes the construct from reference to invocation.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-function-ast',
    title: 'Function AST Schema',
    summary: 'Represent a callable interface separately from the expression that implements it.',
    knowledgePointTitle: 'Prototype body composition',
    exposition: 'A `PrototypeAST` stores a function name plus the ordered names of its parameters; because all values are doubles, the parameter count supplies the complete basic type shape. A `FunctionAST` owns one prototype and one body `ExprAST`. The same prototype representation can describe an external declaration or the interface of a definition, while only a definition has a body. Separating the interface supports forward declarations and later code generation.',
    examples: [
      '`extern hypot(x y);` produces `PrototypeAST("hypot", ["x", "y"])` and no `FunctionAST` body in this declaration.',
      '`def twice(n) n+n;` produces a `FunctionAST` owning `PrototypeAST("twice", ["n"])` and a binary `+` body containing two references to `n`.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-expression-ast', 'A function definition can be represented only after its body can be represented as an expression subtree.'),
    ],
    tags: ['llvm', 'ast', 'functions'],
    sources: [
      source(
        'LangImpl02.rst lines 104-141, prototype and function AST definitions',
        'A prototype captures function name and parameter names, while a function node composes that interface with one expression body; all argument types are implicitly double.',
        'Separate interface information from implementation structure for a definition or extern declaration.',
      ),
    ],
    problems: [
      mc(
        'discriminate',
        'Which stored information is sufficient for the basic prototype `lerp(a b t)`?',
        [
          ['A', 'Only the body expression, because parameter count can be inferred later'],
          ['B', 'Name `lerp` plus ordered parameter names `a`, `b`, and `t`'],
          ['C', 'Name `lerp` plus three independently inferred LLVM types'],
          ['D', 'The original punctuation string including both parentheses'],
        ],
        'B',
        'B preserves the interface the tutorial defines. Types are uniformly double, while a body and exact delimiters are not prototype fields.',
      ),
      written(
        'outline',
        'Outline the AST objects for `def offset(x) x+4;`, identifying which object owns the parameter list and which owns the body.',
        'The answer must place name `offset` and parameter `x` in a `PrototypeAST`, place the binary expression in an `ExprAST` subtree, and make one `FunctionAST` own both.',
        '`FunctionAST` owns `PrototypeAST("offset", ["x"])` and body `BinaryExprAST(\'+\', VariableExprAST("x"), NumberExprAST(4.0))`.',
      ),
      written(
        'compare',
        'Compare the AST products of `extern sample(x);` and `def sample(x) x;`. Name the shared object shape and the extra object required by the second form.',
        'The response must identify matching prototype shape and a `FunctionAST` with a body only for the definition. It must not invent an empty body for the extern.',
        'Both use `PrototypeAST("sample", ["x"])`. The definition additionally wraps that prototype with `VariableExprAST("x")` in a `FunctionAST`; the extern stops at the interface.',
      ),
      written(
        'boundary',
        'A proposed `PrototypeAST` stores only the number 2 for `def divide(numerator denominator) ...`. Explain what later source-level operation becomes harder and repair the representation.',
        'The answer must note that body variable references and readable generated argument names need the actual parameter names, not only arity. The repair stores the ordered string vector.',
        'Arity 2 can form a function type but cannot bind `numerator` and `denominator` in the body. Store `["numerator", "denominator"]`; its length still supplies the arity.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-parser-state',
    title: 'Parser Lookahead State',
    summary: 'Maintain one current token and propagate parser errors without corrupting production boundaries.',
    knowledgePointTitle: 'Single-token parser state',
    exposition: '`CurTok` is the one-token buffer shared by the tutorial parser. `getNextToken()` asks the lexer for one token, stores it in `CurTok`, and returns it. Every production routine is called with its first token current and is responsible for advancing only as its grammar requires. `LogError` and `LogErrorP` report a diagnostic and return `nullptr` of the needed AST pointer type, so callers can propagate failure immediately. This is simple recovery, not a user-friendly general parser strategy.',
    examples: [
      'Before `ParseNumberExpr` handles `8+`, `CurTok` is `tok_number` and `NumVal` is 8. After it consumes the number, `CurTok` is the ASCII value of `+`, ready for the caller.',
      'If a prototype begins with `(` instead of an identifier, `ParsePrototype` calls `LogErrorP("Expected function name in prototype")` and returns null; it does not fabricate a partial prototype.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-token-contract', 'The parser buffer stores exactly the lexer token codes and associated payload contract defined earlier.'),
    ],
    tags: ['llvm', 'parser', 'lookahead', 'errors'],
    sources: [
      source(
        'LangImpl02.rst lines 146-198, parser helpers',
        '`CurTok` and `getNextToken` provide one-token lookahead, while null-returning error helpers let production routines propagate failure across distinct AST return types.',
        'Trace or repair parser state so each routine sees the correct current token and failure remains explicit.',
      ),
    ],
    problems: [
      mc(
        'diagnose',
        'A routine calls `getNextToken()` twice before dispatching a primary expression. The input is `7+x`. What first symptom should a review expect?',
        [
          ['A', 'The parser dispatches on `+` and has skipped the numeric primary.'],
          ['B', 'The lexer merges `7` and `+` into one number token.'],
          ['C', 'The AST contains two copies of 7.'],
          ['D', 'The parser reaches EOF before reading any character.'],
        ],
        'A',
        'A follows the single-token buffer: the first advance makes 7 current and the second replaces it with `+` before the number parser can capture the payload.',
      ),
      written(
        'trace',
        'The token stream is `tok_identifier("x")`, `\')\'`, `tok_eof`. At entry to a variable-reference parser, `CurTok` is the identifier. State `CurTok` immediately after the parser consumes its production and returns the variable node.',
        'The response must leave `)` current because it is not part of the bare identifier production. It must not advance to EOF or leave the identifier current.',
        'After consuming `x`, `CurTok` is `\')\'`; the caller that owns the surrounding parenthesized production must decide how to consume it.',
      ),
      written(
        'repair',
        'A failed subparser returns a non-null placeholder `NumberExprAST(0)` after logging an error. Explain how this can corrupt a caller and give the tutorial failure contract.',
        'The answer must explain that callers interpret non-null as success and may build a valid-looking tree from invalid input. The repair is to return `nullptr` and have callers stop or recover deliberately.',
        'The placeholder makes `if (auto E = ParseExpression())` take its success path and hides the syntax failure. Error helpers should return `nullptr`, which each caller propagates unless it performs explicit recovery.',
      ),
      written(
        'boundary',
        'A parser routine needs to inspect whether the token after an identifier is `(`. Does this design require the lexer to support rewinding? Explain the state transition.',
        'The answer must say no: the identifier spelling is copied, one call advances `CurTok` to the following token, and that current token supplies the lookahead. The next token remains available to the selected branch.',
        'No rewind is needed. Copy `IdentifierStr`, call `getNextToken()`, then inspect the new `CurTok`; it is both the lookahead and the next token to be consumed by the chosen production.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-production-consumption',
    title: 'Production Boundary Discipline',
    summary: 'Consume exactly one recursive-descent production while leaving its first outside token current.',
    knowledgePointTitle: 'Exact production consumption',
    exposition: 'A recursive-descent routine consumes every token belonging to its grammar production and leaves the first token outside that production in `CurTok`. `ParseNumberExpr` captures `NumVal`, advances once, and returns a numeric node. `ParseParenExpr` consumes `(`, recursively parses an expression, requires and consumes `)`, then returns the inner expression rather than a parenthesis node. A missing close delimiter returns null through `LogError`.',
    examples: [
      'On tokens `number(6)`, `*`, `identifier(x)`, `ParseNumberExpr` returns `NumberExprAST(6)` with `*` current; it does not consume an operator owned by a higher grammar rule.',
      'On `(a+2),`, `ParseParenExpr` consumes both delimiters, returns the binary subtree for `a+2`, and leaves comma current. On `(a+2,` it reports `expected \')\'` instead.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-expression-ast', 'A production routine must know which AST object represents the construct it consumes.'),
      prerequisite('llvm-kaleidoscope-parser-state', 'Exact consumption depends on maintaining `CurTok` as the first unconsumed token and propagating null on failure.'),
    ],
    tags: ['llvm', 'parser', 'recursive-descent'],
    sources: [
      source(
        'LangImpl02.rst lines 200-261, numeric and parenthesized expression parsing',
        'Each recursive-descent routine consumes its complete production, leaves the next token current, uses recursion for nested grammar, and drops grouping parentheses from the AST.',
        'Trace a production to its return state or diagnose an over-consumption or delimiter error.',
      ),
    ],
    problems: [
      mc(
        'state',
        'At entry to `ParseParenExpr`, the remaining tokens spell `(4) - 1`. What must be current when the routine successfully returns?',
        [
          ['A', 'The opening parenthesis'],
          ['B', 'The closing parenthesis'],
          ['C', 'The minus operator'],
          ['D', 'The final number 1'],
        ],
        'C',
        'C is the first token outside the parenthesized production. Both delimiters and the inner number belong to the routine.',
      ),
      written(
        'trace',
        'Trace `ParseNumberExpr` on token `tok_number` with `NumVal = 12.5`, followed by `,`. Name the AST result and final parser state.',
        'The answer must create a number node holding 12.5 and leave comma in `CurTok`. It must not retain dependence on `NumVal` after another token can overwrite it.',
        'It copies 12.5 into `NumberExprAST`, calls `getNextToken()`, and returns the node with `CurTok = \',\'`.',
      ),
      written(
        'diagnose',
        'A parenthesis parser returns the inner AST as soon as `ParseExpression()` succeeds and never checks the next token. Show the failure on `(x+1, y)` and state the required check.',
        'The answer must explain that comma would be silently accepted as though it closed the group. The parser must require `CurTok == \')\'`, report an error otherwise, and consume the close delimiter on success.',
        'After parsing `x+1`, comma is current. Returning then would accept a malformed group; require `)` at that point, reject the comma, and advance once after the verified `)`.',
      ),
      written(
        'nested',
        'For source `((9))foo`, state how many times `ParseParenExpr` is entered, the AST it ultimately returns, and the token left current.',
        'The response must identify two recursive parenthesis parses, one numeric AST with value 9, and identifier `foo` current after both close delimiters are consumed.',
        'The routine is entered twice. Both levels return the same `NumberExprAST(9)`, and after the outer `)` is consumed `CurTok` is `tok_identifier` with payload `foo`.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-identifier-expression-parsing',
    title: 'Identifier Expression Parsing',
    summary: 'Use one-token lookahead to distinguish a variable reference from a checked argument-list call.',
    knowledgePointTitle: 'Identifier call disambiguation',
    exposition: '`ParseIdentifierExpr` copies the current identifier name and advances. If the following token is not `(`, it returns a variable-reference node and leaves that token current. If `(` follows, it parses zero or more comma-separated expressions until `)`, rejecting a missing comma or close delimiter, then returns a call node with ordered arguments. Recursive expression parsing allows nested calls and arbitrary argument expressions.',
    examples: [
      'For `scale+1`, the copied name is `scale`; lookahead sees `+`, so the result is `VariableExprAST("scale")` and `+` remains current.',
      'For `scale(2, offset(x))`, lookahead sees `(`, and the routine returns `CallExprAST("scale", [Number(2), Call("offset", [Variable("x")])])` after consuming the final `)`.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-production-consumption', 'The call branch must delegate each argument to an exact-consuming expression routine and leave the surrounding token intact.'),
    ],
    tags: ['llvm', 'parser', 'calls'],
    sources: [
      source(
        'LangImpl02.rst lines 263-311, identifier expression production',
        'One-token lookahead after an identifier selects a variable node or parses a comma-delimited call argument list with recursive expressions and delimiter errors.',
        'Derive the selected AST branch and final token for a fresh identifier expression.',
      ),
    ],
    problems: [
      mc(
        'classify',
        'After copying name `run`, lookahead is `)`. What should `ParseIdentifierExpr` do?',
        [
          ['A', 'Return a zero-argument call and consume `)`.'],
          ['B', 'Return a variable reference and leave `)` current.'],
          ['C', 'Report a missing opening parenthesis.'],
          ['D', 'Discard the identifier as an empty argument.'],
        ],
        'B',
        'B follows the grammar: only an immediate `(` selects a call. The close delimiter belongs to an enclosing production.',
      ),
      written(
        'outline',
        'Give the AST outline for `outer(inner(), 3+x)` and state the order of the outer call arguments.',
        'The response must produce outer call arguments `[Call("inner", []), Binary(\'+\', Number(3), Variable("x"))]` in that order.',
        '`CallExprAST("outer", [CallExprAST("inner", []), BinaryExprAST(\'+\', NumberExprAST(3), VariableExprAST("x"))])`.',
      ),
      written(
        'diagnose',
        'The parser accepts `mix(a b)` as a two-argument call. Identify the missing validation and give the error condition after parsing argument `a`.',
        'The answer must say that after a completed argument the current token must be either `)` or comma. Since `b` is current, the parser should report `Expected \')\' or \',\' in argument list` rather than start another argument.',
        'After `a`, `CurTok` is identifier `b`, neither `)` nor `,`. The routine must reject the list at that point; adjacency alone is not an argument separator for calls.',
      ),
      written(
        'boundary',
        'Compare parsing `zero()` with `zero(,)`. State why only one is a valid zero-argument call.',
        'The answer must say an immediate `)` after `(` denotes an empty list. A leading comma is neither an expression nor a closing delimiter and must fail argument parsing.',
        '`zero()` is valid because the first token inside is `)`, so the argument vector stays empty. `zero(,)` begins with comma, which cannot start an argument expression.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-primary-dispatch',
    title: 'Primary Expression Dispatch',
    summary: 'Route each primary-leading token to exactly one production parser and reject unsupported starts.',
    knowledgePointTitle: 'Token-directed primary routing',
    exposition: '`ParsePrimary` is the common entry point for basic atomic expressions. It examines `CurTok` without consuming it and delegates identifiers, numeric literals, and opening parentheses to their dedicated routines. Those routines rely on being called only for their expected leading token. Any other current token produces `unknown token when expecting an expression`. Later language extensions add new primary-leading keywords to this switch.',
    examples: [
      'With `CurTok = tok_number` and `NumVal = 5`, dispatch calls `ParseNumberExpr`; that callee copies 5 and advances.',
      'With `CurTok = \')\'`, no primary production begins, so dispatch reports an error. The caller may use that failure to diagnose a missing expression before the delimiter.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-identifier-expression-parsing', 'The common dispatcher can safely route identifiers only after the identifier parser handles both reference and call continuations.'),
    ],
    tags: ['llvm', 'parser', 'grammar'],
    sources: [
      source(
        'LangImpl02.rst lines 313-345, primary expression entry point',
        'A token-directed switch delegates each supported primary start to its production parser and rejects every other start without pre-consuming it.',
        'Select or repair primary dispatch for a supplied current token.',
      ),
    ],
    problems: [
      mc(
        'route',
        'Which callee should receive input whose current token is `(`?',
        [
          ['A', '`ParseIdentifierExpr`'],
          ['B', '`ParseNumberExpr`'],
          ['C', '`ParseBinOpRHS`'],
          ['D', '`ParseParenExpr`'],
        ],
        'D',
        'D owns the grammar production beginning with an opening delimiter and will recursively parse its contents.',
      ),
      written(
        'trace',
        'For the token sequence `tok_identifier("f")`, `(`, `tok_number(1)`, `)`, state the dispatch path beginning at `ParsePrimary` and the resulting root node.',
        'The response must route Primary to IdentifierExpr, whose lookahead selects the call branch, and return a `CallExprAST` named f with one numeric argument.',
        '`ParsePrimary → ParseIdentifierExpr → call-list branch`, yielding `CallExprAST("f", [NumberExprAST(1)])`.',
      ),
      written(
        'repair',
        'A dispatcher calls `getNextToken()` before switching, so source `(2)` is switched on `tok_number` rather than `(`. Explain the ownership violation and repair it.',
        'The answer must say dispatch should inspect the production-leading token without consuming it; the selected production owns that token. Remove the pre-advance and let `ParseParenExpr` consume `(`.',
        'The dispatcher stole the opener that tells it which grammar rule applies. Switch directly on the current `(` and delegate; `ParseParenExpr` performs the first advance.',
      ),
      written(
        'boundary',
        'At this chapter, `CurTok` is the ASCII value of `-` at the start of `-3`. Predict the result and explain why arithmetic subtraction support does not yet make this a primary.',
        'The answer must report an unknown-token expression error because no unary production exists yet. Binary `-` requires an already-parsed LHS and therefore cannot start a basic primary.',
        'Primary dispatch fails on `-`. The language currently knows `-` only as a binary separator after a left expression; unary operators are added in Chapter 6.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-precedence-table',
    title: 'Operator Precedence Lookup',
    summary: 'Classify the pending token as a declared binary operator with a usable binding strength.',
    knowledgePointTitle: 'Declared binding strength',
    exposition: '`BinopPrecedence` maps operator characters to positive integer strengths; larger numbers bind more tightly. The tutorial initializes `<` at 10, `+` and `-` at 20, and `*` at 40. `GetTokPrecedence` returns `-1` when `CurTok` is not ASCII or when the map value is nonpositive, so an undeclared punctuation token terminates the binary pair stream rather than becoming an operator. The parsing algorithm depends on relative values, not these particular characters.',
    examples: [
      'With `CurTok = \'+\'`, lookup returns 20. With minimum accepted precedence 0, the parser may consume it; with minimum 40, it must stop before it.',
      'With `CurTok = \')\'`, a default-inserted map value is 0, so lookup returns -1. The close delimiter remains for the enclosing parenthesis parser.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-parser-state', 'Precedence lookup reads the current lexer code and must preserve it when the token is not a usable binary operator.'),
    ],
    tags: ['llvm', 'parser', 'precedence'],
    sources: [
      source(
        'LangImpl02.rst lines 347-396, precedence map and lookup',
        'Positive precedence values declare binary operators, larger values bind tighter, and `GetTokPrecedence` maps non-operators or nonpositive entries to -1.',
        'Determine whether a pending token may be consumed at a supplied minimum precedence.',
      ),
    ],
    problems: [
      mc(
        'classify',
        'A new operator `@` is stored with precedence 30. At a recursive call whose minimum is 31, what should lookup cause the parser to do?',
        [
          ['A', 'Consume `@` because every declared operator is accepted.'],
          ['B', 'Stop and return the accumulated LHS because 30 is below the minimum.'],
          ['C', 'Change `@` to precedence 31 automatically.'],
          ['D', 'Treat `@` as a primary expression.'],
        ],
        'B',
        'B applies the minimum-binding threshold. Declaration makes `@` eligible in general, not eligible inside every tighter recursive context.',
      ),
      written(
        'table',
        'Set precedence values so `^` binds more tightly than `*`, while `?` binds less tightly than `<`. Give one valid pair of positive values using the tutorial table.',
        'The response must choose `^ > 40` and `? < 10` but positive. Any such integers are acceptable because only relative ordering matters.',
        'One valid choice is `BinopPrecedence[\'^\'] = 50` and `BinopPrecedence[\'?\'] = 5`.',
      ),
      written(
        'trace',
        'Report `GetTokPrecedence()` for these current tokens under the basic table: `*`, `,`, and `tok_identifier`.',
        'The response must give 40 for `*` and -1 for both comma and the non-ASCII enum token. It must not infer operator status from punctuation alone.',
        '`* → 40`; `, → -1` because its map entry is nonpositive; `tok_identifier → -1` because it is not an ASCII operator token.',
      ),
      written(
        'boundary',
        'A maintainer stores precedence 0 for `%` intending it to be the weakest operator. Predict the actual parser classification and give the smallest usable repair.',
        'The answer must say `%` is treated as not a binary operator because values `<= 0` map to -1. The repair is any positive precedence, minimally 1.',
        'Precedence 0 disables `%`; `GetTokPrecedence` returns -1. Store 1 if it should be a declared lowest-binding operator.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-precedence-climbing',
    title: 'Precedence Climbing',
    summary: 'Build the correct binary-expression tree by recursively grouping only tighter pending operators.',
    knowledgePointTitle: 'Tighter-RHS recursion',
    exposition: '`ParseExpression` parses one primary as `LHS`, then calls `ParseBinOpRHS(0, LHS)`. The RHS routine treats the rest as `[operator, primary]` pairs. It stops when the pending operator precedence is below its minimum. After consuming one operator and primary RHS, it looks ahead: if the next operator binds more tightly, it recursively parses that tighter sequence with minimum `TokPrec + 1`; otherwise it immediately merges the current LHS and RHS. Equal-precedence operators therefore associate left in this implementation.',
    examples: [
      '`a+b*c` first sees `+` at 20, then sees `*` at 40 after `b`; recursive parsing groups `b*c`, so the final tree is `+(a, *(b,c))`.',
      '`a-b-c` sees equal precedence after the first RHS. Because 20 is not less than 20, it merges `a-b` immediately, then merges the second `-`, producing `-(-(a,b),c)`.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-primary-dispatch', 'Precedence climbing consumes a stream of already-supported primary expressions between operators.'),
      prerequisite('llvm-kaleidoscope-precedence-table', 'The recursion decision requires classifying each pending operator by its relative binding strength.'),
    ],
    tags: ['llvm', 'parser', 'precedence', 'algorithms'],
    sources: [
      source(
        'LangImpl02.rst lines 398-554, binary expression parser',
        'The precedence-climbing parser consumes operator/primary pairs, recurses on a tighter pending operator with `TokPrec+1`, and makes equal-precedence operators left associative.',
        'Trace the algorithm to construct or diagnose a binary-expression tree.',
      ),
    ],
    problems: [
      mc(
        'group',
        'Using `<` at 10, `+` at 20, and `*` at 40, which tree is produced for `a<b+c*d`?',
        [
          ['A', '`*(+(<(a,b),c),d)`'],
          ['B', '`+(<(a,b),*(c,d))`'],
          ['C', '`<(a, +(b, *(c,d)))`'],
          ['D', '`<(+(a,b), *(c,d))`'],
        ],
        'C',
        'C nests both tighter operations on the RHS of `<`, with multiplication nested inside addition.',
      ),
      written(
        'trace',
        'Trace only the recursive grouping decisions for `p+q*r-s`. Give the final tree outline and identify the one lookahead that triggers recursion.',
        'The response must produce `-(+(p, *(q,r)), s)` and identify `*` after `q` as tighter than the current `+`. The later `-` is equal to `+` and does not enter the tighter recursion.',
        'After `+ q`, lookahead `*` has 40 versus 20, so recursion returns `*(q,r)`. The parser merges `+(p,*(q,r))`; equal-precedence `-` then merges on the left, giving `-(+(p,*(q,r)),s)`.',
      ),
      written(
        'diagnose',
        'A buggy implementation recurses when `TokPrec <= NextPrec` instead of only when `TokPrec < NextPrec`. Show the changed grouping for `a-b-c`.',
        'The answer must explain that equality now recurses, grouping the right pair and producing `a-(b-c)` rather than the tutorial\'s left-associated `(a-b)-c`.',
        'At the first `-`, the next `-` has equal precedence, so the buggy `<=` condition parses `b-c` as the RHS. The result becomes `-(a, -(b,c))`.',
      ),
      written(
        'boundary',
        'The pending token after a parsed LHS is `)`, so precedence lookup returns -1. Explain why `ParseBinOpRHS(0, LHS)` must return without consuming it.',
        'The answer must compare -1 with minimum 0, return the accumulated LHS, and leave `)` for the enclosing parenthesis production. Consuming it would violate grammar ownership.',
        'Because -1 is below 0, the binary sequence is empty at that point. The routine returns `LHS`; `ParseParenExpr` still owns and validates the `)`.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-function-form-parsing',
    title: 'Function Form Parsing',
    summary: 'Compose prototypes and expressions into definitions, externs, or anonymous top-level functions.',
    knowledgePointTitle: 'Function-form composition',
    exposition: '`ParsePrototype` requires a function name, `(`, zero or more identifier parameter names, and `)`. `ParseDefinition` consumes `def`, parses that prototype, then parses one body expression into a `FunctionAST`. `ParseExtern` consumes `extern` and returns only a prototype. `ParseTopLevelExpr` wraps an arbitrary expression in a zero-argument prototype named `__anon_expr`, giving later code generation one uniform function-shaped unit.',
    examples: [
      '`def add(x y) x+y;` parses as a function whose prototype names `add`, `x`, and `y`, and whose body is a binary expression. The semicolon remains for top-level handling.',
      'Input `sin(0.5);` at top level becomes a function AST with prototype `__anon_expr()` and a call-expression body, even though the user did not write `def`.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-function-ast', 'Function-form parsing must know the separate prototype and body objects it is constructing.'),
      prerequisite('llvm-kaleidoscope-precedence-climbing', 'Definitions and top-level forms require a complete expression parser for their bodies.'),
    ],
    tags: ['llvm', 'parser', 'functions', 'repl'],
    sources: [
      source(
        'LangImpl02.rst lines 561-639, remaining grammar forms',
        'Prototype parsing supplies definitions and externs, while top-level expressions are normalized into anonymous nullary functions for uniform downstream handling.',
        'Parse a supplied top-level form into the correct prototype and optional body objects.',
      ),
    ],
    problems: [
      mc(
        'classify',
        'What AST product should `extern noise(seed);` create?',
        [
          ['A', 'A `FunctionAST` whose body is numeric zero'],
          ['B', 'A `CallExprAST` invoking `noise`'],
          ['C', 'A `PrototypeAST` named `noise` with parameter `seed` and no body'],
          ['D', 'An anonymous function named `__anon_expr`'],
        ],
        'C',
        'C is the declaration-only product. Adding a body or call would claim behavior absent from the source.',
      ),
      written(
        'trace',
        'Parse the high-level structure of `def constant() 6;`. Name the prototype fields, body node, and token left after the definition parser succeeds.',
        'The answer must give name `constant`, empty parameter list, numeric body 6, and semicolon current after expression parsing.',
        'The result is `FunctionAST(PrototypeAST("constant", []), NumberExprAST(6))`; `CurTok` is `;` for the driver.',
      ),
      written(
        'normalize',
        'Show how the parser normalizes the top-level expression `4*radius` for downstream code generation.',
        'The response must wrap the binary expression in a `FunctionAST` whose prototype is named `__anon_expr` and has zero parameters.',
        '`FunctionAST(PrototypeAST("__anon_expr", []), BinaryExprAST(\'*\', NumberExprAST(4), VariableExprAST("radius")))`.',
      ),
      written(
        'boundary',
        'The prototype source is `pair(x, y)`, but the tutorial grammar is `id \'(\' id* \')\'`. Predict the parser failure point and explain the mismatch.',
        'The answer must say the prototype loop accepts `x` then stops on comma; because `CurTok` is not `)`, it reports an expected-close error. It must distinguish this space-separated prototype grammar from comma-separated call arguments.',
        'After collecting `x`, comma ends the identifier loop. The required next token is `)`, so the comma causes `Expected \')\' in prototype`; commas belong to call lists, not this prototype grammar.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-top-level-driver',
    title: 'Top-Level Parser Driver',
    summary: 'Dispatch complete input forms and use semicolons to mark interactive expression boundaries.',
    knowledgePointTitle: 'Top-level form dispatch',
    exposition: 'The driver loop examines `CurTok`: EOF exits; a semicolon is ignored by consuming it; `def` invokes definition handling; `extern` invokes declaration handling; every other token starts a top-level expression. A semicolon is useful in an interactive stream because a newline alone does not prove an expression has ended: a following line could continue with a binary operator. Handlers perform limited recovery by skipping a token after failure.',
    examples: [
      'For `4+5;`, expression handling stops with `;` current, and the next driver iteration consumes it. The delimiter tells the user and parser that no following `*6` belongs to the same expression.',
      'For `extern cos(x); def use(v) cos(v);`, dispatch selects extern handling, consumes its separator on the next iteration, then selects definition handling.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-function-form-parsing', 'The driver can dispatch only after definitions, externs, and normalized top-level expressions each have a complete parser.'),
    ],
    tags: ['llvm', 'parser', 'driver', 'repl'],
    sources: [
      source(
        'LangImpl02.rst lines 641-714, driver and conclusions',
        'The top-level loop dispatches definitions, externs, expressions, separators, or EOF; semicolons disambiguate interactive expression completion while simple handlers report parse success or failure.',
        'Trace a mixed input stream through driver dispatch and diagnose an incorrect boundary decision.',
      ),
    ],
    problems: [
      mc(
        'dispatch',
        'At the start of a driver iteration, `CurTok` is `tok_number`. Which handler is selected?',
        [
          ['A', '`HandleDefinition`'],
          ['B', '`HandleExtern`'],
          ['C', 'Immediate loop exit'],
          ['D', '`HandleTopLevelExpression`'],
        ],
        'D',
        'D is the default branch for any token that can begin an expression but is neither `def`, `extern`, separator, nor EOF.',
      ),
      written(
        'sequence',
        'A driver receives `;;extern ping(x);ping(2);`. Record its actions from the first semicolon through the final separator.',
        'The answer must consume two separators, handle one extern, consume its separator, handle one top-level expression, then consume its separator, in that order.',
        'consume `;`; consume `;`; call `HandleExtern`; consume `;`; call `HandleTopLevelExpression`; consume `;`.',
      ),
      written(
        'explain',
        'A REPL treats newline as an unconditional end marker. The user enters `4+5` on one line and `*6;` on the next. Explain the semantic choice the tutorial avoids by using an explicit separator.',
        'The answer must say the two lines could form `(4+5)*6` under the expression grammar, so newline termination would prematurely commit to `4+5`. Semicolon makes the user choose the boundary.',
        'After `4+5`, a pending `*6` can still extend the same expression. Treating newline as final would evaluate 9 instead of parsing `(4+5)*6`; `;` explicitly closes the first form.',
      ),
      written(
        'boundary',
        'The current token is `tok_eof` immediately after a successful expression with no semicolon in a file. Should the driver invent an error for the missing separator? Apply the shown dispatch rules.',
        'The response must say no: expression parsing may end when no binary operator remains, and a later driver iteration exits on EOF. Semicolons are accepted interactive delimiters, not declared mandatory after every form in this loop.',
        'No. The expression can finish at EOF, and the next loop iteration returns on `tok_eof`; the driver does not require a synthetic semicolon error.',
      ),
    ],
  },
];
