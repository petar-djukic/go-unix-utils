---
id: srd050-readlink
title: "cmd/readlink: Print Symlink Target or Canonical Path"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

Scripts that manage symbolic links use readlink to inspect link targets and resolve
symlink chains to canonical paths. readlink supports multiple canonicalization modes
(-f, -e, -m) that differ in how they handle missing path components. The Go implementation
must match the Homebrew GNU reference binary (greadlink, installed by coreutils) byte-for-byte
on stdout and exit code, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Print the target of a symbolic link.
- G2: Support canonicalization modes (-f, -e, -m) for resolving full paths.

<!-- req: R1 -->
## R1 - Default behavior and canonicalization

<!-- req: R1.1 -->
### R1.1

When invoked with a symlink operand and no flags, must print the immediate target of the symbolic link followed by a newline and exit 0.

<!-- req: R1.2 -->
### R1.2

If the operand is not a symbolic link (with no flags), must print nothing to stdout and exit 1.

<!-- req: R1.3 -->
### R1.3

-f (--canonicalize) must resolve the full canonical path, following all symlinks. The final component need not exist, but the directory containing it must exist.

<!-- req: R1.4 -->
### R1.4

-e (--canonicalize-existing) must resolve the full canonical path. Every component of the path must exist; otherwise exit 1.

<!-- req: R1.5 -->
### R1.5

-m (--canonicalize-missing) must resolve the full canonical path. No component need exist.

<!-- req: R1.6 -->
### R1.6

-n (--no-newline) must suppress the trailing newline when printing a single operand.

<!-- req: R2 -->
## R2 - Multiple operands

<!-- req: R2.1 -->
### R2.1

When multiple operands are given, must print each result on a separate line.

<!-- req: R2.2 -->
### R2.2

When multiple operands are given with -n, -n is ignored (newlines are always printed between results).

<!-- req: R3 -->
## R3 - Error handling

<!-- req: R3.1 -->
### R3.1

If no operand is provided, must print a usage error to stderr and exit 1.

<!-- req: R3.2 -->
### R3.2

Unknown flags must produce an error message to stderr and exit 1.

<!-- req: R4 -->
## R4 - Differential testing

<!-- req: R4.1 -->
### R4.1

Differential tests must compare stdout output and exit codes between the Go binary and the reference binary (greadlink) via pkg/testutils.

<!-- req: R4.2 -->
### R4.2

Tests must cover: symlink target, non-symlink operand, -f with existing and partial paths, -e with existing and missing paths, -m with missing paths, -n flag, multiple operands, and error cases.

<!-- req: R4.3 -->
### R4.3

All differential tests must set LC_ALL=C in the environment.

<!-- field: non_goals -->
## Non-goals

- cmd/readlink does not create or modify symbolic links; use cmd/ln for that.
- cmd/readlink does not support --relative-to or --relative-base; use cmd/realpath for relative output.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go run ./cmd/readlink on a symlink prints the target, matching greadlink.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)
- [R1.6](#r16)

<!-- ac: AC2 -->
### AC2

go run ./cmd/readlink -f on a symlink prints the canonical path, matching greadlink.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)
- [R4.2](#r42)

<!-- ac: AC3 -->
### AC3

go run ./cmd/readlink on a non-symlink exits 1, matching greadlink.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.4](#r14)
- [R3.1](#r31)
- [R3.2](#r32)
- [R4.1](#r41)

<!-- ac: AC4 -->
### AC4

Differential test against greadlink passes for all flag combinations and error cases.

<!-- field: traces -->
#### Traces

- [R3.1](#r31)
- [R3.2](#r32)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)

<!-- ac: AC5 -->
### AC5

cmd/readlink compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R1.5](#r15)
- [R1.6](#r16)
- [R2.1](#r21)
- [R2.2](#r22)
- [R3.1](#r31)
- [R3.2](#r32)
- [R4.1](#r41)
- [R4.2](#r42)
- [R4.3](#r43)
