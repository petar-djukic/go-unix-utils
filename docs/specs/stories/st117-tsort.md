---
id: st117-tsort
title: "tsort meets srd102-tsort R1 to R2: Topological sorting; Exit codes and SIGPIPE"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep094-tsort
- as_a: user of GNU coreutils' tsort
- i_want: a Go tsort that behaves as gtsort does for Topological sorting; Exit codes and SIGPIPE
- so_that: the Go tsort replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 3
- rank: 117
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd102-tsort.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd102-tsort.md#r2

<!-- field: problem -->
## Problem

srd102-tsort specifies tsort R1 to R2, and the use case and test suite (rel12.1-uc001-tsort, test-rel12.1) give the flow and the differential cases. This story builds cmd/tsort to meet srd102-tsort R1 to R2, and its tests compare it with gtsort.

<!-- field: goals -->
## Goals

- G1: cmd/tsort matches gtsort byte for byte on srd102-tsort R1 to R2.

<!-- req: R1 -->
## R1 - srd102-tsort R1 to R2

<!-- req: R1.1 -->
### R1.1

cmd/tsort meets srd102-tsort R1: Topological sorting (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/tsort meets srd102-tsort R2: Exit codes and SIGPIPE (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd102-tsort leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/tsort's differential tests for srd102-tsort R1 pass against gtsort.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/tsort/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/tsort's differential tests for srd102-tsort R2 pass against gtsort.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/tsort/...

<!-- field: applicability -->
#### Applicability

local
