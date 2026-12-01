---
id: ep060-factor
title: "factor matches GNU coreutils' factor byte for byte"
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

GNU coreutils' factor: Print the prime factorization of each integer argument. go-unix-utils' factor is specified by srd065-factor, with rel08.0-uc006-factor, test-rel08.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/factor's stdout, stderr, and exit code match gfactor's on every case srd065-factor specifies.

<!-- req: R1 -->
## R1 - factor

<!-- req: R1.1 -->
### R1.1

cmd/factor meets srd065-factor R1 to R4 (st083-factor): Core factorization behavior; Stdin mode and input handling; Help, version, and output; Exit codes and differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd065-factor leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/factor/... passes against gfactor.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/factor/...

<!-- field: applicability -->
#### Applicability

local
