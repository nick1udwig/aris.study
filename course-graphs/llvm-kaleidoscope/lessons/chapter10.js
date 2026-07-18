'use strict';

const { mc, written, prerequisite, source } = require('./helpers');

module.exports = [
  {
    id: 'llvm-kaleidoscope-target-independence',
    title: 'IR Target Independence',
    summary: 'Judge whether a language frontend preserves portability or bakes target assumptions into its generated IR.',
    knowledgePointTitle: 'Portable IR boundary',
    exposition: 'Kaleidoscope programs are intended to mean the same thing on every supported target, and its AST-to-IR generator does not query target-specific facts. LLVM IR can therefore preserve much of that target independence until later machine configuration. Libraries can still be nonportable. Fully general C is harder because primitive sizes, ABI behavior, preprocessing, and other assumptions can commit source to one target before IR exists. A restricted C-like language can regain portability by fixing type sizes and relinquishing incompatible ABI features.',
    examples: [
      'The Kaleidoscope expression `x+1` becomes a double `fadd` without asking pointer width or CPU feature questions; the same semantic IR can later be lowered for different supported targets.',
      'C preprocessing that chooses `X=1` under `__i386__` and `X=42` otherwise destroys the alternative branch before IR generation, so one resulting module cannot recover both target meanings.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-target-selection', 'Distinguishing portable IR from machine output requires knowing that a later target triple selects the concrete backend.'),
    ],
    tags: ['llvm', 'ir', 'portability'],
    sources: [
      source(
        'LangImpl10.rst lines 99-153, target independence',
        'LLVM IR can preserve a portable language\'s semantics when frontend code avoids target queries, while C-family source and preprocessing often embed sizes, ABI, or target conditionals; restricted fixed-size subsets can recover portability.',
        'Audit source-to-IR choices for target assumptions and state the portability boundary.',
      ),
    ],
    problems: [
      mc(
        'classify',
        'Which frontend choice most directly destroys one-module target independence before backend selection?',
        [
          ['A', 'Represent every source number as LLVM double.'],
          ['B', 'Use a source conditional on host pointer width to emit different constants.'],
          ['C', 'Attach readable SSA names.'],
          ['D', 'Delay target-machine creation until object emission.'],
        ],
        'B',
        'B commits generated semantics to the build host. The other choices are target-neutral or deliberately defer target selection.',
      ),
      written(
        'audit',
        'A portable language defines `word` as exactly 32 bits. Its frontend always lowers word addition to `i32`, then selects a target later. Explain why this can remain portable and name one separate ABI caveat.',
        'The answer must say the source contract fixes the size independent of host, so `i32` preserves it. A caveat may involve calls to target libraries, layout, calling conventions, or unsupported operations.',
        'Lowering to `i32` follows the language definition rather than querying the compiler host. Portability can still fail at an external-library boundary if the called ABI does not use the same fixed interface.',
      ),
      written(
        'diagnose',
        'One IR file was generated on x86 with constant 8 for `sizeof(pointer)` and is later run on a 32-bit target. Explain the baked-in assumption and a portable direction.',
        'The answer must identify host pointer size folded into IR. It should defer layout-dependent calculation to target-aware IR/codegen, use an appropriate GEP-based expression, or otherwise avoid a host constant.',
        'The frontend encoded x86-64 pointer width as a source constant. Represent the size through target-resolved layout operations rather than calculating 8 from the build host.',
      ),
      written(
        'boundary',
        'A language core is target-independent, but its program calls a platform-only graphics library. Is the complete program necessarily portable? Distinguish language from library.',
        'The answer must say no: portable core semantics/IR do not make every external dependency available or behaviorally identical on all targets.',
        'The language and its generated core IR may be portable, while that program is not runnable where the external graphics API or compatible ABI is absent.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-safety-layering',
    title: 'Language Safety Layering',
    summary: 'Place memory and execution safety guarantees above LLVM IR rather than assuming the IR enforces them.',
    knowledgePointTitle: 'Frontend runtime safety responsibility',
    exposition: 'LLVM can implement safe languages, but LLVM IR is not itself a safety boundary. It permits unsafe pointer casts, buffer overruns, use-after-free, and other operations. A language safety guarantee therefore comes from coordinated language rules, frontend validation/lowering, runtime checks or memory management, and sometimes operating-system isolation. LLVM verification checks IR structural/type rules; it does not prove the high-level program cannot corrupt memory.',
    examples: [
      'A safe array language can insert a bounds check before every element access and expose no unchecked pointer escape; LLVM then optimizes the checked IR but does not invent the source guarantee.',
      'An LLVM function can be perfectly well-typed yet compute an out-of-bounds address and load from it. Passing the verifier is not evidence of memory safety.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-codegen-state', 'Safety decisions affect which operations and checks AST codegen is allowed to place in otherwise valid LLVM IR.'),
    ],
    tags: ['llvm', 'safety', 'language-design'],
    sources: [
      source(
        'LangImpl10.rst lines 155-169, safety guarantees',
        'LLVM IR permits unsafe operations, so a safe language must enforce its guarantee through design, frontend, runtime, and possibly operating-system layers.',
        'Evaluate whether a proposed compiler pipeline actually enforces a stated safety guarantee.',
      ),
    ],
    problems: [
      mc(
        'discriminate',
        'A module passes `verifyFunction`. Which conclusion is justified?',
        [
          ['A', 'Its LLVM structure and checked IR invariants are valid, but source-level memory safety is not thereby proven.'],
          ['B', 'No pointer can ever be out of bounds.'],
          ['C', 'Every heap object will be garbage collected.'],
          ['D', 'The operating system cannot terminate it.'],
        ],
        'A',
        'The verifier detects IR consistency errors, not all unsafe behaviors expressible by valid IR.',
      ),
      written(
        'design',
        'A new language promises every array access is bounds checked. Name two enforcement points its compiler/runtime can use before LLVM executes the load.',
        'The response must require the frontend to preserve/prove bounds or emit a comparison/branch/trap and the runtime to handle failure or provide checked access. Equivalent layered mechanisms are acceptable.',
        'Carry array length with the value and have codegen compare the index against it before forming the load; branch to a runtime bounds-error handler when the check fails.',
      ),
      written(
        'diagnose',
        'A designer claims opaque pointers in generated IR automatically prevent use-after-free. Explain the missing guarantee.',
        'The answer must say pointer representation does not track object lifetime; the language needs ownership, tracing GC, runtime checks, or another lifetime discipline.',
        'Opaque pointer typing hides pointee structure but does not know whether storage was freed. Enforce lifetime through the language/frontend/runtime, such as ownership checks or garbage collection.',
      ),
      written(
        'boundary',
        'A sandbox validates all source syntax but lets extern declarations resolve any process symbol. Explain why syntax validation alone does not establish execution safety.',
        'The answer must say valid syntax can still call dangerous native capabilities; restrict resolver exposure and/or isolate execution in addition to frontend checks.',
        'A well-formed call to an arbitrary host function can perform unsafe I/O or memory operations. Enforce a native-symbol allowlist and use runtime/OS isolation appropriate to the guarantee.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-language-specific-optimization',
    title: 'Language-Specific Optimization',
    summary: 'Preserve or reintroduce source semantics at the layer where a high-level optimization can still prove its rewrite.',
    knowledgePointTitle: 'Semantic optimization placement',
    exposition: 'Lowering can lose high-level distinctions: on an ILP32 target, source `int` and `long` may both become `i32`, and structurally identical source types may map to one LLVM type because LLVM generally uses structural rather than source-name equivalence. That does not prevent language-aware optimization. A frontend can optimize its AST before information is lost, a custom LLVM pass can recognize language/runtime patterns, metadata or IR extensions can preserve facts, and generic LLVM passes can handle lower-level consequences. The right placement depends on which facts the proof needs.',
    examples: [
      'A pass that knows the language runtime function `terminate_success()` never returns can rewrite surrounding control flow when that semantic contract is preserved in a recognizable call or attribute.',
      'If two nominally distinct one-field source structs both lower to the same anonymous LLVM structure and no metadata remains, a later pass cannot safely optimize based on which source name was used.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-pass-kinds', 'One placement option is a language-aware transform pass whose scope and analyses must be chosen deliberately.'),
      prerequisite('llvm-kaleidoscope-target-independence', 'Preserving source facts must be distinguished from prematurely encoding machine-specific facts in otherwise portable IR.'),
    ],
    tags: ['llvm', 'optimization', 'language-design', 'types'],
    sources: [
      source(
        'LangImpl10.rst lines 171-215, language-specific optimizations',
        'LLVM lowering loses some nominal source information, but frontends can optimize before lowering, preserve facts in IR/metadata, extend LLVM, or add language-aware passes and runtime-library knowledge.',
        'Choose the earliest or latest layer that still has enough semantic evidence for a proposed rewrite.',
      ),
    ],
    problems: [
      mc(
        'select',
        'An optimization depends on distinguishing two nominal source types that lower to the same LLVM structure. No metadata preserves their names. Where is the safest available place to perform it?',
        [
          ['A', 'On the source AST before the distinction is erased'],
          ['B', 'After final machine-code emission by guessing from register numbers'],
          ['C', 'In the linker using only equal LLVM layouts'],
          ['D', 'Nowhere, because LLVM forbids frontend optimization'],
        ],
        'A',
        'The AST still carries the nominal fact needed by the proof. Later structural IR cannot reconstruct it without preserved metadata.',
      ),
      written(
        'design',
        'A language defines runtime call `pure_length(s)` as side-effect free and deterministic. Give two ways to make repeated-call elimination possible.',
        'The response must propose either optimizing on a high-level IR/AST with that known contract, annotating or representing the call so an LLVM pass can prove purity, or writing a language-aware pass. Two distinct options are required.',
        'The frontend can combine repeated `pure_length` calls before lowering. Alternatively, preserve purity with suitable LLVM attributes/metadata and let a language-aware or generic CSE pass eliminate duplicates.',
      ),
      written(
        'diagnose',
        'A late pass tries to distinguish source `Meters` from `Seconds`, but both were lowered to plain double and all names were discarded. Explain why debug metadata alone may not be a sound optimization proof.',
        'The answer must say the semantic distinction is gone from normal IR and debug info is primarily descriptive/not necessarily optimization-preserved proof. Preserve a semantic tag or optimize earlier.',
        'Both operands are now structurally identical doubles. Do not infer rewrite legality from optional debug labels; retain a semantic type marker in the optimization IR or perform the unit-aware rewrite before lowering.',
      ),
      written(
        'boundary',
        'Does the fact that LLVM loses some source information imply the backend should know every high-level language rule? Explain the division of labor.',
        'The answer must say no: generic LLVM handles broadly applicable IR optimization, while frontend/high-level IR or custom passes retain language-specific semantics; information can be deliberately preserved when useful.',
        'No. Keep source-only proofs in the frontend or a high-level IR, encode selected contracts for custom/generic LLVM passes, and leave machine-independent low-level cleanup to the backend.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-extension-architecture',
    title: 'Frontend Extension Architecture',
    summary: 'Place a proposed language feature in frontend IR, runtime, target-aware lowering, or control transformation according to its operational needs.',
    knowledgePointTitle: 'Feature implementation placement',
    exposition: 'The conclusion sketches implementation layers. Globals add `GlobalVariable` storage plus a fallback symbol lookup. Typed locals store type information with bindings; arrays and aggregates require type-aware address calculation such as `getelementptr`. High-level containers often lower to a language runtime rather than inlining every operation. Heap memory can use allocation APIs or LLVM garbage-collection support; exceptions can use LLVM unwinding, explicit error returns, or other control conventions. Target-independent `sizeof`/`offsetof` can be represented with GEP-based IR instead of host constants. Explicitly managed stack frames may require continuation-passing style plus tail calls. Compiler technology also applies outside conventional languages.',
    examples: [
      'A hash table feature is naturally split: the frontend type-checks operations and lowers them to calls, while a runtime implements allocation, hashing, growth, and cleanup.',
      'A portable field offset should not be computed from the compiler host layout; emit an IR expression whose target data layout resolves it during lowering.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-host-symbol-resolution', 'Runtime-lowered features need a controlled ABI and symbol-resolution path for their helper functions.'),
      prerequisite('llvm-kaleidoscope-mem2reg-eligibility', 'Choosing stack, heap, aggregate, or escaped storage requires knowing which local shapes LLVM can promote automatically.'),
      prerequisite('llvm-kaleidoscope-language-specific-optimization', 'Feature placement must preserve the semantics needed for high-level checks and optimizations before lowering loses them.'),
      prerequisite('llvm-kaleidoscope-safety-layering', 'Heap, exception, and runtime designs must implement the language\'s claimed safety guarantees rather than inheriting them from IR.'),
    ],
    tags: ['llvm', 'language-design', 'runtime', 'extensions'],
    sources: [
      source(
        'LangImpl10.rst lines 8-97 and 217-251, extension roadmap and IR tips',
        'Future features span global lookup, typed bindings, GEP-based aggregates/layout, runtime lowering, heap or GC support, exception strategies, unusual compiler domains, portable layout expressions, and CPS/tail-call managed frames.',
        'Select and justify an implementation layer for a concrete language extension.',
        'synthesis',
      ),
    ],
    problems: [
      mc(
        'select',
        'A language adds hash maps with resizing, allocation, and collision handling. Which initial architecture best matches the source guidance?',
        [
          ['A', 'Inline the entire hash-map implementation into every element lookup regardless of size.'],
          ['B', 'Type-check/lower map operations in the frontend and call a language runtime that owns complex behavior.'],
          ['C', 'Represent each map as an operator precedence value.'],
          ['D', 'Assume LLVM IR automatically supplies a standard hash map.'],
        ],
        'B',
        'A runtime centralizes a substantial reusable abstraction while the frontend preserves language typing and operation semantics.',
      ),
      written(
        'design',
        'Add typed global variable `counter` of 64-bit integer type to a Kaleidoscope successor. Name the symbol-table and LLVM storage changes needed at a high level.',
        'The response must add type information to bindings, create an LLVM GlobalVariable of matching type, and extend unresolved variable lookup to the global table before erroring. Load/store behavior should respect the global address.',
        'Record `counter : i64` in a global binding table, create an `i64` GlobalVariable in the module, and make variable lookup fall back from locals to that global address; reads load and assignments store using i64 operations.',
      ),
      written(
        'portable',
        'A frontend needs the byte offset of field 3 in a target-dependent struct but wants one portable IR module. Explain why a host-side integer constant is wrong and name the IR technique suggested.',
        'The answer must say host layout may differ from final target and use a getelementptr-based null/base address calculation or equivalent target-resolved GEP expression.',
        'Do not bake the compiler machine\'s offset into IR. Express the field address with `getelementptr` from an appropriate base and convert the resulting offset as needed so target layout resolves it.',
      ),
      written(
        'boundary',
        'A designer wants garbage-collected explicitly managed stack frames for closures. Is adding `malloc` calls alone the full transformation suggested by the conclusion? Name the deeper control-flow requirement.',
        'The answer must say no and identify conversion to continuation-passing style plus use of tail calls for explicit frame management; GC/runtime support also remains necessary.',
        'No. The cited approach rewrites control into continuation-passing style and relies on tail calls so explicit heap-managed frames can replace the native call stack, alongside the chosen collector/runtime.',
      ),
    ],
  },
];
