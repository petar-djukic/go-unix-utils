---
id: srd052-tty
title: "cmd/tty: Print Terminal File Name"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

Scripts use tty to determine whether stdin is connected to a terminal and to obtain the
terminal device name. The -s (silent) flag suppresses output and reports only via exit
code, which is useful in conditional expressions. The Go implementation must match the
Homebrew GNU reference binary (gtty, installed by coreutils) byte-for-byte on stdout
and exit code, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Print the file name of the terminal connected to stdin.
- G2: Support the -s (silent) flag for exit-code-only operation.

<!-- req: R1 -->
## R1 - Default behavior and silent mode

<!-- req: R1.1 -->
### R1.1

When invoked with no arguments and stdin is a terminal, must print the terminal device name (e.g., /dev/ttys000) followed by a newline and exit 0.

<!-- req: R1.2 -->
### R1.2

When invoked with no arguments and stdin is not a terminal, must print "not a tty" followed by a newline and exit 1.

<!-- req: R1.3 -->
### R1.3

-s (--silent, --quiet) must suppress all output. The exit code is 0 if stdin is a terminal, 1 otherwise.

<!-- req: R2 -->
## R2 - Error handling

<!-- req: R2.1 -->
### R2.1

If any extra operand is provided (beyond --help and --version), must print an error message to stderr and exit 2.

<!-- req: R2.2 -->
### R2.2

Unknown flags must produce an error message to stderr and exit 2.

<!-- req: R3 -->
## R3 - Differential testing

<!-- req: R3.1 -->
### R3.1

Differential tests must compare stdout output and exit codes between the Go binary and the reference binary (gtty) via pkg/testutils.

<!-- req: R3.2 -->
### R3.2

Tests must cover: stdin connected to a terminal (if available), stdin redirected from a file or pipe (not a tty), -s flag, and error cases.

<!-- req: R3.3 -->
### R3.3

All differential tests must set LC_ALL=C in the environment.

<!-- field: non_goals -->
## Non-goals

- cmd/tty does not configure terminal settings; use stty for that.
- cmd/tty does not check terminals connected to stdout or stderr; it checks stdin only.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go run ./cmd/tty with stdin from a pipe prints "not a tty" and exits 1, matching gtty.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R2.1](#r21)
- [R2.2](#r22)
- [R3.1](#r31)
- [R3.2](#r32)

<!-- ac: AC2 -->
### AC2

go run ./cmd/tty -s with stdin from a pipe produces no output and exits 1, matching gtty.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R2.1](#r21)
- [R2.2](#r22)
- [R3.1](#r31)
- [R3.2](#r32)

<!-- ac: AC3 -->
### AC3

Differential test against gtty passes for piped and terminal stdin cases.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)

<!-- ac: AC4 -->
### AC4

cmd/tty compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R2.1](#r21)
- [R2.2](#r22)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)
