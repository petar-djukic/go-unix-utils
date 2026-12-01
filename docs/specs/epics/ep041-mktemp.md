---
id: ep041-mktemp
title: "mktemp matches GNU coreutils' mktemp byte for byte"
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

GNU coreutils' mktemp: Create a temporary file or directory with a unique name. go-unix-utils' mktemp is specified by srd036-mktemp, with rel06.0-uc003-mktemp, test-rel06.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/mktemp's stdout, stderr, and exit code match gmktemp's on every case srd036-mktemp specifies.

<!-- req: R1 -->
## R1 - mktemp

<!-- req: R1.1 -->
### R1.1

cmd/mktemp meets srd036-mktemp R1 to R2 (st061-mktemp-1): Default behavior; Directory mode (-d, --directory).

<!-- req: R1.2 -->
### R1.2

cmd/mktemp meets srd036-mktemp R3 to R4 (st062-mktemp-2): Template and location control; Differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd036-mktemp leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/mktemp/... passes against gmktemp.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/mktemp/...

<!-- field: applicability -->
#### Applicability

local
