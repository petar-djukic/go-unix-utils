---
id: ep045-printenv
title: "printenv matches GNU coreutils' printenv byte for byte"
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

GNU coreutils' printenv: Print environment variables; value of a specific variable optionally. go-unix-utils' printenv is specified by srd040-printenv, with rel06.1-uc002-printenv, test-rel06.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/printenv's stdout, stderr, and exit code match gprintenv's on every case srd040-printenv specifies.

<!-- req: R1 -->
## R1 - printenv

<!-- req: R1.1 -->
### R1.1

cmd/printenv meets srd040-printenv R1 to R3 (st067-printenv): Default behavior; Output formatting and exit codes; Differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd040-printenv leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/printenv/... passes against gprintenv.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/printenv/...

<!-- field: applicability -->
#### Applicability

local
