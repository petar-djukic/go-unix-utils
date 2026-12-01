---
id: ep016-nproc
title: "nproc matches GNU coreutils' nproc byte for byte"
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

GNU coreutils' nproc: Print the number of available processing units. go-unix-utils' nproc is specified by srd046-nproc, with rel03.1-uc003-nproc, test-rel03.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/nproc's stdout, stderr, and exit code match gnproc's on every case srd046-nproc specifies.

<!-- req: R1 -->
## R1 - nproc

<!-- req: R1.1 -->
### R1.1

cmd/nproc meets srd046-nproc R1 to R3 (st033-nproc): Default behavior and flags; Error handling; Differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd046-nproc leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/nproc/... passes against gnproc.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/nproc/...

<!-- field: applicability -->
#### Applicability

local
