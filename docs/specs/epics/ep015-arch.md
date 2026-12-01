---
id: ep015-arch
title: "arch matches GNU coreutils' arch byte for byte"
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

GNU coreutils' arch: Print machine hardware name (equivalent to uname -m). go-unix-utils' arch is specified by srd045-arch, with rel03.1-uc002-arch, test-rel03.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/arch's stdout, stderr, and exit code match garch's on every case srd045-arch specifies.

<!-- req: R1 -->
## R1 - arch

<!-- req: R1.1 -->
### R1.1

cmd/arch meets srd045-arch R1 to R3 (st032-arch): Default behavior; Error handling; Differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd045-arch leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/arch/... passes against garch.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/arch/...

<!-- field: applicability -->
#### Applicability

local
