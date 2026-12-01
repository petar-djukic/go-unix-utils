---
id: ep065-fmt
title: "fmt matches GNU coreutils' fmt byte for byte"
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

GNU coreutils' fmt: Simple text formatter that fills and joins short lines. go-unix-utils' fmt is specified by srd070-fmt, with rel08.1-uc004-fmt, test-rel08.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/fmt's stdout, stderr, and exit code match gfmt's on every case srd070-fmt specifies.

<!-- req: R1 -->
## R1 - fmt

<!-- req: R1.1 -->
### R1.1

cmd/fmt meets srd070-fmt R1 to R13 (st088-fmt): Default formatting; Blank line handling; Indentation preservation; File and stdin input; Width control; Goal width; Word boundaries; Space collapsing; Split-only mode; Uniform spacing; Prefix mode; Tagged-paragraph mode; Exit codes and differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd070-fmt leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/fmt/... passes against gfmt.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/fmt/...

<!-- field: applicability -->
#### Applicability

local
