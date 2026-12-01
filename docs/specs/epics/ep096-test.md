---
id: ep096-test
title: "test matches GNU coreutils' test byte for byte"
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

GNU coreutils' test: Evaluate conditional expressions; return 0 (true) or 1 (false). go-unix-utils' test is specified by srd104-test, with rel12.1-uc003-test, test-rel12.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/test's stdout, stderr, and exit code match gtest's on every case srd104-test specifies.

<!-- req: R1 -->
## R1 - test

<!-- req: R1.1 -->
### R1.1

cmd/test meets srd104-test R1 to R4 (st119-test): File tests; String and integer tests; Logical operators; Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd104-test leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/test/... passes against gtest.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/test/...

<!-- field: applicability -->
#### Applicability

local
