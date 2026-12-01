---
id: srd093-mknod
title: "cmd/mknod: Make Block or Character Special Files"
---

<!-- field: problem -->
## Problem

macOS ships mknod but the GNU version supports --mode (-m) for setting permissions.
The Go implementation must match the Homebrew GNU reference binary (gmknod, installed
by coreutils) byte-for-byte on all flag combinations, verified by differential
testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Create block special, character special, or FIFO special files.
- G2: Support permission mode specification at creation.
- G3: Verify functional parity against gmknod via differential testing.

<!-- req: R1 -->
## R1 - Special file creation

<!-- req: R1.1 -->
### R1.1

Must accept NAME TYPE [MAJOR MINOR] arguments. TYPE is b (block special), c or u (character special), or p (FIFO). Block and character types require MAJOR and MINOR device numbers.

<!-- req: R1.2 -->
### R1.2

-m MODE or --mode=MODE must set the file's permission bits to MODE (octal or symbolic). Default is 0666 modified by umask for FIFOs, 0660 for device files.

<!-- req: R1.3 -->
### R1.3

Must exit 1 with an error when arguments are invalid (wrong count, non-numeric device numbers, FIFO with device numbers given).

<!-- req: R2 -->
## R2 - Exit codes and SIGPIPE

<!-- req: R2.1 -->
### R2.1

Must exit 0 when the special file is created successfully.

<!-- req: R2.2 -->
### R2.2

Must exit 1 when creation fails or arguments are invalid.

<!-- req: R2.3 -->
### R2.3

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- field: non_goals -->
## Non-goals

- cmd/mknod does not implement SELinux context setting.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

mknod pipe1 p creates a FIFO, matching gmknod.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- ac: AC2 -->
### AC2

mknod -m 644 pipe1 p creates a FIFO with mode 644, matching gmknod.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- ac: AC3 -->
### AC3

Differential test against gmknod passes for all required test cases.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)

<!-- ac: AC4 -->
### AC4

cmd/mknod compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)

<!-- field: external_contracts | form: "tree" -->
## External contracts

- imports:
  1. github.com/petar-djukic/go-unix-utils/pkg/sys
