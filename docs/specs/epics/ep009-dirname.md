---
id: ep009-dirname
title: "dirname matches GNU coreutils' dirname byte for byte"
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

GNU coreutils' dirname: Strip last component from a file name. go-unix-utils' dirname is specified by srd016-dirname, with rel02.0-uc005-dirname, test-rel02.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/dirname's stdout, stderr, and exit code match gdirname's on every case srd016-dirname specifies.

<!-- req: R1 -->
## R1 - dirname

<!-- req: R1.1 -->
### R1.1

cmd/dirname meets srd016-dirname R1 to R4 (st023-dirname): Core path stripping behavior; Output formatting; Exit codes and error handling; Differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd016-dirname leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/dirname/... passes against gdirname.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/dirname/...

<!-- field: applicability -->
#### Applicability

local
