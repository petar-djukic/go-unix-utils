---
id: srd001-system
title: "System: GNU's Unix utilities in Go, byte for byte"
authors: petar-djukic
---

<!-- field: context | form: "tree" -->
## Context

- owner: The technical program manager

<!-- field: problem -->
## Problem

Scripts and pipelines rely on the exact behaviour of GNU coreutils, moreutils, grep and findutils: their output, their error messages and their exit codes. go-unix-utils reimplements them in Go, for anyone who wants that behaviour from a single static toolchain. Its specifications are written from the C and Perl sources. Coding agents build the code from those specifications, so the system is also a measure of which agents and models can build software from specifications alone.

<!-- field: goals -->
## Goals

- G1: Every utility in docs/utilities.yaml is a Go command whose stdout, stderr and exit code match its GNU reference byte for byte.
- G2: The code is built from the specifications by coding agents, and the merge checks alone decide what lands.

<!-- req: R1 -->
## R1 - Parity with GNU

<!-- req: R1.1 -->
### R1.1

Each utility is a command under cmd/<name> whose stdout, stderr and exit code match those of its Homebrew GNU binary (g<name>) on every case its test suite gives.

<!-- req: R1.2 -->
### R1.2

Each command's tests compare it with the GNU binary through pkg/testutils' differential harness. They skip when the binary is missing, so the tests pass on a machine without it.

<!-- req: R2 -->
## R2 - Shared packages

<!-- req: R2.1 -->
### R2.1

Code that two or more utilities share lives in pkg/: testutils, sys, format, hashutil, sizeparse and encutil, each as its SRD specifies.

<!-- req: R2.2 -->
### R2.2

The only dependencies outside the standard library are golang.org/x/sys and golang.org/x/crypto.

<!-- req: R3 -->
## R3 - How the code is built

<!-- req: R3.1 -->
### R3.1

Coding agents build the code from the SRDs, one admitted issue at a time, through mesh-intelligence/examples' issue orchestrator.

<!-- req: R3.2 -->
### R3.2

The merge checks `go build ./...`, `go vet ./...` and `go test ./...` decide whether an issue's branch merges, and they pass on a tree with no utility code.

<!-- field: non_goals -->
## Non-goals

- Utilities outside the four source repositories that docs/utilities.yaml names.
- Byte-for-byte parity on platforms other than macOS and Linux.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

`go test ./...` passes on a machine with Homebrew's coreutils and moreutils, and every utility's differential tests run instead of skipping.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)

<!-- ac: AC2 -->
### AC2

go.mod requires only golang.org/x/sys and golang.org/x/crypto, and every shared package matches its SRD's criteria.

<!-- field: traces -->
#### Traces

- [R2.1](#r21)
- [R2.2](#r22)

<!-- ac: AC3 -->
### AC3

control/policy.yaml's merge checks are build, vet and test. They pass on main at every merge, and every issue merged on main records the agent and model that wrote it.

<!-- field: traces -->
#### Traces

- [R3.1](#r31)
- [R3.2](#r32)

<!-- field: implementation_targets -->
## Implementation targets

| name | repository | path |
| --- | --- | --- |
| go-unix-utils | https://github.com/petar-djukic/go-unix-utils.git | / |
