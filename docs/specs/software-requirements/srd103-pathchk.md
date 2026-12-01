---
id: srd103-pathchk
title: "cmd/pathchk: Check Whether File Names Are Valid or Portable"
---

<!-- field: problem -->
## Problem

macOS does not ship pathchk. GNU pathchk validates pathnames against POSIX portability
rules. The Go implementation must match the Homebrew GNU reference binary (gpathchk,
installed by coreutils) byte-for-byte, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Check pathnames for validity and POSIX portability.
- G2: Support strict POSIX and extended portability checks.
- G3: Verify functional parity against gpathchk via differential testing.

<!-- req: R1 -->
## R1 - Pathname checking

<!-- req: R1.1 -->
### R1.1

Must check each given pathname and print an error to stderr if the path is invalid on the current system (component too long, non-existent leading directory).

<!-- req: R1.2 -->
### R1.2

-p or --portability must check each pathname against POSIX portability rules: only portable filename characters (A-Z, a-z, 0-9, ., _, -), component length at most 14 characters, total path length at most 256 characters.

<!-- req: R1.3 -->
### R1.3

-P must check that the pathname does not contain a leading hyphen in any component.

<!-- req: R1.4 -->
### R1.4

Must process multiple pathname arguments, checking each and printing errors for invalid ones.

<!-- req: R2 -->
## R2 - Exit codes and SIGPIPE

<!-- req: R2.1 -->
### R2.1

Must exit 0 when all pathnames pass validation.

<!-- req: R2.2 -->
### R2.2

Must exit 1 when any pathname fails validation.

<!-- req: R2.3 -->
### R2.3

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- field: non_goals -->
## Non-goals

- cmd/pathchk does not create or modify files.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

pathchk validpath exits 0, matching gpathchk.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- ac: AC2 -->
### AC2

pathchk -p 'invalid/path@name' exits 1 with error, matching gpathchk -p.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- ac: AC3 -->
### AC3

Differential test against gpathchk passes.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)

<!-- ac: AC4 -->
### AC4

cmd/pathchk compiles with no warnings under golangci-lint.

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
