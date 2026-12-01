---
id: srd099-shred
title: "cmd/shred: Overwrite a File to Hide Its Contents, and Optionally Delete It"
---

<!-- field: problem -->
## Problem

macOS does not ship shred. GNU shred overwrites files with random data to make
recovery difficult. The Go implementation must match the Homebrew GNU reference binary
(gshred, installed by coreutils) byte-for-byte on all flag combinations, verified by
differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Overwrite file contents with random data to prevent recovery.
- G2: Support configurable overwrite iterations, final zero pass, and file removal.
- G3: Verify functional parity against gshred via differential testing.

<!-- req: R1 -->
## R1 - Overwrite behavior

<!-- req: R1.1 -->
### R1.1

Must overwrite each FILE with random data for 3 iterations by default, then optionally remove the file.

<!-- req: R1.2 -->
### R1.2

-n N or --iterations=N must set the number of overwrite passes to N.

<!-- req: R1.3 -->
### R1.3

-z or --zero must add a final overwrite pass with zeros to hide the shredding.

<!-- req: R1.4 -->
### R1.4

-u or --remove must truncate and remove the file after overwriting. Without -u, the file is overwritten but not deleted.

<!-- req: R2 -->
## R2 - Output and size control

<!-- req: R2.1 -->
### R2.1

-v or --verbose must print progress information to stderr for each overwrite pass.

<!-- req: R2.2 -->
### R2.2

-s N or --size=N must shred only the first N bytes. N may use unit suffixes (K, M, G).

<!-- req: R2.3 -->
### R2.3

Must process multiple FILE arguments, shredding each in order.

<!-- req: R2.4 -->
### R2.4

Must exit 1 when any file cannot be opened or overwritten, printing an error to stderr, and continue processing remaining files.

<!-- req: R3 -->
## R3 - Exit codes and SIGPIPE

<!-- req: R3.1 -->
### R3.1

Must exit 0 when all files are processed successfully.

<!-- req: R3.2 -->
### R3.2

Must exit 1 on any error.

<!-- req: R3.3 -->
### R3.3

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- field: non_goals -->
## Non-goals

- cmd/shred does not guarantee unrecoverability on journaled or log-structured filesystems.
- cmd/shred does not implement --random-source.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

shred file overwrites the file with random data for 3 passes, matching gshred.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- ac: AC2 -->
### AC2

shred -n 1 -z -u file overwrites once, zeros, and removes, matching gshred.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC3 -->
### AC3

Differential test against gshred passes.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)

<!-- ac: AC4 -->
### AC4

cmd/shred compiles with no warnings under golangci-lint.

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

<!-- field: external_contracts | form: "tree" -->
## External contracts

- imports:
  1. github.com/petar-djukic/go-unix-utils/pkg/sys
  1. github.com/petar-djukic/go-unix-utils/pkg/sizeparse
