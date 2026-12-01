---
id: ep083-chown
title: "chown matches GNU coreutils' chown byte for byte"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- horizon: 2026-W50..2027-W13
- parent: in001-agent-built-parity

<!-- field: problem -->
## Problem

GNU coreutils' chown: Change file owner and group. go-unix-utils' chown is specified by srd091-chown, with rel10.1-uc003-chown, test-rel10.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/chown's stdout, stderr, and exit code match gchown's on every case srd091-chown specifies.

<!-- req: R1 -->
## R1 - chown

<!-- req: R1.1 -->
### R1.1

cmd/chown meets srd091-chown R1 to R3 (st106-chown): Ownership specification; Recursive and symlink handling; Output control and exit codes.

<!-- field: non_goals -->
## Non-goals

- What srd091-chown leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/chown/... passes against gchown.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/chown/...

<!-- field: applicability -->
#### Applicability

local
