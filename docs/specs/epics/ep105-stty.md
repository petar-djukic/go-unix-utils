---
id: ep105-stty
title: "stty matches GNU coreutils' stty byte for byte"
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

GNU coreutils' stty: Change and print terminal line settings (baud rate, echo, signals, etc.). go-unix-utils' stty is specified by srd105-stty, with rel15.0-uc002-stty, test-rel15.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/stty's stdout, stderr, and exit code match gstty's on every case srd105-stty specifies.

<!-- req: R1 -->
## R1 - stty

<!-- req: R1.1 -->
### R1.1

cmd/stty meets srd105-stty R1 to R7 (st131-stty): Default display; All settings display; Save/restore and device; Change settings; Special characters; Combination and speed settings; Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd105-stty leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/stty/... passes against gstty.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/stty/...

<!-- field: applicability -->
#### Applicability

local
