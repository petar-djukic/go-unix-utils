---
id: ep073-sum
title: "sum matches GNU coreutils' sum byte for byte"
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

GNU coreutils' sum: Compute BSD or SysV checksum and block count for files. go-unix-utils' sum is specified by srd078-sum, with rel09.0-uc005-sum, test-rel09.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/sum's stdout, stderr, and exit code match gsum's on every case srd078-sum specifies.

<!-- req: R1 -->
## R1 - sum

<!-- req: R1.1 -->
### R1.1

cmd/sum meets srd078-sum R1 to R3 (st096-sum): Default checksum computation; Algorithm selection; Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd078-sum leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/sum/... passes against gsum.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/sum/...

<!-- field: applicability -->
#### Applicability

local
