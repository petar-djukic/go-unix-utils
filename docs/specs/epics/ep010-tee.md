---
id: ep010-tee
title: "tee matches GNU coreutils' tee byte for byte"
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

GNU coreutils' tee: Read stdin and write to stdout and files simultaneously. go-unix-utils' tee is specified by srd017-tee, with rel02.1-uc001-tee, test-rel02.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/tee's stdout, stderr, and exit code match gtee's on every case srd017-tee specifies.

<!-- req: R1 -->
## R1 - tee

<!-- req: R1.1 -->
### R1.1

cmd/tee meets srd017-tee R1 to R4 (st024-tee): Core copy behavior; Append mode (-a) and SIGINT suppression (-i); Error handling and exit codes; Differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd017-tee leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/tee/... passes against gtee.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/tee/...

<!-- field: applicability -->
#### Applicability

local
