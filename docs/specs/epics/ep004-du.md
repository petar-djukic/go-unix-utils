---
id: ep004-du
title: "du matches GNU coreutils' du byte for byte"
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

GNU coreutils' du: Estimate file space usage; recurses directories; deduplicates hard links. go-unix-utils' du is specified by srd009-du, with rel01.3-uc001-du, test-rel01.3, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/du's stdout, stderr, and exit code match gdu's on every case srd009-du specifies.

<!-- req: R1 -->
## R1 - du

<!-- req: R1.1 -->
### R1.1

cmd/du meets srd009-du R1 (st016-du-1): Default behavior.

<!-- req: R1.2 -->
### R1.2

cmd/du meets srd009-du R2 to R3 (st017-du-2): Flag behavior; Hard-link deduplication.

<!-- req: R1.3 -->
### R1.3

cmd/du meets srd009-du R4 to R5 (st018-du-3): Exit codes; Signal handling.

<!-- field: non_goals -->
## Non-goals

- What srd009-du leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/du/... passes against gdu.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/du/...

<!-- field: applicability -->
#### Applicability

local
