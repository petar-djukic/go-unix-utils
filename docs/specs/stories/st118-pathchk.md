---
id: st118-pathchk
title: "pathchk meets srd103-pathchk R1 to R2: Pathname checking; Exit codes and SIGPIPE"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep095-pathchk
- as_a: user of GNU coreutils' pathchk
- i_want: a Go pathchk that behaves as gpathchk does for Pathname checking; Exit codes and SIGPIPE
- so_that: the Go pathchk replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 3
- rank: 118
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd103-pathchk.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd103-pathchk.md#r2

<!-- field: problem -->
## Problem

srd103-pathchk specifies pathchk R1 to R2, and the use case and test suite (rel12.1-uc002-pathchk, test-rel12.1) give the flow and the differential cases. This story builds cmd/pathchk to meet srd103-pathchk R1 to R2, and its tests compare it with gpathchk.

<!-- field: goals -->
## Goals

- G1: cmd/pathchk matches gpathchk byte for byte on srd103-pathchk R1 to R2.

<!-- req: R1 -->
## R1 - srd103-pathchk R1 to R2

<!-- req: R1.1 -->
### R1.1

cmd/pathchk meets srd103-pathchk R1: Pathname checking (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/pathchk meets srd103-pathchk R2: Exit codes and SIGPIPE (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd103-pathchk leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/pathchk's differential tests for srd103-pathchk R1 pass against gpathchk.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/pathchk/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/pathchk's differential tests for srd103-pathchk R2 pass against gpathchk.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/pathchk/...

<!-- field: applicability -->
#### Applicability

local
