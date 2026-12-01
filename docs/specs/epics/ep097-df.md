---
id: ep097-df
title: "df matches GNU coreutils' df byte for byte"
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

GNU coreutils' df: Report filesystem disk space usage for mounted filesystems. go-unix-utils' df is specified by srd106-df, with rel13.0-uc001-df, test-rel13.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/df's stdout, stderr, and exit code match gdf's on every case srd106-df specifies.

<!-- req: R1 -->
## R1 - df

<!-- req: R1.1 -->
### R1.1

cmd/df meets srd106-df R1 to R2 (st120-df-1): Default output formatting; Human-readable and SI output.

<!-- req: R1.2 -->
### R1.2

cmd/df meets srd106-df R3 to R4 (st121-df-2): Filesystem type, inode display, and column selection; Exit codes and signal handling.

<!-- field: non_goals -->
## Non-goals

- What srd106-df leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/df/... passes against gdf.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/df/...

<!-- field: applicability -->
#### Applicability

local
