---
id: ep050-tr
title: "tr matches GNU coreutils' tr byte for byte"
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

GNU coreutils' tr: Translate or delete characters; squeeze repeated characters with -s. go-unix-utils' tr is specified by srd054-tr, with rel07.0-uc002-tr, test-rel07.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/tr's stdout, stderr, and exit code match gtr's on every case srd054-tr specifies.

<!-- req: R1 -->
## R1 - tr

<!-- req: R1.1 -->
### R1.1

cmd/tr meets srd054-tr R1 to R4 (st073-tr): Character translation; Delete and squeeze modes; Character class translation pairs; Exit codes and differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd054-tr leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/tr/... passes against gtr.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/tr/...

<!-- field: applicability -->
#### Applicability

local
