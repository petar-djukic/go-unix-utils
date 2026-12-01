---
id: ep049-sort
title: "sort matches GNU coreutils' sort byte for byte"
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

GNU coreutils' sort: Sort lines of text files; locale-aware, numeric, random, and stable sorts. go-unix-utils' sort is specified by srd053-sort, with rel07.0-uc001-sort, test-rel07.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/sort's stdout, stderr, and exit code match gsort's on every case srd053-sort specifies.

<!-- req: R1 -->
## R1 - sort

<!-- req: R1.1 -->
### R1.1

cmd/sort meets srd053-sort R1 to R2 (st071-sort-1): Basic sorting and output control; Sort modes.

<!-- req: R1.2 -->
### R1.2

cmd/sort meets srd053-sort R3 to R4 (st072-sort-2): Key fields and delimiters; Exit codes and differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd053-sort leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/sort/... passes against gsort.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/sort/...

<!-- field: applicability -->
#### Applicability

local
