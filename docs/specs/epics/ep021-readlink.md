---
id: ep021-readlink
title: "readlink matches GNU coreutils' readlink byte for byte"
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

GNU coreutils' readlink: Print the value of a symbolic link or canonical file name. go-unix-utils' readlink is specified by srd050-readlink, with rel04.1-uc002-readlink, test-rel04.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/readlink's stdout, stderr, and exit code match greadlink's on every case srd050-readlink specifies.

<!-- req: R1 -->
## R1 - readlink

<!-- req: R1.1 -->
### R1.1

cmd/readlink meets srd050-readlink R1 to R4 (st041-readlink): Default behavior and canonicalization; Multiple operands; Error handling; Differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd050-readlink leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/readlink/... passes against greadlink.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/readlink/...

<!-- field: applicability -->
#### Applicability

local
