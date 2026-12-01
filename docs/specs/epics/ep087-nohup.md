---
id: ep087-nohup
title: "nohup matches GNU coreutils' nohup byte for byte"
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

GNU coreutils' nohup: Run a command immune to hangups; redirect stdout/stderr if TTY. go-unix-utils' nohup is specified by srd095-nohup, with rel11.0-uc004-nohup, test-rel11.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/nohup's stdout, stderr, and exit code match gnohup's on every case srd095-nohup specifies.

<!-- req: R1 -->
## R1 - nohup

<!-- req: R1.1 -->
### R1.1

cmd/nohup meets srd095-nohup R1 to R2 (st110-nohup): SIGHUP immunity and output redirection; Exit codes.

<!-- field: non_goals -->
## Non-goals

- What srd095-nohup leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/nohup/... passes against gnohup.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/nohup/...

<!-- field: applicability -->
#### Applicability

local
