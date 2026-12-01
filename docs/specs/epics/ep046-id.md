---
id: ep046-id
title: "id matches GNU coreutils' id byte for byte"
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

GNU coreutils' id: Print real and effective user and group IDs. go-unix-utils' id is specified by srd041-id, with rel06.1-uc003-id, test-rel06.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/id's stdout, stderr, and exit code match gid's on every case srd041-id specifies.

<!-- req: R1 -->
## R1 - id

<!-- req: R1.1 -->
### R1.1

cmd/id meets srd041-id R1 to R4 (st068-id): Default output; Selection flags; Modifier flags and named user support; Differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd041-id leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/id/... passes against gid.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/id/...

<!-- field: applicability -->
#### Applicability

local
