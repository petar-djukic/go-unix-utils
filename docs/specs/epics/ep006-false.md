---
id: ep006-false
title: "false matches GNU coreutils' false byte for byte"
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

GNU coreutils' false: Return a non-zero exit code unconditionally. go-unix-utils' false is specified by srd014-false, with rel02.0-uc002-false, test-rel02.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/false's stdout, stderr, and exit code match gfalse's on every case srd014-false specifies.

<!-- req: R1 -->
## R1 - false

<!-- req: R1.1 -->
### R1.1

cmd/false meets srd014-false R1 to R4 (st020-false): Core behavior; Help and version output; Exit codes; Differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd014-false leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/false/... passes against gfalse.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/false/...

<!-- field: applicability -->
#### Applicability

local
