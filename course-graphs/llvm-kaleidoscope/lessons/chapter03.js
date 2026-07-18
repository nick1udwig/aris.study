'use strict';

const { mc, written, prerequisite, source } = require('./helpers');

module.exports = [
  {
    id: 'llvm-kaleidoscope-codegen-state',
    title: 'LLVM Codegen State',
    summary: 'Select the LLVM state object that owns, inserts, contains, or names generated IR.',
    knowledgePointTitle: 'Codegen object roles',
    exposition: 'The tutorial adds a virtual `codegen()` method to each AST class and uses four shared objects. `LLVMContext` owns core uniqued structures such as types and constants. `IRBuilder` remembers an insertion point and creates instructions there. `Module` owns functions, globals, and the generated IR, so AST codegen may return raw `Value*` pointers owned by the module. `NamedValues` is the current-scope symbol table from source names to their LLVM representation. `LogErrorV` reports a code-generation error and returns null.',
    examples: [
      'If an `fadd` appears in the wrong basic block, inspect the `IRBuilder` insertion point; the module owns the instruction but does not choose its position.',
      'If `VariableExprAST("width")` cannot find a function parameter, inspect `NamedValues`; creating another `LLVMContext` would not bind the source name.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-function-ast', 'AST-directed code generation requires the expression, prototype, and function node boundaries that receive `codegen()` methods.'),
    ],
    tags: ['llvm', 'codegen', 'api'],
    sources: [
      source(
        'LangImpl03.rst lines 25-50 and 63-113, code-generation setup',
        'Virtual AST codegen uses a context, insertion-point builder, owning module, current-scope symbol table, and null-returning error helper with distinct responsibilities.',
        'Localize a generation task or failure to the responsible LLVM state object.',
      ),
    ],
    problems: [
      mc(
        'localize',
        'Generated instructions are valid but appear after the terminator of the wrong block. Which state object was most directly misconfigured?',
        [
          ['A', '`NamedValues`'],
          ['B', '`IRBuilder`'],
          ['C', '`LLVMContext`'],
          ['D', '`PrototypeAST`'],
        ],
        'B',
        'The builder owns the current insertion location. The symbol table resolves names, the context owns shared structures, and the prototype describes a function interface.',
      ),
      written(
        'map',
        'Map each task to one object: own the generated function, create an `fmul` at the current location, resolve source name `x`, and obtain the canonical double type.',
        'The response must map ownership to Module, instruction creation/placement to IRBuilder, source-name lookup to NamedValues, and canonical type access to LLVMContext.',
        'Module owns the function; IRBuilder creates and inserts `fmul`; NamedValues resolves `x`; LLVMContext supplies the canonical double type table.',
      ),
      written(
        'diagnose',
        'A developer returns `std::unique_ptr<Value>` from every expression `codegen()` method. Explain why that ownership model conflicts with the tutorial setup.',
        'The answer must state that LLVM IR values are owned within the Module/context-managed IR graph, so expression codegen returns a non-owning raw pointer. It should not propose deleting the instruction when the AST node dies.',
        'The newly created Value belongs to the module IR, not to the AST caller. Returning `Value*` exposes the result without transferring ownership; a `unique_ptr<Value>` could incorrectly delete module-owned IR.',
      ),
      written(
        'boundary',
        'A module contains a function named `area`, but `NamedValues` has no entry named `area`. Is that alone a missing-variable error for `area(2)`? Identify the lookup domains involved.',
        'The answer must distinguish function lookup in the Module from local variable lookup in NamedValues. A call may resolve `area` as a function even though it is not a local variable.',
        'No. `area(2)` resolves its callee through the module function table; `NamedValues` is for expression variables in the current function. The absent local binding matters only for a variable reference.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-ssa-values',
    title: 'LLVM SSA Values',
    summary: 'Interpret an LLVM `Value` as an immutable SSA result produced when its defining instruction executes.',
    knowledgePointTitle: 'Immutable SSA result identity',
    exposition: 'Expression codegen returns an LLVM `Value*`, which commonly denotes an SSA register-like result. An SSA value has one definition in the IR; it is computed whenever that defining instruction executes, but the identity is never reassigned to a different definition. Repeated execution of a loop instruction can produce a new runtime result on each iteration without violating SSA. Source-level mutation later requires memory or newly defined SSA values rather than changing an existing `Value` object.',
    examples: [
      'In `%sum = fadd double %a, %b`, `%sum` is defined once by that instruction. Executing the function for different arguments changes the runtime number computed, not the SSA definition of `%sum`.',
      'Writing `%x = fadd ...` and later `%x = fmul ...` in the same function is not valid SSA. The second result needs another identity such as `%x2`, with control-flow merging represented explicitly when needed.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-codegen-state', 'Interpreting a returned `Value*` requires first knowing how generated values live in the module IR.'),
    ],
    tags: ['llvm', 'ssa', 'ir'],
    sources: [
      source(
        'LangImpl03.rst lines 51-61, LLVM Value and SSA introduction',
        'LLVM `Value` objects represent immutable SSA definitions whose instructions may execute repeatedly without the definitions being reassigned.',
        'Distinguish runtime re-execution from an invalid second SSA definition.',
      ),
    ],
    problems: [
      mc(
        'discriminate',
        'Which trace is compatible with SSA identity?',
        [
          ['A', '`%r` is defined by `fadd`, then the same `%r` name is redefined by `fmul`.'],
          ['B', '`%r = fadd` executes on three loop iterations and computes three runtime numbers from one IR definition.'],
          ['C', 'A store changes the defining instruction attached to `%r`.'],
          ['D', 'A branch silently changes `%r` to refer to whichever operand was assigned last.'],
        ],
        'B',
        'B repeats one definition dynamically. The other choices describe reassignment or hidden merging that SSA does not permit.',
      ),
      written(
        'repair',
        'Repair this invalid outline while preserving both computations: `%v = fadd double %a, %b`; `%v = fmul double %v, 2.0`; `ret double %v`.',
        'The response must give the multiply a fresh SSA name and use the add result as its operand; the return must use the multiply result. Equivalent names are acceptable.',
        '`%v = fadd double %a, %b`; `%v2 = fmul double %v, 2.0`; `ret double %v2`.',
      ),
      written(
        'explain',
        'A loop executes `%next = fadd double %i, 1.0` five times. Explain why five computed values do not imply five IR definitions of `%next`.',
        'The answer must separate static IR from dynamic execution: one instruction and one SSA identity execute on five visits, producing a runtime result per visit.',
        'The function contains one `%next` definition. Control revisits that instruction five times, so the machine computes five dynamic results from the same static SSA definition.',
      ),
      written(
        'boundary',
        'A source variable named `count` is assigned twice. May the frontend model both assignments by mutating one existing LLVM `Value` in place? Give one valid lowering direction without detailing its later implementation.',
        'The answer must say no and propose either memory with stores/loads or distinct SSA definitions plus an appropriate merge. It must not claim source names and SSA identities have the same mutation semantics.',
        'No. Lower `count` to a memory location updated by stores, or create fresh SSA definitions and merge control-flow values; do not redefine one LLVM SSA value.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-constant-codegen',
    title: 'Floating Constant Codegen',
    summary: 'Lower a numeric AST value to the canonical LLVM floating-point constant representation.',
    knowledgePointTitle: 'Canonical floating constants',
    exposition: '`NumberExprAST::codegen()` wraps its stored double in `APFloat` and requests a `ConstantFP` from the current `LLVMContext`. LLVM constants are uniqued: structurally identical constants in one context can share a canonical object, so the API uses `ConstantFP::get` rather than caller-owned construction. Codegen emits no runtime instruction when the expression is already a constant value.',
    examples: [
      '`NumberExprAST(2.5)` returns `ConstantFP::get(*TheContext, APFloat(2.5))`; no builder insertion point is needed to create an arithmetic instruction.',
      'Two numeric AST nodes both holding 0.0 may receive the same uniqued LLVM constant object in one context. Their separate source occurrences do not require separately allocated constant instructions.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-ssa-values', 'A constant is an LLVM value whose canonical identity must be distinguished from a mutable source storage location.'),
    ],
    tags: ['llvm', 'codegen', 'constants'],
    sources: [
      source(
        'LangImpl03.rst lines 115-135, numeric expression codegen',
        'Numeric AST nodes use `APFloat` and `ConstantFP::get`; LLVM uniques constants so callers request rather than own duplicate constant objects.',
        'Choose or diagnose constant construction for a supplied numeric AST value.',
      ),
    ],
    problems: [
      mc(
        'select',
        'Which implementation matches `NumberExprAST(1.25)::codegen()`?',
        [
          ['A', 'Insert an `alloca`, store 1.25, and return the address.'],
          ['B', 'Return `ConstantFP::get(*TheContext, APFloat(1.25))`.'],
          ['C', 'Look up string `"1.25"` in `NamedValues`.'],
          ['D', 'Create a zero-argument LLVM function returning 1.25.'],
        ],
        'B',
        'B directly represents the value as the tutorial constant class. The other options introduce storage, a source-name lookup, or a function wrapper not owned by this leaf.',
      ),
      written(
        'trace',
        'Lower AST outline `Binary(+ , Number(4.0), Number(6.0))` only through its two leaf calls. State what each leaf returns before the binary node acts.',
        'The response must return two `ConstantFP` values corresponding to 4.0 and 6.0; it must not perform the addition in the leaf routines.',
        'The left leaf requests `ConstantFP(APFloat(4.0))`; the right requests `ConstantFP(APFloat(6.0))`. Their parent decides whether to emit or fold the addition.',
      ),
      written(
        'diagnose',
        'A frontend uses `new ConstantFP(...)` for every numeric occurrence and lets each AST node delete it. Identify both contract violations.',
        'The answer must mention that constants are obtained through the uniquing `get` API and owned by LLVM context/module infrastructure, so AST nodes should neither force duplicates nor delete returned IR values.',
        'Use `ConstantFP::get` so the context can canonicalize identical constants. Return the non-owning `Value*`; the AST must not delete context-owned IR objects.',
      ),
      written(
        'boundary',
        'Does requesting a constant require the builder to have a valid basic-block insertion point? Explain the difference from creating `fadd`.',
        'The answer must say no for a uniqued constant and yes for an instruction such as `fadd`, which is inserted at the builder location.',
        'No insertion point is needed to request `ConstantFP`. An `fadd` is an instruction with control-flow position, so `IRBuilder` must know which block receives it.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-variable-codegen',
    title: 'Variable Reference Codegen',
    summary: 'Resolve a source variable name to its current LLVM value or report an undeclared reference.',
    knowledgePointTitle: 'Scoped value lookup',
    exposition: 'In the initial functional language, `VariableExprAST::codegen()` looks up its stored source name in `NamedValues`. The map contains the current function parameters at this stage. A successful lookup returns the already-emitted LLVM value; a missing or null entry reports `Unknown variable name`. The leaf does not create a new instruction or search the module function table.',
    examples: [
      'While generating `def id(x) x;`, function setup maps `"x"` to the LLVM argument. The body variable node returns that argument value directly.',
      'While generating `def bad(x) y;`, no `"y"` binding exists, so variable codegen returns null after an unknown-name diagnostic rather than inventing a global or constant.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-ssa-values', 'The symbol table returns an existing LLVM SSA value, so its immutable definition semantics must already be understood.'),
    ],
    tags: ['llvm', 'codegen', 'symbols'],
    sources: [
      source(
        'LangImpl03.rst lines 136-155, variable expression codegen',
        'Initial variable references resolve through `NamedValues`, which contains function arguments, and unknown source names produce a null codegen result.',
        'Resolve or reject a variable-reference AST in a supplied function scope.',
      ),
    ],
    problems: [
      mc(
        'resolve',
        '`NamedValues` contains `u → %arg0` and `v → %arg1`. What does codegen for `VariableExprAST("v")` return?',
        [
          ['A', 'A new load instruction named `v`'],
          ['B', '`%arg0` because it was inserted first'],
          ['C', '`%arg1`'],
          ['D', 'A module function named `v`'],
        ],
        'C',
        'C is the value stored under the exact source name. This chapter has no variable stack slots yet, so no load is created.',
      ),
      written(
        'trace',
        'For `def choose(left right) right;`, state the symbol-table entries installed before body codegen and the value returned by the body node.',
        'The response must map each parameter name to its corresponding LLVM argument and return the `right` argument value for the body.',
        '`NamedValues["left"] = %left` and `NamedValues["right"] = %right`; the body resolves `right` and returns `%right`.',
      ),
      written(
        'diagnose',
        'A function generator forgets to clear `NamedValues` between functions. After generating `f(old)`, it generates `g(new) old`. Explain the false success and repair the scope transition.',
        'The answer must identify the leaked `old` binding from the previous function and require clearing/repopulating the map with only the current function arguments before body codegen.',
        '`g` incorrectly sees `%old` owned by `f`, possibly creating cross-function invalid IR. Clear `NamedValues`, then insert only `g`\'s argument `new` before generating its body.',
      ),
      written(
        'boundary',
        'The module contains an external function named `cos`, but the current function has no parameter named `cos`. What happens for bare expression `cos` rather than `cos(x)`?',
        'The answer must report an unknown variable for the bare name. Function-table presence affects a call AST, not a `VariableExprAST`.',
        'Bare `cos` is a variable reference, so `NamedValues` lookup fails. Only `cos(x)` creates a call node that searches the module function table.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-arithmetic-codegen',
    title: 'Arithmetic Instruction Codegen',
    summary: 'Recursively lower a binary arithmetic node to the correctly typed LLVM floating instruction.',
    knowledgePointTitle: 'Recursive arithmetic emission',
    exposition: 'Binary arithmetic codegen recursively generates the left operand and then the right operand, propagating null if either fails. It dispatches `+`, `-`, and `*` to `CreateFAdd`, `CreateFSub`, and `CreateFMul` because all Kaleidoscope values are doubles. `IRBuilder` inserts the instruction at its current location and accepts a readable name hint; LLVM makes duplicate hints unique. LLVM verifies that operand and result types obey each instruction contract.',
    examples: [
      'For `x*2`, codegen resolves `%x`, obtains a double constant 2.0, then inserts `%multmp = fmul double %x, 2.0` at the builder point.',
      'For `(a+b)-c`, the left subtree first emits an `fadd`; the root then emits `fsub` using that add result as LHS and `%c` as RHS, preserving noncommutative operand order.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-constant-codegen', 'Arithmetic operands may be numeric leaves that must already lower to double constants.'),
      prerequisite('llvm-kaleidoscope-variable-codegen', 'Arithmetic operands may be source variables that must already resolve to current LLVM values.'),
    ],
    tags: ['llvm', 'codegen', 'arithmetic'],
    sources: [
      source(
        'LangImpl03.rst lines 156-205, binary arithmetic codegen',
        'Binary codegen recursively emits operands, selects floating arithmetic instructions, relies on strict LLVM type rules, and uses optional automatically uniqued name hints.',
        'Predict or repair the instruction sequence emitted for a fresh arithmetic AST.',
      ),
    ],
    problems: [
      mc(
        'select',
        'Which builder call correctly lowers a binary `-` node whose generated operands are `L` and `R`?',
        [
          ['A', '`CreateFSub(L, R, "subtmp")`'],
          ['B', '`CreateFSub(R, L, "subtmp")`'],
          ['C', '`CreateSub(L, R, "subtmp")` using integer arithmetic'],
          ['D', '`CreateFAdd(L, R, "subtmp")`'],
        ],
        'A',
        'A preserves operand order and chooses the floating-point subtraction required by the uniform double language.',
      ),
      written(
        'trace',
        'Give the dependency-ordered LLVM instruction outline for body `(x+1)*(x-1)`. Constants and argument references may be abbreviated.',
        'The response must emit one fadd and one fsub before an fmul that consumes both results. Equivalent SSA names are acceptable.',
        '`%a = fadd double %x, 1.0`; `%b = fsub double %x, 1.0`; `%product = fmul double %a, %b`.',
      ),
      written(
        'diagnose',
        'The LHS codegen of `missing+2` returns null, but the binary routine still calls `CreateFAdd(nullptr, constant2)`. Explain the required short-circuit.',
        'The answer must require checking both recursively generated operands and returning null before building an instruction if either failed.',
        'Operand failure already makes the binary expression invalid. After generating LHS and RHS, test `if (!L || !R) return nullptr;`; do not insert an instruction with a null operand.',
      ),
      written(
        'boundary',
        'Two different additions both request the hint `addtmp`. Must the frontend manually rename the second one? State LLVM\'s behavior and the semantic importance of the names.',
        'The answer must say LLVM will make local names unique with numeric suffixes and that names are readability hints, not semantic identifiers chosen by the source.',
        'No. LLVM may print `%addtmp` and `%addtmp1`; the operands and use-def graph determine semantics, while the hints only improve IR readability.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-comparison-codegen',
    title: 'Comparison Result Normalization',
    summary: 'Lower `<` to an LLVM comparison and normalize its one-bit result to a Kaleidoscope double.',
    knowledgePointTitle: 'Unsigned boolean conversion',
    exposition: 'LLVM `fcmp` returns an `i1`, but every Kaleidoscope expression must produce a double. The `<` implementation creates `fcmp ult` and then applies unsigned-integer-to-floating conversion, yielding 0.0 for false or 1.0 for true. Using signed conversion would interpret one-bit true as signed -1 and produce -1.0. The two-instruction sequence bridges LLVM\'s typed boolean result to the source language\'s numeric truth values.',
    examples: [
      'For `2<5`, `fcmp ult` yields `i1 1`; `uitofp` treats that bit as unsigned one and returns double 1.0.',
      'For `7<3`, comparison yields `i1 0`, so both unsigned and signed conversion produce 0.0; the signed-conversion defect appears only on true.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-arithmetic-codegen', 'Comparison codegen uses the same recursive operand emission and strict type discipline as arithmetic binary nodes.'),
    ],
    tags: ['llvm', 'codegen', 'comparison', 'types'],
    sources: [
      source(
        'LangImpl03.rst lines 164-216, less-than emission',
        'LLVM floating comparison returns `i1`, so Kaleidoscope uses `uitofp` rather than `sitofp` to obtain numeric boolean values 0.0 and 1.0.',
        'Trace or repair the typed conversion from an LLVM comparison to the source-language result.',
      ),
    ],
    problems: [
      mc(
        'diagnose',
        'A true `<` expression evaluates to -1.0 while false evaluates to 0.0. Which lowering choice most directly caused this?',
        [
          ['A', 'The comparison operands were emitted right before left.'],
          ['B', 'The result used `sitofp` on one-bit true.'],
          ['C', 'The result used `uitofp` on one-bit true.'],
          ['D', 'The instruction name was `booltmp`.'],
        ],
        'B',
        'A signed one-bit value with its high bit set represents -1; unsigned conversion is required for numeric true 1.0.',
      ),
      written(
        'trace',
        'Write the two-step typed IR outline for `%a < %b`, ending in a Kaleidoscope-compatible double. SSA names may vary.',
        'The response must use floating comparison producing `i1`, followed by `uitofp i1 ... to double`. It must preserve `%a` as the left comparison operand.',
        '`%cmp = fcmp ult double %a, %b`; `%bool = uitofp i1 %cmp to double`.',
      ),
      written(
        'explain',
        'Why is returning the raw `i1` comparison value not merely a cosmetic mismatch in this tutorial?',
        'The answer must connect the raw type to the source contract: callers and other binary expressions expect double operands/results, so an `i1` breaks type consistency and semantics.',
        'Kaleidoscope promises every expression is a double. Feeding `i1` into later floating arithmetic or returning it from a double function violates LLVM types and the language\'s numeric truth convention.',
      ),
      written(
        'boundary',
        'A false comparison appears correct under both `uitofp` and `sitofp`. Give the smallest concrete test that distinguishes the implementations and state both results.',
        'The response must use any true comparison, such as `1<2`, and state unsigned conversion yields 1.0 while signed one-bit conversion yields -1.0.',
        'Test `1<2`. Its bit result is 1: `uitofp` produces 1.0, while `sitofp` treats one-bit 1 as signed -1 and produces -1.0.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-prototype-codegen',
    title: 'Prototype IR Generation',
    summary: 'Create a module-registered LLVM function declaration whose type and names match a Kaleidoscope prototype.',
    knowledgePointTitle: 'Function declaration construction',
    exposition: 'Prototype codegen builds a non-variadic LLVM `FunctionType` taking N doubles and returning one double, then creates a `Function` with external linkage in the current module. LLVM types are uniqued and obtained through `get` APIs. External linkage permits a definition outside the module and calls from outside it. The generated LLVM argument objects are assigned the prototype\'s source names for readable IR and later symbol-table setup. An extern declaration stops with this bodyless function.',
    examples: [
      '`extern dot(x y);` creates type `double(double,double)`, registers function `dot` with external linkage, and names its LLVM arguments `x` and `y`.',
      '`extern random();` creates a non-variadic `double()` declaration. An empty parameter vector means zero arguments, not arbitrary arguments.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-codegen-state', 'Prototype generation needs the current context for types and the current module for function ownership and symbol registration.'),
    ],
    tags: ['llvm', 'codegen', 'functions', 'linkage'],
    sources: [
      source(
        'LangImpl03.rst lines 258-322, prototype codegen',
        'A Kaleidoscope prototype becomes a non-variadic double function with external linkage in the module, with source argument names assigned to LLVM arguments.',
        'Derive or inspect an LLVM declaration from a supplied prototype AST.',
      ),
    ],
    problems: [
      mc(
        'select',
        'Which LLVM interface matches `PrototypeAST("mix", ["a", "b", "t"])`?',
        [
          ['A', 'Variadic `double(double, ...)` named `mix`'],
          ['B', 'Non-variadic `void(double,double,double)` named `mix`'],
          ['C', 'Non-variadic `double(double,double,double)` named `mix`'],
          ['D', 'Non-variadic `double()` whose locals are a, b, and t'],
        ],
        'C',
        'C uses one double per ordered prototype argument and one double return, with varargs disabled.',
      ),
      written(
        'derive',
        'Derive the LLVM declaration outline for `extern clamp(value low high);`, including argument names.',
        'The response must declare external `clamp` returning double with exactly three double arguments named value, low, and high in order.',
        '`declare double @clamp(double %value, double %low, double %high)`.',
      ),
      written(
        'diagnose',
        'A generated declaration for `extern unary(x);` is marked variadic because the implementation passed `true` to `FunctionType::get`. Explain the observable interface error.',
        'The answer must say the source prototype fixes exactly one argument; variadic true permits extra ABI arguments not described by Kaleidoscope. The repair passes false.',
        'Kaleidoscope declared one and only one double argument. Build `double(double)` with the vararg flag `false`; do not advertise an open-ended call interface.',
      ),
      written(
        'boundary',
        'Argument naming is omitted, but the function type and arity are correct. Is the declaration invalid LLVM IR? Explain the tutorial consequences without overstating them.',
        'The answer must say names are not required for validity but improve readability and allow later code to populate source-name lookup directly from LLVM argument names.',
        'It can still be valid IR. The omission loses readable `%x`-style names and makes later source binding require consulting the prototype separately instead of `Arg.getName()`.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-call-codegen',
    title: 'Call Instruction Codegen',
    summary: 'Resolve a callee, verify arity, generate ordered arguments, and emit an LLVM call.',
    knowledgePointTitle: 'Checked call emission',
    exposition: 'Call codegen resolves the named function from the module, rejects an unknown callee, and compares the LLVM function arity with the AST argument count. It recursively generates each argument in source order, stopping on any null result, then asks `IRBuilder` to create the call. LLVM\'s default native C calling convention lets compatible extern declarations reach functions such as `sin` and `cos` without a custom convention.',
    examples: [
      'For declared `sum(double,double)` and AST `sum(x, 4)`, codegen resolves `sum`, verifies two arguments, generates `%x` then 4.0, and emits `call double @sum(double %x, double 4.0)`.',
      'For AST `sin(1,2)` against one-argument declaration `sin`, codegen reports `Incorrect # arguments passed` before inserting a call.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-variable-codegen', 'Call arguments may contain variable references that must resolve before a call instruction can be formed.'),
      prerequisite('llvm-kaleidoscope-prototype-codegen', 'Callee resolution and arity checking require a module function declaration produced from a prototype.'),
    ],
    tags: ['llvm', 'codegen', 'calls'],
    sources: [
      source(
        'LangImpl03.rst lines 217-256, call expression codegen',
        'Call generation resolves a module function, checks exact arity, emits each argument in order, and uses LLVM\'s default C calling convention for compatible host functions.',
        'Trace or diagnose a call from callee lookup through emitted argument values.',
      ),
    ],
    problems: [
      mc(
        'localize',
        'The module contains `blend(double,double)`. AST `blend(1)` reaches call codegen. Which check must fail before instruction creation?',
        [
          ['A', 'The function-name lookup'],
          ['B', 'The argument-count comparison'],
          ['C', 'The numeric constant conversion'],
          ['D', 'The basic-block verifier after function completion'],
        ],
        'B',
        'The callee exists and the one constant can codegen, but one AST argument does not match the declaration\'s two parameters.',
      ),
      written(
        'trace',
        'Give the call-emission outline for `hypot(y, x+1)` when `hypot` is declared with two parameters. Include the dependency order.',
        'The response must resolve the callee, confirm arity two, resolve y, emit x+1, then create a call with y first and the addition result second.',
        'Resolve `@hypot`; check 2 = 2; obtain `%y`; emit `%inc = fadd double %x, 1.0`; emit `%call = call double @hypot(double %y, double %inc)`.',
      ),
      written(
        'diagnose',
        'A call generator sorts argument ASTs alphabetically by their printed text before codegen. Show the defect for `atan2(y, x)`.',
        'The answer must say positional meaning is changed: sorting may call `atan2(x,y)` instead of the source order. It must require iterating the ordered AST vector unchanged.',
        '`atan2` distinguishes its first and second inputs. Generate the vector in source order `[y, x]`; sorting silently changes the program to `atan2(x, y)`.',
      ),
      written(
        'boundary',
        'A function `hostfun` exists in the operating-system process but has no declaration in the current module. Under Chapter 3 call codegen, is process visibility alone sufficient? State the immediate result.',
        'The answer must say no: this chapter first uses `TheModule->getFunction`, so absent declaration yields unknown-function error. Later JIT symbol resolution does not remove the frontend prototype requirement.',
        'No. Module lookup returns null and call codegen reports `Unknown function referenced`; an `extern hostfun(...)` prototype must first create the LLVM declaration.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-function-codegen',
    title: 'Function Body Codegen',
    summary: 'Turn a function AST into a verified single-entry LLVM function with correctly scoped parameters and return value.',
    knowledgePointTitle: 'Verified function assembly',
    exposition: 'Function codegen reuses an existing bodyless declaration when available or generates one from the prototype, then rejects a function that already has a body. It creates an `entry` basic block, points the builder at it, clears `NamedValues`, and maps each LLVM argument by its source name. Body codegen emits the expression value; `CreateRet` terminates the function with that value, and `verifyFunction` checks structural consistency. In the basic no-control-flow version, one entry block is sufficient.',
    examples: [
      '`def inc(x) x+1;` creates or finds `@inc`, inserts `entry`, binds `x`, emits `fadd`, appends `ret` of that result, and verifies the completed function.',
      'After `extern scale(x);`, defining `def scale(x) x*2;` reuses the bodyless declaration and attaches an entry block. A second definition is rejected because `@scale` is no longer empty.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-arithmetic-codegen', 'A function body must already be able to produce a typed expression value for the return instruction.'),
      prerequisite('llvm-kaleidoscope-call-codegen', 'Function bodies may call declared functions, and the module symbol table used for definitions also supplies those callees.'),
    ],
    tags: ['llvm', 'codegen', 'functions', 'verification'],
    sources: [
      source(
        'LangImpl03.rst lines 319-391, function definition codegen',
        'Function codegen reuses a bodyless declaration, rejects redefinition, creates and selects an entry block, installs argument bindings, emits a return, and verifies the result.',
        'Order the assembly steps or diagnose an invalid generated function.',
      ),
      source(
        'LangImpl03.rst lines 419-539, generated IR observations',
        'Driver-generated IR exposes anonymous expressions, arithmetic, calls, recursion, extern declarations, and the complete module use-def picture.',
        'Read an emitted IR function and relate each instruction to its AST and function-codegen step.',
        'synthesis',
      ),
    ],
    problems: [
      mc(
        'order',
        'Which action must happen before generating body `x*3` for `def triple(x) ...`?',
        [
          ['A', 'Erase the function from the module.'],
          ['B', 'Run the JIT and obtain a native pointer.'],
          ['C', 'Clear the symbol table and bind `x` to the LLVM argument.'],
          ['D', 'Create a PHI node for every parameter.'],
        ],
        'C',
        'Without the current argument binding, the body variable reference cannot resolve. The other operations are unrelated or error-only.',
      ),
      written(
        'sequence',
        'A trace begins codegen for `def const() 9;`. Record the main successful steps from function lookup through return; omit optimizer and JIT work.',
        'The response must include find/create function, confirm bodyless, create/select entry, clear the symbol table, generate constant body, create return, verify, and return the LLVM Function. Argument insertion may be noted as an empty loop.',
        'Find or create `@const`; require it empty; create `entry`; set the builder there; clear bindings; generate constant 9.0; emit `ret double 9.0`; verify and return `@const`.',
      ),
      written(
        'diagnose',
        'Generated IR for `def id(x) x;` has an entry block containing `%x`, but no terminator. Name the omitted frontend action and the verifier rule it violates.',
        'The answer must identify the missing `CreateRet(RetVal)` and state that every basic block must end with a terminator.',
        'The body value was computed but never returned. Emit `ret double %x`; without it the entry block is unterminated and `verifyFunction` should reject the function.',
      ),
      written(
        'boundary',
        'The module already contains `declare double @f(double)`. Explain why `def f(x) x;` is allowed while another `def f(x) x+1;` after that is not.',
        'The response must distinguish a bodyless declaration from a nonempty definition. The first definition may fill the declaration; the second encounters an existing body and is a redefinition.',
        'The declaration has no basic blocks, so the first definition can attach one. After that `@f` is nonempty; a later definition would create two bodies for one symbol and is rejected.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-codegen-rollback',
    title: 'Codegen Failure Rollback',
    summary: 'Remove a partially generated function after body failure and recognize the remaining prototype-signature hazard.',
    knowledgePointTitle: 'Partial function cleanup',
    exposition: 'If body codegen fails after a function and entry block were created, the tutorial calls `eraseFromParent()` and returns null. Removing the partial definition prevents a malformed body from occupying the module symbol and lets the user correct and redefine it. A separate known bug remains: when codegen reuses an earlier extern function, it does not validate that the definition prototype matches the existing signature and argument names, so the earlier declaration can cause a confusing body lookup failure.',
    examples: [
      '`def bad(x) missing;` creates `@bad` but fails on the unknown variable. Erasing `@bad` lets a corrected `def bad(x) x;` create a clean function later.',
      '`extern foo(a); def foo(b) b;` reuses an LLVM argument named `a`; populating bindings from that function leaves no `b`, so the body fails even though both prototypes have arity one.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-function-codegen', 'Rollback is meaningful only after understanding which partial module objects function codegen creates before body success.'),
    ],
    tags: ['llvm', 'codegen', 'errors', 'rollback'],
    sources: [
      source(
        'LangImpl03.rst lines 393-418, function error cleanup and signature bug',
        'A body-generation failure erases the partial function so later redefinition remains possible, while reused extern declarations need missing signature validation.',
        'Decide when to erase generated IR and diagnose an extern-definition mismatch.',
      ),
    ],
    problems: [
      mc(
        'diagnose',
        'After `def broken(x) unknown;` fails, a corrected definition is rejected as already defined. Which omitted cleanup best explains the rejection?',
        [
          ['A', 'The lexer did not reset `NumVal`.'],
          ['B', 'The partial LLVM function was not erased from its module.'],
          ['C', 'The optimizer did not run constant folding.'],
          ['D', 'The prototype used external linkage.'],
        ],
        'B',
        'The incomplete function body remains nonempty in the symbol table unless the error path removes it.',
      ),
      written(
        'sequence',
        'A function body emits two valid instructions and then encounters an unknown variable. State the correct module action and return result for this tutorial implementation.',
        'The response must erase the entire generated function from its parent module and return null, not leave the valid prefix or return a default value.',
        'Call `TheFunction->eraseFromParent()` to remove the partial definition, then return `nullptr` to propagate codegen failure.',
      ),
      written(
        'explain',
        'Why is merely deleting the last bad instruction insufficient after a nested body codegen failure?',
        'The answer must mention that earlier instructions, blocks, and a registered nonempty function may remain without a valid return or complete body. Whole-function rollback restores the predefinition symbol state.',
        'The failure may leave an entry block, operand instructions, and no terminator. Removing one instruction does not make that registered definition reusable; erasing the function removes the entire partial transaction.',
      ),
      written(
        'boundary',
        'Analyze `extern choose(left); def choose(right) right;` under the documented bug. State why matching arity does not prevent failure and name one validation repair.',
        'The response must explain that the reused LLVM argument is still named left, so binding lookup for right fails. A repair may compare prototype names/signature before reuse, rename/rebind arguments consistently, or reject the mismatch explicitly.',
        'Both interfaces have one double, but the existing argument is named `left`; body name `right` is absent from `NamedValues`. Validate the definition against the stored prototype and either reconcile names or issue a signature mismatch before body codegen.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-build-configuration',
    title: 'LLVM Build Configuration',
    summary: 'Choose matching LLVM documentation and link flags for the tutorial capability being compiled.',
    knowledgePointTitle: 'Version-matched link configuration',
    exposition: 'LLVM C++ APIs change across releases, so the tutorial source must match the installed LLVM release; official-release users should prefer that release\'s bundled documentation. `llvm-config` supplies compiler, linker, system-library, and component-library flags. Core IR generation needs `--libs core`; the ORC JIT examples add `orcjit native`; the object-emission chapter uses `--libs all` for its broad target initialization. Host symbol lookup may also require exported executable symbols, such as `-rdynamic` on Linux or explicit exports on Windows. These are build requirements, not Kaleidoscope syntax.',
    examples: [
      'A Chapter 3 build can use `clang++ toy.cpp $(llvm-config --cxxflags --ldflags --system-libs --libs core) -o toy`; the flags come from the same installed LLVM.',
      'A JIT build that compiles but cannot expose `putchard` from the Linux executable may need `-rdynamic` in addition to the `core orcjit native` component set.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-codegen-state', 'Selecting LLVM components requires recognizing whether the program only constructs core IR or also invokes JIT and target facilities.'),
    ],
    tags: ['llvm', 'build', 'toolchain'],
    sources: [
      source(
        'LangImpl03.rst lines 18-23 and 546-560; LangImpl04.rst lines 673-688; LangImpl06.rst lines 741-759; LangImpl07.rst lines 867-878; LangImpl09.rst lines 449-460',
        'Tutorial code must match the LLVM release, `llvm-config` supplies component-specific build flags, and host symbol exposure adds platform-specific linker requirements.',
        'Select and explain a build command for core IR, ORC JIT, object emission, or host symbol lookup.',
        'synthesis',
      ),
    ],
    problems: [
      mc(
        'select',
        'A build adds `KaleidoscopeJIT` and native target initialization to the Chapter 3 program. Which component change is expected relative to `--libs core`?',
        [
          ['A', 'Remove core and link only a C math library.'],
          ['B', 'Add ORC JIT and native target components, such as `--libs core orcjit native`.'],
          ['C', 'Replace `llvm-config` with a Kaleidoscope source declaration.'],
          ['D', 'Add debug metadata but no linker components.'],
        ],
        'B',
        'B corresponds to the newly used LLVM facilities. The other choices confuse language declarations or metadata with native libraries.',
      ),
      written(
        'diagnose',
        'Code copied from `main` documentation fails to compile against an older installed LLVM because a method signature differs. Give the first reproducibility repair recommended by the source.',
        'The answer must recommend using the tutorial documentation shipped with or published for the installed official release, or installing the matching LLVM revision, rather than randomly editing API calls.',
        'Align code and library revision: use the Kaleidoscope tutorial bundled with that installed LLVM release, or build the LLVM revision matching the `main` tutorial snapshot.',
      ),
      written(
        'construct',
        'Write the essential `llvm-config` substitution for compiling the core-only Chapter 3 generator. The source file is `toy.cpp`; optimization flags and output name are optional.',
        'The command must request cxxflags, ldflags, system-libs, and `--libs core` from `llvm-config` and pass them to a C++ compiler. Backtick or `$()` substitution is acceptable.',
        'clang++ toy.cpp $(llvm-config --cxxflags --ldflags --system-libs --libs core) -o toy',
      ),
      written(
        'boundary',
        'A Linux JIT resolves `sin` from linked libraries but cannot find a support function `putchard` defined in the main executable. Explain why adding another Kaleidoscope `extern` alone is insufficient and name the relevant link option.',
        'The response must distinguish an IR declaration from dynamic export visibility. It must recommend exporting executable symbols, commonly `-rdynamic` on Linux, while retaining the extern declaration.',
        '`extern putchard(x)` creates the IR declaration but cannot make the process symbol visible to `dlsym`. Link the host executable with `-rdynamic` so the JIT resolver can find the definition.',
      ),
    ],
  },
];
