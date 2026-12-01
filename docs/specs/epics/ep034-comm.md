---
id: ep034-comm
title: "comm matches GNU coreutils' comm byte for byte"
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

GNU coreutils' comm: Compare two sorted files line by line; print lines unique to each or common. go-unix-utils' comm is specified by srd029-comm, with rel05.3-uc002-comm, test-rel05.3, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/comm's stdout, stderr, and exit code match gcomm's on every case srd029-comm specifies.

<!-- req: R1 -->
## R1 - comm

<!-- req: R1.1 -->
### R1.1

cmd/comm meets srd029-comm R1 to R4 (st054-comm): Three-column comparison output; Column suppression flags (-1, -2, -3); Order checking and output delimiter; Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd029-comm leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/comm/... passes against gcomm.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/comm/...

<!-- field: applicability -->
#### Applicability

local
