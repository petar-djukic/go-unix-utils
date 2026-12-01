---
id: ep023-tty
title: "tty matches GNU coreutils' tty byte for byte"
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

GNU coreutils' tty: Print the file name of the terminal connected to stdin. go-unix-utils' tty is specified by srd052-tty, with rel04.1-uc004-tty, test-rel04.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/tty's stdout, stderr, and exit code match gtty's on every case srd052-tty specifies.

<!-- req: R1 -->
## R1 - tty

<!-- req: R1.1 -->
### R1.1

cmd/tty meets srd052-tty R1 to R3 (st043-tty): Default behavior and silent mode; Error handling; Differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd052-tty leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/tty/... passes against gtty.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/tty/...

<!-- field: applicability -->
#### Applicability

local
