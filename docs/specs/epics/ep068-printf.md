---
id: ep068-printf
title: "printf matches GNU coreutils' printf byte for byte"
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

GNU coreutils' printf: Format and print data per a format string; subset of C printf. go-unix-utils' printf is specified by srd073-printf, with rel08.1-uc007-printf, test-rel08.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/printf's stdout, stderr, and exit code match gprintf's on every case srd073-printf specifies.

<!-- req: R1 -->
## R1 - printf

<!-- req: R1.1 -->
### R1.1

cmd/printf meets srd073-printf R1 to R4 (st091-printf): Format string and conversion specifiers; Width, precision, and flags; Escape sequences and argument handling; Exit codes and differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd073-printf leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/printf/... passes against gprintf.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/printf/...

<!-- field: applicability -->
#### Applicability

local
