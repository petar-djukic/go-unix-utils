---
id: ep030-unexpand
title: "unexpand matches GNU coreutils' unexpand byte for byte"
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

GNU coreutils' unexpand: Convert spaces back to tabs. go-unix-utils' unexpand is specified by srd025-unexpand, with rel05.1-uc002-unexpand, test-rel05.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/unexpand's stdout, stderr, and exit code match gunexpand's on every case srd025-unexpand specifies.

<!-- req: R1 -->
## R1 - unexpand

<!-- req: R1.1 -->
### R1.1

cmd/unexpand meets srd025-unexpand R1 to R4 (st050-unexpand): Default behavior (leading whitespace only); Convert all whitespace (-a); Custom tab stops (-t); Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd025-unexpand leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/unexpand/... passes against gunexpand.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/unexpand/...

<!-- field: applicability -->
#### Applicability

local
