---
id: ep040-rmdir
title: "rmdir matches GNU coreutils' rmdir byte for byte"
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

GNU coreutils' rmdir: Remove empty directories; remove parent directories with -p. go-unix-utils' rmdir is specified by srd035-rmdir, with rel06.0-uc002-rmdir, test-rel06.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/rmdir's stdout, stderr, and exit code match grmdir's on every case srd035-rmdir specifies.

<!-- req: R1 -->
## R1 - rmdir

<!-- req: R1.1 -->
### R1.1

cmd/rmdir meets srd035-rmdir R1 to R4 (st060-rmdir): Basic empty directory removal; Parent removal (-p, --parents); Error handling and verbosity; Differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd035-rmdir leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/rmdir/... passes against grmdir.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/rmdir/...

<!-- field: applicability -->
#### Applicability

local
