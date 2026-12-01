---
id: ep064-join
title: "join matches GNU coreutils' join byte for byte"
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

GNU coreutils' join: Join lines of two sorted files on a common field. go-unix-utils' join is specified by srd069-join, with rel08.1-uc003-join, test-rel08.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/join's stdout, stderr, and exit code match gjoin's on every case srd069-join specifies.

<!-- req: R1 -->
## R1 - join

<!-- req: R1.1 -->
### R1.1

cmd/join meets srd069-join R1 to R4 (st087-join): Default join behavior; Field selection and output format; Unpairable lines and header mode; Exit codes and differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd069-join leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/join/... passes against gjoin.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/join/...

<!-- field: applicability -->
#### Applicability

local
