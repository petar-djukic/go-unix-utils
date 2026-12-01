---
id: ep029-expand
title: "expand matches GNU coreutils' expand byte for byte"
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

GNU coreutils' expand: Convert tabs to spaces. go-unix-utils' expand is specified by srd024-expand, with rel05.1-uc001-expand, test-rel05.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/expand's stdout, stderr, and exit code match gexpand's on every case srd024-expand specifies.

<!-- req: R1 -->
## R1 - expand

<!-- req: R1.1 -->
### R1.1

cmd/expand meets srd024-expand R1 to R4 (st049-expand): Default tab expansion (tab stop every 8 columns); Custom tab stops (-t); Exit codes and SIGPIPE; Differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd024-expand leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/expand/... passes against gexpand.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/expand/...

<!-- field: applicability -->
#### Applicability

local
