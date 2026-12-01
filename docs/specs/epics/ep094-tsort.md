---
id: ep094-tsort
title: "tsort matches GNU coreutils' tsort byte for byte"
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

GNU coreutils' tsort: Perform topological sort; reads directed edges as pairs from stdin. go-unix-utils' tsort is specified by srd102-tsort, with rel12.1-uc001-tsort, test-rel12.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/tsort's stdout, stderr, and exit code match gtsort's on every case srd102-tsort specifies.

<!-- req: R1 -->
## R1 - tsort

<!-- req: R1.1 -->
### R1.1

cmd/tsort meets srd102-tsort R1 to R2 (st117-tsort): Topological sorting; Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd102-tsort leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/tsort/... passes against gtsort.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/tsort/...

<!-- field: applicability -->
#### Applicability

local
