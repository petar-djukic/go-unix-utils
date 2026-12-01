---
id: ep098-dir
title: "dir matches GNU coreutils' dir byte for byte"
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

GNU coreutils' dir: Like ls but defaults to vertical column format (ls --format=vertical). go-unix-utils' dir is specified by srd107-dir, with rel13.0-uc002-dir, test-rel13.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/dir's stdout, stderr, and exit code match gdir's on every case srd107-dir specifies.

<!-- req: R1 -->
## R1 - dir

<!-- req: R1.1 -->
### R1.1

cmd/dir meets srd107-dir R1 to R2 (st122-dir): Default behavior and output format; Exit codes and signal handling.

<!-- field: non_goals -->
## Non-goals

- What srd107-dir leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/dir/... passes against gdir.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/dir/...

<!-- field: applicability -->
#### Applicability

local
