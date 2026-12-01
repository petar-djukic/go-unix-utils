---
id: srd023-fold
title: "cmd/fold: Wrap Long Lines to a Specified Width"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

macOS BSD fold differs from GNU fold in multi-byte character handling and some edge cases
with the -s flag. Scripts that wrap long lines for terminal display or fixed-width output
rely on GNU fold. The Go implementation must match the Homebrew GNU reference binary
(gfold, installed by coreutils) byte-for-byte on all flag combinations and input types,
verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Wrap lines in each input file to a maximum width, inserting newlines at the specified column boundary, matching GNU fold behavior.
- G2: Support -w to set the maximum line width (default 80 columns).
- G3: Support -b to count bytes instead of columns when determining wrap points.
- G4: Support -s to break lines at word boundaries (last space at or before the wrap column) rather than hard column positions.

<!-- req: R1 -->
## R1 - Core line wrapping

<!-- req: R1.1 -->
### R1.1

Must read each file (or stdin when no arguments are given) and write each line wrapped to at most W characters (columns by default, bytes with -b). The default width is 80.

<!-- req: R1.2 -->
### R1.2

Lines shorter than or equal to the maximum width must be written unchanged (including the trailing newline).

<!-- req: R1.3 -->
### R1.3

Lines longer than the maximum width must be split by inserting a newline after exactly W columns (or bytes with -b). Wrapping is applied repeatedly until the remaining portion fits within the width.

<!-- req: R1.4 -->
### R1.4

The final segment of a wrapped line retains the original newline if the source line ended with one; a line without a trailing newline produces a final segment without one.

<!-- req: R2 -->
## R2 - Width and byte-mode flags (-w, -b)

<!-- req: R2.1 -->
### R2.1

-w N must set the maximum line width to N. N must be a positive integer. If N is 0 or negative, fold must exit with an error message to stderr and exit code 1.

<!-- req: R2.2 -->
### R2.2

By default, width is measured in display columns. Tab characters count as the number of columns needed to reach the next tab stop (tab stops every 8 columns). Other control characters count as one column.

<!-- req: R2.3 -->
### R2.3

-b must measure width in bytes rather than columns. Each byte counts as 1 regardless of whether it is a tab or multi-byte character. This disables tab-stop expansion for width measurement.

<!-- req: R3 -->
## R3 - Space-break mode (-s)

<!-- req: R3.1 -->
### R3.1

-s must break lines at the last space character at or before the wrap column, rather than at an exact column position.

<!-- req: R3.2 -->
### R3.2

If no space character appears within the first W columns of a segment, -s must fall back to breaking at exactly W columns (same behavior as without -s).

<!-- req: R3.3 -->
### R3.3

The space character at the break point is written as the last character of the current output line before the inserted newline. The next line starts with the character immediately following the space.

<!-- req: R3.4 -->
### R3.4

-s is compatible with -b; space detection uses byte positions when -b is active.

<!-- req: R4 -->
## R4 - Exit codes and SIGPIPE

<!-- req: R4.1 -->
### R4.1

Must exit 0 when all inputs are processed successfully.

<!-- req: R4.2 -->
### R4.2

Must exit 1 when any input file cannot be opened, printing the error to stderr. Processing continues for remaining files.

<!-- req: R4.3 -->
### R4.3

Must exit 1 when a write error occurs on stdout.

<!-- req: R4.4 -->
### R4.4

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- field: non_goals -->
## Non-goals

- cmd/fold does not implement Unicode grapheme cluster width calculation; it treats each non-tab byte as one column, matching the GNU reference binary behavior under LC_ALL=C.
- cmd/fold does not implement --help or --version beyond the standard behavior.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

printf 'abcdefghij' | fold -w 4 produces 'abcd\nefgh\nij' with no trailing newline, matching gfold -w 4.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)

<!-- ac: AC2 -->
### AC2

printf 'hello world foo bar' | fold -w 11 -s produces 'hello world\nfoo bar' without splitting words, matching gfold -w 11 -s.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.4](#r34)

<!-- ac: AC3 -->
### AC3

A line of exactly 80 characters passes through unchanged, matching gfold default.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC4 -->
### AC4

printf 'a\tb' | fold -w 9 wraps at the correct column accounting for tab stops, matching gfold -w 9.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)

<!-- ac: AC5 -->
### AC5

Differential test against gfold passes for all required test cases.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC6 -->
### AC6

cmd/fold compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)
- [R3.4](#r34)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)
- [R4.4](#r44)
