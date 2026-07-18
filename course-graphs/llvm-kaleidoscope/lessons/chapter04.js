'use strict';

const { mc, written, prerequisite, source } = require('./helpers');

module.exports = [
  {
    id: 'llvm-kaleidoscope-builder-folding',
    title: 'IRBuilder Constant Folding',
    summary: 'Distinguish inline constant folding during instruction creation from optimizations needing broader IR context.',
    knowledgePointTitle: 'Local construction-time folding',
    exposition: '`IRBuilder` checks for simple constant-folding opportunities when a creation method is called. If both operands make the result known, it can return a constant instead of inserting an instruction; the AST needs no duplicate constant evaluator. This analysis is local to the IR being built. It cannot by itself reassociate expressions or detect equivalent computations created at different points, so transformations such as reassociation plus common-subexpression elimination still require optimization passes.',
    examples: [
      'Generating `1+2+x` can make the builder return constant 3.0 for `1+2`, leaving only one `fadd` of 3.0 and `%x` in the function.',
      'For `(1+2+x)*(x+(1+2))`, local folds produce `3+x` and `x+3`, but recognizing those as one reusable computation requires reassociation and common-subexpression elimination.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-arithmetic-codegen', 'Construction-time folding occurs at the same `CreateFAdd` and related builder calls used by arithmetic AST codegen.'),
    ],
    tags: ['llvm', 'optimization', 'constant-folding'],
    sources: [
      source(
        'LangImpl04.rst lines 19-92, trivial constant folding',
        '`IRBuilder` folds constant operations while IR is constructed but cannot perform broader reassociation and common-subexpression elimination that require nonlocal context.',
        'Predict whether a simplification is available inline or requires a later pass pipeline.',
      ),
    ],
    problems: [
      mc(
        'classify',
        'Which optimization can the builder perform at the moment it receives both operands, without inspecting earlier instructions?',
        [
          ['A', 'Replace `4.0*5.0` with constant 20.0.'],
          ['B', 'Discover that `%x+3` duplicates a previously emitted `3+%x` after reassociation.'],
          ['C', 'Inline every call in the module.'],
          ['D', 'Delete an unreachable block created later.'],
        ],
        'A',
        'A depends only on the supplied constant operands. The other transformations need broader function or module structure.',
      ),
      written(
        'predict',
        'With only `IRBuilder` folding enabled, sketch the arithmetic IR left for `def h(x) (2*3)+x;`.',
        'The response must fold `2*3` to constant 6.0 and retain one floating add with `%x`. It must not retain an `fmul` for the constants.',
        'The builder returns constant 6.0 for `2*3`, so the body needs only something like `%sum = fadd double 6.0, %x` followed by return.',
      ),
      written(
        'diagnose',
        'A frontend implements its own recursive constant folder in every AST node and then also uses `IRBuilder`. Explain one maintenance cost avoided by trusting the builder for these local cases.',
        'The answer must identify duplicated semantic/type logic or repeated constant checks in the frontend and note that builder creation already returns the folded LLVM value. It must not claim all optimization passes become unnecessary.',
        'The frontend now duplicates LLVM arithmetic semantics and must keep that evaluator synchronized with emitted instructions. Using the builder centralizes local folding, while later passes still handle nonlocal simplification.',
      ),
      written(
        'boundary',
        'Two emitted instructions compute `%a = fadd %x, 3.0` and `%b = fadd 3.0, %x`. Why does the second builder call not necessarily reuse `%a`, even though floating addition looks symmetric here?',
        'The response must say the expressions are not presented as identical operand sequences at one local call and finding/reusing an earlier instruction is common-subexpression work, often after legality-aware reassociation. It must not assume arbitrary floating reassociation is always semantically allowed.',
        'The builder sees only the current operands `3.0,%x`; it does not search and canonicalize all earlier computations. A pass pipeline must decide whether reassociation is legal and then eliminate a genuinely equivalent duplicate.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-pass-kinds',
    title: 'LLVM Pass Selection',
    summary: 'Choose pass scope and pass role to match the available program context and requested result.',
    knowledgePointTitle: 'Pass scope classification',
    exposition: 'LLVM exposes per-function and whole-module passes. Function passes inspect one function independently; module passes can reason across functions and may see a much larger program at link time. Passes also differ by role: transform passes mutate IR, while analysis passes compute facts used by transforms. A transform\'s required analyses must be registered. The compiler author chooses the pass set, order, scope, and timing to match a language and compilation mode rather than relying on one universal sequence.',
    examples: [
      'An interactive compiler receiving one completed function at a time can run fast cleanup function passes immediately, even though it lacks a whole-file call graph.',
      'A static compiler can parse an entire file before optimization and then choose module-level work that compares or combines multiple functions.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-builder-folding', 'Choosing a pass requires recognizing which desired transformations exceed the builder\'s local construction-time view.'),
    ],
    tags: ['llvm', 'optimization', 'passes'],
    sources: [
      source(
        'LangImpl04.rst lines 94-127, optimization pass categories',
        'LLVM lets frontend authors choose function or module scope, transform or analysis role, order, and timing; transform dependencies require registered analyses.',
        'Classify a requested optimization by scope and analysis/transform role.',
      ),
    ],
    problems: [
      mc(
        'classify',
        'A pass computes dominator information but leaves every instruction unchanged so later transforms can query it. How should it be classified?',
        [
          ['A', 'A module transform solely because it sees CFG edges'],
          ['B', 'An analysis pass'],
          ['C', 'An IRBuilder fold'],
          ['D', 'A JIT symbol resolver'],
        ],
        'B',
        'The decisive property is that it computes reusable information without mutating IR; its exact IR scope is a separate dimension.',
      ),
      written(
        'select',
        'A static compiler wants to delete unused internal functions after reading a complete file. Choose function or module scope and justify it from the evidence needed.',
        'The response must choose module scope because determining that a function is unused requires seeing calls or references beyond the function itself. Link-time scope may be noted if visibility extends further.',
        'Use a module-level transform after the file is assembled. A function cannot prove its own unreachability without observing references from the rest of the module.',
      ),
      written(
        'order',
        'A transform requires alias information. State the registration relationship that must hold before adding or running it.',
        'The response must require registering the relevant analysis manager/pass so the transform\'s dependency can be computed and queried. It need not prescribe an unrelated pass order.',
        'Register the alias analysis with the appropriate analysis manager before the dependent transform runs; the transform may then request that result through the pass framework.',
      ),
      written(
        'boundary',
        'A teammate says, “Whole-module passes are always better because they see more code.” Refute the universal claim using the interactive Kaleidoscope setting.',
        'The answer must cite latency or unavailable future functions in an interactive function-at-a-time compiler and explain why quick per-function cleanup is a deliberate tradeoff, not an inferior pass category.',
        'The REPL needs a just-entered function ready immediately and does not yet have the future module. Per-function passes provide useful low-latency cleanup; broader scope is valuable only when its context and cost fit the mode.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-function-pass-pipeline',
    title: 'Function Pass Pipeline',
    summary: 'Configure analysis managers and run a targeted cleanup sequence on each verified generated function.',
    knowledgePointTitle: 'Registered cleanup pipeline',
    exposition: 'For each module, the tutorial creates a `FunctionPassManager` plus loop, function, CGSCC, and module analysis managers. `PassBuilder` registers analyses and cross-registers proxies; instrumentation callbacks observe pass execution. The transform sequence combines instructions, reassociates expressions, applies GVN for common subexpressions, and simplifies the CFG. After function codegen emits a return and verifies the IR, `TheFPM->run(*TheFunction, *TheFAM)` mutates the function in place.',
    examples: [
      'The two additions in `(1+2+x)*(x+(1+2))` become one `%addtmp = fadd %x, 3.0`, and GVN lets the multiply use `%addtmp` twice after reassociation exposes equivalence.',
      'Running the function pass manager before a return is inserted would give the pipeline an incomplete function; the tutorial first completes and verifies the function, then optimizes it.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-pass-kinds', 'The concrete manager setup depends on knowing transform passes, analysis registrations, and per-function scope.'),
      prerequisite('llvm-kaleidoscope-function-codegen', 'The pipeline operates on a completed LLVM Function produced and verified by function codegen.'),
    ],
    tags: ['llvm', 'optimization', 'pass-manager'],
    sources: [
      source(
        'LangImpl04.rst lines 128-243, pass-manager setup and execution',
        'A per-module manager stack registers analyses and instrumentation, orders four cleanup transforms, and runs on each completed verified function.',
        'Order or diagnose setup and execution of the tutorial function optimization pipeline.',
      ),
    ],
    problems: [
      mc(
        'order',
        'Where does the tutorial run the function pass pipeline?',
        [
          ['A', 'Before parsing the function prototype'],
          ['B', 'After body codegen, return insertion, and verification but before returning the LLVM Function'],
          ['C', 'Only after the entire process exits'],
          ['D', 'Inside numeric literal codegen'],
        ],
        'B',
        'B supplies a structurally complete function while still optimizing it before the caller receives the final IR.',
      ),
      written(
        'map',
        'Map these desired effects to the named tutorial passes: expose equivalent operand grouping, eliminate a repeated computation, and remove an unreachable basic block.',
        'The response must map grouping to ReassociatePass, repeated computation to GVNPass, and unreachable CFG cleanup to SimplifyCFGPass.',
        'ReassociatePass changes expression grouping; GVNPass removes the exposed common subexpression; SimplifyCFGPass deletes or folds unreachable/control-flow structure.',
      ),
      written(
        'diagnose',
        'The transforms are added, but running the pass manager fails because required function analyses are unavailable. Name the missing setup family from the chapter.',
        'The answer must mention `PassBuilder` analysis registration and cross-registration of proxies among the loop/function/CGSCC/module managers. Merely reordering the same transforms is insufficient.',
        'Register the standard analyses with the four analysis managers through `PassBuilder`, then cross-register their proxies before running the function manager.',
      ),
      written(
        'boundary',
        'The pipeline reduces two additions to one. Does that result prove the source AST was rewritten? Explain where the mutation occurs.',
        'The answer must say no: the builder and function pass manager operate on LLVM IR, and `FunctionPassManager::run` updates the LLVM Function in place while the AST may remain unchanged.',
        'No AST rewrite is required. The frontend first emits IR from the original tree; the pass pipeline then mutates the generated LLVM Function body.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-jit-target-setup',
    title: 'Native JIT Setup',
    summary: 'Initialize native code support and align each generated module with the JIT data layout.',
    knowledgePointTitle: 'Native target initialization',
    exposition: 'Before execution, the program initializes the native target, assembly printer, and assembly parser, then creates `KaleidoscopeJIT`. Every new module is assigned `TheJIT->getDataLayout()` so its type sizes and ABI assumptions match the machine code generator. LLVM IR acts as a common interchange representation: the same IR can be optimized, serialized, compiled to assembly or object code, or handed to a JIT. The tutorial takes the small `KaleidoscopeJIT` wrapper API as given here.',
    examples: [
      'On a native x86-64 process, initialization makes the corresponding target available and the module data layout matches the JIT\'s pointer and ABI rules before code is added.',
      'Creating a replacement module after one is submitted to the JIT must repeat the data-layout assignment; inheriting only the module name does not configure target layout.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-build-configuration', 'Using the native JIT requires the ORC and native LLVM components, version alignment, and platform link configuration established by the build lesson.'),
    ],
    tags: ['llvm', 'jit', 'target'],
    sources: [
      source(
        'LangImpl04.rst lines 248-319, JIT initialization and IR reuse',
        'LLVM IR is reusable across compiler tools; native target initialization plus the JIT-derived data layout prepares each module for correct native code generation.',
        'Configure or diagnose the target-dependent state required before adding a module to the JIT.',
      ),
    ],
    problems: [
      mc(
        'diagnose',
        'The JIT is created successfully, but a new module uses a default layout that disagrees with the native target. Which missing call most directly violates the setup?',
        [
          ['A', '`TheModule->setDataLayout(TheJIT->getDataLayout())`'],
          ['B', '`NamedValues.clear()`'],
          ['C', '`ParseTopLevelExpr()`'],
          ['D', '`DBuilder->finalize()`'],
        ],
        'A',
        'A aligns the module with the code generator\'s target assumptions; the other calls concern names, parsing, or later debug metadata.',
      ),
      written(
        'sequence',
        'A startup trace is missing its native-JIT preparation. Supply the initialization calls that precede `KaleidoscopeJIT`, then give the per-module target action.',
        'The response must include native target, native assembly printer, and native assembly parser initialization, followed by setting each module data layout from the JIT.',
        'Call `InitializeNativeTarget()`, `InitializeNativeTargetAsmPrinter()`, and `InitializeNativeTargetAsmParser()`; after JIT construction, set each new module\'s data layout to `TheJIT->getDataLayout()`.',
      ),
      written(
        'transfer',
        'A tool wants to write assembly instead of execute immediately. Explain why the frontend AST-to-IR work can remain useful even though the final consumer changes.',
        'The answer must identify LLVM IR as the common intermediate representation; the same generated module can flow to a target emission pipeline rather than the JIT. It must not claim target setup is identical in every mode.',
        'AST codegen still produces LLVM IR. Replace the JIT consumer with target-machine assembly emission and configure that target; no new source parser is required.',
      ),
      written(
        'boundary',
        'Does calling only `InitializeNativeTarget()` initialize every cross-compilation target for later object emission? Apply the scope of the call.',
        'The answer must say no: it prepares the current host target. Chapter 8 uses all-target initialization when broad object-target lookup is desired.',
        'No. Native initialization covers the process host; a cross-target/static emitter must initialize the requested target families, such as with the all-target routines used later.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-jit-expression-lifecycle',
    title: 'JIT Expression Lifecycle',
    summary: 'Compile, invoke, and release one anonymous top-level expression without modifying a submitted module.',
    knowledgePointTitle: 'Ephemeral expression execution',
    exposition: 'A successful top-level expression becomes the nullary double-returning function `__anon_expr`. The handler creates a `ResourceTracker`, moves the current module and context into a `ThreadSafeModule`, adds it to the JIT, and immediately initializes a new writable module because submitted modules cannot be modified. It looks up `__anon_expr`, converts the symbol address to `double (*)()`, invokes it under the native ABI, prints the result, and removes the tracked module to free its memory.',
    examples: [
      'Input `4+5;` becomes a nullary function returning 9.0. Lookup yields a callable pointer, and invocation prints 9.0 before the anonymous module is removed.',
      'Trying to append another function to `TheModule` after moving it into `ThreadSafeModule` is invalid ownership; `InitializeModuleAndManagers()` must supply the next mutable module.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-top-level-driver', 'The execution handler receives the anonymous function form produced by top-level expression parsing and dispatch.'),
      prerequisite('llvm-kaleidoscope-function-codegen', 'The anonymous expression must first become a valid nullary double-returning LLVM function.'),
      prerequisite('llvm-kaleidoscope-jit-target-setup', 'Adding and invoking a module requires native target initialization and a matching data layout.'),
    ],
    tags: ['llvm', 'jit', 'repl', 'lifecycle'],
    sources: [
      source(
        'LangImpl04.rst lines 321-393, top-level JIT execution',
        'An anonymous expression module is tracked, moved into the JIT, replaced with a new writable module, looked up by symbol, invoked through its exact native function-pointer type, and removed.',
        'Order or diagnose the ownership and invocation lifecycle of one top-level expression.',
      ),
    ],
    problems: [
      mc(
        'order',
        'Why does the handler call `InitializeModuleAndManagers()` immediately after adding the current `ThreadSafeModule`?',
        [
          ['A', 'To parse the same expression twice'],
          ['B', 'Because the submitted module can no longer be modified and later input needs a fresh module'],
          ['C', 'To change the native ABI of `__anon_expr`'],
          ['D', 'Because lookup deletes the module automatically'],
        ],
        'B',
        'Ownership has moved to the JIT, so subsequent code generation needs a separate context/module and associated managers.',
      ),
      written(
        'sequence',
        'Put these actions in a valid order after AST codegen succeeds: lookup, add module, invoke pointer, create resource tracker, initialize replacement module, remove tracked module.',
        'The response must create the tracker before adding; add before replacement/lookup; look up before invocation; invoke before removal. Replacement may occur immediately after add as in the source.',
        'create tracker → add moved module with tracker → initialize replacement module → look up `__anon_expr` → convert and invoke pointer → remove tracked module.',
      ),
      written(
        'diagnose',
        'Lookup succeeds, but code casts `__anon_expr` to `double (*)(double)` and calls it with one argument. Explain the contract mismatch.',
        'The answer must state that the parser synthesized a zero-argument function returning double, so the native pointer type must be `double (*)()`. Calling through an incompatible type violates the ABI contract.',
        '`__anon_expr` has LLVM type `double()`. Convert the symbol to `double (*)()` and call it with no arguments; the one-argument cast does not match the generated function.',
      ),
      written(
        'boundary',
        'The application wants to evaluate the same top-level expression again later. May it remove the resource tracker immediately after the first call and still reuse the saved function pointer? Explain.',
        'The answer must say no: removal frees the JIT resources backing that code, so the pointer is no longer valid. Retain the module/tracker until the final invocation or recompile it.',
        'No. `RT->remove()` invalidates the compiled allocation associated with the symbol. Keep the tracker alive for repeated calls, or add/compile a new module before using another pointer.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-jit-module-lifetime',
    title: 'JIT Module Lifetime Isolation',
    summary: 'Partition persistent definitions from disposable expressions and respect modern duplicate-symbol constraints.',
    knowledgePointTitle: 'Allocation-unit isolation',
    exposition: 'A JIT module is an allocation and removal unit. If a named definition and an anonymous expression share one module, removing the expression\'s tracker removes the definition too. The repair is to submit definitions separately from ephemeral expressions; the tutorial goes further by using one function per module so current declarations can be regenerated. Older tutorial discussion describes newest-definition shadowing, but its explicit LLVM-9+ warning says OrcV2 rejects duplicate symbols to support linker-like rules and concurrent compilation. Isolation therefore solves lifetime, not unrestricted redefinition on current APIs.',
    examples: [
      'If `testfunc` and `__anon_expr` are submitted together, removing the anonymous tracker also removes `testfunc`; a second call cannot resolve it.',
      'Submitting `foo` in its own persistent module and a call to `foo` in an ephemeral module lets the call module be removed while `foo` remains. Submitting another `foo` symbol is still rejected under the warning\'s modern rule.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-jit-expression-lifecycle', 'Lifetime partitioning follows from the resource tracker that owns and removes the anonymous expression module.'),
    ],
    tags: ['llvm', 'jit', 'modules', 'lifetime'],
    sources: [
      source(
        'LangImpl04.rst lines 395-465 and 557-575, module removal failure and duplicate-symbol warning',
        'Module removal frees every definition in that allocation unit, so ephemeral expressions need isolation; modern OrcV2 additionally rejects duplicate symbol definitions despite the older redefinition example.',
        'Choose module boundaries that preserve required definitions without assuming unsupported duplicate symbols.',
      ),
    ],
    problems: [
      mc(
        'diagnose',
        '`keep` works during the first anonymous evaluation but is unresolved during the second. Both `keep` and the first anonymous function were added under one tracker that was removed. What is the cause?',
        [
          ['A', 'The parser forgot operator precedence.'],
          ['B', 'Removing the module allocation also removed `keep`.'],
          ['C', 'The host ABI cannot call double functions twice.'],
          ['D', 'Constant folding renamed the symbol.'],
        ],
        'B',
        'The tracker owns the entire submitted module, not just the anonymous symbol selected for lookup.',
      ),
      written(
        'partition',
        'Design module boundaries for persistent functions `f` and `g` plus disposable top-level expression `f(2)+g(3)`. State what may be removed after evaluation.',
        'The response must keep f and g in persistent submitted modules and put the anonymous caller in its own tracked module. Only the caller module may be removed immediately.',
        'Submit `f` and `g` as persistent function modules. Generate `__anon_expr` in a separate module with its own tracker; after invocation, remove that tracker while leaving both definition modules installed.',
      ),
      written(
        'reconcile',
        'The prose shows redefining `foo`, but the nearby warning says LLVM-9+ forbids duplicate symbols. State the safe conclusion for this source snapshot.',
        'The answer must prioritize the explicit warning: do not rely on same-name redefinition with current OrcV2. It may describe the older behavior as historical context rather than an available feature.',
        'Use separate modules for lifetime management, but keep symbol names unique on modern OrcV2. The newest-definition example documents older behavior and is superseded by the warning for LLVM-9 and later.',
      ),
      written(
        'boundary',
        'Does placing every function in its own module make it safe to remove any one function module at any time? Give a countercondition involving later callers.',
        'The answer must say no: other installed or future modules may reference that symbol, so removal is safe only when those references will not execute or the symbol is otherwise replaced under valid rules.',
        'No. If an installed caller still invokes `g`, removing the module defining `g` leaves that dependency unresolved. Per-function allocation gives finer control but does not prove liveness is over.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-cross-module-prototypes',
    title: 'Cross-Module Prototype Recovery',
    summary: 'Regenerate declarations in a fresh module from persistent prototype ASTs before emitting calls or definitions.',
    knowledgePointTitle: 'Prototype-backed declaration recovery',
    exposition: 'Because each submitted function leaves the current module, later modules cannot find its `Function` object locally. `FunctionProtos` retains the most recent source prototype by name. `getFunction(name)` first checks the current module, then codegens a declaration from the saved prototype, and otherwise returns null. Call codegen uses this helper, and function codegen stores its prototype before lookup. Definition handlers submit the completed module and open a new one; extern handlers save the prototype even though their temporary IR declaration is not submitted.',
    examples: [
      'After `def sq(x) x*x;` is submitted, a fresh module compiling `sq(4)` has no local `@sq`. `getFunction("sq")` regenerates `declare double @sq(double)` from `FunctionProtos` before the call.',
      'After `extern cos(x);`, the saved prototype lets every later module recreate a local declaration for `cos` even though no Kaleidoscope body module was added.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-jit-module-lifetime', 'Fresh per-function modules create the missing-local-declaration problem that persistent prototypes solve.'),
    ],
    tags: ['llvm', 'jit', 'prototypes', 'modules'],
    sources: [
      source(
        'LangImpl04.rst lines 466-555, `FunctionProtos` and handler updates',
        'A persistent prototype map lets `getFunction` recreate declarations in each fresh module; definition and extern handlers update that map and module lifecycle at different points.',
        'Trace function resolution across submitted modules or repair a missing declaration.',
      ),
    ],
    problems: [
      mc(
        'resolve',
        'In a fresh module, `getFunction("wave")` finds no local function but does find a saved prototype. What should it return?',
        [
          ['A', 'A regenerated bodyless declaration for `wave` in the current module'],
          ['B', 'The old module\'s `Function*` inserted directly into the new module'],
          ['C', 'A native pointer from `dlsym`'],
          ['D', 'Null because only definitions may cross modules'],
        ],
        'A',
        'The helper codegens the saved interface in the current module; IR objects remain owned by their original modules.',
      ),
      written(
        'trace',
        'Trace `extern tan(x);` followed later by top-level `tan(0.2);` across fresh modules. Name the persistent record and the local IR object needed for the call.',
        'The answer must save the `tan` PrototypeAST in FunctionProtos and later generate a bodyless `@tan(double)` declaration in the call\'s current module before emitting the call.',
        'HandleExtern stores `FunctionProtos["tan"]`. In the anonymous expression module, `getFunction("tan")` uses it to create `declare double @tan(double)`, which the call instruction references.',
      ),
      written(
        'diagnose',
        'A definition handler submits its module but never saves the function prototype. The function executes once, yet a later module cannot compile a call to it. Explain the failure.',
        'The answer must say the submitted definition is not present in the new module and there is no prototype from which to regenerate a declaration. Save the prototype before moving it or otherwise persist its interface.',
        'The JIT owns the old definition, but IR generation in the new module still needs a local declaration. Retain the PrototypeAST in `FunctionProtos` before submission so `getFunction` can recreate it.',
      ),
      written(
        'boundary',
        'The current module already contains `declare double @f(double)`, while `FunctionProtos` also contains `f`. Which source should `getFunction` use first and why?',
        'The answer must choose the current module object first to avoid creating a duplicate declaration in one module; prototype regeneration is a fallback only.',
        'Return the current module\'s `@f` immediately. Only if local lookup fails should the helper codegen the saved prototype.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-host-symbol-resolution',
    title: 'Host Symbol Resolution',
    summary: 'Explain how declared external calls reach JIT modules or exported process functions under the resolver policy.',
    knowledgePointTitle: 'JIT host lookup policy',
    exposition: 'For a referenced symbol without a definition in the current module, `KaleidoscopeJIT` searches modules already added to the JIT and then falls back to the host process dynamic-symbol lookup. A compatible `extern` supplies the IR declaration, while export visibility makes a process function discoverable. This permits calls to linked math functions and custom `extern "C"` helpers such as `putchard`; Windows needs explicit export decoration, and executable-based lookup on Linux commonly needs `-rdynamic`. Restricting or changing this policy can provide security, generated symbols, or lazy compilation.',
    examples: [
      'With `extern sin(x);`, a call module contains only a declaration. The resolver finds the process `sin` symbol and patches the call to that native implementation.',
      'A C++ helper compiled without `extern "C"` may export a mangled name rather than `putchard`; the Kaleidoscope declaration named `putchard` then fails even though similar source text exists in the executable.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-cross-module-prototypes', 'Runtime symbol search can satisfy a call only after prototype recovery creates a correctly typed declaration in the current IR module.'),
    ],
    tags: ['llvm', 'jit', 'symbols', 'ffi'],
    sources: [
      source(
        'LangImpl04.rst lines 577-664, JIT symbol resolution and host helpers',
        'The JIT searches installed modules then exported process symbols, allowing C-compatible extern functions while making visibility and resolver policy part of capability and security design.',
        'Diagnose or configure an external call from IR declaration through native symbol discovery.',
      ),
    ],
    problems: [
      mc(
        'diagnose',
        '`extern putchard(x);` codegens, but JIT lookup fails on Windows. The helper exists in the executable with C linkage but no export annotation. What is the most direct missing condition?',
        [
          ['A', 'A larger operator precedence value'],
          ['B', 'A `dllexport`-style export making the host symbol visible to `GetProcAddress`'],
          ['C', 'A PHI node in the caller'],
          ['D', 'A variadic prototype'],
        ],
        'B',
        'The IR name and type exist; the process resolver still needs the native symbol exported under that name.',
      ),
      written(
        'trace',
        'Trace the resolution layers for a call to `cos` whose current module has a declaration but no body and whose JIT modules also contain no definition.',
        'The response must move from the IR declaration/reference through installed-module search to host process lookup, where linked/exported `cos` can be found.',
        'The call references local `declare @cos`; the resolver searches previously added JIT modules, finds no definition, then queries the host process dynamic symbols and binds the compatible native `cos`.',
      ),
      written(
        'repair',
        'A helper is compiled as ordinary C++ function `double emit(double)` and the JIT asks for symbol `emit`. Give a portable source-level repair to the naming mismatch, plus the remaining platform caveat.',
        'The answer must use `extern "C"` to avoid C++ name mangling and mention that the symbol must still be exported/visible on the platform.',
        'Define `extern "C" double emit(double x) { ... }`; also export it as required, such as `DLLEXPORT` on Windows or suitable executable export flags on Linux.',
      ),
      written(
        'boundary',
        'A sandboxed language should expose `printd` but never arbitrary process functions. Explain which layer must change; removing the source `extern` keyword alone is not a complete policy.',
        'The answer must require constraining the JIT symbol resolver/allowlist so unapproved host names cannot be resolved. It may also restrict parsing, but runtime lookup is the enforcement boundary described.',
        'Give the resolver an allowlist containing approved helpers such as `printd` and reject every other process symbol. Syntax restrictions can improve UX, but the lookup policy must enforce the sandbox.',
      ),
    ],
  },
];
