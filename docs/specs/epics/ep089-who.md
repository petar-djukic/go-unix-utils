---
id: ep089-who
title: "who matches GNU coreutils' who byte for byte"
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

GNU coreutils' who: Show who is logged on; reads utmp/utmpx. go-unix-utils' who is specified by srd097-who, with rel11.1-uc002-who, test-rel11.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/who's stdout, stderr, and exit code match gwho's on every case srd097-who specifies.

<!-- req: R1 -->
## R1 - who

<!-- req: R1.1 -->
### R1.1

cmd/who meets srd097-who R1 to R3 (st112-who): Default user listing; Display options; Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd097-who leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/who/... passes against gwho.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/who/...

<!-- field: applicability -->
#### Applicability

local
