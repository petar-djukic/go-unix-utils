---
id: ep008-basename
title: "basename matches GNU coreutils' basename byte for byte"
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

GNU coreutils' basename: Strip directory and suffix from filenames. go-unix-utils' basename is specified by srd015-basename, with rel02.0-uc004-basename, test-rel02.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/basename's stdout, stderr, and exit code match gbasename's on every case srd015-basename specifies.

<!-- req: R1 -->
## R1 - basename

<!-- req: R1.1 -->
### R1.1

cmd/basename meets srd015-basename R1 to R4 (st022-basename): Single-argument mode (default); Multi-argument mode (-a, --multiple); Output formatting and exit codes; Differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd015-basename leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/basename/... passes against gbasename.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/basename/...

<!-- field: applicability -->
#### Applicability

local
