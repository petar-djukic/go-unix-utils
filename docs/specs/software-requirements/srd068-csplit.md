---
id: srd068-csplit
title: "cmd/csplit: Split a File into Context-Determined Pieces"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

Shell scripts and data pipelines use csplit to split files at context-determined boundaries
defined by regular expressions or line numbers rather than fixed sizes. The macOS BSD csplit
differs from GNU csplit in regex syntax, repeat counts, and suffix options. The Go
implementation must match the Homebrew GNU reference binary (gcsplit, installed by
coreutils) in output and exit codes for all supported pattern combinations, verified by
differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Split a file at lines matching regular expressions or at specified line numbers.
- G2: Support repeat counts for patterns and elision of empty output files.
- G3: Support configurable output prefix and suffix options.
- G4: Verify functional parity against gcsplit via differential testing.

<!-- req: R1 -->
## R1 - Pattern-based splitting

<!-- req: R1.1 -->
### R1.1

Must accept one or more PATTERN arguments. Each pattern is applied in order to split the input at the matching boundary.

<!-- req: R1.2 -->
### R1.2

/REGEXP/ must split at the next line matching REGEXP. The matching line becomes the first line of the next piece.

<!-- req: R1.3 -->
### R1.3

%REGEXP% must skip to the next line matching REGEXP without creating an output file for the skipped content.

<!-- req: R1.4 -->
### R1.4

INTEGER must split at the given line number. The specified line becomes the first line of the next piece.

<!-- req: R2 -->
## R2 - Repeat counts and offset

<!-- req: R2.1 -->
### R2.1

{N} appended to a pattern must repeat that pattern N additional times (total N+1 applications).

<!-- req: R2.2 -->
### R2.2

{*} appended to a pattern must repeat that pattern as many times as possible until end of input.

<!-- req: R2.3 -->
### R2.3

/REGEXP/+N and /REGEXP/-N must split N lines after or before the matching line, respectively.

<!-- req: R2.4 -->
### R2.4

When a pattern does not match, must print an error to stderr. With --suppress-matched this is not an error if at least one split occurred.

<!-- req: R3 -->
## R3 - Output control and prefix options

<!-- req: R3.1 -->
### R3.1

Must write output files named xx00, xx01, xx02, etc. by default.

<!-- req: R3.2 -->
### R3.2

-f PREFIX or --prefix=PREFIX must use PREFIX instead of 'xx' for output filenames.

<!-- req: R3.3 -->
### R3.3

-n DIGITS or --digits=DIGITS must use DIGITS-wide numeric suffixes (default 2).

<!-- req: R3.4 -->
### R3.4

-z or --elide-empty-files must suppress creation of empty output files.

<!-- req: R4 -->
## R4 - Exit codes and differential testing

<!-- req: R4.1 -->
### R4.1

Must exit 0 when the input is split successfully.

<!-- req: R4.2 -->
### R4.2

Must exit 1 when a pattern fails to match (unless suppressed) or an invalid option is given.

<!-- req: R4.3 -->
### R4.3

Differential tests must compare output file contents and exit codes between the Go binary and the reference binary via pkg/testutils.

<!-- req: R4.4 -->
### R4.4

Tests must cover: regex split, line number split, skip patterns (%), repeat counts ({N} and {*}), offset (+N/-N), -f custom prefix, -n digit width, -z elide empty, stdin input, and error cases (no match, invalid regex).

<!-- field: non_goals -->
## Non-goals

- cmd/csplit does not implement --suppress-matched beyond the basic behavior.
- cmd/csplit does not implement --keep-files on error (files are removed on error by default per GNU behavior).

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

printf 'a\nb\nc\nd\n' | go run ./cmd/csplit - /c/ produces xx00 (a,b) and xx01 (c,d), matching gcsplit.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R3.1](#r31)

<!-- ac: AC2 -->
### AC2

seq 1 10 | go run ./cmd/csplit - 4 7 produces xx00 (1-3), xx01 (4-6), xx02 (7-10), matching gcsplit.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)
- [R4.1](#r41)

<!-- ac: AC3 -->
### AC3

go run ./cmd/csplit -f chunk -n 3 testfile '/pattern/' '{*}' produces chunk000, chunk001, etc., matching gcsplit.

<!-- field: traces -->
#### Traces

- [R2.2](#r22)
- [R3.2](#r32)
- [R3.3](#r33)

<!-- ac: AC4 -->
### AC4

go run ./cmd/csplit testfile '/nomatch/' exits 1 with error on stderr, matching gcsplit.

<!-- field: traces -->
#### Traces

- [R2.4](#r24)
- [R4.2](#r42)

<!-- ac: AC5 -->
### AC5

Differential test against gcsplit passes for all pattern combinations listed in R4.4.

<!-- field: traces -->
#### Traces

- [R4.3](#r43)
- [R4.4](#r44)

<!-- ac: AC6 -->
### AC6

cmd/csplit compiles with no warnings under golangci-lint.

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
- [R3.4](#r34)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)
- [R4.4](#r44)
