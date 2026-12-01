---
id: ep095-pathchk
title: "pathchk matches GNU coreutils' pathchk byte for byte"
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

GNU coreutils' pathchk: Check whether file names are valid and portable. go-unix-utils' pathchk is specified by srd103-pathchk, with rel12.1-uc002-pathchk, test-rel12.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/pathchk's stdout, stderr, and exit code match gpathchk's on every case srd103-pathchk specifies.

<!-- req: R1 -->
## R1 - pathchk

<!-- req: R1.1 -->
### R1.1

cmd/pathchk meets srd103-pathchk R1 to R2 (st118-pathchk): Pathname checking; Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd103-pathchk leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/pathchk/... passes against gpathchk.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/pathchk/...

<!-- field: applicability -->
#### Applicability

local
