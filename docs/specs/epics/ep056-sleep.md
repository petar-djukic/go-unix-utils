---
id: ep056-sleep
title: "sleep matches GNU coreutils' sleep byte for byte"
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

GNU coreutils' sleep: Delay execution for a specified duration (seconds, minutes, hours, days). go-unix-utils' sleep is specified by srd061-sleep, with rel08.0-uc002-sleep, test-rel08.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/sleep's stdout, stderr, and exit code match gsleep's on every case srd061-sleep specifies.

<!-- req: R1 -->
## R1 - sleep

<!-- req: R1.1 -->
### R1.1

cmd/sleep meets srd061-sleep R1 to R4 (st079-sleep): Core sleep behavior; Input validation and error handling; Signal handling and output; Exit codes and differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd061-sleep leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/sleep/... passes against gsleep.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/sleep/...

<!-- field: applicability -->
#### Applicability

local
