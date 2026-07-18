'use strict';

const { mc, written, prerequisite, source } = require('./helpers');

module.exports = [
  {
    id: 'llvm-kaleidoscope-mutable-ssa',
    title: 'Mutable SSA Challenge',
    summary: 'Explain why path-dependent source assignments require value merging even though LLVM register definitions remain immutable.',
    knowledgePointTitle: 'Path-dependent value merging',
    exposition: 'A mutable source variable may receive different values along different control-flow paths. LLVM register values still require one SSA definition, so a later read needs a value selected according to the path that reached it. A direct SSA lowering places PHIs at the necessary merges, but computing all such placements for general assignments requires nontrivial dataflow algorithms. LLVM has no non-SSA register mode; the frontend must either construct SSA or use a lowering that later LLVM passes can promote.',
    examples: [
      'If branch `then` assigns X from G and branch `else` assigns X from H, the merge read needs a PHI pairing the G load with `then` and the H load with `else`.',
      'A variable assigned only before a branch has one reaching value on both paths and needs no path-selecting PHI at the merge; PHI placement depends on definitions and control flow, not merely the presence of an `if`.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-if-codegen-blocks', 'The mutation problem is exposed by branch predecessors and merge blocks already constructed for conditional codegen.'),
    ],
    tags: ['llvm', 'ssa', 'mutation', 'cfg'],
    sources: [
      source(
        'LangImpl07.rst lines 8-95, mutation problem and path PHI example',
        'Mutable assignments create path-dependent values that must be merged in SSA, while LLVM offers no non-SSA register representation and general PHI placement is nontrivial.',
        'Identify when a post-branch source read needs path-dependent value selection.',
      ),
    ],
    problems: [
      mc(
        'classify',
        'Which source outline creates two reaching definitions of local X at the final return?',
        [
          ['A', '`X=1; if C then printd(2) else printd(3); return X`'],
          ['B', '`if C then X=G else X=H; return X`'],
          ['C', '`X=G; return X`'],
          ['D', '`if C then return G else return H` with no X'],
        ],
        'B',
        'Only B assigns the same source variable differently on both predecessor paths and reads it after they merge.',
      ),
      written(
        'construct',
        'Sketch the PHI needed after blocks `%positive` and `%negative` assign SSA values `%p` and `%n` to source variable result before merging at `%done`.',
        'The response must define a fresh result in done with incoming pairs p/positive and n/negative. Pair order and SSA name may vary.',
        '`%result = phi double [ %p, %positive ], [ %n, %negative ]` in `%done`.',
      ),
      written(
        'diagnose',
        'A frontend emits one SSA name `%x` in both sides of a branch, then returns `%x` after the merge. State both violations and the required conceptual repair.',
        'The answer must identify multiple definitions of one SSA name and ambiguity at the merge. It must require fresh branch values plus a predecessor-keyed PHI or a memory lowering.',
        'Each branch must define a distinct SSA value. The merge then needs a PHI selecting by predecessor, or X must be lowered to a memory slot with stores and a later load.',
      ),
      written(
        'boundary',
        'A source variable changes on successive loop iterations. Does the fact that one IR `fadd` instruction executes repeatedly let the frontend redefine one SSA identity for X? Explain.',
        'The answer must say no: repeated dynamic execution is not static reassignment. A loop-carried PHI or memory location represents successive values.',
        'No. One instruction can compute many dynamic results, but its SSA definition remains single. Carry X through a PHI/backedge or through loads and stores.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-memory-lowering',
    title: 'Mutable Memory Lowering',
    summary: 'Represent each mutable local with an addressable stack slot plus explicit load and store instructions.',
    knowledgePointTitle: 'Alloca load store lowering',
    exposition: 'LLVM register values are SSA, but memory objects are not versioned as SSA identities. A frontend can therefore create one entry-block `alloca` for each mutable local, lower every read to a load, and lower every update to a store. The alloca result is an address: a source variable of double type is represented by a pointer to double storage. Taking an address uses that pointer directly. This simple lowering handles arbitrary control flow without frontend PHI placement, though it initially creates stack traffic.',
    examples: [
      '`var x = 4` can allocate `%x.addr`, store 4.0, and a later `x+1` loads `%x.current` before the fadd. `x = 9` stores 9.0 into the same address.',
      'Two branch stores to `%x.addr` need no frontend PHI; a load in the merge block reads the value written on the executed path.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-mutable-ssa', 'Memory lowering is the alternative to explicitly constructing the path-dependent PHIs required by source mutation.'),
    ],
    tags: ['llvm', 'memory', 'mutation', 'alloca'],
    sources: [
      source(
        'LangImpl07.rst lines 96-180, LLVM memory model and alloca technique',
        'Mutable locals can use stack allocas, explicit loads for reads, and stores for updates because memory objects are not SSA definitions; addresses are the allocation values themselves.',
        'Lower a fresh mutable-variable trace to alloca/load/store operations.',
      ),
    ],
    problems: [
      mc(
        'lower',
        'Which instruction represents reading the current value of mutable double local at address `%x.addr`?',
        [
          ['A', '`load double, ptr %x.addr`'],
          ['B', '`alloca double %x.addr` on every read'],
          ['C', '`phi ptr [%x.addr,%entry]` regardless of control flow'],
          ['D', '`store ptr %x.addr, double %x`'],
        ],
        'A',
        'A reads the double stored at the address. Alloca creates storage, while store writes rather than reads.',
      ),
      written(
        'translate',
        'Give the memory-operation outline for local x initialized to 2, updated to x+3, then returned.',
        'The response must allocate one slot, store 2, load for the addition, store the sum, load the final value, and return it. Equivalent typed pointer syntax is acceptable.',
        '`%x=alloca double`; `store 2.0,%x`; `%old=load %x`; `%sum=fadd %old,3.0`; `store %sum,%x`; `%final=load %x`; `ret %final`.',
      ),
      written(
        'diagnose',
        'A mutable assignment computes a new value but merely changes the C++ pointer stored in `NamedValues` to point at that SSA result. Explain why later loads cannot use that as the same variable location.',
        'The answer must distinguish a value from an addressable alloca. NamedValues should retain the stack address and assignment should store into it, not replace the address with a computed double Value.',
        'The fadd result is a double SSA value, not a `double*` storage location. Keep `%x.addr` in the map and emit `store %new, ptr %x.addr`; later reads load from that address.',
      ),
      written(
        'boundary',
        'Must an LLVM source-level address-of operator be emitted to pass a mutable local slot to a helper? Explain using the alloca result type.',
        'The answer must say no: the `alloca` already yields the address/pointer. Passing that pointer uses the storage address directly, subject to the helper\'s type.',
        'No extra address-of instruction exists or is needed. `%x.addr = alloca double` is already a pointer to the slot and can be passed as such.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-mem2reg-eligibility',
    title: 'Mem2Reg Eligibility',
    summary: 'Decide whether a stack variable can be promoted to SSA and choose a broader pass when its shape exceeds mem2reg.',
    knowledgePointTitle: 'Promotable alloca conditions',
    exposition: '`mem2reg` (the promote pass) finds eligible allocas and replaces their load/store traffic with SSA values and PHIs. It considers allocas in a function entry block, allocated once, for first-class scalar/pointer/vector values with allocation count one, whose uses are direct loads and stores. It does not promote globals, heap objects, escaped addresses, pointer-arithmetic uses, structs, or arrays. SROA can handle many aggregate cases. The strategy is fast, proven, and compatible with debug information because source variables initially have addresses.',
    examples: [
      'An entry-block `alloca double` used only by loads and stores is a canonical promotable local; mem2reg may remove every memory instruction and introduce a PHI at a branch merge.',
      'An entry-block `alloca double` whose pointer is passed to `capture(ptr)` is not mem2reg-promotable because the address escapes beyond direct loads and stores.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-function-pass-pipeline', 'Mem2reg is installed and run as an LLVM transform in the function pass pipeline.'),
      prerequisite('llvm-kaleidoscope-memory-lowering', 'Eligibility is evaluated on the allocas, loads, stores, and pointer uses produced by mutable memory lowering.'),
    ],
    tags: ['llvm', 'optimization', 'mem2reg', 'ssa'],
    sources: [
      source(
        'LangImpl07.rst lines 175-255, mem2reg behavior constraints and benefits',
        'Mem2reg promotes entry-block first-class allocas with only direct loads/stores, excludes globals, heap, escaped pointers, and aggregates, and is preferred for tested speed and debug compatibility.',
        'Classify an allocation as promotable or select a different lowering/pass from its use trace.',
      ),
    ],
    problems: [
      mc(
        'classify',
        'Which allocation is the strongest mem2reg candidate?',
        [
          ['A', 'A global double read by two functions'],
          ['B', 'An entry-block `alloca double` used only by loads and stores in its function'],
          ['C', 'An entry-block struct alloca passed to an unknown helper'],
          ['D', 'A heap allocation returned to the caller'],
        ],
        'B',
        'B satisfies location, type, count, and direct-use conditions. The other objects are outside mem2reg scope or escape.',
      ),
      written(
        'audit',
        'An `alloca double` appears inside a loop header and is used only by direct loads/stores. Identify the failed criterion and the structural repair for a source local intended to exist once per function call.',
        'The answer must say mem2reg looks for entry-block allocas and move creation to the entry block so it executes once per function invocation.',
        'Its uses are simple, but its placement is not: allocate the slot at the start of the function entry block rather than each loop iteration.',
      ),
      written(
        'select',
        'A local fixed-size struct is accessed through separable fields and never escapes. Mem2reg does not directly promote the aggregate. Name the broader pass suggested by the source and its likely role.',
        'The response must name SROA and explain it can split/replace aggregate storage so components become promotable scalar values in suitable cases.',
        'Use SROA. It can break the struct allocation into scalar pieces; subsequent promotion can then remove the component load/store traffic when their uses qualify.',
      ),
      written(
        'boundary',
        'Mem2reg removes every stack access for one function. Does that prove the frontend performed SSA construction itself? Explain the phase boundary.',
        'The answer must say no: the frontend emitted memory form and the LLVM transform analyzed it, inserted any needed PHIs, and rewrote it to SSA.',
        'No. The frontend supplied allocas, loads, and stores; mem2reg performed the SSA promotion later inside the LLVM pass pipeline.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-alloca-symbol-table',
    title: 'Alloca Symbol Table',
    summary: 'Refactor source-name lookup to store entry-block addresses and emit a load for each variable reference.',
    knowledgePointTitle: 'Address-based variable bindings',
    exposition: 'Mutation changes `NamedValues` from `string → Value*` current values to `string → AllocaInst*` storage addresses. `CreateEntryBlockAlloca` uses a temporary builder positioned at the start of the function entry block, regardless of the main builder\'s current block, and allocates one double slot. `VariableExprAST::codegen()` looks up that address and emits a typed load. This refactor alone preserves source behavior while preparing arguments, loop variables, and later locals for stores and mem2reg.',
    examples: [
      'Even while main codegen is inside block `%then`, creating local slot x with the helper inserts `%x = alloca double` at the beginning of `%entry`, satisfying promotion placement.',
      'A reference to x no longer returns the mapped object itself, because that object is `double*`; it emits `load double, ptr %x.addr` and returns the loaded double.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-memory-lowering', 'The refactored map stores the alloca addresses required by explicit load/store lowering.'),
    ],
    tags: ['llvm', 'codegen', 'symbols', 'alloca'],
    sources: [
      source(
        'LangImpl07.rst lines 303-367, NamedValues refactor and entry alloca helper',
        'The symbol table stores AllocaInst addresses, a temporary entry-positioned builder creates each slot, and variable references load the stored value.',
        'Trace or repair a name binding from stack-slot creation through variable-reference load.',
      ),
    ],
    problems: [
      mc(
        'select',
        '`NamedValues["rate"]` is an `AllocaInst*`. What type of value should `VariableExprAST("rate")::codegen()` return to an arithmetic parent?',
        [
          ['A', 'The pointer itself without a load'],
          ['B', 'A loaded double value from the pointer'],
          ['C', 'A second alloca pointer'],
          ['D', 'The string `rate`'],
        ],
        'B',
        'Arithmetic needs the current double, while the symbol table retains its address. A typed load bridges them.',
      ),
      written(
        'trace',
        'The main builder currently inserts in `%loop`. Trace where `CreateEntryBlockAlloca(F,"temp")` inserts and where a following `Builder->CreateStore(v, slot)` inserts.',
        'The response must put the alloca at the first instruction area of F\'s entry block through the temporary builder, while the store uses the unchanged main builder and appears in `%loop`.',
        '`%temp.addr = alloca double` is inserted at the entry-block beginning. The main Builder still points at `%loop`, so the initialization store appears there.',
      ),
      written(
        'diagnose',
        'After the map refactor, old variable codegen still returns `NamedValues[Name]` directly. Predict the type failure in `x+1`.',
        'The answer must say the binary fadd receives a pointer for x instead of a double. Repair variable codegen by loading `A->getAllocatedType()` from the alloca.',
        'The left operand is `double*`, so it cannot be used by `fadd double`. Emit `CreateLoad(A->getAllocatedType(), A, Name)` and return that loaded value.',
      ),
      written(
        'boundary',
        'Why not reuse the main builder in its current block to create each alloca and rely on mem2reg to move it later?',
        'The answer must state mem2reg only considers allocas already in the entry block; the helper deliberately satisfies that eligibility condition regardless of current control flow.',
        'An alloca created in `%loop` or `%then` may execute conditionally or repeatedly and is outside mem2reg\'s search. The temporary builder guarantees entry placement up front.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-mutable-binding-refactor',
    title: 'Mutable Binding Refactor',
    summary: 'Initialize argument and induction-variable stack slots while preserving body mutation and lexical shadowing.',
    knowledgePointTitle: 'Existing binding storage conversion',
    exposition: 'Every existing variable definition must now install an alloca. Function codegen creates an entry-block slot for each argument, stores the incoming LLVM argument, and maps its name to the slot. Loop codegen creates a slot for the induction variable, generates its start value before the new binding enters scope, stores it, and maps the loop name while saving any outer slot. After the body, it reloads the current induction value before adding the step, because the body may have assigned to it, then stores the next value and eventually restores the outer binding. The explicit loop PHI is no longer needed for the mutable variable.',
    examples: [
      'For parameter x, `%x.addr = alloca double` is placed in entry and `store double %x, ptr %x.addr` initializes it; a body assignment changes the slot without changing the LLVM argument value.',
      'If a loop body assigns `i = 10`, codegen must load 10 from `%i.addr` before applying step 1, so the next iteration starts from 11 rather than from the stale pre-body value.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-loop-scope-cleanup', 'The mutable loop must preserve the existing start-before-scope rule and outer-binding restoration from the earlier PHI version.'),
      prerequisite('llvm-kaleidoscope-alloca-symbol-table', 'Arguments and induction variables now enter the symbol table through entry-block alloca addresses.'),
      prerequisite('llvm-kaleidoscope-function-codegen', 'Argument slot initialization occurs during function entry-block setup before body codegen.'),
    ],
    tags: ['llvm', 'codegen', 'mutation', 'arguments', 'loops'],
    sources: [
      source(
        'LangImpl07.rst lines 368-552, mutable loop and argument conversion plus optimized IR',
        'Function arguments and loop variables receive entry-block allocas and initialization stores; loop stepping reloads after a mutating body, while mem2reg and later passes recover compact SSA IR.',
        'Trace or repair storage initialization and update for an existing variable kind.',
      ),
    ],
    problems: [
      mc(
        'diagnose',
        'A loop body assigns `i=20`, but next-value code adds the step to an SSA value captured before the body. What incorrect behavior results?',
        [
          ['A', 'The next iteration ignores the assignment and advances the stale value.'],
          ['B', 'The alloca is automatically converted to a global.'],
          ['C', 'The lexer treats 20 as a keyword.'],
          ['D', 'The loop returns 20 instead of 0 only.'],
        ],
        'A',
        'Mutable lowering requires reloading the slot after body codegen so an assignment affects the subsequent step.',
      ),
      written(
        'trace',
        'Give the entry setup for `def adjust(amount) ...` after the refactor, from LLVM argument to `NamedValues` entry.',
        'The response must create an entry-block double alloca, store the incoming `%amount`, and map source name amount to that alloca.',
        '`%amount.addr = alloca double` in entry; `store double %amount, ptr %amount.addr`; `NamedValues["amount"] = %amount.addr`.',
      ),
      written(
        'repair',
        'Loop code creates `%i.addr` but stores the start value only after generating the body. Explain the uninitialized-read hazard and correct order.',
        'The answer must require generating start outside the new scope, creating/storing it before body references to i, then installing the binding. Exact helper ordering may create alloca before StartVal as long as i is not in scope and store precedes body.',
        'The body could load `%i.addr` before any store. Compute StartVal without the inner i, store it into the entry slot, install that slot as i, then generate the body.',
      ),
      written(
        'boundary',
        'After converting the induction variable to memory, should the conditional-expression PHI from an `if` body also be replaced by an alloca solely for consistency?',
        'The answer must say no: the structural if result is conveniently and directly represented by a PHI, while mutable user variables use memory to avoid general SSA placement. Different value categories may use different lowering strategies.',
        'No. Keep the local PHI for the if expression result; it already has explicit predecessor values. Use allocas for mutable source bindings whose assignments would otherwise require general placement analysis.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-assignment-codegen',
    title: 'Assignment Operator Codegen',
    summary: 'Special-case low-precedence assignment so only a named variable destination is stored and the assigned value is returned.',
    knowledgePointTitle: 'Variable destination store',
    exposition: 'The parser treats `=` as a binary operator at low precedence 2, but codegen handles it before ordinary binary evaluation. The LHS denotes a destination and must be a `VariableExprAST`; it must not be generated as a load. Codegen generates the RHS, resolves the variable\'s alloca, stores the value, and returns that same value so explicitly parenthesized chained assignments such as `x = (y = z)` can compose. A robust implementation must validate the LHS node kind; the tutorial discusses static versus dynamic casting under LLVM\'s RTTI build choice.',
    examples: [
      '`x = 4` resolves `%x.addr`, emits `store double 4.0, ptr %x.addr`, and returns constant 4.0 as the expression value.',
      '`(x+1) = 7` is invalid because the binary-add node denotes a computed value, not a named storage destination; codegen must reject it before any LHS load is treated as an address.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-precedence-climbing', 'Assignment participates in the existing binary parse table and its low precedence determines the AST presented to codegen.'),
      prerequisite('llvm-kaleidoscope-alloca-symbol-table', 'A valid assignment destination resolves to the alloca address stored for its source variable name.'),
    ],
    tags: ['llvm', 'codegen', 'assignment', 'mutation'],
    sources: [
      source(
        'LangImpl07.rst lines 554-640, assignment operator',
        'Assignment has low binary precedence but special codegen: require a variable LHS, generate RHS, store into its alloca, and return the stored value.',
        'Validate and lower a fresh assignment expression or diagnose an invalid destination.',
      ),
    ],
    problems: [
      mc(
        'validate',
        'Which LHS is a valid destination under the shown assignment implementation?',
        [
          ['A', '`a+b`'],
          ['B', '`call()`'],
          ['C', 'numeric literal `3`'],
          ['D', 'variable reference `total`'],
        ],
        'D',
        'Only the variable-reference node carries a source name that maps to mutable storage.',
      ),
      written(
        'trace',
        'Lower `count = count+1` when `NamedValues["count"] = %count.addr`. Give the operation order and returned expression value.',
        'The response must load count for the RHS, add 1, store the result to the same address, and return the added SSA value. It must not load the LHS before treating it as a destination.',
        '`%old=load %count.addr`; `%new=fadd %old,1.0`; `store %new,%count.addr`; assignment returns `%new`.',
      ),
      written(
        'diagnose',
        'Generic binary codegen runs before the `=` special case and emits both LHS and RHS as values. Explain why the resulting LHS is unusable for the store.',
        'The answer must say variable LHS codegen returns the loaded double, losing its destination address. Assignment must inspect the LHS AST/name first and look up its alloca directly.',
        'Generating the LHS turns `x` into its current double value, but store needs `ptr %x.addr`. Handle `=` before recursive LHS codegen and resolve the variable name to its slot.',
      ),
      written(
        'boundary',
        'Trace the values of `x = (y = 5)` assuming both destinations exist. Explain why the inner assignment result matters.',
        'The answer must store 5 to y, return 5 from the inner expression, then store that value to x and return 5 from the outer expression.',
        'The inner assignment writes 5.0 to y and yields 5.0. The outer assignment uses that RHS value, writes 5.0 to x, and also yields 5.0.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-var-in-parsing',
    title: 'Local Binding Parsing',
    summary: 'Parse one or more optionally initialized local names plus the expression evaluated in their scope.',
    knowledgePointTitle: 'Var-in syntax capture',
    exposition: 'The lexer reserves `var`. `VarExprAST` stores an ordered vector of `(name, optional initializer)` pairs and one body expression. Grammar requires at least one name: `var id (= expr)? (, id (= expr)?)* in expr`. Each initializer is optional; omission remains null for codegen to default. The parser validates a name after every comma and requires `in` before the body, then primary dispatch makes `var` an expression start.',
    examples: [
      '`var a = 1, b, c = a+2 in b+c` stores three ordered pairs: a with 1, b with null, c with `a+2`, plus body `b+c`.',
      '`var in 4` fails immediately because `tok_in` appears where at least one identifier is required; an empty declaration list is not allowed.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-assignment-codegen', 'The parser must distinguish declaration initializer `=` delimiters from assignment expressions parsed inside those initializers or the body.'),
    ],
    tags: ['llvm', 'parser', 'locals', 'scope'],
    sources: [
      source(
        'LangImpl07.rst lines 642-786, var lexer AST and parser',
        'The var-in expression captures an ordered nonempty list of names with optional initializer ASTs plus a body, with comma and `in` validation and primary dispatch.',
        'Derive or repair the AST representation of a local-binding declaration.',
      ),
    ],
    problems: [
      mc(
        'parse',
        'Which AST pair list matches `var x, y = 2 in x+y`?',
        [
          ['A', '`[(x,null),(y,Number(2))]`'],
          ['B', '`[(x,Number(0)),(y,null)]` at parse time'],
          ['C', '`[(x,Binary(+,y,2))]`'],
          ['D', 'An empty pair list with body x+y'],
        ],
        'A',
        'The parser records omission as null and the explicit initializer only on y. The 0.0 default belongs to codegen.',
      ),
      written(
        'outline',
        'Give the `VarExprAST` outline for `var low = input(), high = low+10 in high-low`.',
        'The response must preserve pair order, map low to call input, high to addition referencing low, and body to subtraction high-low.',
        '`VarExprAST([(low, Call("input",[])), (high, Binary(\'+\',low,10))], Body=Binary(\'-\',high,low))`.',
      ),
      written(
        'diagnose',
        'The source is `var a = 1, in a`. State the exact list-boundary error rather than treating it as an omitted second initializer.',
        'The answer must say a comma commits to another identifier; `tok_in` is invalid there, so report expected identifier list after var.',
        'After comma, the grammar requires another identifier. Since `in` appears instead, reject the list before body parsing.',
      ),
      written(
        'boundary',
        'Compare `var a in a` with `var a = in a`. Explain why only the first uses a default initializer.',
        'The answer must say absence of `=` means initializer null/default. In the second, `=` commits to parsing an expression, and `in` cannot start one, so parsing fails.',
        '`var a in a` stores a null initializer. `var a = in a` has a present `=` but no expression after it, so it is malformed rather than defaulted.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-var-in-scope',
    title: 'Local Binding Scope',
    summary: 'Initialize local slots in declaration order, expose them only in scope, restore shadowed bindings, and return the body value.',
    knowledgePointTitle: 'Ordered lexical binding installation',
    exposition: 'Var codegen processes declarations in order. For each name, it generates the initializer before installing that new binding, so a same-name initializer can refer to an outer variable; omission yields 0.0. It creates an entry-block alloca, stores the initializer, saves the old map binding, and installs the new slot. Earlier declarations are therefore visible to later initializers. After all names are installed, it generates the body, restores each saved binding, and returns the body value. Mem2reg later promotes eligible slots and inserts PHIs where mutation requires them.',
    examples: [
      'With outer a=7, `var a = a+1 in a` computes 8 from the outer a before installing the inner slot; the body sees inner 8, and codegen restores outer a afterward.',
      '`var a=2, b=a*3 in b` installs a before generating b\'s initializer, so b receives 6; the body returns 6 and both local bindings then leave scope.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-mem2reg-eligibility', 'The local slots are intentionally shaped as promotable entry allocas so later LLVM passes recover SSA form.'),
      prerequisite('llvm-kaleidoscope-mutable-binding-refactor', 'Local installation reuses the address-based symbol table and outer-binding restoration already applied to arguments and loops.'),
      prerequisite('llvm-kaleidoscope-var-in-parsing', 'Codegen relies on the ordered name/optional-initializer vector and body constructed by the var parser.'),
    ],
    tags: ['llvm', 'codegen', 'locals', 'scope'],
    sources: [
      source(
        'LangImpl07.rst lines 788-865, var-in codegen and SSA result',
        'Local declarations generate initializers before self-binding, default to 0.0, install entry allocas in order, save and restore shadowed bindings, return the body, and rely on mem2reg.',
        'Trace declaration visibility and storage across nested var-in expressions.',
      ),
    ],
    problems: [
      mc(
        'scope',
        'Outer x is 5. What value initializes inner x in `var x = x+2 in x`?',
        [
          ['A', '0 because the inner slot is defaulted first'],
          ['B', '2 because the inner x is uninitialized'],
          ['C', '7 because the initializer resolves outer x before installing inner x'],
          ['D', 'A parser error because shadowing is forbidden'],
        ],
        'C',
        'Initializer-before-binding semantics deliberately allow a new declaration to derive from the outer binding of the same name.',
      ),
      written(
        'trace',
        'Trace visible bindings and values for `var a=3, b=a+4 in b`, assuming neither name existed outside.',
        'The response must initialize/install a=3, let b initializer see a and become 7, let body see both and return b=7, then remove both bindings.',
        'Create/store a=3 and install a; generate b as load(a)+4=7, create/store/install b; body loads b and returns 7; restore absence of a and b.',
      ),
      written(
        'diagnose',
        'A code generator installs each new slot before generating its initializer. Show the self-reference failure for `var q = q+1 in q` with no outer q.',
        'The answer must say q resolves to its uninitialized new slot during its own initializer. Generate the initializer first so the missing outer q is diagnosed instead of reading undefined storage.',
        'The premature binding makes `q+1` load from `%q.addr` before any store. Correct order evaluates the initializer against the outer scope, which properly reports unknown q here.',
      ),
      written(
        'boundary',
        'Outer a exists. After `var a=1 in a` finishes, should `NamedValues["a"]` be erased or restored? Distinguish this from a new unshadowed local.',
        'The answer must restore the saved outer alloca for a. Only a name with no previous binding should become absent after scope exit.',
        'Restore the outer a slot from `OldBindings`; erasing it would incorrectly end the outer variable\'s scope. A wholly new local would be removed instead.',
      ),
    ],
  },
];
