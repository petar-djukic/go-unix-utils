---
id: ep044-env
title: "env matches GNU coreutils' env byte for byte"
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

GNU coreutils' env: Run a program in a modified environment; unset or set variables. go-unix-utils' env is specified by srd039-env, with rel06.1-uc001-env, test-rel06.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/env's stdout, stderr, and exit code match genv's on every case srd039-env specifies.

<!-- req: R1 -->
## R1 - env

<!-- req: R1.1 -->
### R1.1

cmd/env meets srd039-env R1 to R4 (st066-env): Default behavior; Environment modification; Output formatting and exit codes; Differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd039-env leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/env/... passes against genv.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/env/...

<!-- field: applicability -->
#### Applicability

local
