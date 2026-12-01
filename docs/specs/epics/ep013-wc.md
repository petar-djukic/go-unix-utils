---
id: ep013-wc
title: "wc matches GNU coreutils' wc byte for byte"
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

GNU coreutils' wc: Count newlines, words, and bytes in files. go-unix-utils' wc is specified by srd005-wc, with rel03.0-uc001-wc, test-rel03.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/wc's stdout, stderr, and exit code match gwc's on every case srd005-wc specifies.

<!-- req: R1 -->
## R1 - wc

<!-- req: R1.1 -->
### R1.1

cmd/wc meets srd005-wc R1 to R2 (st029-wc-1): Default behavior (no flags); Flag behavior.

<!-- req: R1.2 -->
### R1.2

cmd/wc meets srd005-wc R3 to R6 (st030-wc-2): Multi-file output and column alignment; Stdin and special inputs; Locale handling; Exit codes.

<!-- field: non_goals -->
## Non-goals

- What srd005-wc leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/wc/... passes against gwc.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/wc/...

<!-- field: applicability -->
#### Applicability

local
