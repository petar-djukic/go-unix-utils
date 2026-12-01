---
id: ep103-vidir
title: "vidir matches moreutils' vidir byte for byte"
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

moreutils' vidir: Edit file and directory names in a text editor; applies renames on save. go-unix-utils' vidir is specified by srd114-vidir, with rel14.0-uc003-vidir, test-rel14.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/vidir's stdout, stderr, and exit code match vidir's on every case srd114-vidir specifies.

<!-- req: R1 -->
## R1 - vidir

<!-- req: R1.1 -->
### R1.1

cmd/vidir meets srd114-vidir R1 to R2 (st127-vidir): Directory editing; Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd114-vidir leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/vidir/... passes against vidir.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/vidir/...

<!-- field: applicability -->
#### Applicability

local
