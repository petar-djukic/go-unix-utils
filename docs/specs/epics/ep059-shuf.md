---
id: ep059-shuf
title: "shuf matches GNU coreutils' shuf byte for byte"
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

GNU coreutils' shuf: Generate random permutations of lines or a range of numbers. go-unix-utils' shuf is specified by srd064-shuf, with rel08.0-uc005-shuf, test-rel08.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/shuf's stdout, stderr, and exit code match gshuf's on every case srd064-shuf specifies.

<!-- req: R1 -->
## R1 - shuf

<!-- req: R1.1 -->
### R1.1

cmd/shuf meets srd064-shuf R1 to R4 (st082-shuf): Default shuffle behavior; Range mode and output control; Random source and zero-delimiter; Exit codes and differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd064-shuf leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/shuf/... passes against gshuf.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/shuf/...

<!-- field: applicability -->
#### Applicability

local
