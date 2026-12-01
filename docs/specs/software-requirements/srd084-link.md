---
id: srd084-link
title: "cmd/link: Create a Hard Link"
authors: petar-djukic
---

<!-- field: problem -->
## Problem

The link utility creates a single hard link using the link(2) system call, unlike ln
which supports multiple targets, symlinks, and directory handling. macOS ships link but
the Go implementation must match the Homebrew GNU reference binary (glink, installed
by coreutils) byte-for-byte, verified by differential testing via pkg/testutils.

<!-- field: goals -->
## Goals

- G1: Create a hard link from FILE1 to FILE2 using the link(2) system call.
- G2: Verify functional parity against glink via differential testing.

<!-- req: R1 -->
## R1 - Hard link creation

<!-- req: R1.1 -->
### R1.1

Must accept exactly two arguments FILE1 and FILE2 and create a hard link at FILE2 pointing to FILE1 using the link(2) system call.

<!-- req: R1.2 -->
### R1.2

Must not follow symlinks, create symlinks, or handle directories specially — the raw link(2) semantics apply.

<!-- req: R1.3 -->
### R1.3

Must exit 1 with an error to stderr if fewer or more than two arguments are given.

<!-- req: R1.4 -->
### R1.4

Must exit 1 with an error to stderr if the link(2) call fails (e.g., FILE1 does not exist, FILE2 already exists, cross-device link).

<!-- req: R2 -->
## R2 - Exit codes and SIGPIPE

<!-- req: R2.1 -->
### R2.1

Must exit 0 when the hard link is created successfully.

<!-- req: R2.2 -->
### R2.2

Must exit 1 on any error.

<!-- req: R2.3 -->
### R2.3

Must handle SIGPIPE gracefully (exit 0) using pkg/sys.InstallSIGPIPEHandler.

<!-- field: non_goals -->
## Non-goals

- cmd/link does not support symbolic links; use ln -s for that.
- cmd/link does not support multiple targets or directory handling; use ln for that.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

link file1 file2 creates a hard link at file2, matching glink behavior.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)

<!-- ac: AC2 -->
### AC2

link with wrong number of arguments exits 1 with usage error, matching glink.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- ac: AC3 -->
### AC3

Differential test against glink passes for all required test cases.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- ac: AC4 -->
### AC4

cmd/link compiles with no warnings under golangci-lint.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)
- [R2.1](#r21)
- [R2.2](#r22)
- [R2.3](#r23)
