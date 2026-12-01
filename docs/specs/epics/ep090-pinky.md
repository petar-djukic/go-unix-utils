---
id: ep090-pinky
title: "pinky matches GNU coreutils' pinky byte for byte"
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

GNU coreutils' pinky: Lightweight finger; show user information. go-unix-utils' pinky is specified by srd098-pinky, with rel11.1-uc003-pinky, test-rel11.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/pinky's stdout, stderr, and exit code match gpinky's on every case srd098-pinky specifies.

<!-- req: R1 -->
## R1 - pinky

<!-- req: R1.1 -->
### R1.1

cmd/pinky meets srd098-pinky R1 to R3 (st113-pinky): Short format (default); Long format and field control; Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd098-pinky leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/pinky/... passes against gpinky.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/pinky/...

<!-- field: applicability -->
#### Applicability

local
