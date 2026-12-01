---
id: ep078-truncate
title: "truncate matches GNU coreutils' truncate byte for byte"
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

GNU coreutils' truncate: Shrink or extend a file to a given size. go-unix-utils' truncate is specified by srd083-truncate, with rel10.0-uc002-truncate, test-rel10.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/truncate's stdout, stderr, and exit code match gtruncate's on every case srd083-truncate specifies.

<!-- req: R1 -->
## R1 - truncate

<!-- req: R1.1 -->
### R1.1

cmd/truncate meets srd083-truncate R1 to R3 (st101-truncate): Size specification; Reference file; Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd083-truncate leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/truncate/... passes against gtruncate.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/truncate/...

<!-- field: applicability -->
#### Applicability

local
