---
id: st031-uname
title: "uname meets srd044-uname R1 to R4: Individual information flags; Combined output; Error handling; Differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep014-uname
- as_a: user of GNU coreutils' uname
- i_want: a Go uname that behaves as guname does for Individual information flags; Combined output; Error handling; Differential testing
- so_that: the Go uname replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 31
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd044-uname.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd044-uname.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd044-uname.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd044-uname.md#r4

<!-- field: problem -->
## Problem

srd044-uname specifies uname R1 to R4, and the use case and test suite (rel03.1-uc001-uname, test-rel03.1) give the flow and the differential cases. This story builds cmd/uname to meet srd044-uname R1 to R4, and its tests compare it with guname.

<!-- field: goals -->
## Goals

- G1: cmd/uname matches guname byte for byte on srd044-uname R1 to R4.

<!-- req: R1 -->
## R1 - srd044-uname R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/uname meets srd044-uname R1: Individual information flags (9 items).

<!-- req: R1.2 -->
### R1.2

cmd/uname meets srd044-uname R2: Combined output (2 items).

<!-- req: R1.3 -->
### R1.3

cmd/uname meets srd044-uname R3: Error handling (2 items).

<!-- req: R1.4 -->
### R1.4

cmd/uname meets srd044-uname R4: Differential testing (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd044-uname leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/uname's differential tests for srd044-uname R1 pass against guname.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/uname/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/uname's differential tests for srd044-uname R2 pass against guname.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/uname/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/uname's differential tests for srd044-uname R3 pass against guname.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/uname/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/uname's differential tests for srd044-uname R4 pass against guname.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/uname/...

<!-- field: applicability -->
#### Applicability

local
