---
id: ep007-yes
title: "yes matches GNU coreutils' yes byte for byte"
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

GNU coreutils' yes: Repeatedly output a string (default 'y') until killed. go-unix-utils' yes is specified by srd012-yes, with rel02.0-uc003-yes, test-rel02.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/yes's stdout, stderr, and exit code match gyes's on every case srd012-yes specifies.

<!-- req: R1 -->
## R1 - yes

<!-- req: R1.1 -->
### R1.1

cmd/yes meets srd012-yes R1 to R4 (st021-yes): Core output behavior; Output buffering and performance; Exit codes and signal handling; Differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd012-yes leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/yes/... passes against gyes.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/yes/...

<!-- field: applicability -->
#### Applicability

local
