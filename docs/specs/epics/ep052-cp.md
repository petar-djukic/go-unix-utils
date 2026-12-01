---
id: ep052-cp
title: "cp matches GNU coreutils' cp byte for byte"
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

GNU coreutils' cp: Copy files and directories; preserves attributes with -a; supports reflinks. go-unix-utils' cp is specified by srd056-cp, with rel07.1-uc001-cp, test-rel07.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/cp's stdout, stderr, and exit code match gcp's on every case srd056-cp specifies.

<!-- req: R1 -->
## R1 - cp

<!-- req: R1.1 -->
### R1.1

cmd/cp meets srd056-cp R1 to R4 (st075-cp): Basic file copying; Recursive copying and symlinks; Attribute preservation; Exit codes and differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd056-cp leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/cp/... passes against gcp.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/cp/...

<!-- field: applicability -->
#### Applicability

local
