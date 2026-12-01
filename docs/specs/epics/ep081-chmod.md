---
id: ep081-chmod
title: "chmod matches GNU coreutils' chmod byte for byte"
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

GNU coreutils' chmod: Change file mode bits (permissions). go-unix-utils' chmod is specified by srd089-chmod, with rel10.1-uc001-chmod, test-rel10.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/chmod's stdout, stderr, and exit code match gchmod's on every case srd089-chmod specifies.

<!-- req: R1 -->
## R1 - chmod

<!-- req: R1.1 -->
### R1.1

cmd/chmod meets srd089-chmod R1 to R4 (st104-chmod): Mode specification; Recursive and output control; Special mode bits and reference; Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd089-chmod leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/chmod/... passes against gchmod.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/chmod/...

<!-- field: applicability -->
#### Applicability

local
