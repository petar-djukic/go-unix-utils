---
id: srd111-ptx
title: "cmd/ptx: Produce a Permuted Index"
---

<!-- field: problem -->
## Problem

macOS does not ship ptx. GNU ptx produces a permuted (keyword-in-context) index of
text input. The Go implementation must match the Homebrew GNU reference binary (gptx,
installed by coreutils) byte-for-byte, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Produce a permuted (KWIC) index from text input.
- G2: Support output width, gap size, and reference control.
- G3: Verify functional parity against gptx via differential testing.

<!-- req: R1 -->
## R1 - KWIC index generation

<!-- req: R1.1 -->
### R1.1

Must read input lines and produce a permuted index where each significant word appears as a keyword in context, with the surrounding text shown on either side.

<!-- req: R2 -->
## R2 - Index options

<!-- req: R2.1 -->
### R2.1

-w N or --width=N must set the output line width (default 72). -g N or --gap-size=N must set the minimum gap between columns (default 3).

<!-- req: R2.2 -->
### R2.2

-f or --ignore-case must fold lowercase to uppercase for sorting purposes.

<!-- req: R2.3 -->
### R2.3

Must read from FILE or stdin when no file or "-" is given.

<!-- req: R3 -->
## R3 - Word regexp

<!-- req: R3.1 -->
### R3.1

-W REGEXP or --word-regexp=REGEXP must use REGEXP to define what constitutes a word.

<!-- req: R4 -->
## R4 - Reference control

<!-- req: R4.1 -->
### R4.1

-A or --auto-reference must produce automatically generated references based on file name and line number.

<!-- req: R4.2 -->
### R4.2

-r or --references must treat the first field of each line as a reference and exclude it from the index.

<!-- req: R5 -->
## R5 - Exit codes and SIGPIPE

<!-- req: R5.1 -->
### R5.1

Must exit 0 on success. Must exit 1 on any error.

<!-- req: R5.2 -->
### R5.2

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- field: non_goals -->
## Non-goals

- cmd/ptx does not implement TeX/roff output format in this release.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

ptx on a text file produces a permuted index, matching gptx.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R2.3](#r23)

<!-- ac: AC2 -->
### AC2

ptx -f folds case for sorting, matching gptx -f.

<!-- field: traces -->
#### Traces

- [R2.2](#r22)

<!-- ac: AC3 -->
### AC3

Differential test against gptx passes.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- ac: AC4 -->
### AC4

cmd/ptx compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R3.1](#r31)
- [R4.1](#r41)
- [R4.2](#r42)
- [R5.1](#r51)
- [R5.2](#r52)

<!-- field: external_contracts | form: "tree" -->
## External contracts

- imports:
  1. github.com/petar-djukic/go-unix-utils/pkg/sys
