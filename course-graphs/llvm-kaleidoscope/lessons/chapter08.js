'use strict';

const { mc, written, prerequisite, source } = require('./helpers');

module.exports = [
  {
    id: 'llvm-kaleidoscope-target-selection',
    title: 'LLVM Target Selection',
    summary: 'Obtain and validate a target triple after initializing the target registries required for object emission.',
    knowledgePointTitle: 'Target triple lookup',
    exposition: 'LLVM can generate code for the host or a different architecture. A target triple identifies architecture/subarchitecture, vendor, system, and ABI. The tutorial calls `sys::getDefaultTargetTriple()` for the current machine rather than hard-coding one, initializes all target infos, targets, target MCs, assembly parsers, and assembly printers, then asks `TargetRegistry::lookupTarget`. Lookup failure usually means an invalid triple or an omitted registry initialization and must be reported before machine creation.',
    examples: [
      'On one Linux host the default may be `x86_64-unknown-linux-gnu`; another host can produce a different string, so copying that literal would not mean “current machine.”',
      'A valid AArch64 triple still fails lookup if the program did not link and initialize that target. The spelling and the registry contents are separate requirements.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-codegen-state', 'Target selection configures the module and IR generation infrastructure already used by the frontend.'),
    ],
    tags: ['llvm', 'object-code', 'targets'],
    sources: [
      source(
        'LangImpl08.rst lines 15-77, choosing a target',
        'A target triple identifies the code-generation platform; the host default avoids hard-coding, all needed registries must be initialized, and lookup errors precede target-machine creation.',
        'Select or diagnose a target triple and registry lookup for a requested compilation platform.',
      ),
    ],
    problems: [
      mc(
        'diagnose',
        '`lookupTarget` reports that a known x86 triple is unavailable. The string was copied correctly. Which check should come first?',
        [
          ['A', 'Whether target registry initialization routines were called and the target was linked'],
          ['B', 'Whether the parser uses comma-separated call arguments'],
          ['C', 'Whether mem2reg promoted local variables'],
          ['D', 'Whether debug locations were finalized'],
        ],
        'A',
        'A addresses the two failure causes named by this setup: target availability/initialization and triple validity.',
      ),
      written(
        'construct',
        'Write the essential C++ steps to choose the current host triple and look up its `Target`, including error handling in prose or pseudocode.',
        'The response must obtain `sys::getDefaultTargetTriple`, initialize appropriate target registries, call `TargetRegistry::lookupTarget(triple,error)`, and stop/report when null.',
        'Initialize target infos/targets/MCs/asm support; `auto triple=sys::getDefaultTargetTriple(); std::string error; auto target=TargetRegistry::lookupTarget(triple,error); if(!target){ errs()<<error; return 1; }`.',
      ),
      written(
        'compare',
        'A build requirement says “compile for the current machine.” Compare using a literal `x86_64-unknown-linux-gnu` with `getDefaultTargetTriple()` on an ARM laptop.',
        'The answer must say the literal requests x86-64 Linux cross output, while the API returns the ARM host triple. The latter matches the stated current-machine requirement.',
        'The literal does not adapt and would target x86-64. `getDefaultTargetTriple()` asks LLVM for the ARM laptop\'s own architecture/system/ABI and therefore implements native output.',
      ),
      written(
        'boundary',
        'Does initializing only the native target satisfy a later request to cross-compile for a target not built into the executable? Explain.',
        'The answer must say no: lookup can only find linked/initialized targets. Cross compilation requires including and initializing the requested backend, while the tutorial chooses all for simplicity.',
        'No. A triple is only a name; its backend must be linked and registered. Initialize the requested cross target or use the all-target setup shown for this object emitter.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-target-machine',
    title: 'LLVM Target Machine',
    summary: 'Create a concrete machine description from target triple, CPU, feature, option, and relocation choices.',
    knowledgePointTitle: 'Machine description configuration',
    exposition: 'A `Target` identifies a backend family; `TargetMachine` adds the concrete triple, CPU, feature string, target options, and relocation model used to generate code. `llc -march=... -mattr=help` can list known CPU and feature names. The tutorial chooses CPU `generic`, no additional features, default options, and position-independent relocation. Choosing a specific CPU or features can enable specialized instructions but also narrows where the object may run.',
    examples: [
      'Creating the machine with CPU `generic` and empty features avoids assuming an optional instruction set beyond the target baseline.',
      'Choosing an AVX2 feature for an x86 target may improve generated code on supporting CPUs, but the resulting object is not safely runnable on an older x86 processor without AVX2.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-target-selection', 'A validated `Target` and triple are required inputs to `createTargetMachine`.'),
    ],
    tags: ['llvm', 'object-code', 'target-machine'],
    sources: [
      source(
        'LangImpl08.rst lines 79-118, Target Machine',
        'A target machine combines triple, CPU, features, options, and relocation model; `llc` reveals valid choices and the tutorial uses generic CPU with PIC.',
        'Configure a machine description or evaluate its portability tradeoff.',
      ),
    ],
    problems: [
      mc(
        'select',
        'Which configuration best matches the tutorial\'s broadly compatible native example?',
        [
          ['A', 'CPU `generic`, empty features, default TargetOptions, PIC relocation'],
          ['B', 'A hard-coded unrelated CPU with every optional feature enabled'],
          ['C', 'No target triple and no TargetMachine'],
          ['D', 'A parser precedence map used as CPU features'],
        ],
        'A',
        'A is the concrete configuration shown. It supplies required machine information without optional CPU specialization.',
      ),
      written(
        'query',
        'Give the command pattern from the source for discovering CPUs and features known to the x86 backend, and state what decision it informs.',
        'The response must use llvm-as piped to llc with `-march=x86 -mattr=help` or equivalent and say it informs valid CPU/feature strings for TargetMachine.',
        '`llvm-as < /dev/null | llc -march=x86 -mattr=help`; use the listed names when selecting the TargetMachine CPU and feature set.',
      ),
      written(
        'tradeoff',
        'A compiler targets a deployment fleet containing both baseline x86-64 and newer AVX2 machines. Explain the consequence of setting AVX2 unconditionally.',
        'The answer must say specialized instructions may improve newer-machine performance but can make the object unusable on baseline machines. It should choose generic/baseline or produce separate variants if broad compatibility is required.',
        'An unconditional AVX2 feature permits instructions older fleet members cannot execute. Use a common baseline, or build and select separate machine-specific objects.',
      ),
      written(
        'boundary',
        'Is the `Target` returned by registry lookup already the complete object-code configuration? Name at least two choices still supplied to `TargetMachine`.',
        'The answer must say no and name items such as CPU, feature set, TargetOptions, relocation model, or the concrete triple.',
        'No. The backend family still needs a concrete triple plus choices such as CPU `generic`, feature string, target options, and PIC relocation when creating `TargetMachine`.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-module-target-config',
    title: 'Module Target Configuration',
    summary: 'Attach target triple and data layout to the LLVM module before optimization and emission.',
    knowledgePointTitle: 'Module layout annotation',
    exposition: 'The module is configured with the selected target triple and `TargetMachine->createDataLayout()`. The triple identifies the intended platform; the data layout records target properties such as sizes, alignments, and representation conventions that optimization and code generation need. LLVM can sometimes proceed without explicit settings, but the frontend performance guidance recommends supplying them so transformations do not guess or miss target-aware opportunities.',
    examples: [
      'An x86-64 target machine creates a layout describing that target\'s pointer and alignment rules; storing it on the module lets later passes interpret memory operations consistently.',
      'Setting an AArch64 triple while retaining a layout copied from x86-64 creates contradictory target metadata; both properties must come from the same selected machine.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-target-machine', 'Only the concrete TargetMachine can create the data layout that must agree with the chosen triple.'),
    ],
    tags: ['llvm', 'module', 'data-layout'],
    sources: [
      source(
        'LangImpl08.rst lines 120-133, configuring the Module',
        'The module should receive both the chosen target triple and the data layout produced by that same target machine so optimization and emission know target properties.',
        'Audit or repair target metadata attached to a module.',
      ),
    ],
    problems: [
      mc(
        'diagnose',
        'A module says its triple is AArch64 but its data layout was copied from an x86-64 TargetMachine. What is the correct repair?',
        [
          ['A', 'Remove every function argument name.'],
          ['B', 'Generate both triple and layout from the same intended TargetMachine.'],
          ['C', 'Raise multiplication precedence.'],
          ['D', 'Run mem2reg twice.'],
        ],
        'B',
        'Target metadata must describe one coherent machine; mixing layouts can misstate size/alignment conventions.',
      ),
      written(
        'construct',
        'Write the two module-configuration calls after `TargetTriple` and `TargetMachine` are available.',
        'The response must call setDataLayout with TargetMachine createDataLayout and setTargetTriple with TargetTriple. Order is not semantically important.',
        '`TheModule->setDataLayout(TargetMachine->createDataLayout()); TheModule->setTargetTriple(TargetTriple);`',
      ),
      written(
        'explain',
        'Why can target layout information improve optimization even before the object-emission pass runs?',
        'The answer must connect data layout to sizes, alignments, or legal/efficient memory transformations known to analysis passes. It must not claim the module becomes machine code immediately.',
        'Passes can use exact target size and alignment facts when simplifying memory and pointer operations. The module stays IR, but its transformations become target-informed.',
      ),
      written(
        'boundary',
        'The tutorial says explicit configuration is not strictly necessary. Does that make a wrong explicit layout harmless? Explain the distinction.',
        'The answer must say no: omission may allow defaults or deferred decisions, while contradictory metadata positively asserts false target properties and can mislead passes/codegen.',
        'No. “Optional” means LLVM may derive or defer missing information; a supplied incorrect layout is an affirmative, inconsistent contract and should be fixed or removed.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-object-emission',
    title: 'Object File Emission',
    summary: 'Open a destination safely and run the target emission pass pipeline to produce a flushed object file.',
    knowledgePointTitle: 'Target emission pass execution',
    exposition: 'The static compiler opens `output.o` with `raw_fd_ostream` and checks its `error_code` before use. A legacy `PassManager` is configured for `CodeGenFileType::ObjectFile`; `TargetMachine->addPassesToEmitFile` may reject an unsupported file type, which is another fatal setup error. Running the pass manager on the configured module generates bytes, and flushing the destination completes the write. Success requires target setup, a writable destination, a supported emission mode, and a valid module.',
    examples: [
      'If opening `output.o` reports permission denied, the compiler prints that error and exits before building an emission pipeline; pass configuration cannot repair the file system.',
      'If `addPassesToEmitFile` succeeds, `pass.run(*TheModule)` performs target lowering and writes object bytes through the destination stream, which is then flushed.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-module-target-config', 'The emission pipeline consumes a module whose target triple and layout agree with the TargetMachine.'),
    ],
    tags: ['llvm', 'object-code', 'emission'],
    sources: [
      source(
        'LangImpl08.rst lines 134-165, Emit Object Code',
        'Object emission checks output-stream creation, asks the target machine to add an object-file emission pipeline, runs it on the module, and flushes the destination.',
        'Order or diagnose the file and pass-manager operations that produce an object file.',
      ),
    ],
    problems: [
      mc(
        'localize',
        'The compiler prints “Could not open file: Permission denied.” Which later action should not run?',
        [
          ['A', 'Target pass execution writing to that invalid destination'],
          ['B', 'Lexer keyword recognition during an earlier successful parse'],
          ['C', 'Creation of the source file by the user'],
          ['D', 'Selection of operator precedence'],
        ],
        'A',
        'An unusable stream is a terminal I/O setup failure; running target emission cannot produce a valid object there.',
      ),
      written(
        'sequence',
        'Order these object-emission actions: run passes, open destination, flush, add target emission passes, check open error, check addPasses result.',
        'The response must open then check; add passes then check; run; flush. It must not run after either error.',
        'open destination → check `EC` → call `addPassesToEmitFile` → check its result → `pass.run(*TheModule)` → `dest.flush()`.',
      ),
      written(
        'diagnose',
        '`addPassesToEmitFile` returns true. The program ignores it and runs an otherwise empty pass manager, producing an empty file. Explain the API result and repair.',
        'The answer must say true signals the target cannot emit the requested file type; report and stop rather than treating it as success.',
        'The setup failed: this TargetMachine cannot emit that object-file mode. Print the error and return before `pass.run`, or select a supported target/file type.',
      ),
      written(
        'boundary',
        'A nonempty `output.o` exists from a previous run, but the current open attempt fails. May the compiler report current success merely because the path contains bytes? Explain.',
        'The answer must say no: stale file existence is not evidence that the current module was emitted. Success must follow this run\'s open, pipeline, run, and flush sequence.',
        'No. Those bytes may be stale. Report the current open error and avoid claiming this module produced the preexisting file.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-object-linking',
    title: 'Object ABI Linking',
    summary: 'Verify emitted code by linking a C-compatible caller whose declaration exactly matches the generated function.',
    knowledgePointTitle: 'C ABI caller compatibility',
    exposition: 'The tutorial verifies `output.o` by linking it with a small C++ program. The caller declares the generated function inside `extern "C"` so its symbol name follows C linkage and matches the LLVM function. Its parameter count and double types must match the Kaleidoscope prototype. The link step combines caller and object; running the executable tests both symbol resolution and behavior. The object-emission example links broad LLVM components during compiler construction, but the final caller only needs the emitted object\'s external interface.',
    examples: [
      'Kaleidoscope `def average(x y) (x+y)*0.5;` is called from C++ as `extern "C" double average(double,double);`; linking with `output.o` lets `average(3,4)` print 3.5.',
      'Declaring `int average(int,int)` may name the same symbol under C linkage but gives the caller an incompatible ABI/type expectation, so matching the name alone is insufficient.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-object-emission', 'A linkable object file must first be successfully emitted for the configured target.'),
      prerequisite('llvm-kaleidoscope-prototype-codegen', 'The external caller declaration must match the function type and linkage derived from the Kaleidoscope prototype.'),
    ],
    tags: ['llvm', 'object-code', 'linking', 'abi'],
    sources: [
      source(
        'LangImpl08.rst lines 167-209, compiling testing and linking output',
        'The compiler emits an average function object, and a C++ caller with matching `extern "C"` double interface links and executes it to verify the artifact.',
        'Construct or audit a native caller declaration and link test for a generated function.',
      ),
    ],
    problems: [
      mc(
        'select',
        'Kaleidoscope defines `def weighted(x y w) ...`. Which C++ declaration best matches its emitted interface?',
        [
          ['A', '`double weighted(double, double);`'],
          ['B', '`extern "C" void weighted(double, double, double);`'],
          ['C', '`extern "C" double weighted(double, double, double);`'],
          ['D', '`extern "C" double weighted(...);`'],
        ],
        'C',
        'The source has three implicit double parameters and a double result, and C linkage preserves the expected symbol name.',
      ),
      written(
        'construct',
        'Write a minimal C++ declaration and call expression for emitted Kaleidoscope `def square(x) x*x;` using input 5.0.',
        'The response must declare `extern "C" double square(double);` and call `square(5.0)`. A surrounding main/print statement is optional.',
        '`extern "C" double square(double);` then, for example, `std::cout << square(5.0);`.',
      ),
      written(
        'diagnose',
        'The object exports symbol `average`, but a C++ caller declares it without `extern "C"` and the linker reports an undefined mangled name. Explain the mismatch.',
        'The answer must identify C++ name mangling versus the plain LLVM/C ABI symbol and repair the declaration with C linkage.',
        'The caller requests a C++-mangled `average` symbol that the object does not define. Wrap the matching prototype in `extern "C"`.',
      ),
      written(
        'boundary',
        'A caller links successfully but passes one argument to a generated two-argument function through an incorrect manual function-pointer cast. Does successful symbol resolution prove the call is valid? Explain.',
        'The answer must say no: symbol name resolution and ABI type compatibility are separate; the call signature must match arity and double types or behavior is invalid/undefined.',
        'No. The linker found a name, but the calling code supplies the wrong register/stack argument contract. Use the exact two-double function type before invocation.',
      ),
    ],
  },
];
