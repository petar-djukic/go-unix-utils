---
id: ep018-hostid
title: "hostid matches GNU coreutils' hostid byte for byte"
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

GNU coreutils' hostid: Print the numeric identifier for the current host. go-unix-utils' hostid is specified by srd048-hostid, with rel03.1-uc005-hostid, test-rel03.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/hostid's stdout, stderr, and exit code match ghostid's on every case srd048-hostid specifies.

<!-- req: R1 -->
## R1 - hostid

<!-- req: R1.1 -->
### R1.1

cmd/hostid meets srd048-hostid R1 to R3 (st035-hostid): Default behavior; Error handling; Differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd048-hostid leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/hostid/... passes against ghostid.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/hostid/...

<!-- field: applicability -->
#### Applicability

local
