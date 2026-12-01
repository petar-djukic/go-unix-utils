---
id: ep058-timeout
title: "timeout matches GNU coreutils' timeout byte for byte"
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

GNU coreutils' timeout: Run a command with a time limit; send a signal on expiry. go-unix-utils' timeout is specified by srd063-timeout, with rel08.0-uc004-timeout, test-rel08.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/timeout's stdout, stderr, and exit code match gtimeout's on every case srd063-timeout specifies.

<!-- req: R1 -->
## R1 - timeout

<!-- req: R1.1 -->
### R1.1

cmd/timeout meets srd063-timeout R1 to R4 (st081-timeout): Core timeout behavior; Signal selection and kill-after; Exit codes; Differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd063-timeout leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/timeout/... passes against gtimeout.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/timeout/...

<!-- field: applicability -->
#### Applicability

local
