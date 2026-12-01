---
id: ep048-groups
title: "groups matches GNU coreutils' groups byte for byte"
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

GNU coreutils' groups: Print the groups a user is in. go-unix-utils' groups is specified by srd043-groups, with rel06.1-uc005-groups, test-rel06.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/groups's stdout, stderr, and exit code match ggroups's on every case srd043-groups specifies.

<!-- req: R1 -->
## R1 - groups

<!-- req: R1.1 -->
### R1.1

cmd/groups meets srd043-groups R1 to R3 (st070-groups): Default behavior; Output format; Differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd043-groups leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/groups/... passes against ggroups.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/groups/...

<!-- field: applicability -->
#### Applicability

local
