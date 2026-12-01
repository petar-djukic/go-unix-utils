---
id: ep051-tail
title: "tail matches GNU coreutils' tail byte for byte"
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

GNU coreutils' tail: Print the last N lines or bytes; follow a file with -f. go-unix-utils' tail is specified by srd055-tail, with rel07.0-uc003-tail, test-rel07.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/tail's stdout, stderr, and exit code match gtail's on every case srd055-tail specifies.

<!-- req: R1 -->
## R1 - tail

<!-- req: R1.1 -->
### R1.1

cmd/tail meets srd055-tail R1 to R4 (st074-tail): Line-count mode (default and -n); Byte-count mode (-c); Multi-file output and headers; Exit codes and differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd055-tail leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/tail/... passes against gtail.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/tail/...

<!-- field: applicability -->
#### Applicability

local
