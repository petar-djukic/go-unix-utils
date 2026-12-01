---
id: srd038-unlink
title: "cmd/unlink: Remove a Single File"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

The unlink utility provides a minimal interface to the unlink(2) system call, removing exactly
one file without the recursive or force semantics of rm. The macOS BSD unlink and GNU unlink
behave identically for valid inputs but differ in error message formatting. The Go implementation
must match the Homebrew GNU reference binary (gunlink, installed by coreutils) byte-for-byte on
output and exit codes, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Remove exactly one file by calling the unlink(2) system call.
- G2: Reject invalid usage with appropriate error messages and exit codes.

<!-- req: R1 -->
## R1 - Basic operation

<!-- req: R1.1 -->
### R1.1

Must call unlink(2) on exactly one FILE argument provided on the command line.

<!-- req: R1.2 -->
### R1.2

Must produce no output on stdout when the operation succeeds.

<!-- req: R1.3 -->
### R1.3

Must exit 0 on success.

<!-- req: R2 -->
## R2 - Error handling

<!-- req: R2.1 -->
### R2.1

Must exit with a non-zero status and print an error to stderr when called with zero arguments.

<!-- req: R2.2 -->
### R2.2

Must exit with a non-zero status and print an error to stderr when called with more than one argument.

<!-- req: R2.3 -->
### R2.3

Must exit with a non-zero status and print an error to stderr when the specified FILE does not exist.

<!-- req: R2.4 -->
### R2.4

Must exit with a non-zero status and print an error to stderr when the specified FILE is a directory, since unlink(2) does not remove directories on standard systems.

<!-- req: R3 -->
## R3 - Differential testing

<!-- req: R3.1 -->
### R3.1

Differential tests must compare stdout, stderr, and exit codes between the Go binary and gunlink via pkg/testutils.

<!-- req: R3.2 -->
### R3.2

Tests must cover: successful removal of a regular file, successful removal of a symbolic link, zero-argument error, multi-argument error, non-existent file error, and directory argument error.

<!-- req: R3.3 -->
### R3.3

Tests must verify that the target file no longer exists after a successful invocation, matching gunlink behavior.

<!-- field: non_goals -->
## Non-goals

- cmd/unlink does not support any flags; it accepts exactly one positional argument.
- cmd/unlink does not remove directories; use rmdir for empty directories or rm -r for non-empty ones.
- cmd/unlink does not read filenames from stdin; input comes from the command-line argument only.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go run ./cmd/unlink testfile removes testfile and exits 0, matching gunlink.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R2.4](#r24)
- [R3.1](#r31)

<!-- ac: AC2 -->
### AC2

go run ./cmd/unlink (no arguments) exits non-zero with an error message, matching gunlink.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R2.4](#r24)
- [R3.1](#r31)
- [R3.2](#r32)

<!-- ac: AC3 -->
### AC3

go run ./cmd/unlink a b exits non-zero with an error message, matching gunlink.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R2.4](#r24)
- [R3.1](#r31)
- [R3.2](#r32)

<!-- ac: AC4 -->
### AC4

go run ./cmd/unlink nonexistent exits non-zero with an error message, matching gunlink.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R2.4](#r24)
- [R3.1](#r31)
- [R3.2](#r32)

<!-- ac: AC5 -->
### AC5

Differential test against gunlink passes for regular file, symbolic link, zero args, multi args, non-existent, and directory cases.

<!-- field: traces -->
#### Traces

- [R3.1](#r31)
- [R3.2](#r32)

<!-- ac: AC6 -->
### AC6

cmd/unlink compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R2.4](#r24)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)
