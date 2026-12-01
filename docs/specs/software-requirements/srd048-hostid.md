---
id: srd048-hostid
title: "cmd/hostid: Print Numeric Host Identifier"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

The hostid utility prints the numeric identifier of the current host as an 8-digit
hexadecimal number. While rarely used in modern systems, it appears in legacy license
managers and system fingerprinting scripts. The Go implementation must match the Homebrew
GNU reference binary (ghostid, installed by coreutils) byte-for-byte on stdout and exit
code, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Print the 32-bit host identifier as an 8-digit lowercase hexadecimal number.
- G2: Reject any extra operands with an error message and nonzero exit.

<!-- req: R1 -->
## R1 - Default behavior

<!-- req: R1.1 -->
### R1.1

When invoked with no arguments, must print the 32-bit host identifier as an 8-digit lowercase hexadecimal number followed by a newline and exit 0.

<!-- req: R1.2 -->
### R1.2

The value must be derived from the gethostid(3) syscall or equivalent system call on the current platform.

<!-- req: R2 -->
## R2 - Error handling

<!-- req: R2.1 -->
### R2.1

If any extra operand is provided (beyond --help and --version), must print an error message to stderr and exit 1.

<!-- req: R2.2 -->
### R2.2

Must not accept any flags other than --help and --version. Unknown flags must produce an error message to stderr and exit 1.

<!-- req: R3 -->
## R3 - Differential testing

<!-- req: R3.1 -->
### R3.1

Differential tests must compare stdout output and exit codes between the Go binary and the reference binary (ghostid) via pkg/testutils.

<!-- req: R3.2 -->
### R3.2

Tests must cover: normal invocation (no arguments), extra operand error, and unknown flag error.

<!-- req: R3.3 -->
### R3.3

All differential tests must set LC_ALL=C in the environment.

<!-- field: non_goals -->
## Non-goals

- cmd/hostid does not set the host identifier.
- cmd/hostid does not support any formatting options.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go run ./cmd/hostid prints the host identifier in 8-digit hex, matching ghostid.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)

<!-- ac: AC2 -->
### AC2

go run ./cmd/hostid extraarg exits 1 with an error message to stderr, matching ghostid.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R2.1](#r21)
- [R2.2](#r22)
- [R3.1](#r31)
- [R3.2](#r32)

<!-- ac: AC3 -->
### AC3

Differential test against ghostid passes for normal invocation and error cases.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.2](#r22)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)

<!-- ac: AC4 -->
### AC4

cmd/hostid compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R2.1](#r21)
- [R2.2](#r22)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)
