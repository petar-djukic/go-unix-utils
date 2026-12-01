---
id: ep057-touch
title: "touch matches GNU coreutils' touch byte for byte"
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

GNU coreutils' touch: Change file timestamps; create empty files when they do not exist. go-unix-utils' touch is specified by srd062-touch, with rel08.0-uc003-touch, test-rel08.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/touch's stdout, stderr, and exit code match gtouch's on every case srd062-touch specifies.

<!-- req: R1 -->
## R1 - touch

<!-- req: R1.1 -->
### R1.1

cmd/touch meets srd062-touch R1 to R4 (st080-touch): Default behavior and file creation; Timestamp selection and explicit times; Reference file and date string; Exit codes and differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd062-touch leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/touch/... passes against gtouch.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/touch/...

<!-- field: applicability -->
#### Applicability

local
