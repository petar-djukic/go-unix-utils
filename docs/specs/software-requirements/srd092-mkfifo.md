---
id: srd092-mkfifo
title: "cmd/mkfifo: Make FIFOs (Named Pipes)"
---

<!-- field: problem -->
## Problem

macOS ships mkfifo but the GNU version supports --mode (-m) for setting permissions
at creation. The Go implementation must match the Homebrew GNU reference binary
(gmkfifo, installed by coreutils) byte-for-byte on all flag combinations, verified
by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Create one or more named pipes (FIFOs).
- G2: Support permission mode specification at creation.
- G3: Verify functional parity against gmkfifo via differential testing.

<!-- req: R1 -->
## R1 - FIFO creation

<!-- req: R1.1 -->
### R1.1

Must create a FIFO (named pipe) at each specified path using the mkfifo(2) system call.

<!-- req: R1.2 -->
### R1.2

Must process multiple NAME arguments, creating a FIFO for each.

<!-- req: R1.3 -->
### R1.3

-m MODE or --mode=MODE must set the FIFO's permission bits to MODE (octal or symbolic). Default is 0666 modified by umask.

<!-- req: R1.4 -->
### R1.4

Must exit 1 when any FIFO cannot be created (e.g., path already exists), printing an error to stderr, and continue processing remaining arguments.

<!-- req: R2 -->
## R2 - Exit codes and SIGPIPE

<!-- req: R2.1 -->
### R2.1

Must exit 0 when all FIFOs are created successfully.

<!-- req: R2.2 -->
### R2.2

Must exit 1 when any creation fails.

<!-- req: R2.3 -->
### R2.3

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- field: non_goals -->
## Non-goals

- cmd/mkfifo does not implement SELinux context setting.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

mkfifo pipe1 creates a FIFO at pipe1, matching gmkfifo.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)

<!-- ac: AC2 -->
### AC2

mkfifo -m 600 pipe1 creates a FIFO with mode 600, matching gmkfifo.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- ac: AC3 -->
### AC3

Differential test against gmkfifo passes for all required test cases.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC4 -->
### AC4

cmd/mkfifo compiles with no warnings under golangci-lint.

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
