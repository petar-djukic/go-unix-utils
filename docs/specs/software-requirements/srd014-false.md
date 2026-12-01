---
id: srd014-false
title: "cmd/false: Exit Unsuccessfully"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

Shell scripts use false as a no-op command that always fails. It appears in conditional
expressions, error-path testing, and as a placeholder where a non-zero exit is needed.
The Go implementation must match the Homebrew GNU reference binary (gfalse, installed by
coreutils) in exit code behavior, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Exit with status 1 unconditionally, ignoring all arguments.
- G2: Produce no output unless --help or --version is given.

<!-- req: R1 -->
## R1 - Core behavior

<!-- req: R1.1 -->
### R1.1

Must exit with status 1 when invoked with no arguments.

<!-- req: R1.2 -->
### R1.2

Must exit with status 1 when invoked with any arguments, ignoring them entirely. Arguments are not parsed, validated, or acted upon.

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

Must exit 1 in all cases except when --help or --version is given and output succeeds (exit 0).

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

- cmd/false does not implement any flags beyond --help and --version.
- cmd/false does not perform any computation or I/O beyond the optional help/version output.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go run ./cmd/false; echo $? prints 1.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)

<!-- ac: AC2 -->
### AC2

go run ./cmd/false foo bar --baz; echo $? prints 1.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)

<!-- ac: AC3 -->
### AC3

go run ./cmd/false --help prints a usage message and exits 0, matching gfalse --help.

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

Differential test against gfalse passes for no-args and arbitrary-args cases.

<!-- field: traces -->
#### Traces

- [R4.1](#r41)

<!-- ac: AC5 -->
### AC5

cmd/false compiles with no warnings under golangci-lint.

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
