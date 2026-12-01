---
id: ep011-head
title: "head matches GNU coreutils' head byte for byte"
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

GNU coreutils' head: Print the first N lines or bytes of each file. go-unix-utils' head is specified by srd018-head, with rel02.2-uc001-head, test-rel02.2, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/head's stdout, stderr, and exit code match ghead's on every case srd018-head specifies.

<!-- req: R1 -->
## R1 - head

<!-- req: R1.1 -->
### R1.1

cmd/head meets srd018-head R1 to R2 (st025-head-1): Line-count mode (default and -n); Byte-count mode (-c).

<!-- req: R1.2 -->
### R1.2

cmd/head meets srd018-head R3 to R4 (st026-head-2): Multi-file output and headers; Exit codes and differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd018-head leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/head/... passes against ghead.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/head/...

<!-- field: applicability -->
#### Applicability

local
