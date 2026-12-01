---
id: ep104-ts
title: "ts matches moreutils' ts byte for byte"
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

moreutils' ts: Timestamp each line of stdin; -i/-s elapsed modes; -r relative conversion. go-unix-utils' ts is specified by srd004-ts, with rel15.0-uc001-ts, test-rel15.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/ts's stdout, stderr, and exit code match ts's on every case srd004-ts specifies.

<!-- req: R1 -->
## R1 - ts

<!-- req: R1.1 -->
### R1.1

cmd/ts meets srd004-ts R1 to R2 (st128-ts-1): Default behavior (no flags); Custom format string.

<!-- req: R1.2 -->
### R1.2

cmd/ts meets srd004-ts R3 to R6 (st129-ts-2): Incremental mode (-i); Elapsed-since-start mode (-s); Monotonic clock mode (-m); Relative-time parsing and age output.

<!-- req: R1.3 -->
### R1.3

cmd/ts meets srd004-ts R10 to R9 (st130-ts-3): Relative-time format override and integration; Exit codes and error handling; Environment; Differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd004-ts leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/ts/... passes against ts.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)
- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/ts/...

<!-- field: applicability -->
#### Applicability

local
