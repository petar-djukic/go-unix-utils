---
id: ep091-shred
title: "shred matches GNU coreutils' shred byte for byte"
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

GNU coreutils' shred: Overwrite a file multiple times to make recovery harder; optionally delete. go-unix-utils' shred is specified by srd099-shred, with rel12.0-uc001-shred, test-rel12.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/shred's stdout, stderr, and exit code match gshred's on every case srd099-shred specifies.

<!-- req: R1 -->
## R1 - shred

<!-- req: R1.1 -->
### R1.1

cmd/shred meets srd099-shred R1 to R3 (st114-shred): Overwrite behavior; Output and size control; Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd099-shred leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/shred/... passes against gshred.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/shred/...

<!-- field: applicability -->
#### Applicability

local
