---
id: ep002-cat
title: "cat matches GNU coreutils' cat byte for byte"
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

GNU coreutils' cat: Concatenate files and print to stdout; display control chars with -v/-E/-T. go-unix-utils' cat is specified by srd006-cat, with rel01.1-uc001-cat, test-rel01.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/cat's stdout, stderr, and exit code match gcat's on every case srd006-cat specifies.

<!-- req: R1 -->
## R1 - cat

<!-- req: R1.1 -->
### R1.1

cmd/cat meets srd006-cat R1 to R3 (st011-cat-1): Default behavior (no flags); Line numbering (-n, -b); Blank-line squeezing (-s).

<!-- req: R1.2 -->
### R1.2

cmd/cat meets srd006-cat R4 (st012-cat-2): Non-printing display (-v, -E, -T, -A, -e, -t).

<!-- req: R1.3 -->
### R1.3

cmd/cat meets srd006-cat R5 (st013-cat-3): Error handling and exit codes.

<!-- field: non_goals -->
## Non-goals

- What srd006-cat leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/cat/... passes against gcat.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/cat/...

<!-- field: applicability -->
#### Applicability

local
