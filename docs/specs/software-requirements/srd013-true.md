---
id: srd013-true
title: "cmd/true: Exit Successfully"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

Shell scripts use true as a no-op command that always succeeds. It appears in conditional
expressions, while loops (while true; do ...; done), and as a placeholder in pipelines.
The Go implementation must match the Homebrew GNU reference binary (gtrue, installed by
coreutils) in exit code behavior, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Exit with status 0 unconditionally, ignoring all arguments.
- G2: Produce no output unless --help or --version is given.

<!-- req: R1 -->
## R1 - Core behavior

<!-- req: R1.1 -->
### R1.1

Must exit with status 0 when invoked with no arguments.

<!-- req: R1.2 -->
### R1.2

Must exit with status 0 when invoked with any arguments, ignoring them entirely. Arguments are not parsed, validated, or acted upon.

<!-- req: R1.3 -->
### R1.3

Must not read from stdin. Must not write to stdout or stderr under normal operation (no arguments or unrecognized arguments).

<!-- req: R2 -->
## R2 - Help and version output

<!-- req: R2.1 -->
### R2.1

When --help is the first argument, must print a usage message to stdout and exit 0.

<!-- req: R2.2 -->
### R2.2

When --version is the first argument, must print version information to stdout and exit 0.

<!-- req: R2.3 -->
### R2.3

If a write error occurs while printing --help or --version output, must exit 1.

<!-- req: R3 -->
## R3 - Exit codes

<!-- req: R3.1 -->
### R3.1

Must exit 0 in all cases except a write error during --help or --version output.

<!-- req: R3.2 -->
### R3.2

Must not exit with any status other than 0 or 1.

<!-- req: R4 -->
## R4 - Differential testing

<!-- req: R4.1 -->
### R4.1

Differential tests must compare exit codes between the Go binary and the reference binary via pkg/testutils.

<!-- req: R4.2 -->
### R4.2

Tests must cover: no arguments, arbitrary arguments (ignored), --help output, and --version output.

<!-- req: R4.3 -->
### R4.3

Tests must verify that no output is produced on stdout or stderr when invoked without --help or --version.

<!-- field: non_goals -->
## Non-goals

- cmd/true does not implement any flags beyond --help and --version.
- cmd/true does not perform any computation or I/O beyond the optional help/version output.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go run ./cmd/true; echo $? prints 0.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)

<!-- ac: AC2 -->
### AC2

go run ./cmd/true foo bar --baz; echo $? prints 0.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)

<!-- ac: AC3 -->
### AC3

go run ./cmd/true --help prints a usage message and exits 0, matching gtrue --help.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R3.1](#r31)
- [R3.2](#r32)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)

<!-- ac: AC4 -->
### AC4

Differential test against gtrue passes for no-args and arbitrary-args cases.

<!-- field: traces -->
#### Traces

- [R4.1](#r41)

<!-- ac: AC5 -->
### AC5

cmd/true compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R3.1](#r31)
- [R3.2](#r32)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)
