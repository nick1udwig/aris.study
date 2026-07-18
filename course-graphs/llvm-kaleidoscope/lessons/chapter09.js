'use strict';

const { mc, written, prerequisite, source } = require('./helpers');

module.exports = [
  {
    id: 'llvm-kaleidoscope-debugging-contract',
    title: 'Source Debugging Contract',
    summary: 'Identify the metadata needed to map optimized machine state back to source functions, variables, types, and locations.',
    knowledgePointTitle: 'Binary-to-source mapping',
    exposition: 'Source-level debugging needs metadata that relates machine code and runtime state back to the programmer\'s file. LLVM commonly emits DWARF descriptions of types, source locations, functions, and variable locations. Optimization complicates this mapping: instructions can merge or move, source locations compete, variables can move or disappear, and stepping may jump. The tutorial disables optimization to teach the basic metadata path and uses ahead-of-time output because its current JIT path is not debug-enabled.',
    examples: [
      'A breakpoint on a Kaleidoscope expression needs generated instructions tagged with that expression\'s line, column, and lexical scope; function name alone cannot select the source statement.',
      'If an optimizer merges two source operations into one machine instruction, only limited location metadata can remain on that instruction, so stepping may not mirror source order exactly.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-object-linking', 'The chapter debugs a standalone executable built from emitted IR/object code rather than the earlier interactive JIT.'),
    ],
    tags: ['llvm', 'debugging', 'dwarf'],
    sources: [
      source(
        'LangImpl09.rst lines 8-62, debug information purpose and optimization difficulty',
        'DWARF maps binary state to source types, locations, and variables; optimization can merge instructions or obscure variables, so the tutorial disables it and avoids JIT debugging.',
        'Determine which missing or transformed metadata explains a debugger symptom.',
      ),
    ],
    problems: [
      mc(
        'localize',
        'A debugger names function `fib` correctly but cannot show which source expression produced the current instruction. Which metadata class is most directly missing?',
        [
          ['A', 'Operator precedence'],
          ['B', 'Per-instruction source location metadata'],
          ['C', 'JIT resource trackers'],
          ['D', 'Numeric lexer payload'],
        ],
        'B',
        'Function metadata identifies the subprogram, but line/column locations connect individual instructions to source expressions.',
      ),
      written(
        'map',
        'For each debugger task, name the needed metadata category: show parameter x, stop on line 7 column 4, display its type as double, and show the current function name.',
        'The response must map x to variable-location metadata, line/column to source location, double to type metadata, and function name to subprogram/function metadata.',
        'Parameter x needs local-variable/location metadata; line 7 column 4 needs DILocation; double needs DIType; the function name needs a DISubprogram.',
      ),
      written(
        'explain',
        'An optimizer replaces two adjacent source arithmetic operations with one instruction. Explain why perfect single-step correspondence may be impossible even if passes preserve one valid location.',
        'The answer must say one generated instruction cannot simultaneously behave as two separate source stops with one retained location, so one location wins and stepping can skip/jump.',
        'The optimized instruction embodies both operations but carries only one practical current source location. The debugger cannot reconstruct two distinct execution steps from that one machine action.',
      ),
      written(
        'boundary',
        'Does emitting DWARF by itself make the tutorial\'s ORC JIT session source-debuggable? Apply the chapter caveat.',
        'The answer must say no: the tutorial explicitly avoids JIT debugging and changes to standalone ahead-of-time compilation. JIT registration/support would require additional work outside this path.',
        'No. This chapter emits debug metadata into a standalone compilation path; it does not register the JIT\'s generated objects and symbols with a debugger.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-debug-aot-mode',
    title: 'Debuggable AOT Mode',
    summary: 'Convert the interactive compiler into a simple one-input standalone IR producer for source-debugging experiments.',
    knowledgePointTitle: 'Standalone debug compilation mode',
    exposition: 'To isolate debug metadata from JIT debugging, the tutorial names the synthesized top-level function `main`, removes REPL prompts, disables optimization passes and JIT invocation, and prints the completed LLVM IR. It accepts a source file through standard input and limits the demo to one top-level command to minimize changes. Piping the emitted IR to `clang -x ir -` produces a standalone executable. These are mode changes for the demonstration, not permanent requirements of LLVM debug information.',
    examples: [
      '`Kaleidoscope-Ch9 < fib.ks |& clang -x ir -` sends the compiler\'s IR stream to clang and creates a native executable that a debugger can load.',
      'Keeping the top-level name anonymous would not provide the conventional program entry symbol expected by the native linker; renaming it `main` supplies that entry in this demo.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-top-level-driver', 'The ahead-of-time mode edits the existing driver prompts and top-level-expression wrapper behavior.'),
      prerequisite('llvm-kaleidoscope-debugging-contract', 'Disabling JIT and optimization is a deliberate scope choice motivated by the source-debugging contract and its complications.'),
    ],
    tags: ['llvm', 'debugging', 'aot'],
    sources: [
      source(
        'LangImpl09.rst lines 27-47 and 64-154, standalone debug mode',
        'The debug demo uses one source input, names the top-level function main, removes prompts, disables JIT and optimization, prints IR, and pipes it to clang for a standalone executable.',
        'Reconfigure or diagnose the tutorial compiler in its minimal ahead-of-time debug mode.',
      ),
    ],
    problems: [
      mc(
        'select',
        'Which change supplies a conventional native entry point for the standalone demo?',
        [
          ['A', 'Rename the synthesized top-level prototype to `main`.'],
          ['B', 'Increase `*` precedence.'],
          ['C', 'Keep only `__anon_expr` and remove all names.'],
          ['D', 'Turn every variable into a global.'],
        ],
        'A',
        'The native link/run path expects an entry symbol, and this demo makes the one top-level expression function serve that role.',
      ),
      written(
        'configure',
        'A patch converts the REPL into the Chapter 9 debug demo. Identify four interactive or optimized behaviors that the patch removes or changes.',
        'The response must include naming main, removing prompts, disabling JIT execution, and disabling optimization; printing IR/limiting top-level input may also be named.',
        'Name the synthesized function `main`; remove `ready>` prompts; stop adding/invoking JIT modules; disable the optimization pass set; dump the finished IR for external compilation.',
      ),
      written(
        'pipeline',
        'Describe the data flow in `Kaleidoscope-Ch9 < fib.ks |& clang -x ir -`, from source file to executable.',
        'The answer must say fib.ks feeds the frontend on stdin, the frontend emits LLVM IR, the shell pipes that IR stream to clang with IR input mode, and clang creates the executable.',
        '`fib.ks` is stdin to the Kaleidoscope frontend; its emitted LLVM IR is piped to `clang -x ir -`; clang compiles/links that IR into `a.out` or the platform equivalent.',
      ),
      written(
        'boundary',
        'A production compiler keeps optimization enabled while emitting debug info. Does that contradict LLVM\'s capability, or only exceed this tutorial\'s simplified mode? Explain.',
        'The answer must say optimization with debug metadata is supported but creates mapping compromises; the tutorial disables it for clarity rather than declaring it impossible.',
        'It exceeds the teaching simplification, not LLVM. Real optimized builds preserve and transform debug metadata, accepting that stepping and variable visibility may be less exact.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-compile-unit-metadata',
    title: 'DWARF Compile Unit',
    summary: 'Create and finalize module-level debug metadata with a file, producer, language/ABI choice, and cached double type.',
    knowledgePointTitle: 'Compile-unit metadata setup',
    exposition: 'A DWARF compile unit is the top-level debug container for one source translation unit. `DIBuilder` is created for the LLVM module; a small `DebugInfo` cache retains the compile unit and lazily creates one 64-bit floating `DIType`. `createCompileUnit` records language, source file/directory, and producer. The tutorial uses `DW_LANG_C` because generated functions follow the C ABI and debuggers understand it, and hard-codes `fib.ks` because input arrives by redirection. `DIBuilder::finalize()` must run before the module is dumped.',
    examples: [
      'The first request for the Kaleidoscope value type calls `createBasicType("double",64,DW_ATE_float)`; later requests reuse the cached `DIType*`.',
      'A normal file-based frontend would pass the actual input filename to `createFile`; the hard-coded `fib.ks` is correct only for this constrained demo invocation.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-debug-aot-mode', 'The compile-unit file and producer describe the standalone source translation unit introduced by the debug mode.'),
    ],
    tags: ['llvm', 'debugging', 'dwarf', 'metadata'],
    sources: [
      source(
        'LangImpl09.rst lines 156-235, compile unit and DIBuilder setup',
        'DIBuilder creates one file-backed compile unit and cached double type, uses a C language code to match the generated ABI, and must finalize metadata before module output.',
        'Construct or audit the module-level debug metadata lifecycle.',
      ),
    ],
    problems: [
      mc(
        'explain',
        'Why does the tutorial choose `DW_LANG_C` for a language named Kaleidoscope?',
        [
          ['A', 'The lexer is implemented in C rather than C++.'],
          ['B', 'The generated calling convention and ABI match C, which debuggers understand.'],
          ['C', 'DWARF cannot describe floating-point values in any other language.'],
          ['D', 'The source file extension is `.c`.'],
        ],
        'B',
        'The metadata language code is chosen as the closest accurate debugger ABI model, not from implementation language or filename.',
      ),
      written(
        'construct',
        'Name the essential values recorded when creating the demo compile unit for `fib.ks`.',
        'The response must include a language code (C in the tutorial), DIFile filename/directory, producer string, and association with the DIBuilder/module. Optimization flag details are optional.',
        'Use `DW_LANG_C`, file `fib.ks` in `.`, producer `Kaleidoscope Compiler`, and create the unit through the module\'s `DIBuilder`.',
      ),
      written(
        'diagnose',
        'All debug nodes were created, but the module is printed before `DBuilder->finalize()`. State the lifecycle error and repair point.',
        'The answer must require finalizing near the end of main after metadata construction and before dumping/emitting the module.',
        'The DIBuilder has not completed its metadata graph. Call `DBuilder->finalize()` after all functions/variables are described and before printing the module.',
      ),
      written(
        'boundary',
        'A compiler processes `other.ks` but leaves the hard-coded debug filename `fib.ks`. Will generated arithmetic be wrong? State the actual observable defect.',
        'The answer must say code execution can remain correct, but debugger locations point to the wrong source file and break source display/breakpoints. Use the real input path.',
        'Machine behavior is unchanged, but the debugger associates lines with `fib.ks`, so it may open the wrong text. Record `other.ks` (and its directory) in the compile unit.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-function-debug-metadata',
    title: 'Function Debug Metadata',
    summary: 'Describe each generated function as a DWARF subprogram and attach it to the corresponding LLVM Function.',
    knowledgePointTitle: 'Subprogram attachment',
    exposition: 'During `FunctionAST::codegen`, the debug builder creates a `DIFile` from the compile unit and uses it as the function scope. `createFunction` records source name, file, line and scope line, function debug type, prototyped flag, and definition flag, yielding a `DISubprogram`. `TheFunction->setSubprogram(SP)` attaches that description to generated code. The initial tutorial uses line 0 because source locations have not yet been threaded into the AST; the next step repairs that limitation.',
    examples: [
      'Generated LLVM `@fib` receives a `DISubprogram` named `fib`, scoped to the `fib.ks` DIFile and marked as a definition, so a debugger can name the frame.',
      'Creating a DISubprogram but never calling `setSubprogram` leaves the metadata detached from the LLVM function and prevents the association from guiding later locations.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-function-codegen', 'Function debug metadata is created during the existing LLVM Function assembly path.'),
      prerequisite('llvm-kaleidoscope-compile-unit-metadata', 'Each subprogram needs the compile unit\'s file, type cache, producer context, and DIBuilder.'),
    ],
    tags: ['llvm', 'debugging', 'functions', 'metadata'],
    sources: [
      source(
        'LangImpl09.rst lines 237-271, function debug information',
        'Function codegen creates a file-scoped DISubprogram with a debug function type and attaches it to the LLVM Function.',
        'Construct or diagnose the association between one source function and its debug subprogram.',
      ),
    ],
    problems: [
      mc(
        'localize',
        'A `DISubprogram` named `calc` exists in metadata, but debugger backtraces show no source function for LLVM `@calc`. Which omitted call is most direct?',
        [
          ['A', '`TheFunction->setSubprogram(SP)`'],
          ['B', '`BinopPrecedence[\'*\']=40`'],
          ['C', '`RT->remove()`'],
          ['D', '`TargetRegistry::lookupTarget()`'],
        ],
        'A',
        'The attachment connects the otherwise valid metadata node to the generated function.',
      ),
      written(
        'construct',
        'A metadata builder is about to describe source function `sum` with two double arguments. Specify the information it needs without writing exact API syntax.',
        'The response must include file/scope, function source name, source line/scope line, function debug type matching two arguments, prototyped/definition status, and attachment to the LLVM Function.',
        'Use the compile-unit DIFile as scope, name `sum`, its source line, a debug function type for two double parameters and a double result, definition/prototyped flags, then attach the resulting DISubprogram to `@sum`.',
      ),
      written(
        'diagnose',
        'Two functions both use the same DISubprogram object named `first`. Explain why attaching that object to LLVM function `second` is not harmless metadata reuse.',
        'The answer must say subprogram metadata describes a specific source function identity, type, location, and scope. Create a separate node matching second rather than reusing first.',
        'A DISubprogram is not merely a shared type; it says which source function generated the code. Create and attach a `second` subprogram with its own name/location and matching signature.',
      ),
      written(
        'boundary',
        'Before lexer locations are added, line number 0 is used. Does attaching that subprogram alone enable accurate line breakpoints inside the body? Explain.',
        'The answer must say no: function identity exists, but individual AST/instruction source locations are still absent. Later location tracking and builder debug locations are required.',
        'No. The debugger may recognize the function/frame, but body instructions need real line/column DILocations before source-line breakpoints can be accurate.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-source-location-tracking',
    title: 'Source Location Tracking',
    summary: 'Capture token-start line and column positions and preserve the relevant location on every expression AST node.',
    knowledgePointTitle: 'Token-start location propagation',
    exposition: 'A `SourceLocation` holds line and column. Replacing raw `getchar()` calls with `advance()` updates the lexical cursor: newline or carriage return increments line and resets column, while another character increments column. At each token start the lexer records the current location, and expression AST constructors copy an appropriate location. For a binary expression, the operator location is saved before parsing further tokens and passed into `BinaryExprAST`; otherwise mutable global location state would drift to a later token.',
    examples: [
      'After reading a newline, the next token begins on the next line at column 0 under the tutorial counters; the AST node copies that location rather than referencing the changing cursor.',
      'While parsing `a+b`, the parser saves the `+` token location as `BinLoc` before consuming the RHS, so the binary AST reports the operator position rather than b\'s later position.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-identifier-lexing', 'Location capture is integrated into the character-advance and token-start logic of the existing lexer.'),
      prerequisite('llvm-kaleidoscope-compile-unit-metadata', 'Captured line and column values ultimately refer to the source file declared by the compile unit.'),
    ],
    tags: ['llvm', 'debugging', 'lexer', 'locations'],
    sources: [
      source(
        'LangImpl09.rst lines 273-330, lexical and AST source locations',
        'A location-aware character advance tracks line/column, token starts update current location, AST nodes copy it, and binary nodes preserve the operator location before recursive parsing advances.',
        'Trace or repair line/column propagation from characters to AST nodes.',
      ),
    ],
    problems: [
      mc(
        'diagnose',
        'Every binary expression reports the location of its RHS variable rather than its operator. Which parser action is missing?',
        [
          ['A', 'Save the operator location before consuming the operator/RHS and pass it to the binary node.'],
          ['B', 'Make every token start at column zero.'],
          ['C', 'Use the function prototype line for all expressions.'],
          ['D', 'Delete line tracking from the lexer.'],
        ],
        'A',
        'Recursive parsing advances global lexical state, so the operator position must be copied before that advance.',
      ),
      written(
        'trace',
        'Starting with `LexLoc={Line:3, Col:5}`, `advance()` reads a newline and then the letter `x` on its next call. Give the location state after each call under the shown code.',
        'The response must give line 4 column 0 after newline, then line 4 column 1 after x.',
        'After newline: `{4,0}`. After reading `x`: `{4,1}`.',
      ),
      written(
        'repair',
        'Some lexer branches still call raw `getchar()` while others call `advance()`. Explain the resulting location drift and the systematic repair.',
        'The answer must say untracked characters fail to update line/column, making later token starts incorrect. Replace every input-character read in lexer paths with the location-aware helper.',
        'Any whitespace, identifier, number, or comment character read directly is invisible to the counters. Route all character consumption through `advance()`.',
      ),
      written(
        'boundary',
        'Why should an AST node copy `{Line,Col}` rather than store a pointer to the global `CurLoc`?',
        'The answer must say the global changes as lexing continues; a pointer would make old nodes appear at the newest token. Copying freezes the source position for that construct.',
        'The cursor is mutable session state. Each node needs an immutable snapshot, or every stored pointer would eventually report the same later location.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-debug-scope-locations',
    title: 'Instruction Debug Locations',
    summary: 'Set the IRBuilder debug location from each AST node and maintain the nearest lexical scope with a balanced stack.',
    knowledgePointTitle: 'Scoped builder location state',
    exposition: '`DebugInfo::emitLocation(AST)` sets `IRBuilder`\'s current `DILocation` from the node line, column, and current debug scope. A scope stack contains enclosing `DIScope` objects: the function subprogram is pushed before its body and popped after codegen, while the compile unit is fallback when no lexical block is active. Each AST codegen entry calls the helper so newly emitted instructions inherit the correct location. Passing null clears the builder location, which is later used to mark prologue instructions as source-less.',
    examples: [
      'Inside function `fib`, the top scope is its DISubprogram; emitting location for the AST at line 4 column 8 tags following recursive-call instructions within that function scope.',
      'If codegen forgets to pop `fib` before generating `main`, instructions in main can receive fib\'s lexical scope even when their line numbers look plausible.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-function-debug-metadata', 'The scope stack needs the DISubprogram attached to each generated function.'),
      prerequisite('llvm-kaleidoscope-source-location-tracking', 'The helper needs stable line and column snapshots stored on AST nodes.'),
    ],
    tags: ['llvm', 'debugging', 'locations', 'scope'],
    sources: [
      source(
        'LangImpl09.rst lines 332-381, builder locations and lexical scope stack',
        'Codegen sets the builder DILocation from each AST node and nearest scope, pushes/pops function scopes, and can clear location state with a null AST.',
        'Trace or repair current debug scope and location across function codegen.',
      ),
    ],
    problems: [
      mc(
        'scope',
        'While generating a function body, `LexicalBlocks.back()` is its DISubprogram. Which scope should a new expression DILocation use?',
        [
          ['A', 'Always the compile unit even though a function scope is active'],
          ['B', 'The nearest active DISubprogram from the stack'],
          ['C', 'The previous function left in the module'],
          ['D', 'No scope because expressions are doubles'],
        ],
        'B',
        'The active lexical block is the closest source scope for instructions emitted from the function expression.',
      ),
      written(
        'sequence',
        'Give the scope-stack lifecycle for generating function `calc`: subprogram exists, body codegen emits nodes, function completes.',
        'The response must push calc SP before body locations, emit each node using that top scope, and pop calc unconditionally at function end, including careful error cleanup.',
        'Push `calc`\'s DISubprogram; call `emitLocation(this)` as each AST node begins codegen; after body/function handling, pop the subprogram so the prior scope is restored.',
      ),
      written(
        'diagnose',
        'The debugger attributes `main` instructions to `fib` after fib codegen failed early. Identify the likely unbalanced state and repair principle.',
        'The answer must identify a missing pop on an error path and require balanced/RAII cleanup so every unconditional push has a corresponding pop.',
        'Fib\'s DISubprogram remained on `LexicalBlocks`. Ensure all returns after the push pop it, preferably with scoped cleanup, before generating another function.',
      ),
      written(
        'boundary',
        'A prologue calls `emitLocation(nullptr)`. Interpret that state change without treating it as source line zero.',
        'The answer must say it clears the current debug location using an empty DebugLoc so subsequent setup instructions have no source location.',
        'It resets the builder to no current source location. The following instructions are deliberately untagged rather than attributed to a fabricated line 0.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-variable-debug-metadata',
    title: 'Parameter Debug Metadata',
    summary: 'Describe each argument variable at its alloca and keep prologue instructions outside ordinary source stepping.',
    knowledgePointTitle: 'Argument variable declaration record',
    exposition: 'While creating argument allocas, codegen creates a `DILocalVariable` for each parameter with subprogram scope, source name, one-based argument index, source file/line, and cached double type. `insertDeclare` emits a `#dbg_declare` record tying that source variable to its alloca at a starting location. The incoming argument is then stored and the slot enters `NamedValues`. Before emitting these prologue operations, codegen clears the builder source location; debuggers conventionally skip leading unlocated instructions. It sets the body AST location when real source computation begins.',
    examples: [
      'For `fib(x)`, x receives parameter index 1, double debug type, and a declare record pointing at `%x.addr`; a debugger can inspect x through that storage description.',
      'If the initialization store inherits the first body line, a breakpoint on that line may stop in compiler-generated setup before the source expression; clearing the prologue location avoids that misleading stop.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-alloca-symbol-table', 'The debug declaration describes the entry-block alloca used as the source argument\'s storage location.'),
      prerequisite('llvm-kaleidoscope-debug-scope-locations', 'Parameter records and prologue handling rely on the active function DISubprogram and builder location state.'),
    ],
    tags: ['llvm', 'debugging', 'variables', 'parameters'],
    sources: [
      source(
        'LangImpl09.rst lines 382-447, variable debug descriptors and prologue locations',
        'Each argument gets a scoped typed one-based parameter descriptor and dbg-declare tied to its alloca; clearing prologue locations lets debuggers skip generated setup before body locations begin.',
        'Construct or diagnose the debug record and stepping behavior of a function argument.',
      ),
    ],
    problems: [
      mc(
        'index',
        'For `def pair(left right) ...`, what argument index should the debug descriptor for `right` carry?',
        [
          ['A', '0 because vectors are zero-based'],
          ['B', '1 because every function starts over'],
          ['C', '2 because debug parameter indices are one-based and right is second'],
          ['D', 'No index because all values are double'],
        ],
        'C',
        'The source increments ArgIdx before descriptor creation, producing one-based parameter positions.',
      ),
      written(
        'construct',
        'Function `scale` has first parameter `amount`. Specify the key descriptor fields and its storage association.',
        'The response must include scale DISubprogram scope, name amount, index 1, file/line, double type, parameter status, and a dbg-declare tied to amount\'s alloca.',
        'Create parameter variable `amount` in `scale`\'s SP with argument number 1, its source file/line and double DIType; insert a declare record that maps it to `%amount.addr`.',
      ),
      written(
        'diagnose',
        'The debugger can stop in `f` but prints parameter x as unavailable even before optimization. The alloca and store exist, but no debug record references the slot. Name the missing operation.',
        'The answer must require creating the DILocalVariable and inserting a dbg-declare that connects it to the alloca at the function scope/location.',
        'Create x\'s parameter descriptor and call `insertDeclare(%x.addr, descriptor, expression, location, entry block)` so the debugger knows where x lives.',
      ),
      written(
        'boundary',
        'A breakpoint on the first body line stops at the argument initialization store. Explain the location-state repair and when a nonempty location resumes.',
        'The answer must clear the current location before prologue alloca/store/declare work, then set the location from the body AST immediately before generating source computation.',
        'Call `emitLocation(nullptr)` for the prologue. Once setup is complete, call `emitLocation(Body.get())`; the breakpoint then corresponds to the first body instruction.',
      ),
    ],
  },
];
