---
id: ep031-cut
title: "cut matches GNU coreutils' cut byte for byte"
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

GNU coreutils' cut: Remove sections from lines by byte, character, or field delimiter. go-unix-utils' cut is specified by srd026-cut, with rel05.2-uc001-cut, test-rel05.2, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/cut's stdout, stderr, and exit code match gcut's on every case srd026-cut specifies.

<!-- req: R1 -->
## R1 - cut

<!-- req: R1.1 -->
### R1.1

cmd/cut meets srd026-cut R1 to R4 (st051-cut): Byte and character selection (-b, -c); Field selection (-f, -d, -s); Complement mode (--complement); Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd026-cut leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/cut/... passes against gcut.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/cut/...

<!-- field: applicability -->
#### Applicability

local
