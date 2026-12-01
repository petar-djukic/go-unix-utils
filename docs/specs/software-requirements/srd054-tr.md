---
id: srd054-tr
title: "cmd/tr: Translate or Delete Characters"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

tr is a character-level stream transform used for case conversion, character deletion,
and whitespace normalization in Unix pipelines. The macOS BSD tr differs from GNU tr
in character class support, octal escape handling, and squeeze behavior with complement
mode. The Go implementation must match the Homebrew GNU reference binary (gtr, installed
by coreutils) byte-for-byte on all flag combinations, verified by differential testing
via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Translate characters from SET1 to corresponding characters in SET2.
- G2: Delete characters in SET1 with -d, squeeze repeated characters with -s.
- G3: Support character classes, ranges, and escape sequences in SET specifications.
- G4: Verify functional parity against gtr via differential testing.

<!-- req: R1 -->
## R1 - Character translation

<!-- req: R1.1 -->
### R1.1

When two SETs are given without flags, must translate each character in SET1 to the corresponding character in SET2. If SET2 is shorter than SET1, the last character of SET2 is repeated to match SET1's length.

<!-- req: R1.2 -->
### R1.2

Must read from stdin and write translated output to stdout. tr does not accept file arguments.

<!-- req: R1.3 -->
### R1.3

SET specifications must support: individual characters, ranges (a-z), octal escapes (\NNN), backslash escapes (\n, \t, \\, \a, \b, \f, \r, \v), and repetition (CHAR*N, CHAR*).

<!-- req: R1.4 -->
### R1.4

SET specifications must support POSIX character classes: [:alnum:], [:alpha:], [:blank:], [:cntrl:], [:digit:], [:graph:], [:lower:], [:print:], [:punct:], [:space:], [:upper:], [:xdigit:].

<!-- req: R2 -->
## R2 - Delete and squeeze modes

<!-- req: R2.1 -->
### R2.1

-d or --delete must delete all characters in SET1 from the input. SET2 is not used with -d alone.

<!-- req: R2.2 -->
### R2.2

-s or --squeeze-repeats must replace each run of repeated characters listed in the last SET with a single occurrence of that character.

<!-- req: R2.3 -->
### R2.3

When -d and -s are used together, must delete characters in SET1 and squeeze characters in SET2.

<!-- req: R2.4 -->
### R2.4

-c or -C or --complement must complement SET1, operating on all characters not in SET1.

<!-- req: R3 -->
## R3 - Character class translation pairs

<!-- req: R3.1 -->
### R3.1

[:lower:] to [:upper:] must translate lowercase to uppercase. [:upper:] to [:lower:] must translate uppercase to lowercase.

<!-- req: R3.2 -->
### R3.2

When translating (not deleting), SET2 must not be empty. If SET2 is omitted, must print a usage error.

<!-- req: R3.3 -->
### R3.3

Equivalence classes [=CHAR=] must be supported in SET2 for specifying characters that sort identically.

<!-- req: R4 -->
## R4 - Exit codes and differential testing

<!-- req: R4.1 -->
### R4.1

Must exit 0 when translation or deletion completes successfully.

<!-- req: R4.2 -->
### R4.2

Must exit 1 on usage errors (missing SET, invalid class, conflicting flags).

<!-- req: R4.3 -->
### R4.3

Differential tests must compare stdout output and exit codes between the Go binary and the reference binary via pkg/testutils. Tests must cover: basic translation, -d delete, -s squeeze, -c complement, -ds combined, character ranges, POSIX classes, case conversion, octal escapes, and error cases.

<!-- field: non_goals -->
## Non-goals

- cmd/tr does not implement multibyte character support beyond single-byte encodings. All tests use LC_ALL=C.
- cmd/tr does not accept file arguments; it reads exclusively from stdin per the POSIX specification.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

echo 'hello' | go run ./cmd/tr 'a-z' 'A-Z' produces HELLO, matching gtr.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC2 -->
### AC2

echo 'hello' | go run ./cmd/tr -d 'l' produces heo, matching gtr.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.3](#r23)
- [R4.3](#r43)

<!-- ac: AC3 -->
### AC3

echo 'aabbcc' | go run ./cmd/tr -s 'a-c' produces abc, matching gtr.

<!-- field: traces -->
#### Traces

- [R2.2](#r22)
- [R2.3](#r23)
- [R4.3](#r43)

<!-- ac: AC4 -->
### AC4

echo 'hello world' | go run ./cmd/tr -c 'a-z\n' '*' replaces non-alpha characters with *, matching gtr.

<!-- field: traces -->
#### Traces

- [R2.4](#r24)
- [R4.3](#r43)

<!-- ac: AC5 -->
### AC5

echo 'hello 123' | go run ./cmd/tr -d '[:digit:]' produces 'hello ', matching gtr.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.3](#r23)
- [R4.3](#r43)

<!-- ac: AC6 -->
### AC6

Differential test against gtr passes for all flag combinations listed in R4.3.

<!-- field: traces -->
#### Traces

- [R4.3](#r43)

<!-- ac: AC7 -->
### AC7

cmd/tr compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R2.4](#r24)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)
