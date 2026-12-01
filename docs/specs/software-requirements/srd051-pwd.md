---
id: srd051-pwd
title: "cmd/pwd: Print Working Directory"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

Scripts use pwd to obtain the current working directory as an absolute path. The utility
supports two modes: logical (-L, uses the PWD environment variable preserving symlink
names) and physical (-P, resolves symlinks via the filesystem). The Go implementation
must match the Homebrew GNU reference binary (gpwd, installed by coreutils) byte-for-byte
on stdout and exit code, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Print the absolute pathname of the current working directory.
- G2: Support logical (-L) and physical (-P) modes.

<!-- req: R1 -->
## R1 - Default behavior and modes

<!-- req: R1.1 -->
### R1.1

When invoked with no arguments, must print the current working directory followed by a newline and exit 0. The default mode is -P (physical).

<!-- req: R1.2 -->
### R1.2

-L (--logical) must print the value of the PWD environment variable if it names the current directory and contains no . or .. components. If PWD is unset or invalid, must fall back to physical mode.

<!-- req: R1.3 -->
### R1.3

-P (--physical) must print the resolved physical path with all symlinks resolved.

<!-- req: R1.4 -->
### R1.4

When both -L and -P are given, the last one specified takes precedence.

<!-- req: R2 -->
## R2 - Error handling

<!-- req: R2.1 -->
### R2.1

If any positional operand is provided, must print an error message to stderr and exit 1.

<!-- req: R2.2 -->
### R2.2

Unknown flags must produce an error message to stderr and exit 1.

<!-- req: R3 -->
## R3 - Differential testing

<!-- req: R3.1 -->
### R3.1

Differential tests must compare stdout output and exit codes between the Go binary and the reference binary (gpwd) via pkg/testutils.

<!-- req: R3.2 -->
### R3.2

Tests must cover: default invocation, -L, -P, -L -P precedence, and error cases.

<!-- req: R3.3 -->
### R3.3

All differential tests must set LC_ALL=C in the environment.

<!-- field: non_goals -->
## Non-goals

- cmd/pwd does not change the working directory.
- cmd/pwd does not support any output formatting options.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go run ./cmd/pwd prints the current directory, matching gpwd.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC2 -->
### AC2

go run ./cmd/pwd -L prints the logical path from PWD, matching gpwd -L.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)
- [R1.4](#r14)
- [R3.2](#r32)

<!-- ac: AC3 -->
### AC3

go run ./cmd/pwd -P prints the physical path, matching gpwd -P.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.3](#r13)
- [R1.4](#r14)
- [R3.2](#r32)

<!-- ac: AC4 -->
### AC4

Differential test against gpwd passes for all modes and error cases.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.2](#r22)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)

<!-- ac: AC5 -->
### AC5

cmd/pwd compiles with no warnings under golangci-lint.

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
