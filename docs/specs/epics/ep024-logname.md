---
id: ep024-logname
title: "logname matches GNU coreutils' logname byte for byte"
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

GNU coreutils' logname: Print the current login name. go-unix-utils' logname is specified by srd053-logname, with rel04.1-uc005-logname, test-rel04.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/logname's stdout, stderr, and exit code match glogname's on every case srd053-logname specifies.

<!-- req: R1 -->
## R1 - logname

<!-- req: R1.1 -->
### R1.1

cmd/logname meets srd053-logname R1 to R3 (st044-logname): Default behavior; Error handling; Differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd053-logname leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/logname/... passes against glogname.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/logname/...

<!-- field: applicability -->
#### Applicability

local
