---
id: srd024-expand
title: "cmd/expand: Convert Tabs to Spaces"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

macOS BSD expand supports only a single tab stop interval, while GNU expand supports
arbitrary tab stop lists. Scripts that align columnar data with custom tab stops
depend on the GNU behavior. The Go implementation must match the Homebrew GNU reference
binary (gexpand, installed by coreutils) byte-for-byte on all flag combinations,
verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Replace tab characters in each input file with the appropriate number of spaces to reach the next tab stop, matching GNU expand behavior.
- G2: Support -t to configure tab stop positions as a single interval or a comma-separated list of absolute positions.
- G3: Pass non-tab characters through unchanged, preserving newlines and other bytes.

<!-- req: R1 -->
## R1 - Default tab expansion (tab stop every 8 columns)

<!-- req: R1.1 -->
### R1.1

By default, tab characters must be replaced by enough spaces to advance to the next multiple-of-8 column position. Column positions are 1-indexed; a tab at column 1 advances to column 9.

<!-- req: R1.2 -->
### R1.2

Multiple consecutive tabs must each advance to the next tab stop independently.

<!-- req: R1.3 -->
### R1.3

Non-tab characters must be written unchanged. Each non-tab byte (including multi-byte UTF-8 sequences under LC_ALL=C) counts as one column.

<!-- req: R1.4 -->
### R1.4

Newline characters reset the column position to 1 for the next line.

<!-- req: R2 -->
## R2 - Custom tab stops (-t)

<!-- req: R2.1 -->
### R2.1

-t N must set a uniform tab stop interval of N columns (equivalent to tab stops at N, 2N, 3N, ...). N must be a positive integer.

<!-- req: R2.2 -->
### R2.2

-t LIST must set tab stops at the absolute column positions given in LIST (comma-separated or space-separated positive integers in strictly increasing order). A tab at or past the last explicit tab stop is replaced by a single space.

<!-- req: R2.3 -->
### R2.3

The -t option replaces the default tab stop interval of 8. If -t is given multiple times, the last value takes effect.

<!-- req: R2.4 -->
### R2.4

When LIST contains a single value, it behaves identically to -t N (uniform interval).

<!-- req: R3 -->
## R3 - Exit codes and SIGPIPE

<!-- req: R3.1 -->
### R3.1

Must exit 0 when all inputs are processed successfully.

<!-- req: R3.2 -->
### R3.2

Must exit 1 when any input file cannot be opened, printing the error to stderr. Processing continues for remaining files.

<!-- req: R3.3 -->
### R3.3

Must exit 1 when a write error occurs on stdout.

<!-- req: R3.4 -->
### R3.4

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- req: R4 -->
## R4 - Differential testing

<!-- req: R4.1 -->
### R4.1

Differential tests must compare Go expand output against gexpand byte-for-byte via pkg/testutils.RunDiffTests.

<!-- req: R4.2 -->
### R4.2

Tests must cover: default tab expansion, -t N with a single interval, -t LIST with multiple tab stops, input with no tabs (passthrough), and multiple tabs in succession.

<!-- req: R4.3 -->
### R4.3

Tests must use LC_ALL=C to eliminate locale-dependent divergence.

<!-- field: non_goals -->
## Non-goals

- cmd/expand does not process backspace characters for column position adjustment (GNU expand does not adjust for backspaces either under LC_ALL=C).
- cmd/expand does not implement Unicode grapheme cluster width; each byte counts as one column under LC_ALL=C.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

printf 'a\tb' | expand produces 'a       b' (7 spaces, total 8 columns), matching gexpand.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC2 -->
### AC2

printf 'a\tb' | expand -t 4 produces 'a   b' (3 spaces), matching gexpand -t 4.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R2.4](#r24)
- [R4.2](#r42)

<!-- ac: AC3 -->
### AC3

printf 'a\tb\tc' | expand -t 1,5,9 expands each tab to the correct absolute position, matching gexpand -t 1,5,9.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R2.4](#r24)
- [R4.2](#r42)

<!-- ac: AC4 -->
### AC4

Input with no tabs passes through unchanged, matching gexpand.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC5 -->
### AC5

Differential test against gexpand passes for all required test cases.

<!-- field: traces -->
#### Traces

- [R4.1](#r41)

<!-- ac: AC6 -->
### AC6

cmd/expand compiles with no warnings under golangci-lint.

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
