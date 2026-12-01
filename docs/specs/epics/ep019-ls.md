---
id: ep019-ls
title: "ls matches GNU coreutils' ls byte for byte"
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

GNU coreutils' ls: List directory contents; multi-column, long format, color, human-readable sizes. go-unix-utils' ls is specified by srd008-ls, with rel04.0-uc001-ls, rel04.0-uc002-ls-extended, test-rel04.0-ext, test-rel04.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/ls's stdout, stderr, and exit code match gls's on every case srd008-ls specifies.

<!-- req: R1 -->
## R1 - ls

<!-- req: R1.1 -->
### R1.1

cmd/ls meets srd008-ls R1 (st036-ls-1): Output formats and layout (default, -1, -l, -C, -x).

<!-- req: R1.2 -->
### R1.2

cmd/ls meets srd008-ls R2 (st037-ls-2): Filtering, sorting, and metadata display (-a, -A, -d, -t, -S, -r, -U, -v, -i, -s, -n).

<!-- req: R1.3 -->
### R1.3

cmd/ls meets srd008-ls R3 (st038-ls-3): Display features (--color, -h, -F, -R).

<!-- req: R1.4 -->
### R1.4

cmd/ls meets srd008-ls R4 (st039-ls-4): Exit codes, signal handling, and flag interactions.

<!-- field: non_goals -->
## Non-goals

- What srd008-ls leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/ls/... passes against gls.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)
- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/ls/...

<!-- field: applicability -->
#### Applicability

local
