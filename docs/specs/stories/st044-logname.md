---
id: st044-logname
title: "logname meets srd053-logname R1 to R3: Default behavior; Error handling; Differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep024-logname
- as_a: user of GNU coreutils' logname
- i_want: a Go logname that behaves as glogname does for Default behavior; Error handling; Differential testing
- so_that: the Go logname replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 3
- rank: 44
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd053-logname.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd053-logname.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd053-logname.md#r3

<!-- field: problem -->
## Problem

srd053-logname specifies logname R1 to R3, and the use case and test suite (rel04.1-uc005-logname, test-rel04.1) give the flow and the differential cases. This story builds cmd/logname to meet srd053-logname R1 to R3, and its tests compare it with glogname.

<!-- field: goals -->
## Goals

- G1: cmd/logname matches glogname byte for byte on srd053-logname R1 to R3.

<!-- req: R1 -->
## R1 - srd053-logname R1 to R3

<!-- req: R1.1 -->
### R1.1

cmd/logname meets srd053-logname R1: Default behavior (2 items).

<!-- req: R1.2 -->
### R1.2

cmd/logname meets srd053-logname R2: Error handling (3 items).

<!-- req: R1.3 -->
### R1.3

cmd/logname meets srd053-logname R3: Differential testing (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd053-logname leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/logname's differential tests for srd053-logname R1 pass against glogname.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/logname/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/logname's differential tests for srd053-logname R2 pass against glogname.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/logname/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/logname's differential tests for srd053-logname R3 pass against glogname.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/logname/...

<!-- field: applicability -->
#### Applicability

local
