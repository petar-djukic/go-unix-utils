---
id: st002-testutils-2
title: "pkg/testutils meets srd001-testutils R3 to R5: Comparison and reporting; Normalization hooks; File-state comparison"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep001-foundation
- as_a: coding agent building a go-unix-utils utility
- i_want: pkg/testutils built as srd001-testutils R3 to R5 specifies
- so_that: the utilities build on one shared, tested implementation
- points: 5
- rank: 2
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd001-testutils.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd001-testutils.md#r4
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd001-testutils.md#r5
- depends_on:
  1. st001-testutils-1

<!-- field: problem -->
## Problem

pkg/testutils (Differential Testing Harness) is specified by srd001-testutils, with the use case and test suite rel00.0-uc004-testutils, test-rel00.0. It has no code yet, and this story builds srd001-testutils R3 to R5, part of the package's 2 stories.

<!-- field: goals -->
## Goals

- G1: pkg/testutils meets srd001-testutils R3 to R5.

<!-- req: R1 -->
## R1 - srd001-testutils R3 to R5

<!-- req: R1.1 -->
### R1.1

pkg/testutils meets srd001-testutils R3: Comparison and reporting (6 items).

<!-- req: R1.2 -->
### R1.2

pkg/testutils meets srd001-testutils R4: Normalization hooks (4 items).

<!-- req: R1.3 -->
### R1.3

pkg/testutils meets srd001-testutils R5: File-state comparison (2 items).

<!-- field: non_goals -->
## Non-goals

- The requirement groups of srd001-testutils outside R3 to R5, which the package's other stories hold.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./pkg/testutils/... passes, covering srd001-testutils R3.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./pkg/testutils/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

go test ./pkg/testutils/... passes, covering srd001-testutils R4.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./pkg/testutils/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

go test ./pkg/testutils/... passes, covering srd001-testutils R5.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./pkg/testutils/...

<!-- field: applicability -->
#### Applicability

local
