const { writeCoursePackage } = require('../sol-u-v1-builder');

function visual(id, title, subtitle, alt, caption, stages, accent = '#0f766e') {
  return { id, title, subtitle, alt, caption, stages, accent, eyebrow: 'SUPER TINY COMPILER • FRESH TOUR' };
}

const nodes = [
  {
    id: 'tiny-owner-orientation',
    title: 'Translation promise',
    summary: 'Explain what this repository translates, what it deliberately omits, and where each major implementation stage lives.',
    tags: ['orientation', 'compiler', 'scope'],
    visual: visual(
      'tiny-v1-owner-orientation',
      'One file, one translation promise',
      'Read the repository as a sequence of artifact-producing functions, not as a vocabulary quiz.',
      'Five numbered cards show Lisp-like source text entering tokenizer, parser, transformer, and code generator functions before C-like output text leaves the compiler.',
      'The owner map names each function’s input and output before later lessons inspect its loop or recursion.',
      [
        { heading: 'Source text', body: 'Lisp-like prefix calls are the accepted input notation' },
        { heading: 'Tokenizer', body: 'characters become labeled token records' },
        { heading: 'Parser', body: 'tokens become a nested source tree' },
        { heading: 'Transformer', body: 'source tree becomes a target tree' },
        { heading: 'Generator', body: 'target tree becomes C-like output text' },
      ],
    ),
    knowledgePoints: [{
      id: 'tiny-compiler-contract',
      title: 'Compiler scope',
      exposition: `A **compiler** is a program that accepts code written in a source language and produces an equivalent artifact in a target language. A **language** here means a set of allowed forms and their meaning; **syntax** is the written shape of those forms. The Super Tiny Compiler accepts a deliberately tiny Lisp-like source syntax and emits a deliberately tiny C-like call syntax.

For example, source \`(add 2 (subtract 4 2))\` becomes \`add(2, subtract(4, 2));\`. In the source, a call begins with \`(\`, places the function name first, lists arguments separated by whitespace, and ends with \`)\`. In the target, the name precedes parenthesized comma-separated arguments; a top-level call ends with a semicolon.

The repository is a teaching model, not a complete implementation of Lisp, C, or JavaScript. It handles parentheses, unsigned decimal digit runs, letter-only names, and double-quoted strings. It has no operators, variables, escape sequences, comments, negative-number grammar, or recovery from malformed input.

The owner-level reading order is the exported pipeline: \`tokenizer\` → \`parser\` → \`transformer\` → \`codeGenerator\`; \`compiler\` composes them. Later implementation details matter because each stage must honor the next stage’s input contract.`,
      example: `Translate source \`(print "hi")\` at the contract level. It is one top-level call named \`print\` with one string argument. The target is \`print("hi");\`. Do not infer unsupported behavior such as escaping embedded quotes or validating that \`print\` exists; this compiler translates notation rather than executing calls.`,
      problemContext: `The Super Tiny Compiler translates a tiny Lisp-like source notation into C-like call text. A source call is (name argument ...); calls may nest. The target is name(argument, ...), and each top-level call ends with a semicolon. Supported literal forms are unsigned digit runs and double-quoted strings; this is not complete Lisp or C.`,
      cases: [
        {
          prompt: 'Translate the complete source program (max 7 9) into target text.',
          rubric: 'The response must produce max(7, 9); with comma-space argument separation and a top-level semicolon.',
          answer: 'max(7, 9);',
        },
        {
          prompt: 'Which target text preserves the structure of the complete source program (send (join "a" "b") 3)?',
          choices: [
            'send(join("a", "b"), 3);',
            'send, join, "a", "b", 3;',
            '(send (join "a" "b") 3)',
            'send(join);("a", "b", 3)',
          ],
          correct: 0,
          rubric: 'Choice A preserves nested call structure, string values, argument order, target delimiters, and the top-level semicolon.',
        },
        {
          prompt: 'A learner claims that because the output looks C-like, the compiler must type-check whether add accepts two numbers. Evaluate the claim.',
          rubric: 'The response must reject the inference and bound the repository to syntactic translation rather than name resolution or type checking.',
          answer: 'The claim is unsupported. This repository restructures a small notation and prints it; it does not define function declarations, types, or a type-checking stage.',
        },
        {
          prompt: 'Translate the two-form complete source program (ping) (echo "ok") and preserve program order.',
          rubric: 'The response must emit ping(); followed by echo("ok"); on the next line.',
          answer: 'ping();\necho("ok");',
        },
        {
          prompt: 'Source (neg -2) is supplied to the unmodified repository. Explain why “the mathematical meaning is obvious” is not enough to predict successful compilation.',
          rubric: 'The response must state that minus is outside the supported lexical grammar and therefore translation fails before mathematical interpretation.',
          answer: 'The tokenizer supports digit runs but not a minus character or negative-number grammar. It rejects the hyphen before any parser or semantic interpretation can treat -2 as a number.',
        },
        {
          prompt: 'A proposed course problem asks only “What happens to foo?” with no source program or stage named. Explain why that would not validly test this compiler contract, then repair the prompt.',
          rubric: 'The response must identify missing input/action/output and supply an unambiguous full program plus requested translation or stage artifact.',
          answer: '“foo” could be a function name, raw text, a token, or output, so the task is under-specified. A repair is: “Translate the complete supported source program (foo 8) into the exact target string, including punctuation.”',
        },
      ],
    }],
  },
  {
    id: 'tiny-artifact-pipeline',
    title: 'Artifact pipeline',
    summary: 'Name each stage by the representation it consumes and produces, then localize a defect to the earliest broken artifact.',
    tags: ['pipeline', 'artifacts', 'debugging'],
    visual: visual(
      'tiny-v1-artifact-pipeline',
      'Debug the first broken artifact',
      'Every arrow is a contract: the next function assumes the previous representation is valid.',
      'Five cards show source characters becoming tokens, a source abstract syntax tree, a target abstract syntax tree, and final code text, with stage names on their producing cards.',
      'The first representation that differs from expectation identifies the stage to inspect.',
      [
        { heading: 'Characters', body: 'raw source string is the tokenizer input' },
        { heading: 'Tokens', body: 'labeled isolated syntax pieces are parser input' },
        { heading: 'Source AST', body: 'nested source relationships are transformer input' },
        { heading: 'Target AST', body: 'target-specific node shape is generator input' },
        { heading: 'Code string', body: 'printed target program is compiler output' },
      ],
      '#2563eb',
    ),
    knowledgePoints: [{
      id: 'tiny-stage-contracts',
      title: 'Stage localization',
      exposition: `A compiler pipeline uses intermediate artifacts so each stage can solve one problem. The **tokenizer** performs lexical analysis: it groups source characters into **tokens**, small records with a type and value. The **parser** performs syntactic analysis: it organizes tokens into an **abstract syntax tree (AST)**, a nested object whose node types and child fields represent code structure. The **transformer** builds a different AST shaped for the target language. The **code generator** recursively prints that target tree into a string.

The contracts in this repository are:

\`string → tokenizer → token[] → parser → source AST → transformer → target AST → codeGenerator → string\`.

An **artifact** is any one of those representations. To localize a regression, compare artifacts in order and inspect the producer of the first incorrect one. If tokens are wrong, later tree and output failures are consequences. If tokens and source AST are correct but the target AST is wrong, inspect transformation rather than tokenization. If both trees are correct but commas are missing, inspect code generation.

The stage boundaries also make tests useful. Exact stage-local assertions reveal where an integrated compiler assertion cannot.`,
      example: `Input \`(add 12 3)\` yields correct tokens and the correct source AST \`CallExpression{name:add, params:[12,3]}\`. The target AST incorrectly names its callee \`subtract\`, and the output is \`subtract(12, 3);\`. The earliest bad artifact is the target AST, so the transformer owns the defect.`,
      problemContext: `The repository pipeline is source string → tokenizer → token array → parser → source AST → transformer → target AST → codeGenerator → output string. An AST is a nested object representation of code. Localize a defect to the producer of the first artifact that differs from its expected value.`,
      cases: [
        {
          prompt: 'For one run, tokens already omit a closing paren, and every later artifact is wrong. Which stage is the first suspect?',
          rubric: 'The response must name tokenizer because it produced the earliest incorrect artifact.',
          answer: 'Inspect the tokenizer first. The parser consumed an already incorrect token stream, so its later failure does not yet show a parser defect.',
        },
        {
          prompt: 'Tokens and the source AST exactly match expectations. The target AST places nested call arguments in body instead of arguments. Which stage owns the first broken contract?',
          choices: [
            'Tokenizer',
            'Parser',
            'Transformer',
            'Code generator',
          ],
          correct: 2,
          rubric: 'Choice C is correct because the transformer produces the first incorrect artifact, the target AST.',
        },
        {
          prompt: 'Both ASTs are exact, but output is add(2 3) with no comma. Localize the defect.',
          rubric: 'The response must name codeGenerator and identify target punctuation printing rather than earlier structure.',
          answer: 'The code generator is the first suspect. It receives the correct target argument array but prints the wrong separator.',
        },
        {
          prompt: 'List the exact artifact type consumed by transformer and the exact artifact type it produces in this repository.',
          rubric: 'The response must say source-language AST in and target-language AST out.',
          answer: 'The transformer consumes the source AST and produces a separate target AST.',
        },
        {
          prompt: 'An integrated compiler test fails, but no stage-local values are asserted. Give the minimum diagnostic sequence.',
          rubric: 'The response must inspect tokenizer, parser, transformer, then generator artifacts in order and stop at the first mismatch.',
          answer: 'Compare expected and actual tokens, then source AST, then target AST, then output string. Stop at the first mismatch and inspect that artifact’s producer.',
        },
        {
          prompt: 'A maintainer calls the raw token array “the AST” because both are JavaScript objects. Explain the practical debugging error.',
          rubric: 'The response must distinguish isolated token sequence from nested structural relationships and connect the distinction to stage ownership.',
          answer: 'Tokens are a flat ordered sequence of labeled pieces; an AST encodes parent-child structure. Confusing them erases the tokenizer/parser boundary and sends structural parsing bugs to the lexical scanner.',
        },
      ],
      keyPrerequisites: ['tiny-owner-orientation'],
    }],
  },
  {
    id: 'tiny-lexical-cursor',
    title: 'Tokenizer state',
    summary: 'Represent isolated syntax pieces as tokens and maintain current as the next unconsumed character index.',
    tags: ['tokenizer', 'tokens', 'cursor'],
    visual: visual(
      'tiny-v1-lexical-cursor',
      'The tokenizer owns one moving boundary',
      'Everything left of current is consumed; input[current] is the next decision.',
      'Four cards show source characters, the current cursor at the next unconsumed character, a selected scanner branch, and an appended token with an advanced cursor.',
      'Token type records lexical class; token value preserves source spelling without tree structure.',
      [
        { heading: 'Input string', body: 'characters wait at zero-based positions' },
        { heading: 'Current index', body: 'points to the next unconsumed character' },
        { heading: 'Scanner branch', body: 'one branch consumes a complete lexical unit' },
        { heading: 'Token array', body: 'append a type value record then continue' },
      ],
      '#0891b2',
    ),
    knowledgePoints: [
      {
        id: 'tiny-token-record-contract',
        title: 'Token records',
        exposition: `A **token** is a small record representing one lexical unit. This tokenizer emits five types: \`paren\`, \`number\`, \`string\`, \`name\`, while whitespace is consumed but emits nothing. Both opening and closing parentheses share type \`paren\`; their values \`(\` and \`)\` distinguish them. Number, string, and name values remain strings because this stage records spelling, not runtime values.

Tokens preserve order but not nesting. For \`(add 2)\`, the array contains paren \`(\`, name \`add\`, number \`2\`, paren \`)\`. The parser later interprets those pieces as a call. Keeping the token contract small makes the parser independent of raw character scanning.`,
        example: `Input \`(say "go" 12)\` becomes six tokens in order: \`{paren:(}\`, \`{name:say}\`, \`{string:go}\`, \`{number:12}\`, \`{paren:)}\`—five tokens, not six, because the space characters are consumed without records. The quote characters delimit the string and are not included in its value.`,
        problemContext: `The tokenizer emits ordered {type,value} records. Parentheses use type paren with value ( or ). Letter runs use name, digit runs use number, quoted contents use string, and whitespace emits no token. Values remain strings.`,
        cases: [
          {
            prompt: 'Write the exact token records for the complete input (f 007), in order.',
            rubric: 'The response must include paren (, name f, number 007, paren ), preserving 007 as a string spelling.',
            answer: '[{type:"paren",value:"("},{type:"name",value:"f"},{type:"number",value:"007"},{type:"paren",value:")"}]',
          },
          {
            prompt: 'Which token represents the source fragment "hi" including its surrounding quotes?',
            choices: [
              '{type:"string", value:"hi"}',
              '{type:"string", value:"\\"hi\\""}',
              '{type:"name", value:"hi"}',
              'Two paren tokens plus a name token',
            ],
            correct: 0,
            rubric: 'Choice A removes delimiter quotes from the token value while preserving the inner characters.',
          },
          {
            prompt: 'Input contains three spaces between add and 2. How many whitespace tokens are emitted?',
            rubric: 'The response must say zero while explaining that the cursor still consumes all three characters.',
            answer: 'Zero whitespace tokens are emitted. Each space advances scanning, but whitespace exists only as a separator in this grammar.',
          },
          {
            prompt: 'A token is {type:"paren",value:")"}. Can the tokenizer alone decide which call it closes?',
            rubric: 'The response must say no and assign nesting interpretation to the parser.',
            answer: 'No. The token records an isolated closing delimiter in sequence. The parser’s recursive structure determines which open call owns it.',
          },
          {
            prompt: 'A maintainer converts number token value "007" to numeric 7 in the tokenizer. Name one observable contract change.',
            rubric: 'The response must identify loss of source spelling or changed parser/generator expectations.',
            answer: 'The token no longer preserves the lexical spelling. Downstream ASTs and output would receive 7 rather than "007", changing exact translation even though numeric magnitude matches.',
          },
          {
            prompt: 'Explain why a flat token list is insufficient to represent that 4 and 2 belong to subtract inside (add 2 (subtract 4 2)).',
            rubric: 'The response must distinguish order from explicit parent-child structure and name parsing as the stage that adds it.',
            answer: 'The list records positions and delimiters but has no child arrays. Parsing consumes those delimiters to build a nested CallExpression whose params own 4 and 2.',
          },
        ],
        keyPrerequisites: ['tiny-artifact-pipeline'],
      },
      {
        id: 'tiny-cursor-invariant',
        title: 'Cursor invariant',
        exposition: `The tokenizer variable \`current\` is a **cursor**: a zero-based index into the input string. At the top of every outer loop iteration, \`input[current]\` is the next unconsumed character. Everything at a smaller index has already been emitted as a token or intentionally skipped.

Each successful branch must make progress. A one-character token increments once. Whitespace increments once without emitting. A run scanner increments inside its inner loop until the first nonmatching character; it must not increment again before the outer loop examines that boundary. \`continue\` returns control to the outer loop with \`current\` already positioned correctly.

This invariant is the best way to diagnose off-by-one defects. Double advancement skips the first character of the next token. Missing advancement repeats the same character forever.`,
        example: `For input \`(go 12)\`, indices are 0:(, 1:g, 2:o, 3:space, 4:1, 5:2, 6:). After emitting \`(\`, current=1. The name scanner consumes g and o, stops with current=3, and emits \`go\`. Whitespace makes current=4. The number scanner stops at current=6, leaving the closing parenthesis for the next outer iteration.`,
        problemContext: `In tokenizer(input), current is the zero-based index of the next unconsumed character at each outer-loop boundary. Single-character and whitespace branches increment once. Number/name run scanners increment internally and stop on the first nonmatching character without consuming it.`,
        cases: [
          {
            prompt: 'For input (x 34), current is 3 at character 3 when the number branch begins. What is current immediately after the number run stops?',
            rubric: 'The response must correct the supplied indexing inconsistency or explicitly map positions: (0,x1,space2,3 at3,4 at4,) at5; current becomes 5.',
            answer: 'The cursor becomes 5, the index of ). Positions are 0:(, 1:x, 2:space, 3:3, 4:4, 5:). The run consumes indices 3 and 4 and leaves the delimiter unconsumed.',
          },
          {
            prompt: 'After a name scanner stops on a space, a patch increments current once more before continue. What is the likely next observable error?',
            choices: [
              'The space is skipped twice, which skips the first character after it.',
              'The same name character is scanned forever.',
              'The parser wraps every call in two statements.',
              'The code generator inserts an extra semicolon.',
            ],
            correct: 0,
            rubric: 'Choice A follows the next-unconsumed invariant: the run already left current on the boundary, so extra advancement consumes it without normal branch handling.',
          },
          {
            prompt: 'The whitespace branch executes continue without current++. Predict the tokenizer behavior on input (a 1).',
            rubric: 'The response must identify an infinite outer loop at the first space because no progress occurs.',
            answer: 'After scanning a, current points to the space. The whitespace branch repeats forever because it neither emits nor advances, violating progress.',
          },
          {
            prompt: 'At an outer-loop boundary current equals input.length. Should the tokenizer inspect input[current] once more?',
            rubric: 'The response must say no because the loop condition current < input.length fails and scanning returns tokens.',
            answer: 'No. There is no next character; the outer while condition is false and the tokenizer returns the completed token array.',
          },
          {
            prompt: 'Trace current through input () at the start of each outer iteration and at return.',
            rubric: 'The response must give starts 0 and 1, then return at 2 with two paren tokens.',
            answer: 'Iteration starts are current=0 for ( and current=1 for ). Each branch increments once. current=2 equals input.length, so the loop ends with two paren tokens.',
          },
          {
            prompt: 'A new comma branch emits a token but forgets to increment current. State the exact invariant violation and runtime symptom.',
            rubric: 'The response must say current still points to the consumed comma and predict repeated comma tokens/nontermination.',
            answer: 'The emitted comma is supposedly consumed, yet current still names it as unconsumed. The outer loop repeatedly emits comma tokens and never reaches the next character.',
          },
        ],
        keyPrerequisites: ['tiny-artifact-pipeline'],
      },
    ],
  },
  {
    id: 'tiny-token-branches',
    title: 'Fixed scanner branches',
    summary: 'Apply the tokenizer’s ordered one-character and whitespace branches while preserving progress and token order.',
    tags: ['tokenizer', 'branch-order', 'whitespace'],
    visual: visual(
      'tiny-v1-token-branches',
      'Fixed-width branches consume exactly once',
      'Recognition, optional emission, advancement, and continue form one complete branch contract.',
      'Four cards show inspecting one character, selecting paren or whitespace recognition, optionally appending a token, and advancing exactly once before continuing.',
      'Whitespace differs only because it emits no record; it still must advance.',
      [
        { heading: 'Inspect char', body: 'read input at the current cursor' },
        { heading: 'Recognize', body: 'match opening closing or whitespace' },
        { heading: 'Emit or skip', body: 'paren appends a token whitespace does not' },
        { heading: 'Advance once', body: 'move current then continue outer scanning' },
      ],
      '#0284c7',
    ),
    knowledgePoints: [{
      id: 'tiny-fixed-token-branches',
      title: 'Fixed-width scanning',
      exposition: `The tokenizer checks branches in source order. Opening parenthesis, closing parenthesis, and whitespace are **fixed-width** units: once recognized, each consumes exactly one character. Parentheses append \`paren\` tokens; whitespace only advances.

Each branch ends with \`continue\`, so later recognition rules do not also process the same character. This is significant when adding syntax. A new branch must be placed where it cannot steal characters from a more specific rule, must emit the intended token if any, and must advance before continuing.

Whitespace uses \`/\s/\`, so spaces, tabs, and newlines are separators. Because the parser consumes tokens rather than raw text, all such layouts become the same token sequence.`,
      example: `Inputs \`(add 1 2)\` and \`(add\n1\t2)\` produce identical tokens. Every parenthesis emits and advances. The space, newline, and tab each advance without emitting. The parser therefore sees no formatting distinction.`,
      problemContext: `In the tokenizer, (, ), and each whitespace character are fixed-width branches. Parentheses append {type:"paren",value:char}; whitespace appends nothing. Every matched branch increments current once and continues, so later branches do not reprocess that character.`,
      cases: [
        {
          prompt: 'For input (\n), list emitted tokens and the number of single-character advances.',
          rubric: 'The response must list two paren tokens and three advances: (, newline, ).',
          answer: 'Tokens are paren ( and paren ). The tokenizer performs three one-character advances, including the skipped newline.',
        },
        {
          prompt: 'Why does each fixed branch use continue after advancing?',
          choices: [
            'To prevent later token rules from examining the already consumed character.',
            'To make the parser recurse into nested calls.',
            'To convert token values into numbers.',
            'To add a semicolon to generated output.',
          ],
          correct: 0,
          rubric: 'Choice A captures branch exclusivity within one outer-loop iteration.',
        },
        {
          prompt: 'A patch makes whitespace emit {type:"space",value:" "}. Name the first downstream contract that must change.',
          rubric: 'The response must identify parser token handling because parser.walk has no space-token branch.',
          answer: 'The parser contract changes first. Its walk function recognizes literals and opening-paren calls, not space tokens, so it would throw unless updated or whitespace remains filtered.',
        },
        {
          prompt: 'Input has a tab between function name and argument. Does the parser need a tab-specific case?',
          rubric: 'The response must say no because lexical whitespace is removed before parsing.',
          answer: 'No. The tokenizer consumes the tab without emitting a token, so the parser receives the same name and argument sequence as with a space.',
        },
        {
          prompt: 'A closing-parenthesis branch emits the right token but increments current twice. Predict the earliest artifact difference for input (f).',
          rubric: 'The response must identify tokenizer cursor overshoot/incorrect processing; if at end, current exceeds length but token list may coincidentally match, so mention the bug becomes observable with following forms.',
          answer: 'For (f) alone the token list may coincidentally match while current ends past input.length. With a following form, the extra increment skips its first character, so the earliest incorrect artifact is the token array.',
        },
        {
          prompt: 'A maintainer adds a semicolon source character and places its branch after the final unknown-character throw. Will it ever run?',
          rubric: 'The response must say no because the throw exits before later code and require placement before the fallback.',
          answer: 'No. The fallback throw terminates scanning for any unmatched character. The semicolon recognition branch must appear before that final rejection path and must advance on success.',
        },
      ],
      keyPrerequisites: ['tiny-lexical-cursor'],
    }],
  },
  {
    id: 'tiny-maximal-runs',
    title: 'Maximal lexical runs',
    summary: 'Consume a complete contiguous digit or letter run while leaving its first nonmatching boundary for the outer loop.',
    tags: ['tokenizer', 'numbers', 'names'],
    visual: visual(
      'tiny-v1-maximal-runs',
      'A run scanner stops at the boundary',
      'The inner loop consumes matching characters; the outer loop owns the first nonmatch.',
      'Four cards show recognizing the first digit or letter, accumulating a value, stopping on the first nonmatching character, and emitting one maximal number or name token.',
      'The boundary character remains at current and is processed by the next outer iteration.',
      [
        { heading: 'First match', body: 'digit starts number letter starts name' },
        { heading: 'Accumulate', body: 'append while the same class keeps matching' },
        { heading: 'Stop boundary', body: 'leave current on the first nonmatch' },
        { heading: 'Emit one token', body: 'preserve the complete run as its value' },
      ],
      '#7c3aed',
    ),
    knowledgePoints: [{
      id: 'tiny-maximal-run-scanning',
      title: 'Run scanning',
      exposition: `Numbers and names can contain more than one character, so their branches use an inner loop. A **maximal run** is the longest contiguous sequence that matches the class from the starting position. \`/[0-9]/\` recognizes each digit; \`/[a-z]/i\` recognizes each ASCII letter without case sensitivity.

The branch initializes an empty value, appends the current character, and advances. When the next character no longer matches, it emits one token and continues the outer loop without another increment. Thus \`123\` is one number token, \`add\` is one name token, and \`abc123\` becomes name \`abc\` followed by number \`123\`—although that sequence may not form a valid call name/argument arrangement for the parser.

The tokenizer recognizes lexical pieces; it does not decide whether their sequence is syntactically legal.`,
      example: `Input \`(mix Ab9 007)\` is scanned as paren \`(\`, name \`mix\`, name \`Ab\`, number \`9\`, number \`007\`, paren \`)\`. The case-insensitive letter rule preserves original case in values. Each inner loop stops at the first space, digit, or delimiter without consuming it twice.`,
      problemContext: `Digit and letter branches consume maximal contiguous runs. /[0-9]/ creates one number token; /[a-z]/i creates one name token and preserves spelling. The inner loop leaves current on the first nonmatching character for the outer loop. Tokenization does not guarantee the resulting sequence is valid syntax.`,
      cases: [
        {
          prompt: 'Write the token types and values produced by raw input abc123 before any parsing.',
          rubric: 'The response must produce name abc followed by number 123.',
          answer: '[{type:"name",value:"abc"},{type:"number",value:"123"}]',
        },
        {
          prompt: 'Which tokenization is produced for letter run MiXeD?',
          choices: [
            'One name token with value "MiXeD"',
            'Five lowercase name tokens',
            'One string token with value "mixed"',
            'An unknown-character error at uppercase M',
          ],
          correct: 0,
          rubric: 'Choice A applies the case-insensitive recognition while preserving source spelling.',
        },
        {
          prompt: 'A number scanner consumes 45 and stops on ). What character must input[current] name after the inner loop?',
          rubric: 'The response must identify ) as unconsumed boundary.',
          answer: 'input[current] must be ). The number value is already "45", and the next outer iteration owns the closing delimiter.',
        },
        {
          prompt: 'A developer changes the number loop to advance once after it sees the first non-digit. Predict the effect on (f 12).',
          rubric: 'The response must explain that the closing paren boundary is skipped and therefore its token is absent.',
          answer: 'The run consumes 1 and 2, then incorrectly advances past ). The outer loop never emits the closing paren token, so parsing later sees an unterminated call.',
        },
        {
          prompt: 'Raw text foo_bar enters the unmodified tokenizer. Give the earliest stage and character at which it fails.',
          rubric: 'The response must say tokenizer rejects underscore after emitting name foo.',
          answer: 'The tokenizer first emits name "foo", then current points to _. No branch recognizes underscore, so lexical rejection occurs there before parsing.',
        },
        {
          prompt: 'The tokens for (9abc) can be produced: paren (, number 9, name abc, paren ). Does successful tokenization prove the call syntax is meaningful?',
          rubric: 'The response must say no and distinguish lexical recognition from the parser’s expectation of a function-name token after opening paren.',
          answer: 'No. Tokenization only classifies runs. The parser assumes the token after ( supplies the call name and does not robustly validate it, exposing a grammar/validation limitation rather than lexical success proving syntax.',
        },
      ],
      keyPrerequisites: ['tiny-token-branches'],
    }],
  },
  {
    id: 'tiny-string-boundary',
    title: 'String boundary',
    summary: 'Scan characters between plain double quotes and identify the repository’s missing termination and escape safeguards.',
    tags: ['tokenizer', 'strings', 'limitations'],
    visual: visual(
      'tiny-v1-string-boundary',
      'Quotes delimit but do not belong to the value',
      'The current implementation has no escape syntax and no end-of-input guard.',
      'Five cards show recognizing an opening quote, skipping it, accumulating raw characters, finding the next quote, and emitting a string token after skipping the close.',
      'A separate warning notes that missing closing quote never reaches the emit stage in the unmodified loop.',
      [
        { heading: 'Open quote', body: 'double quote selects the string branch' },
        { heading: 'Skip delimiter', body: 'advance so the quote is not in value' },
        { heading: 'Accumulate', body: 'append every character until another quote' },
        { heading: 'Close quote', body: 'advance past the terminating delimiter' },
        { heading: 'String token', body: 'emit inner text exactly as collected' },
      ],
      '#c026d3',
    ),
    knowledgePoints: [{
      id: 'tiny-string-scan-boundary',
      title: 'Delimited scanning',
      exposition: `A double quote acts as a **delimiter**, a boundary marker that begins or ends a string. The tokenizer skips the opening quote, appends characters until the next double quote, skips that closing quote, and emits one \`string\` token containing only the inner text.

This grammar has no escape syntax. A quote always ends the string; a backslash is not recognized specially. It also lacks an end-of-input check inside the string loop. If no closing quote exists, \`char\` becomes \`undefined\`; because that is still not a quote, the loop continues rather than throwing a useful unterminated-string error. A robust repair must check the cursor against input length before appending and throw at a defined source position.

Teaching the limitation matters: learners should trace the code that exists, not assume production-language behavior the repository never implements.`,
      example: `Input \`(say "a b")\` emits a string token with value \`a b\`; whitespace inside quotes is data, not a separator. Input \`(say "a)\` has no closing quote. The unmodified inner loop advances beyond the input indefinitely instead of reaching the normal unknown-character throw. A repair checks \`current >= input.length\` inside the loop and throws \`Unterminated string\`.`,
      problemContext: `The string branch starts at ", skips the opening quote, accumulates every character until the next ", skips that closing quote, and emits {type:"string",value:innerText}. There are no escape sequences. In the unmodified code, a missing closing quote lacks an end-of-input guard and the inner loop does not terminate normally.`,
      cases: [
        {
          prompt: 'Write the string token emitted from the complete input (say "a b").',
          rubric: 'The response must give value a b without quotes and recognize the inner space as data.',
          answer: '{type:"string",value:"a b"}',
        },
        {
          prompt: 'What does the first quote after the opening quote do in this grammar?',
          choices: [
            'It always terminates the string.',
            'It is escaped automatically when preceded by a backslash.',
            'It becomes part of the token value.',
            'It starts a nested string token.',
          ],
          correct: 0,
          rubric: 'Choice A reflects the repository’s plain delimiter rule and absence of escapes.',
        },
        {
          prompt: 'Predict the unmodified tokenizer behavior for input (say "oops) where the quote never closes.',
          rubric: 'The response must describe nonterminating inner-loop advancement rather than claiming the final unknown-character throw handles it.',
          answer: 'The string inner loop advances past input.length, repeatedly sees undefined rather than a closing quote, and does not normally terminate or emit a token.',
        },
        {
          prompt: 'Specify a minimal guard that turns the missing-quote behavior into a localized error.',
          rubric: 'The response must check current against input.length inside the string loop before appending and throw an unterminated-string error.',
          answer: 'Inside while(char !== "\"") check if current >= input.length and throw TypeError("Unterminated string"); only otherwise append char and advance.',
        },
        {
          prompt: 'A patch includes both quote characters in the token value. Name the later output difference for source (say "hi").',
          rubric: 'The response must explain that codeGenerator adds quotes again, yielding doubled or malformed quoting.',
          answer: 'The target StringLiteral would carry quotes as data, then codeGenerator would wrap that value in another pair of quotes, producing malformed doubled quoting instead of say("hi");.',
        },
        {
          prompt: 'Input (say "") contains an empty string. Trace the string value and cursor movement at its two adjacent quotes.',
          rubric: 'The response must produce empty value, advance past opening and closing quotes, and emit one string token.',
          answer: 'After skipping the opening quote, char is already the closing quote, so the accumulation loop runs zero times. The branch skips the close and emits {type:"string",value:""}.',
        },
      ],
      keyPrerequisites: ['tiny-maximal-runs'],
    }],
  },
  {
    id: 'tiny-lexical-failure',
    title: 'Lexical rejection',
    summary: 'Locate the first unsupported source character and distinguish lexical rejection from later malformed-token failures.',
    tags: ['tokenizer', 'errors', 'grammar'],
    visual: visual(
      'tiny-v1-lexical-failure',
      'Unknown characters stop at the tokenizer boundary',
      'A precise rejection identifies source position before later artifacts can become misleading.',
      'Four cards show all supported tokenizer branches failing, the current unsupported character being named, a TypeError being thrown, and no token array being returned.',
      'Malformed but recognized token sequences instead continue to the parser and fail at a different boundary.',
      [
        { heading: 'Try branches', body: 'paren whitespace digit quote and letter all fail' },
        { heading: 'Name character', body: 'current still points to the unsupported source unit' },
        { heading: 'Throw error', body: 'tokenizer exits with character-specific TypeError' },
        { heading: 'No artifact', body: 'parser is never called with a token array' },
      ],
      '#dc2626',
    ),
    knowledgePoints: [{
      id: 'tiny-unknown-character-rejection',
      title: 'Failure localization',
      exposition: `After every supported recognition branch, the tokenizer has one fallback: throw a \`TypeError\` naming the current character. A **lexical rejection** means the character itself is outside the tokenizer’s supported alphabet at that position. No complete token array is returned, so the parser does not own the failure.

This differs from a syntactic failure. Characters may all be recognized but arranged in a sequence the parser cannot consume, such as a lone name token at program level or an unbalanced call. The first broken boundary distinguishes the cases.

When extending the language, add recognition before the fallback and add downstream representation support intentionally. Merely suppressing the throw can violate progress or pass undefined artifacts onward.`,
      example: `Input \`(add 2, 3)\` scans through \`2\`, then reaches comma. No branch recognizes comma, so the tokenizer throws at \`,\`; there is no parser AST to inspect. By contrast, input \`add\` contains only recognized letters and produces a name token, but parser \`walk\` has no top-level name case, so that failure is syntactic.`,
      problemContext: `The tokenizer supports parentheses, whitespace, digit runs, quoted strings, and letter runs. If none matches input[current], it throws TypeError naming that character and returns no token array. A sequence made entirely from supported characters may still fail later in parser syntax handling.`,
      cases: [
        {
          prompt: 'For complete input (add 2, 3), identify the first failing stage and exact character.',
          rubric: 'The response must identify tokenizer at comma, after the number 2.',
          answer: 'The tokenizer fails at the comma. Parentheses, name add, whitespace, and number 2 are recognized first; comma has no lexical branch.',
        },
        {
          prompt: 'Raw input foo contains only supported letters but is not parenthesized. Which boundary is first likely to fail?',
          choices: [
            'Tokenizer, before it can emit a name token',
            'Parser, because walk has no standalone name-token branch',
            'Transformer, after a valid source CallExpression',
            'Code generator, while joining arguments',
          ],
          correct: 1,
          rubric: 'Choice B distinguishes recognized lexical input from unsupported syntactic arrangement.',
        },
        {
          prompt: 'A patch replaces the unknown-character throw with continue but does not increment current. Predict the behavior on @.',
          rubric: 'The response must identify an infinite loop on @ due to no token and no cursor progress.',
          answer: 'The outer loop repeatedly sees @, matches no branch, continues without advancing, and never returns.',
        },
        {
          prompt: 'A language extension wants comma separators in source. Name two stage contracts that must be decided, not merely the tokenizer branch.',
          rubric: 'The response must include token representation and parser grammar/consumption; target transformation or generation implications are acceptable additions.',
          answer: 'Define whether comma becomes a token or ignorable separator, then teach the parser where commas are legal and how it consumes them. Tests must also pin resulting AST and output behavior.',
        },
        {
          prompt: 'Input (f #x) fails at #. Explain why inspecting transformer visitor hooks first would be misleading.',
          rubric: 'The response must state that no complete tokens or AST exist, so transformation is downstream and never called.',
          answer: 'Lexical scanning stops before parser, traverser, or transformer runs. Transformer behavior cannot explain an artifact that was never produced.',
        },
        {
          prompt: 'A test expects an “unknown node type” parser error for source (f 1_2), but receives an unknown character error. Reconcile the observation.',
          rubric: 'The response must identify underscore as unsupported lexically and explain why parser error expectation is unreachable.',
          answer: 'The number scanner emits 1, then the tokenizer rejects _. Because tokenization never completes, parser.walk cannot observe any token sequence or throw its node-type error.',
        },
      ],
      keyPrerequisites: ['tiny-string-boundary'],
    }],
  },
  {
    id: 'tiny-source-tree',
    title: 'Source tree schema',
    summary: 'Construct Program, CallExpression, NumberLiteral, and StringLiteral nodes that make nesting explicit.',
    tags: ['parser', 'ast', 'schema'],
    visual: visual(
      'tiny-v1-source-tree',
      'The source AST makes ownership explicit',
      'Arrays represent ordered child relationships that a flat token list only implies.',
      'Four cards show a Program root owning body entries, a CallExpression owning name and params, and NumberLiteral or StringLiteral leaf nodes preserving values.',
      'Nested calls appear as CallExpression objects inside another call’s params array.',
      [
        { heading: 'Program root', body: 'body stores each top-level source form in order' },
        { heading: 'Call node', body: 'name identifies function and params stores children' },
        { heading: 'Nested call', body: 'a child call occupies one params position' },
        { heading: 'Literal leaves', body: 'number or string value has no child array' },
      ],
      '#4f46e5',
    ),
    knowledgePoints: [{
      id: 'tiny-source-ast-schema',
      title: 'Tree construction',
      exposition: `An AST is a tree of typed objects. A **root** is the top node; a **child** is a node stored by another node. This source AST uses four node types:

- \`Program { body: [...] }\` is the root and stores top-level forms in order.
- \`CallExpression { name, params: [...] }\` stores a source call. Each argument is a child in \`params\`.
- \`NumberLiteral { value }\` and \`StringLiteral { value }\` are leaves with no children.

The tree discards punctuation tokens after they establish structure. Parentheses are not AST nodes. A nested call is represented directly as a CallExpression child, making argument ownership explicit for later traversal and transformation.`,
      example: `Source \`(outer 1 (inner "x"))\` becomes Program.body with one CallExpression named outer. outer.params contains NumberLiteral \`1\` then CallExpression named inner. inner.params contains StringLiteral \`x\`. The two closing parentheses are absent from the tree because the nested arrays now encode their grouping.`,
      problemContext: `The source AST schema is Program{body:[top-level nodes]}, CallExpression{name,params:[argument nodes]}, NumberLiteral{value}, and StringLiteral{value}. Parentheses do not become AST nodes; nested calls are CallExpression children inside params, preserving argument order.`,
      cases: [
        {
          prompt: 'Describe the complete source AST shape for program (f 2) without including target-language fields.',
          rubric: 'The response must include Program.body containing CallExpression{name:f,params:[NumberLiteral{value:"2"}]}.',
          answer: '{type:"Program",body:[{type:"CallExpression",name:"f",params:[{type:"NumberLiteral",value:"2"}]}]}',
        },
        {
          prompt: 'Where does the inner call live in the AST for (a (b 1) 2)?',
          choices: [
            'As the first element of a.params',
            'As a second Program root',
            'Inside the value string of a NumberLiteral',
            'As a paren node beside a',
          ],
          correct: 0,
          rubric: 'Choice A preserves the inner call as the first ordered argument of outer call a.',
        },
        {
          prompt: 'Why are opening and closing paren tokens absent from the AST?',
          rubric: 'The response must explain that their grouping information is represented by nested nodes and child arrays.',
          answer: 'The parser consumes parentheses to determine call boundaries. Once params arrays and nested CallExpressions encode that ownership, punctuation nodes would duplicate structural information.',
        },
        {
          prompt: 'Program source contains (a) (b 3). State Program.body length and order.',
          rubric: 'The response must give length 2 with a then b, and b owning NumberLiteral 3.',
          answer: 'body has length 2: CallExpression a with empty params, followed by CallExpression b with one NumberLiteral value "3".',
        },
        {
          prompt: 'A transformer receives a source CallExpression whose children are stored under arguments instead of params. Why is this the first broken stage contract even if the values look right?',
          rubric: 'The response must identify invalid source AST schema/parser output and explain traverser/transformer expect params.',
          answer: 'The parser produced a target-like field in the source schema. Source traversal dispatch reads CallExpression.params, so the children become unreachable before transformation can preserve them.',
        },
        {
          prompt: 'Construct the source AST leaf for token {type:"string",value:"42"}. Should it become a number because its characters are digits?',
          rubric: 'The response must produce StringLiteral value 42 and preserve token type rather than reclassify by contents.',
          answer: '{type:"StringLiteral",value:"42"}. The quotes caused lexical type string; parser dispatch follows token type and does not reinterpret the inner text.',
        },
      ],
      keyPrerequisites: ['tiny-lexical-failure'],
    }],
  },
  {
    id: 'tiny-parser-cursor',
    title: 'Parser consumption',
    summary: 'Maintain the parser cursor as the next unconsumed token and require each walk call to return exactly one complete source node.',
    tags: ['parser', 'cursor', 'recursion'],
    visual: visual(
      'tiny-v1-parser-cursor',
      'walk consumes one complete node',
      'The caller does not know a nested node’s width; the shared cursor records it.',
      'Four cards show the current token, walk selecting a node branch, that branch consuming all tokens belonging to one node, and returning the node with current on the next token.',
      'The Program loop repeats walk only while unconsumed tokens remain.',
      [
        { heading: 'Current token', body: 'cursor identifies the next unconsumed token record' },
        { heading: 'walk branch', body: 'token type selects literal or call construction' },
        { heading: 'Consume node', body: 'recursive work advances across the whole subtree' },
        { heading: 'Return node', body: 'cursor now names the caller next token' },
      ],
      '#0d9488',
    ),
    knowledgePoints: [{
      id: 'tiny-parser-walk-contract',
      title: 'Walk contract',
      exposition: `The parser has its own \`current\` cursor, now indexing tokens rather than characters. The nested function \`walk()\` follows one contract: starting at the next unconsumed token, consume exactly the tokens for one complete source AST node, return that node, and leave \`current\` on the next token for the caller.

Literal branches consume one token. A call branch can consume many tokens, including nested calls, but its caller does not need to count them. The shared cursor communicates how far recursion advanced.

At top level, the parser creates \`Program{body:[]}\` and repeatedly pushes \`walk()\` while tokens remain. A missing increment repeats a token; an extra increment skips the beginning of the next node.`,
      example: `For tokens representing \`2 (f 3) 4\`, the first walk consumes number token 2 and leaves current at the opening paren. The second walk consumes the entire call, including its closing paren, and leaves current at number 4. The third consumes 4. Program.body therefore has three nodes even though the middle node spans four tokens.`,
      problemContext: `In parser(tokens), current indexes the next unconsumed token. Each walk() call must consume exactly one complete AST node, return it, and leave current on the caller’s next token. Literal nodes consume one token; calls may recursively consume many. Program repeatedly calls walk while tokens remain.`,
      cases: [
        {
          prompt: 'Tokens are number 1, number 2, number 3. Give current immediately after each top-level walk call.',
          rubric: 'The response must give 1, 2, and 3, with three literal nodes in Program.body.',
          answer: 'After the walks current is 1, then 2, then 3. Each number branch consumes one token and returns one NumberLiteral.',
        },
        {
          prompt: 'A literal branch returns a NumberLiteral without current++. What happens in the Program loop?',
          choices: [
            'The same token is parsed repeatedly and the loop does not make progress.',
            'The next token is skipped but parsing finishes.',
            'The transformer adds two Identifier nodes.',
            'The generator omits a comma.',
          ],
          correct: 0,
          rubric: 'Choice A follows the next-unconsumed token invariant and Program loop condition.',
        },
        {
          prompt: 'A nested call walk consumes through its closing paren. Should the outer caller also add the nested call’s token count manually?',
          rubric: 'The response must say no because the shared cursor already records recursive consumption.',
          answer: 'No. The recursive walk owns the entire nested node and returns with current positioned after its close. Manual counting would double-advance and skip an outer token.',
        },
        {
          prompt: 'Parser receives an empty token array. Apply the Program-loop contract to determine the exact AST.',
          rubric: 'The response must return Program with empty body and no walk call.',
          answer: '{type:"Program",body:[]}. current=0 is not less than tokens.length=0, so the loop never calls walk.',
        },
        {
          prompt: 'After a walk returns one node, current points to a closing paren owned by the caller. Is that necessarily a bug?',
          rubric: 'The response must say no for a child walk inside call parsing and explain caller ownership of delimiter.',
          answer: 'No. A literal or nested-child walk can correctly stop before the enclosing call’s closing paren. The call branch’s loop detects and consumes that delimiter.',
        },
        {
          prompt: 'A parser error says TypeError(name) for a standalone name token. Explain which walk contract branch is missing.',
          rubric: 'The response must state that walk supports number, string, and opening-paren call nodes but no standalone name expression.',
          answer: 'No branch converts a name token into a source AST node. Names are consumed specially only immediately after an opening paren as the CallExpression.name.',
        },
      ],
      keyPrerequisites: ['tiny-source-tree'],
    }],
  },
  {
    id: 'tiny-literal-walk',
    title: 'Literal parsing',
    summary: 'Convert one number or string token into the corresponding source AST leaf and advance exactly once.',
    tags: ['parser', 'literal', 'ast'],
    visual: visual(
      'tiny-v1-literal-walk',
      'Token type selects the leaf schema',
      'Literal parsing preserves value and changes representation, not meaning.',
      'Four cards show a number or string token at current, a type branch, one cursor increment, and a NumberLiteral or StringLiteral return value.',
      'The returned AST leaf owns no children and preserves the token value exactly.',
      [
        { heading: 'Current token', body: 'number or string record supplies type and value' },
        { heading: 'Select branch', body: 'token type chooses one literal node schema' },
        { heading: 'Advance once', body: 'current moves to the next unconsumed token' },
        { heading: 'Return leaf', body: 'AST node preserves value and has no children' },
      ],
      '#8b5cf6',
    ),
    knowledgePoints: [{
      id: 'tiny-literal-node-construction',
      title: 'Literal conversion',
      exposition: `The first two parser branches handle literal tokens. A number token becomes \`NumberLiteral { value: token.value }\`; a string token becomes \`StringLiteral { value: token.value }\`. Each branch increments \`current\` exactly once before returning.

A **literal** is source text that directly represents a value rather than a call. The parser preserves token values as strings. It does not calculate numbers or add quote delimiters; code generation later decides how target literals are printed.

Because these leaves have no children, one token fully determines one node. This simple case establishes the \`walk\` contract before the variable-width call branch.`,
      example: `At current=4, token \`{type:"string",value:"hello"}\` is next. The branch increments current to 5 and returns \`{type:"StringLiteral",value:"hello"}\`. It does not include quotes in the stored value and does not inspect token 5.`,
      problemContext: `Parser walk converts one number token to NumberLiteral{value} or one string token to StringLiteral{value}. It preserves the token value as a string, increments current once, returns a leaf with no children, and leaves the next token unconsumed.`,
      cases: [
        {
          prompt: 'At current=2 the token is {type:"number",value:"009"}. Give the returned node and new current.',
          rubric: 'The response must return NumberLiteral value 009 and current=3 without numeric conversion.',
          answer: '{type:"NumberLiteral",value:"009"}; current becomes 3.',
        },
        {
          prompt: 'Which node is returned for token {type:"string",value:"7"}?',
          choices: [
            '{type:"StringLiteral",value:"7"}',
            '{type:"NumberLiteral",value:7}',
            '{type:"Identifier",name:"7"}',
            '{type:"CallExpression",name:"7",params:[]}',
          ],
          correct: 0,
          rubric: 'Choice A follows token type rather than reclassifying the digit-looking string contents.',
        },
        {
          prompt: 'A patch parses number value "12" with Number(...) and stores numeric 12. Name the stage contract it changes.',
          rubric: 'The response must identify source AST literal value representation and downstream exact-output/test expectations.',
          answer: 'It changes the parser’s source-AST schema from preserved string spelling to a numeric runtime value. Transformer and generator tests that expect value "12" must then change or normalize it.',
        },
        {
          prompt: 'Why does the string literal parser not add double quotes around token.value?',
          rubric: 'The response must explain that quotes were lexical delimiters and target printing belongs to codeGenerator.',
          answer: 'The tokenizer already removed source delimiters, and the AST stores semantic inner text. The target StringLiteral generator adds output quotes later.',
        },
        {
          prompt: 'A number literal branch increments current twice. Tokens are number 1, number 2. Predict Program.body.',
          rubric: 'The response must state that only NumberLiteral 1 is returned and token 2 is skipped, leaving current at length.',
          answer: 'The first walk returns NumberLiteral "1" but moves current from 0 to 2. The Program loop ends, so NumberLiteral "2" never appears in body.',
        },
        {
          prompt: 'A StringLiteral node unexpectedly contains params:[]. Explain why that field is misleading even if traversal ignores it.',
          rubric: 'The response must identify literals as leaves and preserve a minimal type-specific schema so child ownership remains unambiguous.',
          answer: 'StringLiteral is a leaf whose only data field is value. Adding params suggests it can own source arguments and blurs the traversal contract; calls alone should expose params.',
        },
      ],
      keyPrerequisites: ['tiny-parser-cursor'],
    }],
  },
  {
    id: 'tiny-call-recursion',
    title: 'Balanced call parsing',
    summary: 'Parse one parenthesized call so nested recursion consumes its own closing delimiter and the caller resumes at the correct token.',
    tags: ['parser', 'recursive-descent', 'delimiters'],
    visual: visual(
      'tiny-v1-call-recursion',
      'Each call owns one closing parenthesis',
      'Recursive walk consumes a nested subtree before the outer parameter loop continues.',
      'Five cards show an opening paren, the following name token, a parameter loop, recursive child walks, and consumption of this call’s closing paren before returning.',
      'The shared cursor means the outer call resumes after the entire nested call, not inside it.',
      [
        { heading: 'Open delimiter', body: 'paren left selects the call branch' },
        { heading: 'Read name', body: 'next token value becomes CallExpression name' },
        { heading: 'Parameter loop', body: 'continue until this call sees paren right' },
        { heading: 'Recursive child', body: 'walk consumes a literal or complete nested call' },
        { heading: 'Close and return', body: 'skip one closing paren and return the call node' },
      ],
      '#ea580c',
    ),
    knowledgePoints: [{
      id: 'tiny-balanced-call-consumption',
      title: 'Delimiter ownership',
      exposition: `The call branch is a small **recursive-descent parser**: a function recognizes a grammar form and calls itself when that form contains another form of the same family. An opening parenthesis selects the branch. The parser advances to the following token and uses its value as the function name, then advances to the first parameter.

While the current token is not closing \`)\`, the branch calls \`walk()\` and appends the returned node to \`params\`. A literal child advances one token. A nested call child recursively advances through its own closing delimiter. The outer loop then reloads \`tokens[current]\`.

When this call sees its closing parenthesis, it increments once to consume that delimiter and returns. The invariant is **delimiter ownership**: each call branch consumes exactly the closing parenthesis paired with its opening one. If the final increment is removed, the caller sees the same closing token and can terminate the wrong loop or fail at top level.`,
      example: `For \`(one (two 3) 4)\`, outer one reads its name and begins params at the inner opening paren. Recursive walk returns CallExpression two after consuming the inner \`)\`; current now points to number 4. The next walk returns NumberLiteral 4. Outer one then consumes the remaining \`)\` and returns with current after the entire form.`,
      problemContext: `The parser call branch starts on paren (, advances to a name token, then repeatedly appends walk() results until current is paren ). Nested walk calls consume their own complete subtrees and closing parens. The branch finally current++ skips this call’s closing paren before returning.`,
      cases: [
        {
          prompt: 'Trace the parameter node types and names/values returned for complete source (a 1 (b 2)).',
          rubric: 'The response must give outer a params [NumberLiteral 1, CallExpression b with NumberLiteral 2].',
          answer: 'CallExpression a has params NumberLiteral "1" and CallExpression b; b has one param NumberLiteral "2".',
        },
        {
          prompt: 'The inner call branch returns without its final current++ that skips ). While parsing complete program (one) (two), what is the next observable failure?',
          choices: [
            'Program pushes CallExpression one, then the next top-level walk sees the leftover ) and throws TypeError("paren").',
            'Tokenizer rejects the opening parenthesis of two.',
            'Transformer wraps both calls twice.',
            'Generator prints one(two());',
          ],
          correct: 0,
          rubric: 'Choice A fully supplies the parser context and follows the leftover closing token into the next Program-loop walk.',
        },
        {
          prompt: 'Why must token=tokens[current] be reloaded after every child walk in the parameter loop?',
          rubric: 'The response must explain that recursive consumption changes shared current by a variable amount and the loop condition needs the new token.',
          answer: 'A child may be one literal token or an arbitrarily nested call. Reloading observes the first token after that whole child so the loop can detect the parent close or parse the next parameter.',
        },
        {
          prompt: 'For source (empty), how many parameter walk calls occur and where is current when the call returns?',
          rubric: 'The response must say zero child walks; after reading name current points to ), final increment moves after it.',
          answer: 'Zero parameter walks occur. The name advance lands on the closing paren, the loop is skipped, and final current++ leaves the cursor just after the call.',
        },
        {
          prompt: 'Tokens begin paren (, number 9, paren ). The current implementation uses the token after ( as node.name without validating its type. State the resulting source AST and the design limitation.',
          rubric: 'The response must say CallExpression name "9" with empty params and note missing function-name token validation.',
          answer: 'It constructs CallExpression{name:"9",params:[]}. The parser assumes rather than checks that a name token follows (, so malformed syntax can enter the AST.',
        },
        {
          prompt: 'A malformed token stream for (f 1 lacks the closing paren. Explain the first unsafe access in the call loop.',
          rubric: 'The response must follow current past the number to tokens[current] undefined and identify token.type access in the loop condition.',
          answer: 'After NumberLiteral 1, current equals tokens.length and token becomes undefined. The while condition attempts token.type, causing a JavaScript error rather than a localized “missing )” diagnostic.',
        },
      ],
      keyPrerequisites: ['tiny-literal-walk'],
    }],
  },
  {
    id: 'tiny-program-root',
    title: 'Program accumulation',
    summary: 'Build one Program root whose body contains every sequential top-level source form in order, including the empty program.',
    tags: ['parser', 'program', 'sequence'],
    visual: visual(
      'tiny-v1-program-root',
      'Program owns sequential top-level forms',
      'The same walk contract handles one form or many; the outer loop supplies the root.',
      'Four cards show an empty Program body, the current cursor test, one complete walk result appended to body, and repetition until current equals token length.',
      'Nested calls remain inside params; only forms parsed by the outer loop become Program body entries.',
      [
        { heading: 'Create Program', body: 'initialize one root with an empty body array' },
        { heading: 'Tokens remain', body: 'compare current with total token length' },
        { heading: 'Append walk', body: 'consume one complete top-level node' },
        { heading: 'Return root', body: 'body preserves form count and source order' },
      ],
      '#16a34a',
    ),
    knowledgePoints: [{
      id: 'tiny-program-body-construction',
      title: 'Root accumulation',
      exposition: `The parser always returns one \`Program\` root. Its \`body\` array holds zero or more top-level forms. The outer \`while (current < tokens.length)\` loop calls \`walk()\` once per complete top-level node and appends the result.

This outer loop is distinct from a call’s parameter loop. The Program loop separates sequential forms; recursive call parsing owns nested forms. Empty input is valid at this implementation level and returns an empty body. The later generator joins multiple target statements with newlines.

The root gives every stage a stable entry point regardless of program length.`,
      example: `Tokens for \`(a 1) (b (c 2))\` cause two top-level walks. Program.body[0] is call a. Program.body[1] is call b, whose params contains call c. The nested c is not a third Program entry because its tokens were consumed by b’s recursive walk.`,
      problemContext: `parser always creates Program{body:[]}, then while current < tokens.length it appends one complete walk() result. Sequential source forms become separate body entries in order. Nested calls stay in params. Empty tokens return Program with empty body.`,
      cases: [
        {
          prompt: 'Complete source is (a) (b) (c). State Program.body length and node-name order.',
          rubric: 'The response must give length 3 and order a,b,c.',
          answer: 'body length is 3, containing CallExpression names a, b, then c.',
        },
        {
          prompt: 'Where does call c appear for complete source (a (c)) (b)?',
          choices: [
            'Inside a.params; Program.body still has two entries a and b.',
            'As Program.body[1], pushing b to index 2.',
            'As the Program root itself.',
            'Only in the token array, not the AST.',
          ],
          correct: 0,
          rubric: 'Choice A distinguishes nested recursive ownership from top-level accumulation.',
        },
        {
          prompt: 'Determine parser([]) exactly.',
          rubric: 'The response must return {type:"Program",body:[]} without an error or walk call.',
          answer: '{type:"Program",body:[]}',
        },
        {
          prompt: 'A top-level walk returns without advancing current. Explain what happens to Program.body.',
          rubric: 'The response must predict repeated appends of the same node/nontermination because the outer condition never changes.',
          answer: 'The loop calls walk at the same token forever and keeps appending equivalent nodes until the process fails; the cursor progress contract is violated.',
        },
        {
          prompt: 'A maintainer changes Program.body to hold only the last parsed form. Which complete source program is the smallest counterexample?',
          rubric: 'The response must provide any two-form program and show the first form is lost.',
          answer: 'Use (a) (b). Correct body is [a,b]; overwriting leaves only b and later output loses a();.',
        },
        {
          prompt: 'Explain why Program is useful even when the input has exactly one call.',
          rubric: 'The response must name a stable stage entry shape and uniform support for zero/one/many forms or generator joining.',
          answer: 'Every later stage can accept one root schema instead of special-casing program length. The same body traversal and generation logic then handles empty, single, and multi-form programs.',
        },
      ],
      keyPrerequisites: ['tiny-call-recursion'],
    }],
  },
  {
    id: 'tiny-tree-walk',
    title: 'Depth-first traversal',
    summary: 'Derive the exact pre-order visitation and parent argument for every node in the source AST.',
    tags: ['traverser', 'depth-first', 'parent'],
    visual: visual(
      'tiny-v1-tree-walk',
      'Traversal follows schema-owned child arrays',
      'Visit a node, recurse through children left to right, then return to its parent.',
      'Five cards show Program entry, left-to-right body traversal, CallExpression entry, left-to-right params traversal, and literal leaves returning without children.',
      'Every recursive call receives the current node as parent; the Program root receives null.',
      [
        { heading: 'Enter Program', body: 'root has null parent and owns body children' },
        { heading: 'Walk body', body: 'visit top-level forms from left to right' },
        { heading: 'Enter call', body: 'CallExpression owns params children' },
        { heading: 'Walk params', body: 'visit each argument subtree in stored order' },
        { heading: 'Literal leaf', body: 'number or string returns without recursion' },
      ],
      '#059669',
    ),
    knowledgePoints: [{
      id: 'tiny-depth-first-order',
      title: 'Traversal order',
      exposition: `A **traversal** visits every node in a tree. This traverser is **depth-first**: it visits a node, then completely visits each child subtree from left to right before moving to the next sibling. \`traverseNode(node,parent)\` carries both the current node and the node that owns it.

Child fields come from the source AST schema. Program traverses \`body\`; CallExpression traverses \`params\`; NumberLiteral and StringLiteral are leaves. An unknown node type throws. The Program root has parent \`null\`; every other node’s parent is the object whose child array contains it.

Traversal order is a structural fact independent of what a visitor later does. Deriving it first prevents transformation logic from seeming magical.`,
      example: `For Program containing call add with params NumberLiteral 2 and call sub(NumberLiteral 4), enter order is Program → add → 2 → sub → 4. Parent pairs are (Program,null), (add,Program), (2,add), (sub,add), (4,sub). The second child subtree is not entered until the first literal has fully returned.`,
      problemContext: `traverser visits the source AST depth-first, left to right. Program children are body; CallExpression children are params; NumberLiteral and StringLiteral are leaves. traverseNode receives (node,parent), and the Program root parent is null. Unknown node types throw.`,
      cases: [
        {
          prompt: 'Give enter order for Program.body containing call a(params:[call b(params:[number 1]), string x]).',
          rubric: 'The response must give Program,a,b,NumberLiteral 1,StringLiteral x.',
          answer: 'Program → CallExpression a → CallExpression b → NumberLiteral 1 → StringLiteral x.',
        },
        {
          prompt: 'What parent is supplied when visiting NumberLiteral 1 inside call b inside call a?',
          choices: [
            'CallExpression b',
            'CallExpression a',
            'Program',
            'null',
          ],
          correct: 0,
          rubric: 'Choice A uses the immediate owner, not the root or grandparent.',
        },
        {
          prompt: 'A patch traverses CallExpression.arguments instead of params on the source AST. Predict the first effect.',
          rubric: 'The response must identify undefined/wrong child array and skipped or failed traversal of arguments before transformation.',
          answer: 'Source CallExpressions have params, not arguments. traverseArray receives undefined or no children, so nested literals/calls are not visited and transformation cannot reproduce them.',
        },
        {
          prompt: 'Why does Program root use parent=null rather than parent=Program?',
          rubric: 'The response must explain that root has no owning node and avoid a self-cycle.',
          answer: 'No AST node contains the Program as a child, so it has no parent. Passing itself would invent a cycle and mislead visitor logic that distinguishes top level.',
        },
        {
          prompt: 'Add node {type:"BooleanLiteral",value:true} to params without changing traverser. Where does failure occur?',
          rubric: 'The response must identify traverseNode default TypeError(BooleanLiteral) after its enter hook opportunity and before any exit hook.',
          answer: 'traverseNode reaches the switch default and throws TypeError("BooleanLiteral"). A matching visitor enter could run first, but traversal still fails because child schema dispatch lacks the type.',
        },
        {
          prompt: 'Program.body is [NumberLiteral 1, NumberLiteral 2]. Could depth-first traversal legally visit 2 before 1?',
          rubric: 'The response must say no because traverseArray uses forEach in stored left-to-right order.',
          answer: 'No. Both are leaves, and traverseArray calls traverseNode on body[0] before body[1], so order is Program,1,2.',
        },
      ],
      keyPrerequisites: ['tiny-program-root'],
    }],
  },
  {
    id: 'tiny-visitor-hooks',
    title: 'Visitor hooks',
    summary: 'Dispatch optional enter and exit functions by node type around the traversal of that node’s children.',
    tags: ['traverser', 'visitor', 'hooks'],
    visual: visual(
      'tiny-v1-visitor-hooks',
      'Enter wraps children; exit follows them',
      'Visitor dispatch adds behavior without changing the tree-walking algorithm.',
      'Five cards show looking up visitor methods by node.type, optional enter call, recursive child traversal, optional exit call, and return to the parent.',
      'A missing visitor entry is allowed; an unknown AST node type is still rejected by traversal dispatch.',
      [
        { heading: 'Type lookup', body: 'visitor at node type yields optional methods' },
        { heading: 'Enter hook', body: 'run before any child traversal' },
        { heading: 'Walk children', body: 'schema dispatch recurses depth first' },
        { heading: 'Exit hook', body: 'run after the complete subtree finishes' },
        { heading: 'Return', body: 'control resumes in the parent child loop' },
      ],
      '#2563eb',
    ),
    knowledgePoints: [{
      id: 'tiny-hook-dispatch',
      title: 'Enter-exit events',
      exposition: `A **visitor** is an object whose keys are AST node types. Each value may provide an \`enter(node,parent)\` function, an \`exit(node,parent)\` function, or both. A **hook** is one of those functions called at a defined traversal moment.

\`enter\` runs before children; \`exit\` runs after the complete subtree. For a leaf, enter and exit are adjacent. A missing visitor entry is harmless: traversal still visits children according to the AST schema. Visitor dispatch and schema dispatch are separate—having a BooleanLiteral visitor does not teach the traverser how BooleanLiteral children work.

Enter/exit ordering supports transformations that need to create a destination container before children arrive or finalize it after they finish. This repository’s transformer uses enter hooks only.`,
      example: `Tree Program → call f → number 1 produces events: Program enter, f enter, 1 enter, 1 exit, f exit, Program exit, assuming every hook exists. The NumberLiteral parent is f; f’s parent is Program; Program’s parent is null. If the visitor defines only NumberLiteral.enter, the tree is still fully traversed but only that one event invokes user behavior.`,
      problemContext: `A visitor maps node.type to optional enter(node,parent) and exit(node,parent) hooks. Enter runs before children, exit after the complete subtree. Missing visitor methods do not stop traversal. The traverser’s own switch still must recognize every AST node type.`,
      cases: [
        {
          prompt: 'List complete enter/exit order for Program with one CallExpression f whose only child is NumberLiteral 1.',
          rubric: 'The response must give Program enter, f enter, 1 enter, 1 exit, f exit, Program exit.',
          answer: 'Program enter → f enter → NumberLiteral 1 enter → NumberLiteral 1 exit → f exit → Program exit.',
        },
        {
          prompt: 'Visitor defines only CallExpression.enter. What happens when traversal reaches NumberLiteral children?',
          choices: [
            'They are traversed normally but invoke no visitor hook.',
            'Traversal stops at the first missing NumberLiteral method.',
            'They are converted into Identifier nodes automatically.',
            'CallExpression.enter runs again for each literal.',
          ],
          correct: 0,
          rubric: 'Choice A separates optional visitor behavior from mandatory AST schema traversal.',
        },
        {
          prompt: 'A CallExpression.exit hook observes its params. Have all descendant exit hooks already run?',
          rubric: 'The response must say yes because exit follows complete child traversal.',
          answer: 'Yes. Each parameter subtree is entered and exited before the parent CallExpression.exit hook runs.',
        },
        {
          prompt: 'A BooleanLiteral visitor entry exists, but traverser switch has no BooleanLiteral case. Does the visitor entry prevent failure?',
          rubric: 'The response must say no; enter may run, then schema switch throws on the unknown node type.',
          answer: 'No. Visitor lookup can call BooleanLiteral.enter, but traversal still reaches its default switch case and throws because node-child behavior is undefined.',
        },
        {
          prompt: 'Explain why a transformation might allocate a target CallExpression in enter rather than exit.',
          rubric: 'The response must connect enter timing to establishing a destination arguments context before child hooks run.',
          answer: 'Enter runs before parameter children. Allocating the target call and exposing its arguments array then gives each child hook a destination while it is visited.',
        },
        {
          prompt: 'A trace shows parent CallExpression exit before its NumberLiteral child exit. Diagnose the traversal order violation.',
          rubric: 'The response must state that parent exit must follow all descendant traversal and likely moved exit dispatch before the switch/children.',
          answer: 'The implementation is firing exit too early. Exit dispatch belongs after the node-type switch recursively traverses every child; otherwise it is not a subtree-completion event.',
        },
      ],
      keyPrerequisites: ['tiny-tree-walk'],
    }],
  },
  {
    id: 'tiny-target-tree',
    title: 'Target tree schema',
    summary: 'Map source node fields to the separate target AST node types expected by the code generator.',
    tags: ['transformer', 'target-ast', 'schema'],
    visual: visual(
      'tiny-v1-target-tree',
      'The target AST speaks the output language',
      'Calls gain a callee node and arguments; top-level expressions may gain statement wrappers.',
      'Five cards show a target Program body, optional ExpressionStatement wrapper, CallExpression with callee and arguments, Identifier name, and preserved NumberLiteral or StringLiteral leaves.',
      'Source fields name and params do not appear on target CallExpression nodes.',
      [
        { heading: 'Target Program', body: 'body stores printable top-level statements' },
        { heading: 'Statement wrapper', body: 'top-level call may become ExpressionStatement' },
        { heading: 'Target call', body: 'callee and arguments replace name and params' },
        { heading: 'Identifier', body: 'callee name becomes its own target node' },
        { heading: 'Literal leaves', body: 'number and string values are preserved' },
      ],
      '#7c3aed',
    ),
    knowledgePoints: [{
      id: 'tiny-target-schema',
      title: 'Schema translation',
      exposition: `The transformer builds a separate AST shaped for target printing. The target Program still has \`body\`, and NumberLiteral/StringLiteral still have \`value\`. Calls change shape:

\`CallExpression { callee: Identifier{name}, arguments:[...] }\`

The source \`name\` becomes an explicit \`Identifier\` child, and source \`params\` becomes target \`arguments\`. A top-level call may be wrapped in \`ExpressionStatement{expression}\` so the generator knows to append a semicolon. Nested calls remain expressions and are not wrapped.

This is a **schema translation**: source meaning and order are preserved while node types and field ownership change to match target-language printing.`,
      example: `Source CallExpression \`{name:"sum",params:[NumberLiteral 1]}\` becomes target CallExpression \`{callee:{type:"Identifier",name:"sum"},arguments:[{type:"NumberLiteral",value:"1"}]}\`. If it is directly in Program.body, an ExpressionStatement wraps that call; if it is inside another call’s arguments, no statement wrapper appears.`,
      problemContext: `The target AST uses Program{body}, ExpressionStatement{expression}, CallExpression{callee:Identifier{name},arguments}, Identifier{name}, NumberLiteral{value}, and StringLiteral{value}. Source CallExpression{name,params} becomes target callee/arguments. Only top-level calls are statement-wrapped. Use these exact field names when choosing or constructing a node.`,
      cases: [
        {
          prompt: 'Write the target CallExpression shape, without a top-level wrapper, for source call f with one NumberLiteral value "2".',
          rubric: 'The response must include callee Identifier f and arguments containing NumberLiteral 2, with no source name/params fields.',
          answer: '{type:"CallExpression",callee:{type:"Identifier",name:"f"},arguments:[{type:"NumberLiteral",value:"2"}]}',
        },
        {
          prompt: 'Which field pair belongs to a target CallExpression in this repository?',
          choices: [
            'callee and arguments',
            'name and params',
            'body and value',
            'expression and params',
          ],
          correct: 0,
          rubric: 'Choice A identifies the target-specific call schema.',
        },
        {
          prompt: 'A transformed nested call is wrapped in ExpressionStatement inside its parent arguments. Name the output defect this schema permits.',
          rubric: 'The response must explain that statement nodes are invalid where an expression argument is expected and generator would insert an inner semicolon.',
          answer: 'The nested argument would print with a semicolon as if it were a complete statement, producing malformed text such as outer(inner();). Nested calls must remain expressions.',
        },
        {
          prompt: 'Why create an Identifier node instead of leaving callee as the string "f"?',
          rubric: 'The response must connect uniform typed target-node dispatch and future callee structure, not claim the string is impossible.',
          answer: 'A typed Identifier lets the generator dispatch uniformly on target nodes and makes the callee an explicit part of the target syntax tree rather than an untyped special string.',
        },
        {
          prompt: 'A transformer renames source params to target body instead of arguments. Which consumer fails first?',
          rubric: 'The response must name codeGenerator CallExpression branch, which maps node.arguments.',
          answer: 'The code generator’s CallExpression branch expects node.arguments. With body instead, it cannot map and join the call arguments.',
        },
        {
          prompt: 'Source NumberLiteral value is "004". State the target literal value and justify whether leading zeros are preserved.',
          rubric: 'The response must preserve string value 004 because transformation copies literal data without numeric evaluation.',
          answer: 'The target node remains {type:"NumberLiteral",value:"004"}. Transformation preserves source spelling; it does not compute a numeric value.',
        },
      ],
      keyPrerequisites: ['tiny-visitor-hooks'],
    }],
  },
  {
    id: 'tiny-context-link',
    title: 'Context routing',
    summary: 'Use _context references on source parents to route newly created target children into the correct destination array during depth-first traversal.',
    tags: ['transformer', 'context', 'mutation'],
    visual: visual(
      'tiny-v1-context-link',
      '_context points from source ownership to target destination',
      'Each enter hook pushes a new target node into the array selected by its source parent.',
      'Five cards show target Program body assigned to source Program _context, a source call creating target arguments, source call _context assigned to those arguments, child visits pushing into parent context, and completed target nesting.',
      'The source AST is mutated with routing references even though target nodes are newly allocated.',
      [
        { heading: 'Root context', body: 'source Program points to target Program body' },
        { heading: 'Create target call', body: 'callee and empty arguments are allocated' },
        { heading: 'Child context', body: 'source call points to target arguments array' },
        { heading: 'Push children', body: 'literal or nested call enters parent context' },
        { heading: 'Target nesting', body: 'destination arrays now mirror source ownership' },
      ],
      '#be123c',
    ),
    knowledgePoints: [{
      id: 'tiny-context-routing',
      title: 'Destination routing',
      exposition: `The transformer creates \`newAst\` while traversing the source AST. It needs to know where each newly created target node belongs. The repository uses a temporary \`_context\` property: a reference from a source node to the target array that should receive its transformed children.

First, source Program \`ast._context\` points to \`newAst.body\`. When a source CallExpression is entered, the transformer creates a target call with an empty \`arguments\` array, then sets \`sourceCall._context = targetCall.arguments\`. Later depth-first child hooks use \`parent._context.push(...)\`, so literals and nested calls land in the correct target array.

This is a reference, not a copy. Pushing through \`_context\` mutates the target array immediately. The technique also mutates the source AST by adding routing properties, even though target syntax nodes are separately allocated. Production code might use an explicit stack or returned nodes instead; this tutorial chooses a compact teaching mechanism.`,
      example: `While transforming outer(inner(1)), source Program._context points to target body. Entering outer creates target outer and makes source outer._context point to target outer.arguments. Entering inner pushes target inner into outer’s context, then makes source inner._context point to target inner.arguments. Visiting 1 pushes its target literal into inner.arguments. No exit hook is needed because the parent references already route children.`,
      problemContext: `During transformation, each source parent._context is a reference to the target array that should receive transformed children. Source Program._context points to newAst.body. A source CallExpression creates a target call, sets its own _context to targetCall.arguments, then pushes the target call into parent._context. Literal hooks push copies into parent._context.`,
      cases: [
        {
          prompt: 'When visiting NumberLiteral 2 whose source parent is call f, identify the exact destination array.',
          rubric: 'The response must say the target CallExpression f.arguments array referenced by source f._context.',
          answer: 'The literal copy is pushed into parent._context, which is the target f CallExpression.arguments array.',
        },
        {
          prompt: 'What must source Program._context reference before traversal starts?',
          choices: [
            'newAst.body',
            'source Program.body',
            'the code output string',
            'the tokenizer token array',
          ],
          correct: 0,
          rubric: 'Choice A provides the destination for transformed top-level nodes.',
        },
        {
          prompt: 'A patch assigns node._context = expression.arguments.slice(). What defect does the copy introduce?',
          rubric: 'The response must explain that later pushes mutate the detached copy, not the target call’s actual arguments array.',
          answer: 'Child hooks push into a separate array returned by slice. The target expression.arguments remains empty, so generated calls lose all arguments.',
        },
        {
          prompt: 'Does transformer(ast) leave the supplied source AST byte-for-byte unchanged?',
          rubric: 'The response must say no and identify added _context properties while distinguishing new target node allocation.',
          answer: 'No. It builds separate target syntax nodes but mutates source Program and CallExpression objects by attaching _context references.',
        },
        {
          prompt: 'A source nested call is visited before its parent call sets _context. Predict the immediate failure.',
          rubric: 'The response must identify missing parent destination and failed parent._context.push, motivating parent enter before child traversal.',
          answer: 'The nested call has nowhere to push its target node; parent._context is undefined. Establishing the parent context in enter before children is essential.',
        },
        {
          prompt: 'Propose one alternative to mutating source nodes with _context while preserving correct nesting.',
          rubric: 'The response must provide a concrete routing mechanism such as an explicit destination stack or recursive transform returning nodes.',
          answer: 'Use a recursive transform(node) that returns the target node; transform a call by mapping transform over params into its arguments. An explicit stack of current target arrays would also avoid source mutation.',
        },
      ],
      keyPrerequisites: ['tiny-target-tree'],
    }],
  },
  {
    id: 'tiny-statement-wrap',
    title: 'Statement wrapping',
    summary: 'Wrap only calls whose source parent is not a CallExpression so target top-level expressions receive semicolons without corrupting nested arguments.',
    tags: ['transformer', 'statements', 'nesting'],
    visual: visual(
      'tiny-v1-statement-wrap',
      'Parent type decides expression or statement',
      'The same target call node is wrapped only when it occupies Program body.',
      'Four cards show creating a target CallExpression, inspecting the source parent type, leaving nested calls unwrapped or wrapping top-level calls in ExpressionStatement, then pushing the result into parent context.',
      'The wrapper controls the generator’s semicolon branch and is not part of nested argument syntax.',
      [
        { heading: 'Create call', body: 'build target callee and empty arguments first' },
        { heading: 'Inspect parent', body: 'source CallExpression means nested expression' },
        { heading: 'Maybe wrap', body: 'non-call parent receives ExpressionStatement' },
        { heading: 'Push result', body: 'parent context receives call or wrapper' },
      ],
      '#d97706',
    ),
    knowledgePoints: [{
      id: 'tiny-top-level-wrapping',
      title: 'Parent-sensitive wrapping',
      exposition: `In the target schema, a **statement** is a complete top-level instruction; an **expression** produces a value and may appear inside another expression. Target CallExpression is an expression. When it appears directly in Program.body, the transformer wraps it in \`ExpressionStatement\` so code generation appends \`;\`.

The transformer uses the source parent type as a compact test. If \`parent.type !== 'CallExpression'\`, the new call is top-level in this grammar and gets wrapped. If the parent is a CallExpression, the new call is an argument and remains unwrapped.

The order matters: source call \`node._context\` must point to the unwrapped target call’s \`arguments\` even if the value pushed into the parent context is a wrapper. Otherwise child arguments would have no destination.`,
      example: `For \`(print (add 1 2))\`, source print has parent Program, so target print is wrapped in ExpressionStatement. Source add has parent CallExpression print, so target add is pushed directly into print.arguments. Generator prints \`print(add(1, 2));\` with one semicolon at the program level.`,
      problemContext: `The transformer creates a target CallExpression for every source call. If the source parent.type is not CallExpression, it wraps the target call in ExpressionStatement before pushing to parent._context. A nested source call has a CallExpression parent and stays unwrapped. node._context always points to the unwrapped target call.arguments.`,
      cases: [
        {
          prompt: 'For complete source (a (b)), identify which target calls are wrapped.',
          rubric: 'The response must wrap a only and leave b as a direct argument expression.',
          answer: 'Target call a is inside ExpressionStatement because its source parent is Program. Target call b is unwrapped inside a.arguments.',
        },
        {
          prompt: 'Why is a nested target call not wrapped in ExpressionStatement?',
          choices: [
            'It occupies an expression argument position where a statement and semicolon would be invalid.',
            'Nested calls have no callee.',
            'The tokenizer removes nested parentheses.',
            'Only string arguments can be nested.',
          ],
          correct: 0,
          rubric: 'Choice A matches the expression-versus-statement target contract.',
        },
        {
          prompt: 'A patch tests parent.type === "Program" instead of parent.type !== "CallExpression". For the current source grammar, does that change ordinary top-level call wrapping?',
          rubric: 'The response must say it is equivalent for current Program/CallExpression parent possibilities while noting it is less general for future parent types.',
          answer: 'For current call positions it produces the same result: top-level parent is Program and nested parent is CallExpression. A future non-call container would reveal the behavioral difference.',
        },
        {
          prompt: 'A developer sets node._context after replacing expression with the ExpressionStatement wrapper and points it at wrapper.arguments. Diagnose the field error.',
          rubric: 'The response must state ExpressionStatement has expression, not arguments, and context must target the inner CallExpression.arguments.',
          answer: 'The wrapper has no arguments array. Capture the inner call’s arguments in node._context before wrapping, then push the wrapper separately into Program body.',
        },
        {
          prompt: 'Two top-level forms (a) (b 1) are transformed. State the target Program.body node types.',
          rubric: 'The response must give two ExpressionStatement nodes in source order.',
          answer: 'Program.body contains ExpressionStatement for a, followed by ExpressionStatement for b.',
        },
        {
          prompt: 'All calls are left unwrapped. Predict exact punctuation difference for compiling (a) (b).',
          rubric: 'The response must explain missing semicolons while Program still joins outputs with newline.',
          answer: 'The output would be a()\nb() rather than a();\nb(); because only ExpressionStatement generation adds semicolons.',
        },
      ],
      keyPrerequisites: ['tiny-context-link'],
    }],
  },
  {
    id: 'tiny-code-output',
    title: 'Output verification',
    summary: 'Generate exact target text by recursive node dispatch and use stage-local assertions to localize regressions across the composed compiler.',
    tags: ['code-generator', 'tests', 'composition'],
    visual: visual(
      'tiny-v1-code-output',
      'Recursive printing closes the tested pipeline',
      'Each target node owns one text rule; exact intermediate assertions protect every boundary.',
      'Five cards show target Program dispatching into statements, expressions recursively printing children, separators and delimiters assembling text, compiler composing all four stages, and tests comparing every expected artifact.',
      'A stage-local mismatch identifies the first contract broken by a change.',
      [
        { heading: 'Node dispatch', body: 'switch on target type selects one print rule' },
        { heading: 'Recursive print', body: 'child nodes return their own exact text' },
        { heading: 'Assemble syntax', body: 'commas quotes parens semicolons and newlines join' },
        { heading: 'Compose compiler', body: 'tokenize parse transform then generate' },
        { heading: 'Assert artifacts', body: 'tokens both trees output and integration compare' },
      ],
      '#334155',
    ),
    knowledgePoints: [
      {
        id: 'tiny-generator-dispatch',
        title: 'Recursive printing',
        exposition: `The code generator accepts one target AST node and dispatches on \`node.type\`. Program maps and joins body outputs with newline. ExpressionStatement prints its expression plus semicolon. CallExpression prints its callee, opening parenthesis, recursively generated arguments joined by comma-space, and closing parenthesis. Identifier returns \`name\`; NumberLiteral returns \`value\`; StringLiteral surrounds \`value\` with double quotes. Unknown target types throw.

This is **recursive printing**: parent syntax is assembled from child strings. The generator does not need source tokens or source fields. Exact delimiters live in the node rule whose target syntax owns them.

The current string rule does not escape quotes, backslashes, or newlines inside values. That is another deliberate limitation; robust target generation would need an escaping policy.`,
        example: `Target ExpressionStatement wrapping call log with arguments StringLiteral \`x\` and nested call id(NumberLiteral \`7\`) prints children first: \`log\`, \`"x"\`, \`id(7)\`. Call assembly gives \`log("x", id(7))\`; statement assembly adds \`;\`.`,
        problemContext: `codeGenerator dispatches on target node.type. Program joins generated body with newline; ExpressionStatement adds ; to generated expression; CallExpression prints generated callee + ( + generated arguments joined by ", " + ); Identifier returns name; NumberLiteral returns value; StringLiteral wraps value in double quotes. Unknown types throw.`,
        cases: [
          {
            prompt: 'Generate exact text for target Program with two ExpressionStatements: call a with no arguments, then call b with NumberLiteral "2".',
            rubric: 'The response must produce a(); newline b(2); exactly.',
            answer: 'a();\nb(2);',
          },
          {
            prompt: 'Which node rule owns the comma-space between two call arguments?',
            choices: [
              'CallExpression joins recursively generated arguments with ", ".',
              'Program inserts commas between body statements.',
              'NumberLiteral appends a comma to every value.',
              'Tokenizer preserves source whitespace as comma tokens.',
            ],
            correct: 0,
            rubric: 'Choice A assigns punctuation to the target construct that owns the argument list.',
          },
          {
            prompt: 'Generate exact text for target CallExpression callee Identifier f with one StringLiteral value hi, without an ExpressionStatement wrapper.',
            rubric: 'The response must produce f("hi") with no semicolon.',
            answer: 'f("hi")',
          },
          {
            prompt: 'A target node has type SourceCallExpression. Where does codeGenerator fail?',
            rubric: 'The response must identify the switch default TypeError because only target schema types are supported.',
            answer: 'It reaches the default branch and throws TypeError("SourceCallExpression"). The generator is not a source-AST printer.',
          },
          {
            prompt: 'StringLiteral value contains an actual double quote. Explain why the current generator cannot produce safely escaped target text.',
            rubric: 'The response must state that it concatenates raw value between quotes and lacks escape processing.',
            answer: 'The rule simply returns quote + value + quote. An embedded quote terminates or corrupts the target literal because no escape transformation is applied.',
          },
          {
            prompt: 'A patch moves semicolon insertion into CallExpression. Predict the nested-call defect for target outer(inner()).',
            rubric: 'The response must explain that every call, including inner expression arguments, receives a semicolon and produces malformed nested syntax.',
            answer: 'The inner call would print inner(); inside the outer argument list, and the outer call would also gain punctuation. Semicolons belong to ExpressionStatement so only top-level statements receive them.',
          },
        ],
        keyPrerequisites: ['tiny-statement-wrap'],
      },
      {
        id: 'tiny-stage-local-testing',
        title: 'Regression localization',
        exposition: `The exported \`compiler(input)\` composes the four stages in order and returns generated output. The test file pins one canonical example at five boundaries: tokenizer tokens, parser source AST, transformer target AST, code-generator output, and full compiler output.

An **assertion** compares an observed value with an expected value and fails when they differ. A **regression** is behavior that used to satisfy the contract but no longer does. \`assert.deepStrictEqual\` checks complete nested structure, so a changed field name, order, wrapper, or value is visible.

Stage-local assertions make change impact legible. Add cases at the narrowest boundary for new behavior, then retain an integrated assertion to prove composition. A tokenizer feature without parser tests may produce valid new tokens that the next stage cannot consume.`,
        example: `A change adds string support. A complete vertical test set includes tokenizer assertion for one string token, parser assertion for StringLiteral, transformer assertion preserving the literal in target arguments, generator assertion for quoted output, and compiler assertion from source to target. If only the final assertion fails, compare those artifacts in order to locate the missing stage update.`,
        problemContext: `The test suite can assert tokenizer tokens, parser source AST, transformer target AST, codeGenerator output, and compiler(input) output with deepStrictEqual. An assertion compares actual and expected artifacts; a regression breaks a previously satisfied contract. Diagnose the first failing stage-local assertion, while retaining an integrated composition test.`,
        cases: [
          {
            prompt: 'Tokenizer and parser assertions pass; transformer and both output assertions fail. Which implementation stage is the first suspect?',
            rubric: 'The response must name transformer because its artifact is the first failed boundary.',
            answer: 'Inspect transformer first. Correct source AST input reaches it, but its target AST assertion is the earliest failure; later output failures are expected consequences.',
          },
          {
            prompt: 'Which test best detects a parser changing source field params to arguments before transformation?',
            choices: [
              'A deepStrictEqual assertion on parser(tokens) against the source AST schema',
              'Only a README spelling check',
              'A tokenizer assertion that contains no AST',
              'A test that codeGenerator rejects an unrelated node type',
            ],
            correct: 0,
            rubric: 'Choice A pins the boundary where the wrong field is first produced.',
          },
          {
            prompt: 'A new BooleanLiteral tokenizer/parser feature is added, but traverser has no BooleanLiteral switch case. Name the smallest test that exposes the missing vertical slice before an integrated compiler test.',
            rubric: 'The response must propose transformer or traverser test using a BooleanLiteral source AST and expecting traversal/target behavior.',
            answer: 'Call transformer on a source Program containing BooleanLiteral and assert the target AST. It will fail in traverser’s unknown-node switch, localizing the missing traversal/transform step.',
          },
          {
            prompt: 'Why retain compiler(input) assertion when every individual stage has its own assertion?',
            rubric: 'The response must explain that stage tests may pass individually with fixtures while composition wiring/order/export can still be wrong.',
            answer: 'The integrated assertion proves actual outputs are passed between exported stages in the right order. Stage fixtures cannot detect compiler accidentally skipping transformer or returning the wrong local variable.',
          },
          {
            prompt: 'A refactor intentionally changes target AST shape but preserves output. Which assertions should change, and which invariant should remain?',
            rubric: 'The response must update transformer/code-generator boundary fixtures intentionally while keep integrated source-to-output behavior unless scope says otherwise.',
            answer: 'Update expected target AST and the generator input fixture together, with tests documenting the new schema. The compiler’s exact source-to-target output should remain unchanged if the refactor is behavior-preserving.',
          },
          {
            prompt: 'A test says only “compiler works” and compares truthiness. Explain two defects it can miss.',
            rubric: 'The response must name exact artifact/content defects such as wrong punctuation, ordering, node fields, or stage localization.',
            answer: 'Any nonempty wrong output passes, including missing commas or reversed forms. It also gives no stage boundary, so malformed tokens or ASTs can hide until an unrelated later symptom.',
          },
        ],
        keyPrerequisites: ['tiny-statement-wrap'],
      },
    ],
  },
];

const prerequisiteEdges = nodes.slice(0, -1).map((node, index) => ({
  from: node.id,
  to: nodes[index + 1].id,
  kind: 'prerequisite',
  metadata: {
    label: `Solving ${nodes[index + 1].title.toLowerCase()} tasks requires the representation contract established by ${node.title.toLowerCase()}.`,
  },
}));

const edges = [
  ...prerequisiteEdges,
  {
    from: 'tiny-call-recursion',
    to: 'tiny-parser-cursor',
    kind: 'encompassing',
    weight: 0.6,
    metadata: { label: 'Balanced nested-call traces necessarily maintain the next-unconsumed parser cursor.' },
  },
  {
    from: 'tiny-context-link',
    to: 'tiny-tree-walk',
    kind: 'encompassing',
    weight: 0.55,
    metadata: { label: 'Context-routing traces reuse depth-first parent and child visitation order.' },
  },
  {
    from: 'tiny-code-output',
    to: 'tiny-artifact-pipeline',
    kind: 'encompassing',
    weight: 0.5,
    metadata: { label: 'Stage-local regression tasks reconstruct the complete artifact pipeline.' },
  },
  {
    from: 'tiny-lexical-cursor',
    to: 'tiny-parser-cursor',
    kind: 'association',
    metadata: { label: 'Both stages use a next-unconsumed cursor invariant over different input units.' },
  },
  {
    from: 'tiny-source-tree',
    to: 'tiny-target-tree',
    kind: 'association',
    metadata: { label: 'The two AST schemas preserve meaning while changing field ownership.' },
  },
  {
    from: 'tiny-lexical-failure',
    to: 'tiny-code-output',
    kind: 'association',
    metadata: { label: 'Boundary-specific failure messages and tests both localize the first broken stage.' },
  },
];

const sourceFiles = [
  'course-sources/the-super-tiny-compiler/README.md',
  'course-sources/the-super-tiny-compiler/the-super-tiny-compiler.js',
  'course-sources/the-super-tiny-compiler/test.js',
];

const sourceEntries = [
  ['README.md lines 3-41; the-super-tiny-compiler.js lines 78-115 and 1018-1053', 'The repository is a deliberately tiny end-to-end compiler model that translates Lisp-like prefix calls to C-like call text through four exported stages.', 'Bound the language scope and translate complete supported source programs.', 'tiny-owner-orientation', 'tiny-compiler-contract', 'direct'],
  ['the-super-tiny-compiler.js lines 103-180 and 183-220', 'Tokenizer, parser, transformer, and generator consume and produce distinct token, source-AST, target-AST, and string artifacts.', 'Localize a supplied defect to the producer of its first incorrect artifact.', 'tiny-artifact-pipeline', 'tiny-stage-contracts', 'direct'],
  ['the-super-tiny-compiler.js lines 369-394 and 396-537', 'The tokenizer emits typed value records while current denotes the next unconsumed source character.', 'Construct exact token records and preserve the cursor invariant.', 'tiny-lexical-cursor', 'tiny-token-record-contract', 'direct'],
  ['the-super-tiny-compiler.js lines 379-394 and 404-533', 'Every tokenizer branch must consume at least one character or terminate; run scanners stop at the first nonmatch.', 'Trace current and diagnose missing or double advancement.', 'tiny-lexical-cursor', 'tiny-cursor-invariant', 'synthesis'],
  ['the-super-tiny-compiler.js lines 396-443', 'Parentheses emit one token while whitespace is skipped; every fixed-width branch advances exactly once and continues.', 'Predict token and cursor effects for fixed characters and layout changes.', 'tiny-token-branches', 'tiny-fixed-token-branches', 'direct'],
  ['the-super-tiny-compiler.js lines 445-474 and 506-529', 'Number and name scanners accumulate maximal digit or letter runs and leave the first boundary character for the outer loop.', 'Trace run values and cursor boundaries across fresh inputs.', 'tiny-maximal-runs', 'tiny-maximal-run-scanning', 'direct'],
  ['the-super-tiny-compiler.js lines 476-504', 'The string scanner removes plain quote delimiters, has no escape syntax, and lacks an end-of-input guard for unterminated strings.', 'Predict quoted token values and repair the unbounded missing-quote loop.', 'tiny-string-boundary', 'tiny-string-scan-boundary', 'synthesis'],
  ['the-super-tiny-compiler.js lines 531-533', 'An unsupported source character throws at the tokenizer boundary before any complete token artifact reaches parsing.', 'Distinguish lexical rejection from syntactic token-sequence failure.', 'tiny-lexical-failure', 'tiny-unknown-character-rejection', 'direct'],
  ['the-super-tiny-compiler.js lines 127-180 and 675-697; test.js lines 25-45', 'The source AST uses Program.body, CallExpression.name/params, and literal value leaves to represent nested ownership.', 'Construct the exact source tree for a supplied program.', 'tiny-source-tree', 'tiny-source-ast-schema', 'direct'],
  ['the-super-tiny-compiler.js lines 554-672', 'Parser walk consumes exactly one complete node and leaves the shared token cursor on the caller next token.', 'Trace token consumption and diagnose cursor imbalance.', 'tiny-parser-cursor', 'tiny-parser-walk-contract', 'synthesis'],
  ['the-super-tiny-compiler.js lines 564-593', 'Number and string token branches increment once and return source AST literal leaves that preserve token values.', 'Produce exact literal nodes and cursor positions.', 'tiny-literal-walk', 'tiny-literal-node-construction', 'direct'],
  ['the-super-tiny-compiler.js lines 595-668', 'The call branch uses recursive walk calls and consumes exactly its own closing parenthesis after all params.', 'Trace nested call construction and delimiter ownership.', 'tiny-call-recursion', 'tiny-balanced-call-consumption', 'direct'],
  ['the-super-tiny-compiler.js lines 675-697', 'The Program loop appends sequential complete walk results and returns an empty body for empty tokens.', 'Determine body membership and order for zero, one, or several source forms.', 'tiny-program-root', 'tiny-program-body-construction', 'direct'],
  ['the-super-tiny-compiler.js lines 741-807', 'The traverser visits Program.body and CallExpression.params depth-first in stored order while passing immediate parent.', 'Derive exact visitation and parent pairs.', 'tiny-tree-walk', 'tiny-depth-first-order', 'direct'],
  ['the-super-tiny-compiler.js lines 711-739 and 757-801', 'Visitor enter hooks run before child traversal and exit hooks after the complete subtree; missing hooks are optional.', 'Derive enter/exit event order and distinguish visitor dispatch from node-schema dispatch.', 'tiny-visitor-hooks', 'tiny-hook-dispatch', 'direct'],
  ['the-super-tiny-compiler.js lines 816-855 and 902-939; test.js lines 47-76', 'The target AST replaces source call name/params with callee Identifier/arguments and adds ExpressionStatement at top level.', 'Map supplied source nodes to the exact target schema.', 'tiny-target-tree', 'tiny-target-schema', 'direct'],
  ['the-super-tiny-compiler.js lines 857-945', 'Temporary _context references route transformed children into target body or arguments arrays during source-tree traversal.', 'Trace destination arrays and identify aliasing or ordering defects.', 'tiny-context-link', 'tiny-context-routing', 'direct'],
  ['the-super-tiny-compiler.js lines 917-938', 'A target call is statement-wrapped only when its source parent is not CallExpression; nested calls remain expressions.', 'Decide wrapper placement and resulting semicolon behavior.', 'tiny-statement-wrap', 'tiny-top-level-wrapping', 'direct'],
  ['the-super-tiny-compiler.js lines 954-1009', 'The code generator recursively dispatches on target node types and owns exact target delimiters, separators, quotes, semicolons, and newlines.', 'Generate exact target text or localize a printing defect.', 'tiny-code-output', 'tiny-generator-dispatch', 'direct'],
  ['the-super-tiny-compiler.js lines 1018-1053; test.js lines 1-84; README.md lines 39-41', 'The compiler composes all four stages, and deep stage-local plus integrated assertions pin each artifact contract.', 'Choose the first failing assertion and design a vertical regression test.', 'tiny-code-output', 'tiny-stage-local-testing', 'direct'],
];

const result = writeCoursePackage({
  directory: 'the-super-tiny-compiler',
  fileStem: 'the-super-tiny-compiler',
  id: 'the-super-tiny-compiler',
  title: 'The Super Tiny Compiler: A Boundary-by-Boundary Tour',
  description: 'A from-scratch, novice-safe course that defines compiler terminology before use and builds an exact mental model of tokenization, recursive parsing, AST traversal, transformation, code generation, and stage-local debugging.',
  source: 'The Super Tiny Compiler at commit d8d40130459d1537f6117a927947cd46c83182b0; exact local source-file digests are recorded in the sol-u-v1 source map.',
  sourceFiles,
  nodes,
  edges,
  sourceMap: ({ sourceFingerprint }) => ({
    course_id: 'the-super-tiny-compiler',
    candidate_version: 'sol-u-v1',
    publication_status: 'comparison-only; noncanonical; requires an intentional learner-state reset or explicit migration before replacement',
    comparison_baseline: 'course-graphs/the-super-tiny-compiler/the-super-tiny-compiler-sol-u-v0.json',
    source_revision: {
      upstream_url: 'https://github.com/jamiebuilds/the-super-tiny-compiler',
      commit: 'd8d40130459d1537f6117a927947cd46c83182b0',
      local_path: 'course-sources/the-super-tiny-compiler',
      ...sourceFingerprint,
    },
    scope: [
      'README.md lines 3-41: purpose, deliberately simplified scope, reading entry, and test command.',
      'the-super-tiny-compiler.js lines 78-1053: source/target contract, definitions, tokenizer, parser, traverser, transformer, code generator, composition, and exports.',
      'test.js lines 1-84: canonical tokens, both ASTs, exact output, stage-local assertions, and integrated assertion.',
    ],
    target_learner: 'A JavaScript programmer who has never studied compiler construction and needs every compiler-specific term defined before tracing the repository.',
    available_modalities: ['plain-language definitions', 'small supplied source, token, AST, cursor, and output artifacts', 'collision-preflight SVG flows', 'written tracing and multiple-choice diagnosis'],
    tools_required: [],
    assumed_knowledge: [
      'Trace JavaScript functions, local variables, conditionals, while loops, switch statements, and return values.',
      'Read arrays, object literals, callbacks, recursion, regular-expression test, map, join, and thrown TypeError values.',
      'Read CommonJS require/module.exports and deepStrictEqual calls; no compiler terminology is assumed.',
    ],
    terminology_ledger: [
      { term: 'compiler; source language; target language; syntax', first_use_node_id: 'tiny-owner-orientation', knowledge_point_id: 'tiny-compiler-contract', disposition: 'defined-locally', definition_anchor: 'The first paragraph defines the complete translation contract before any stage names are required.' },
      { term: 'tokenizer; lexical analysis; token; parser; syntactic analysis; abstract syntax tree; transformer; code generator; artifact', first_use_node_id: 'tiny-artifact-pipeline', knowledge_point_id: 'tiny-stage-contracts', disposition: 'defined-locally', definition_anchor: 'Each stage and representation is defined in input/output order with a concrete debugging rule.' },
      { term: 'cursor; zero-based index; consumed', first_use_node_id: 'tiny-lexical-cursor', knowledge_point_id: 'tiny-cursor-invariant', disposition: 'defined-locally', definition_anchor: 'Defined as the index of the next unconsumed character and reinforced with progress cases.' },
      { term: 'maximal run', first_use_node_id: 'tiny-maximal-runs', knowledge_point_id: 'tiny-maximal-run-scanning', disposition: 'defined-locally', definition_anchor: 'Defined as the longest contiguous matching sequence from the scanner start.' },
      { term: 'delimiter', first_use_node_id: 'tiny-string-boundary', knowledge_point_id: 'tiny-string-scan-boundary', disposition: 'defined-locally', definition_anchor: 'Defined as the opening or closing boundary marker before quote-scanning tasks.' },
      { term: 'lexical rejection', first_use_node_id: 'tiny-lexical-failure', knowledge_point_id: 'tiny-unknown-character-rejection', disposition: 'defined-locally', definition_anchor: 'Defined by the unsupported-character boundary and contrasted with syntactic failure.' },
      { term: 'AST root; child; leaf', first_use_node_id: 'tiny-source-tree', knowledge_point_id: 'tiny-source-ast-schema', disposition: 'defined-locally', definition_anchor: 'The exposition defines tree ownership terms alongside the source schema.' },
      { term: 'recursive descent; delimiter ownership', first_use_node_id: 'tiny-call-recursion', knowledge_point_id: 'tiny-balanced-call-consumption', disposition: 'defined-locally', definition_anchor: 'The exposition defines recursive recognition and the exact closing-token responsibility.' },
      { term: 'traversal; depth-first; parent', first_use_node_id: 'tiny-tree-walk', knowledge_point_id: 'tiny-depth-first-order', disposition: 'defined-locally', definition_anchor: 'The traversal lesson defines order and immediate ownership before visitor terminology.' },
      { term: 'visitor; hook; enter; exit', first_use_node_id: 'tiny-visitor-hooks', knowledge_point_id: 'tiny-hook-dispatch', disposition: 'defined-locally', definition_anchor: 'The visitor object and both hook moments are defined before event-order problems.' },
      { term: 'statement; expression', first_use_node_id: 'tiny-statement-wrap', knowledge_point_id: 'tiny-top-level-wrapping', disposition: 'defined-locally', definition_anchor: 'The exposition contrasts complete top-level instructions with nestable value-producing forms.' },
      { term: 'assertion; regression', first_use_node_id: 'tiny-code-output', knowledge_point_id: 'tiny-stage-local-testing', disposition: 'defined-locally', definition_anchor: 'The testing exposition defines observed/expected comparison and previously working behavior before test-localization tasks.' },
      { term: 'JavaScript control flow and library operations listed in assumed_knowledge', first_use_node_id: 'learner-contract', knowledge_point_id: 'learner-contract', disposition: 'explicitly-assumed', definition_anchor: 'The assumed_knowledge list names programming constructs the course uses without reteaching.' },
    ],
    representation_ledger: nodes.map((node) => ({
      node_id: node.id,
      relationship: node.visual.title,
      representation: 'deterministic left-to-right SVG flow',
      placement: `canonical worked example for ${node.knowledgePoints.map((kp) => kp.id).join(', ')}`,
      overlap_control: 'fixed card geometry, wrapped-line limits, gutter-only connectors, and generation-time collision assertions',
    })),
    coverage_notes: [
      'This candidate was authored from the pinned upstream source rather than revised from the existing course; the baseline supplied only the target structural size for comparison.',
      'Compiler-specific vocabulary is never assumed: each term is defined locally or appears in an explicit prerequisite node before later tasks use it.',
      'Every problem is self-contained with the relevant stage contract, complete input artifact, and requested observable output or diagnosis.',
      'Limitations inferred from executable branches—unterminated strings, unvalidated call names, missing delimiters, source _context mutation, and unescaped target strings—are labeled synthesis where appropriate.',
      'No inter-course edge is declared because the supplied JavaScript background is explicit assumed knowledge rather than a task-level dependency on another loaded course.',
    ],
    entries: sourceEntries.map(([source_anchor, source_atom, learner_action, node_id, knowledge_point_id, source_role]) => ({
      source_anchor,
      source_atom,
      learner_action,
      disposition: 'teach',
      source_role,
      node_id,
      knowledge_point_id,
    })),
  }),
});

console.log(JSON.stringify(result, null, 2));
