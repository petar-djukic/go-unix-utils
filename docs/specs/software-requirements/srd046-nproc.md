---
id: srd046-nproc
title: "cmd/nproc: Print Number of Available Processing Units"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

Build scripts and parallel job schedulers use nproc to determine the number of available
CPUs for concurrency decisions (e.g., make -j$(nproc)). The utility supports an --all flag
for installed processors and an --ignore=N flag to reserve cores. The Go implementation must
match the Homebrew GNU reference binary (gnproc, installed by coreutils) on stdout and exit
code, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Print the number of available processing units.
- G2: Support --all and --ignore=N flags for installed count and core reservation.

<!-- req: R1 -->
## R1 - Default behavior and flags

<!-- req: R1.1 -->
### R1.1

When invoked with no arguments, must print the number of available processing units followed by a newline and exit 0.

<!-- req: R1.2 -->
### R1.2

--all must print the number of installed processors, which may differ from the available count if CPU affinity or cgroups restrict the set.

<!-- req: R1.3 -->
### R1.3

--ignore=N must subtract N from the processor count and print the result. The result must never be less than 1.

<!-- req: R1.4 -->
### R1.4

--all and --ignore=N may be combined. When combined, --ignore subtracts from the installed count.

<!-- req: R2 -->
## R2 - Error handling

<!-- req: R2.1 -->
### R2.1

If any positional operand is provided, must print an error message to stderr and exit 1.

<!-- req: R2.2 -->
### R2.2

If --ignore is given a non-numeric value, must print an error message to stderr and exit 1.

<!-- req: R2.3 -->
### R2.3

Unknown flags must produce an error message to stderr and exit 1.

<!-- req: R3 -->
## R3 - Differential testing

<!-- req: R3.1 -->
### R3.1

Differential tests must compare stdout output and exit codes between the Go binary and the reference binary (gnproc) via pkg/testutils.

<!-- req: R3.2 -->
### R3.2

Tests must cover: default invocation, --all, --ignore=1, --all --ignore=1, and error cases.

<!-- req: R3.3 -->
### R3.3

All differential tests must set LC_ALL=C in the environment.

<!-- field: non_goals -->
## Non-goals

- cmd/nproc does not set CPU affinity or modify scheduling.
- cmd/nproc does not read cgroup limits on macOS; the available and installed counts may be identical.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go run ./cmd/nproc prints the CPU count, matching gnproc.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC2 -->
### AC2

go run ./cmd/nproc --ignore=1 prints one fewer than the default, matching gnproc.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)
- [R1.4](#r14)
- [R2.2](#r22)
- [R3.2](#r32)

<!-- ac: AC3 -->
### AC3

Differential test against gnproc passes for all supported flags and error cases.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)

<!-- ac: AC4 -->
### AC4

cmd/nproc compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
- [R3.1](#r31)
- [R3.2](#r32)
- [R3.3](#r33)
