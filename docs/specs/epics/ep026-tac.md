---
id: ep026-tac
title: "tac matches GNU coreutils' tac byte for byte"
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

GNU coreutils' tac: Concatenate files in reverse (last line first). go-unix-utils' tac is specified by srd021-tac, with rel05.0-uc002-tac, test-rel05.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/tac's stdout, stderr, and exit code match gtac's on every case srd021-tac specifies.

<!-- req: R1 -->
## R1 - tac

<!-- req: R1.1 -->
### R1.1

cmd/tac meets srd021-tac R1 to R4 (st046-tac): Core reversal behavior; Separator options (-s, -b, -r); Exit codes and SIGPIPE; Differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd021-tac leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/tac/... passes against gtac.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/tac/...

<!-- field: applicability -->
#### Applicability

local
