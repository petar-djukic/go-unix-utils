---
id: ep014-uname
title: "uname matches GNU coreutils' uname byte for byte"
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

GNU coreutils' uname: Print system information (kernel name, version, hardware, OS). go-unix-utils' uname is specified by srd044-uname, with rel03.1-uc001-uname, test-rel03.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/uname's stdout, stderr, and exit code match guname's on every case srd044-uname specifies.

<!-- req: R1 -->
## R1 - uname

<!-- req: R1.1 -->
### R1.1

cmd/uname meets srd044-uname R1 to R4 (st031-uname): Individual information flags; Combined output; Error handling; Differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd044-uname leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/uname/... passes against guname.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/uname/...

<!-- field: applicability -->
#### Applicability

local
