---
id: ep053-mv
title: "mv matches GNU coreutils' mv byte for byte"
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

GNU coreutils' mv: Move (rename) files; falls back to copy+delete on cross-device moves. go-unix-utils' mv is specified by srd057-mv, with rel07.1-uc002-mv, test-rel07.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/mv's stdout, stderr, and exit code match gmv's on every case srd057-mv specifies.

<!-- req: R1 -->
## R1 - mv

<!-- req: R1.1 -->
### R1.1

cmd/mv meets srd057-mv R1 to R4 (st076-mv): Basic move and rename; Overwrite control; Output control and target directory; Exit codes and differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd057-mv leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/mv/... passes against gmv.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/mv/...

<!-- field: applicability -->
#### Applicability

local
