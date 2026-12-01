---
id: st110-nohup
title: "nohup meets srd095-nohup R1 to R2: SIGHUP immunity and output redirection; Exit codes"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep087-nohup
- as_a: user of GNU coreutils' nohup
- i_want: a Go nohup that behaves as gnohup does for SIGHUP immunity and output redirection; Exit codes
- so_that: the Go nohup replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 3
- rank: 110
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd095-nohup.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd095-nohup.md#r2

<!-- field: problem -->
## Problem

srd095-nohup specifies nohup R1 to R2, and the use case and test suite (rel11.0-uc004-nohup, test-rel11.0) give the flow and the differential cases. This story builds cmd/nohup to meet srd095-nohup R1 to R2, and its tests compare it with gnohup.

<!-- field: goals -->
## Goals

- G1: cmd/nohup matches gnohup byte for byte on srd095-nohup R1 to R2.

<!-- req: R1 -->
## R1 - srd095-nohup R1 to R2

<!-- req: R1.1 -->
### R1.1

cmd/nohup meets srd095-nohup R1: SIGHUP immunity and output redirection (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/nohup meets srd095-nohup R2: Exit codes (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd095-nohup leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/nohup's differential tests for srd095-nohup R1 pass against gnohup.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/nohup/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/nohup's differential tests for srd095-nohup R2 pass against gnohup.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/nohup/...

<!-- field: applicability -->
#### Applicability

local
