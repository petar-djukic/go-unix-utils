---
id: srd025-unexpand
title: "cmd/unexpand: Convert Spaces to Tabs"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

macOS BSD unexpand converts only leading spaces, while GNU unexpand adds -a to convert
all runs of spaces in the line. Scripts that compact whitespace in structured files
depend on the GNU behavior. The Go implementation must match the Homebrew GNU reference
binary (gunexpand, installed by coreutils) byte-for-byte on all flag combinations,
verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Convert runs of spaces to tabs where alignment permits, matching GNU unexpand behavior.
- G2: By default, convert only leading whitespace (spaces and tabs at the start of each line).
- G3: Support -a to convert all occurrences of two or more spaces, not just leading whitespace.
- G4: Support -t to configure tab stop positions as a single interval or a list, matching the srd024-expand convention.

<!-- req: R1 -->
## R1 - Default behavior (leading whitespace only)

<!-- req: R1.1 -->
### R1.1

By default, unexpand must replace leading spaces (and mixed leading spaces and tabs) with tabs only when doing so advances to the same column position. Tabs are preferred over spaces when a run of spaces reaches a tab stop exactly.

<!-- req: R1.2 -->
### R1.2

Non-leading whitespace must be written unchanged in default mode. Characters after the first non-whitespace character on a line are not converted.

<!-- req: R1.3 -->
### R1.3

A run of spaces that does not exactly reach a tab stop must be kept as spaces; unexpand must not insert a tab that would overshoot the column.

<!-- req: R1.4 -->
### R1.4

Existing tab characters in leading whitespace count toward the column position as in expand; they do not prevent further tab substitution.

<!-- req: R2 -->
## R2 - Convert all whitespace (-a)

<!-- req: R2.1 -->
### R2.1

-a must convert all runs of spaces (not just leading) where replacement with tabs aligns to a tab stop. The rule is the same as R1.1 applied at every column position in the line, not only at the start.

<!-- req: R2.2 -->
### R2.2

A single space that does not reach a tab stop must be kept as a space even with -a.

<!-- req: R2.3 -->
### R2.3

The first non-space, non-tab character on the line does not stop the conversion; -a processes the entire line.

<!-- req: R3 -->
## R3 - Custom tab stops (-t)

<!-- req: R3.1 -->
### R3.1

-t N must set a uniform tab stop interval of N columns. -t LIST must set absolute tab stop positions. Behavior mirrors srd024-expand R2.1 and R2.2 for tab stop resolution.

<!-- req: R3.2 -->
### R3.2

When past the last explicit tab stop in a LIST, remaining spaces are kept as-is (no tab can be inserted beyond the last defined stop).

<!-- req: R3.3 -->
### R3.3

-t implies -a; when custom tab stops are given, all whitespace in the line is subject to conversion, not just leading whitespace.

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

- cmd/unexpand is not the exact inverse of expand for all inputs; the asymmetry (leading-only default, space-only conversion) is intentional and matches GNU behavior.
- cmd/unexpand does not implement Unicode grapheme width; each byte counts as one column under LC_ALL=C.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

printf '        text' | unexpand produces '\ttext' (leading 8 spaces become one tab), matching gunexpand.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC2 -->
### AC2

printf '        text' | unexpand -a produces '\ttext' (all-mode still converts leading spaces), matching gunexpand -a.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R3.3](#r33)

<!-- ac: AC3 -->
### AC3

printf 'a        b' | unexpand produces 'a        b' (non-leading spaces unchanged in default mode), matching gunexpand.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC4 -->
### AC4

printf 'a        b' | unexpand -a produces 'a\tb' (non-leading spaces converted with -a), matching gunexpand -a.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R3.3](#r33)

<!-- ac: AC5 -->
### AC5

Differential test against gunexpand passes for all required test cases.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC6 -->
### AC6

cmd/unexpand compiles with no warnings under golangci-lint.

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
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)
- [R4.4](#r44)
