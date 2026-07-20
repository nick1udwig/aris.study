'use strict';

const { mc, written, prerequisite, source } = require('./helpers');

module.exports = [
  {
    id: 'llvm-kaleidoscope-value-model',
    title: 'Kaleidoscope Value Model',
    summary: 'Interpret basic Kaleidoscope source under its uniform expression-valued double contract.',
    knowledgePointTitle: 'Uniform double expressions',
    exposition: 'Basic Kaleidoscope is a procedural expression language whose only data type is a 64-bit floating-point value. Parameters and results therefore need no written type declarations. A `def` supplies a function prototype followed by one body expression; an `extern` supplies only a callable interface, including interfaces to host functions. Calls and nested arithmetic expressions also produce doubles. This uniform model is a deliberate tutorial simplification, not a claim that LLVM itself has only one type.',
    examples: [
      'In `def square(x) x*x;`, the parameter `x`, both multiplication operands, and the body result are doubles. No `double` annotation or `return` keyword appears because the body expression itself supplies the function result.',
      'The declaration `extern atan2(y x);` introduces a two-double-argument function returning a double. The later expression `atan2(1.0, 2.0)` can call a host implementation through that interface without adding Kaleidoscope type syntax.',
    ],
    prerequisites: [],
    tags: ['llvm', 'kaleidoscope', 'language-design'],
    sources: [
      source(
        'LangImpl01.rst lines 8-55, The Kaleidoscope Language',
        'Kaleidoscope uses one implicit double type, expression-valued function bodies, definitions, extern declarations, calls, recursion, and host-library interoperability.',
        'Interpret or construct a basic Kaleidoscope function interface without importing type or statement rules from another language.',
      ),
    ],
    problems: [
      mc(
        'classify',
        'A frontend developer lowers `def keep(x) x;` with parameter `x` as an `i32` because the only observed call is `keep(7)`. Which review comment matches the declared Kaleidoscope value model?',
        [
          ['A', 'Keep `i32`; an integer-looking call permanently determines the parameter type.'],
          ['B', 'Use a double parameter and double result; every Kaleidoscope value is implicitly double regardless of literal spelling.'],
          ['C', 'Reject the function because `x` lacks an explicit type annotation.'],
          ['D', 'Infer a distinct type for each call and clone the function at runtime.'],
        ],
        'B',
        'B applies the tutorial language contract. The other choices import integer inference, mandatory annotations, or polymorphic specialization that Kaleidoscope does not define.',
      ),
      written(
        'construct',
        'Write a Kaleidoscope external declaration for a host function named `mix` with three parameters named `red`, `green`, and `blue`, followed by a call using values 0.2, 0.4, and 0.6.',
        'The declaration must use `extern mix(red green blue);` with three untyped names, and the call must pass the three supplied values in order. Harmless whitespace and an optional final semicolon are acceptable.',
        'extern mix(red green blue);\nmix(0.2, 0.4, 0.6);',
      ),
      written(
        'transfer',
        'A teammate proposes the body `def midpoint(a b) return (a+b)/2;`. Rewrite it for the basic Kaleidoscope contract and explain the one removed construct.',
        'The response must give an expression body such as `def midpoint(a b) (a+b)/2;` and explain that the body expression is the return value, so a statement-level `return` keyword is not part of this syntax.',
        'Use `def midpoint(a b) (a+b)/2;`. The function body is already a value-producing expression, so `return` would be an unsupported statement borrowed from another language.',
      ),
      written(
        'boundary',
        'Two declarations are proposed: `extern wave(x);` and `extern wave(x y);`. May both simultaneously describe one Kaleidoscope function named `wave` under this tutorial model? State the decisive interface property.',
        'The answer must say no: a prototype fixes the function name and argument count, and the tutorial does not define overloading by arity. It may note that all argument and result types are already fixed as double.',
        'No. With all types fixed to double, the prototype still fixes one name to one arity; the two declarations disagree about whether `wave` accepts one or two arguments.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-token-contract',
    title: 'Lexer Token Contract',
    summary: 'Translate source characters into token codes plus the metadata consumed by the parser.',
    knowledgePointTitle: 'Token code metadata',
    exposition: 'The lexer returns negative enum codes for recognized multi-character classes such as end-of-file, `def`, `extern`, identifiers, and numbers. A punctuation or operator character that has no dedicated token is returned as its ASCII character value. Token-specific payload travels out of band: `IdentifierStr` stores the current identifier spelling and `NumVal` stores the converted numeric value. This simple global metadata design is pedagogical and makes each return value meaningful only together with the corresponding payload state.',
    examples: [
      'For source `def area`, the lexer returns `tok_def` for the keyword and then `tok_identifier` while setting `IdentifierStr` to `area`. The parser must read the payload before a later token overwrites it.',
      'For source `2.5+z`, the lexer returns `tok_number` with `NumVal = 2.5`, then the ASCII code for `+`, then `tok_identifier` with `IdentifierStr = "z"`.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-value-model', 'Recognizing tokens for definitions, externs, identifiers, and numeric expressions requires first recognizing those constructs in the source language.'),
    ],
    tags: ['llvm', 'lexer', 'tokens'],
    sources: [
      source(
        'LangImpl01.rst lines 57-98, The Lexer token definitions',
        'A Kaleidoscope token consists of a returned token code and, for identifiers or numbers, associated metadata stored in `IdentifierStr` or `NumVal`; unmatched punctuation uses its ASCII code.',
        'Derive the token code and payload produced for a fresh source fragment.',
      ),
    ],
    problems: [
      mc(
        'classify',
        'The next unconsumed source character is `*`, and `*` has no dedicated enum member. What should the Chapter 1 lexer return?',
        [
          ['A', '`tok_identifier` with `IdentifierStr = "*"`'],
          ['B', '`tok_number` with `NumVal = 0`'],
          ['C', 'The ASCII value of `*`'],
          ['D', '`tok_eof` because the character is unknown'],
        ],
        'C',
        'C follows the fallback token contract: unknown single characters are still usable punctuation/operator tokens and are returned by character value.',
      ),
      written(
        'trace',
        'A token-trace panel receives `extern radius`. Record the token codes and payload updates in order; do not include whitespace as a token.',
        'The response must give `tok_extern`, followed by `tok_identifier` with `IdentifierStr` equal to `radius`. It must not attach identifier metadata to the keyword token or emit a whitespace token.',
        '`tok_extern`; then `tok_identifier` with `IdentifierStr = "radius"`.',
      ),
      written(
        'diagnose',
        'A parser saves only the integer returned by `gettok()` for the fragment `alpha beta`, then tries to recover both names after lexing has finished. Explain why the saved data is insufficient and give a minimal repair.',
        'The answer must identify that both returns are the same `tok_identifier` code while `IdentifierStr` is overwritten for each token. The repair must copy each payload when its token is received or use a token object that contains code and payload.',
        'Both saved codes say only “identifier”; after the second token, the global payload contains `beta`. Copy `IdentifierStr` into parser-owned storage at each read, or return a token record carrying its spelling.',
      ),
      written(
        'boundary',
        'For the two-character source `42`, should this lexer return two ASCII digit tokens or one recognized token? Give the returned code and payload.',
        'The response must identify one `tok_number` token and numeric payload `NumVal = 42`; digits are consumed by the numeric recognizer rather than reaching the single-character fallback.',
        'It returns one `tok_number` and sets `NumVal` to 42. The number scanner consumes the whole digit run before fallback handling is considered.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-identifier-lexing',
    title: 'Identifier Lexing',
    summary: 'Scan maximal identifier spellings and distinguish reserved words after capture.',
    knowledgePointTitle: 'Identifier keyword recognition',
    exposition: 'An identifier starts with an alphabetic character and continues through alphanumeric characters. The lexer first captures the full spelling in `IdentifierStr`, leaving the first non-alphanumeric character in `LastChar`. It then compares the spelling with reserved words such as `def` and `extern`; only an exact match becomes a keyword token. Prefixes and longer names remain ordinary identifiers.',
    examples: [
      'Scanning `def2(` captures the maximal spelling `def2`, leaves `(` pending, and returns `tok_identifier`; the exact keyword is `def`, not every name that begins with those letters.',
      'Scanning `extern ` captures `extern`, leaves the separating space pending, and returns `tok_extern`. No separate identifier token is emitted for that same character run.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-token-contract', 'Identifier scanning must produce the token code and `IdentifierStr` payload defined by the lexer contract.'),
    ],
    tags: ['llvm', 'lexer', 'identifiers'],
    sources: [
      source(
        'LangImpl01.rst lines 95-135, `gettok` state and identifier branch',
        'The lexer preserves one unprocessed character in `LastChar`, scans `[a-zA-Z][a-zA-Z0-9]*`, stores the spelling, and recognizes keywords by exact spelling.',
        'Trace an identifier run through cursor state and choose the resulting identifier or keyword token.',
      ),
    ],
    problems: [
      mc(
        'classify',
        'Which result is correct after scanning `externally,`?',
        [
          ['A', '`tok_extern`, with `ally` left for a second token'],
          ['B', '`tok_identifier` with `IdentifierStr = "externally"`, with `,` left pending'],
          ['C', '`tok_identifier` with `IdentifierStr = "extern"`, with `a` left pending'],
          ['D', 'The ASCII value of `e`, because names need a declaration first'],
        ],
        'B',
        'B consumes the maximal alphanumeric run and performs an exact keyword comparison. The comma is the first character outside that run.',
      ),
      written(
        'trace',
        'Trace the identifier branch for `a9+4`. Give `IdentifierStr`, the returned token, and the value retained in `LastChar` when the branch returns.',
        'The response must give spelling `a9`, token `tok_identifier`, and pending character `+`. It must not consume `+` into the name or lose it.',
        '`IdentifierStr` becomes `a9`, the branch returns `tok_identifier`, and `LastChar` remains `+` for the next call.',
      ),
      written(
        'construct',
        'Give one shortest identifier that begins with the letters `def` but is not tokenized as `tok_def`, then state its token and payload.',
        'Any valid four-character or longer alphanumeric identifier beginning with `def` is acceptable, such as `def0` or `defx`. The response must return `tok_identifier` with the exact spelling.',
        '`defx` is scanned as `tok_identifier` with `IdentifierStr = "defx"` because only the exact three-character spelling `def` is reserved.',
      ),
      written(
        'boundary',
        'Under the Chapter 1 rule, tokenize the fragment `_x`. Explain which character prevents `_x` from being one identifier.',
        'The answer must say `_` is not alphabetic and therefore enters the single-character fallback; `x` is then a separate identifier. It must not apply a C++ identifier rule that permits underscore.',
        'The lexer first returns the ASCII value of `_`. On the next call it returns `tok_identifier` with `IdentifierStr = "x"`; underscore cannot start this tutorial grammar\'s identifier.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-number-lexing',
    title: 'Numeric Literal Lexing',
    summary: 'Trace the permissive numeric scanner and identify malformed spellings it fails to reject.',
    knowledgePointTitle: 'Permissive decimal scanning',
    exposition: 'The numeric branch starts on a digit or period, consumes a maximal run matching `[0-9.]+`, and passes the captured string to `strtod`; it returns `tok_number` with the converted value in `NumVal`. The branch deliberately lacks full validation. Because it accepts any number of periods while scanning and ignores how much `strtod` consumed, a spelling such as `1.23.45` is tokenized as one number but converted only from its valid prefix.',
    examples: [
      'For `0.75)`, the scanner captures `0.75`, leaves `)` in `LastChar`, converts the spelling to 0.75, and returns `tok_number`.',
      'For `2..8+1`, the scanner captures `2..8`; `strtod` converts the valid prefix `2` while the lexer still reports one `tok_number`. This is an error-checking defect rather than a defined multi-period number format.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-token-contract', 'Numeric scanning must populate the `tok_number` code and `NumVal` payload consumed by the parser.'),
    ],
    tags: ['llvm', 'lexer', 'numbers'],
    sources: [
      source(
        'LangImpl01.rst lines 137-155, numeric literal branch',
        'The lexer consumes `[0-9.]+`, converts with `strtod`, and therefore accepts malformed multi-period runs without sufficient error checking.',
        'Predict both token boundaries and conversion behavior for ordinary or malformed numeric spellings.',
      ),
    ],
    problems: [
      mc(
        'diagnose',
        'The input begins `3.1.4*x`. Which observation best describes the unmodified tutorial lexer?',
        [
          ['A', 'It emits `3.1`, `.4`, `*`, and `x` as four valid tokens.'],
          ['B', 'It rejects the second period before calling `strtod`.'],
          ['C', 'It captures `3.1.4` as one numeric run, reports `tok_number`, and may retain only the valid `3.1` prefix as `NumVal`.'],
          ['D', 'It treats the entire fragment as an identifier because it contains `x`.'],
        ],
        'C',
        'C distinguishes the permissive scan boundary from `strtod` conversion. The code neither validates the full spelling nor splits at the second period.',
      ),
      written(
        'trace',
        'Trace the numeric branch for `.625,`. Report the captured string, returned token, payload value, and pending character.',
        'The response must capture `.625`, return `tok_number`, set `NumVal` to 0.625, and leave comma pending. Equivalent decimal notation for the value is acceptable.',
        'The scanner captures `.625`, sets `NumVal = 0.625`, returns `tok_number`, and leaves `,` in `LastChar`.',
      ),
      written(
        'repair',
        'Specify a validation check that would make the lexer reject `8.0.1` rather than silently accept a prefix. State what information from conversion must be inspected.',
        'The response must require checking that conversion consumed the entire captured spelling, for example by using `strtod` with an end pointer and rejecting when that pointer is not at the string end. A separate one-period lexical check is also acceptable if it rejects the case before conversion.',
        'Call `strtod` with an end pointer and accept the token only when the end pointer reaches the captured string terminator. For `8.0.1`, it stops before the second period, so the lexer should report a malformed literal.',
      ),
      written(
        'boundary',
        'Under this exact scanner, compare `.` with `.0`. For each fragment, state whether the numeric branch runs and whether the spelling itself supplies a valid numeric value.',
        'The answer must say both start the numeric branch because a period is accepted. `.0` is a valid decimal spelling yielding 0.0; `.` has no numeric digits and exposes the missing validation even though the branch still returns a number token in the tutorial implementation.',
        'Both enter the number branch. `.0` converts to 0.0, while `.` is not a meaningful numeric literal; reporting it as `tok_number` is another consequence of failing to verify `strtod` consumption.',
      ),
    ],
  },
  {
    id: 'llvm-kaleidoscope-comment-fallback-lexing',
    title: 'Lexer Terminal Cases',
    summary: 'Handle comments, end-of-file, and unmatched characters without losing the next source token.',
    knowledgePointTitle: 'Comment fallback termination',
    exposition: 'When `LastChar` is `#`, the lexer consumes through a line ending or end-of-file. If a line ending was found, it recursively asks for the next real token; a comment therefore produces no token. If end-of-file is pending, `tok_eof` is returned without trying to consume beyond it. Any other unmatched character is saved as `ThisChar`, one new character is read into `LastChar`, and the saved ASCII value is returned. These branches preserve the one-character lookahead invariant.',
    examples: [
      'For `# note\n+`, comment scanning stops on the newline, the recursive call skips that whitespace, and the next observable token is the ASCII value of `+`.',
      'For source ending with `# final note`, the loop reaches `EOF`; the comment branch does not recurse, and the following EOF check returns `tok_eof` while retaining the terminal condition.',
    ],
    prerequisites: [
      prerequisite('llvm-kaleidoscope-token-contract', 'Terminal branches must still obey the returned-code and pending-character contract established for every lexer token.'),
    ],
    tags: ['llvm', 'lexer', 'comments', 'eof'],
    sources: [
      source(
        'LangImpl01.rst lines 157-191, comments and terminal fallback',
        'Comments disappear through end-of-line skipping, EOF maps to `tok_eof` without being eaten, and an unmatched character is returned while the following character becomes lookahead.',
        'Trace comment, EOF, or fallback input while preserving the next unprocessed character.',
      ),
    ],
    problems: [
      mc(
        'trace',
        'The remaining input is `# why\n)`. What is the first token visible to the parser after it calls `gettok()`?',
        [
          ['A', 'A dedicated comment token'],
          ['B', 'The ASCII value of `#`'],
          ['C', 'A newline token'],
          ['D', 'The ASCII value of `)`'],
        ],
        'D',
        'D follows both skips: the comment branch consumes to newline and recursively resumes, while ordinary whitespace handling consumes the newline.',
      ),
      written(
        'state',
        'For the unmatched fragment `@x`, report the first returned token and the value left in `LastChar`; then report the next token and identifier payload.',
        'The response must first return ASCII `@` with `x` pending, then return `tok_identifier` with `IdentifierStr = "x"`. It must not discard or combine the two characters.',
        'The first call returns the ASCII value of `@` and leaves `LastChar = \'x\'`. The second returns `tok_identifier` with `IdentifierStr = "x"`.',
      ),
      written(
        'diagnose',
        'A modified comment branch always executes `return gettok();`, even when its scan stopped at `EOF`. Explain the unnecessary risk and give the tutorial branch condition.',
        'The answer must say recursion is useful only when a non-EOF terminator remains; at EOF the function should fall through to the explicit EOF check. It must give the condition `if (LastChar != EOF) return gettok();` or an equivalent control flow.',
        'At EOF there is no later token to discover, so recursive calls only add avoidable stack growth or obscure termination. Recurse only when `LastChar != EOF`; otherwise let the EOF branch return `tok_eof`.',
      ),
      written(
        'boundary',
        'Compare source `#c\rdef f(x) x` with `#c` followed immediately by EOF. State the first observable token in each case and why they differ.',
        'The response must say the carriage-return case resumes after whitespace and returns `tok_def`, while the EOF case returns `tok_eof`. The comment itself must produce no token in either case.',
        'After `#c\r`, scanning resumes past the carriage return and the first visible token is `tok_def`. When `#c` reaches EOF, there is no next line, so the first visible result is `tok_eof`.',
      ),
    ],
  },
];
