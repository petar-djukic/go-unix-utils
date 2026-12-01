---
id: ep099-vdir
title: "vdir matches GNU coreutils' vdir byte for byte"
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

GNU coreutils' vdir: Like ls but defaults to long format (ls --format=long). go-unix-utils' vdir is specified by srd108-vdir, with rel13.0-uc003-vdir, test-rel13.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/vdir's stdout, stderr, and exit code match gvdir's on every case srd108-vdir specifies.

<!-- req: R1 -->
## R1 - vdir

<!-- req: R1.1 -->
### R1.1

cmd/vdir meets srd108-vdir R1 to R2 (st123-vdir): Default behavior and output format; Exit codes and signal handling.

<!-- field: non_goals -->
## Non-goals

- What srd108-vdir leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/vdir/... passes against gvdir.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/vdir/...

<!-- field: applicability -->
#### Applicability

local
