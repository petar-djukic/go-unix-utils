---
id: ep043-unlink
title: "unlink matches GNU coreutils' unlink byte for byte"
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

GNU coreutils' unlink: Call the unlink syscall to remove a single file. go-unix-utils' unlink is specified by srd038-unlink, with rel06.0-uc005-unlink, test-rel06.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/unlink's stdout, stderr, and exit code match gunlink's on every case srd038-unlink specifies.

<!-- req: R1 -->
## R1 - unlink

<!-- req: R1.1 -->
### R1.1

cmd/unlink meets srd038-unlink R1 to R3 (st065-unlink): Basic operation; Error handling; Differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd038-unlink leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/unlink/... passes against gunlink.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/unlink/...

<!-- field: applicability -->
#### Applicability

local
