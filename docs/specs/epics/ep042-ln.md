---
id: ep042-ln
title: "ln matches GNU coreutils' ln byte for byte"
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

GNU coreutils' ln: Create hard or symbolic links between files. go-unix-utils' ln is specified by srd037-ln, with rel06.0-uc004-ln, test-rel06.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/ln's stdout, stderr, and exit code match gln's on every case srd037-ln specifies.

<!-- req: R1 -->
## R1 - ln

<!-- req: R1.1 -->
### R1.1

cmd/ln meets srd037-ln R1 to R2 (st063-ln-1): Hard link creation (default); Symbolic link creation (-s, --symbolic).

<!-- req: R1.2 -->
### R1.2

cmd/ln meets srd037-ln R3 to R4 (st064-ln-2): Force, safety, and verbosity flags; Differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd037-ln leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/ln/... passes against gln.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/ln/...

<!-- field: applicability -->
#### Applicability

local
