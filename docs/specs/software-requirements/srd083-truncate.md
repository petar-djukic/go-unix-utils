---
id: srd083-truncate
title: "cmd/truncate: Shrink or Extend File Size"
---

<!-- field: problem -->
## Problem

macOS ships a BSD truncate that differs from GNU truncate in flag syntax and relative
size adjustment support. The Go implementation must match the Homebrew GNU reference
binary (gtruncate, installed by coreutils) byte-for-byte on all flag combinations,
verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Set or adjust the size of files.
- G2: Support absolute and relative size specifications with unit suffixes.
- G3: Support reference file sizing.
- G4: Verify functional parity against gtruncate via differential testing.

<!-- req: R1 -->
## R1 - Size specification

<!-- req: R1.1 -->
### R1.1

-s SIZE or --size=SIZE must set each FILE's size to SIZE bytes. SIZE may include unit suffixes (K, M, G, T, P, E, Z, Y for powers of 1024; KB, MB, GB for powers of 1000).

<!-- req: R1.2 -->
### R1.2

SIZE may be prefixed with + or - for relative adjustment (grow or shrink), < to set at most SIZE, > to set at least SIZE, / to round down to multiple, % to round up to multiple.

<!-- req: R1.3 -->
### R1.3

Must process multiple FILE arguments, applying the same size operation to each.

<!-- req: R1.4 -->
### R1.4

-c or --no-create must not create files that do not exist. Without -c, missing files are created.

<!-- req: R2 -->
## R2 - Reference file

<!-- req: R2.1 -->
### R2.1

-r RFILE or --reference=RFILE must use the size of RFILE as the base size instead of an explicit SIZE. Can be combined with -s for relative adjustment from the reference size.

<!-- req: R2.2 -->
### R2.2

Must exit 1 if the reference file cannot be accessed.

<!-- req: R3 -->
## R3 - Exit codes and SIGPIPE

<!-- req: R3.1 -->
### R3.1

Must exit 0 when all files are processed successfully.

<!-- req: R3.2 -->
### R3.2

Must exit 1 when any file cannot be opened, created, or resized, or when SIZE is invalid.

<!-- req: R3.3 -->
### R3.3

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- field: non_goals -->
## Non-goals

- cmd/truncate does not implement sparse file optimization.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

truncate -s 100 file creates or resizes file to 100 bytes, matching gtruncate.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC2 -->
### AC2

truncate -s +50 file grows file by 50 bytes, matching gtruncate.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- ac: AC3 -->
### AC3

truncate -r ref file sets file to ref's size, matching gtruncate.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)

<!-- ac: AC4 -->
### AC4

Differential test against gtruncate passes for all required test cases.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R2.1](#r21)

<!-- ac: AC5 -->
### AC5

cmd/truncate compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R2.1](#r21)
- [R2.2](#r22)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)

<!-- field: external_contracts | form: "tree" -->
## External contracts

- imports:
  1. github.com/petar-djukic/go-unix-utils/pkg/sizeparse
  1. github.com/petar-djukic/go-unix-utils/pkg/sys
