---
id: ep107-ptx
title: "ptx matches GNU coreutils' ptx byte for byte"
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

GNU coreutils' ptx: Produce permuted index of file words (KWIC index). go-unix-utils' ptx is specified by srd111-ptx, with rel15.0-uc004-ptx, test-rel15.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/ptx's stdout, stderr, and exit code match gptx's on every case srd111-ptx specifies.

<!-- req: R1 -->
## R1 - ptx

<!-- req: R1.1 -->
### R1.1

cmd/ptx meets srd111-ptx R1 to R5 (st133-ptx): KWIC index generation; Index options; Word regexp; Reference control; Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd111-ptx leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/ptx/... passes against gptx.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/ptx/...

<!-- field: applicability -->
#### Applicability

local
