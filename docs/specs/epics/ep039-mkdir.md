---
id: ep039-mkdir
title: "mkdir matches GNU coreutils' mkdir byte for byte"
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

GNU coreutils' mkdir: Create directories; create parent directories with -p. go-unix-utils' mkdir is specified by srd034-mkdir, with rel06.0-uc001-mkdir, test-rel06.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/mkdir's stdout, stderr, and exit code match gmkdir's on every case srd034-mkdir specifies.

<!-- req: R1 -->
## R1 - mkdir

<!-- req: R1.1 -->
### R1.1

cmd/mkdir meets srd034-mkdir R1 to R4 (st059-mkdir): Basic directory creation; Parent directory creation (-p, --parents); Mode setting (-m, --mode); Differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd034-mkdir leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/mkdir/... passes against gmkdir.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/mkdir/...

<!-- field: applicability -->
#### Applicability

local
