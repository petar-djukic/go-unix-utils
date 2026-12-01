---
id: ep062-split
title: "split matches GNU coreutils' split byte for byte"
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

GNU coreutils' split: Split a file into pieces by line count, byte count, or N chunks. go-unix-utils' split is specified by srd067-split, with rel08.1-uc001-split, test-rel08.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/split's stdout, stderr, and exit code match gsplit's on every case srd067-split specifies.

<!-- req: R1 -->
## R1 - split

<!-- req: R1.1 -->
### R1.1

cmd/split meets srd067-split R1 to R4 (st085-split): Default behavior and line-based splitting; Byte-based and chunk-based splitting; Suffix control and additional options; Exit codes and differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd067-split leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/split/... passes against gsplit.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/split/...

<!-- field: applicability -->
#### Applicability

local
