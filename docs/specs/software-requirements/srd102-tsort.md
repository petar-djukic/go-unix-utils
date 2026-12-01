---
id: srd102-tsort
title: "cmd/tsort: Topological Sort"
---

<!-- field: problem -->
## Problem

macOS ships tsort but the GNU version has consistent error formatting. The Go
implementation must match the Homebrew GNU reference binary (gtsort, installed by
coreutils) byte-for-byte, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Perform a topological sort on a set of partial orderings.
- G2: Detect and report cycles.
- G3: Verify functional parity against gtsort via differential testing.

<!-- req: R1 -->
## R1 - Topological sorting

<!-- req: R1.1 -->
### R1.1

Must read pairs of strings from stdin (or FILE argument), where each pair "A B" means A must come before B, and produce a topological ordering on stdout, one item per line.

<!-- req: R1.2 -->
### R1.2

When a cycle is detected, must print a cycle diagnostic to stderr and continue sorting the remaining items. Must exit 1 when any cycle is found.

<!-- req: R1.3 -->
### R1.3

Must exit 1 when the input has an odd number of tokens (incomplete pair).

<!-- req: R1.4 -->
### R1.4

Must read from FILE when given as argument, or stdin when no argument or "-" is given.

<!-- req: R2 -->
## R2 - Exit codes and SIGPIPE

<!-- req: R2.1 -->
### R2.1

Must exit 0 when sorting completes with no cycles.

<!-- req: R2.2 -->
### R2.2

Must exit 1 when any cycle is detected or input is malformed.

<!-- req: R2.3 -->
### R2.3

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- field: non_goals -->
## Non-goals

- cmd/tsort does not implement graphical cycle visualization.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

echo 'a b b c' | tsort produces a, b, c in order, matching gtsort.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.4](#r14)

<!-- ac: AC2 -->
### AC2

tsort detects a cycle and exits 1, matching gtsort.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- ac: AC3 -->
### AC3

Differential test against gtsort passes.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)

<!-- ac: AC4 -->
### AC4

cmd/tsort compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)

<!-- field: external_contracts | form: "tree" -->
## External contracts

- imports:
  1. github.com/petar-djukic/go-unix-utils/pkg/sys
