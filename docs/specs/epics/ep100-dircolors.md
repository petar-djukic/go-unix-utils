---
id: ep100-dircolors
title: "dircolors matches GNU coreutils' dircolors byte for byte"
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

GNU coreutils' dircolors: Output shell commands to set LS_COLORS from a color configuration database. go-unix-utils' dircolors is specified by srd109-dircolors, with rel13.0-uc004-dircolors, test-rel13.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/dircolors's stdout, stderr, and exit code match gdircolors's on every case srd109-dircolors specifies.

<!-- req: R1 -->
## R1 - dircolors

<!-- req: R1.1 -->
### R1.1

cmd/dircolors meets srd109-dircolors R1 to R3 (st124-dircolors): Shell output format; Database parsing; Print database, exit codes, and signal handling.

<!-- field: non_goals -->
## Non-goals

- What srd109-dircolors leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/dircolors/... passes against gdircolors.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/dircolors/...

<!-- field: applicability -->
#### Applicability

local
