---
id: ep054-rm
title: "rm matches GNU coreutils' rm byte for byte"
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

GNU coreutils' rm: Remove files or directories; recursive with -r; interactive with -i. go-unix-utils' rm is specified by srd058-rm, with rel07.1-uc003-rm, test-rel07.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/rm's stdout, stderr, and exit code match grm's on every case srd058-rm specifies.

<!-- req: R1 -->
## R1 - rm

<!-- req: R1.1 -->
### R1.1

cmd/rm meets srd058-rm R1 to R4 (st077-rm): Basic file removal; Recursive removal and force mode; Interactive modes and verbose output; Exit codes and differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd058-rm leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/rm/... passes against grm.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/rm/...

<!-- field: applicability -->
#### Applicability

local
