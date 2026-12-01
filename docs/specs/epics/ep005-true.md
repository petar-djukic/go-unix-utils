---
id: ep005-true
title: "true matches GNU coreutils' true byte for byte"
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

GNU coreutils' true: Return a zero exit code unconditionally. go-unix-utils' true is specified by srd013-true, with rel02.0-uc001-true, test-rel02.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/true's stdout, stderr, and exit code match gtrue's on every case srd013-true specifies.

<!-- req: R1 -->
## R1 - true

<!-- req: R1.1 -->
### R1.1

cmd/true meets srd013-true R1 to R4 (st019-true): Core behavior; Help and version output; Exit codes; Differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd013-true leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/true/... passes against gtrue.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/true/...

<!-- field: applicability -->
#### Applicability

local
