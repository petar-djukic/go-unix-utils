---
id: ep067-od
title: "od matches GNU coreutils' od byte for byte"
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

GNU coreutils' od: Dump files in octal, hex, decimal, or character representation. go-unix-utils' od is specified by srd072-od, with rel08.1-uc006-od, test-rel08.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/od's stdout, stderr, and exit code match god's on every case srd072-od specifies.

<!-- req: R1 -->
## R1 - od

<!-- req: R1.1 -->
### R1.1

cmd/od meets srd072-od R1 to R4 (st090-od): Default behavior and type specifiers; Address format and byte range; Output width and traditional options; Exit codes and differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd072-od leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/od/... passes against god.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/od/...

<!-- field: applicability -->
#### Applicability

local
