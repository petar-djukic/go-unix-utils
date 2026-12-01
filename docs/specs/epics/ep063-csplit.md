---
id: ep063-csplit
title: "csplit matches GNU coreutils' csplit byte for byte"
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

GNU coreutils' csplit: Split a file into sections by context lines matching patterns. go-unix-utils' csplit is specified by srd068-csplit, with rel08.1-uc002-csplit, test-rel08.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/csplit's stdout, stderr, and exit code match gcsplit's on every case srd068-csplit specifies.

<!-- req: R1 -->
## R1 - csplit

<!-- req: R1.1 -->
### R1.1

cmd/csplit meets srd068-csplit R1 to R4 (st086-csplit): Pattern-based splitting; Repeat counts and offset; Output control and prefix options; Exit codes and differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd068-csplit leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/csplit/... passes against gcsplit.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/csplit/...

<!-- field: applicability -->
#### Applicability

local
