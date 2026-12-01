---
id: ep086-nice
title: "nice matches GNU coreutils' nice byte for byte"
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

GNU coreutils' nice: Run a command with modified scheduling priority. go-unix-utils' nice is specified by srd094-nice, with rel11.0-uc003-nice, test-rel11.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/nice's stdout, stderr, and exit code match gnice's on every case srd094-nice specifies.

<!-- req: R1 -->
## R1 - nice

<!-- req: R1.1 -->
### R1.1

cmd/nice meets srd094-nice R1 to R2 (st109-nice): Priority adjustment; Exit codes.

<!-- field: non_goals -->
## Non-goals

- What srd094-nice leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/nice/... passes against gnice.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/nice/...

<!-- field: applicability -->
#### Applicability

local
