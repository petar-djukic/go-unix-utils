---
id: st007-sizeparse
title: "pkg/sizeparse meets srd087-sizeparse R1 to R3: Size parsing; Extended parsing options; Constraints"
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
- i_want: pkg/sizeparse built as srd087-sizeparse R1 to R3 specifies
- so_that: the utilities build on one shared, tested implementation
- points: 3
- rank: 7
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd087-sizeparse.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd087-sizeparse.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd087-sizeparse.md#r3

<!-- field: problem -->
## Problem

pkg/sizeparse (Size String Parser with Unit Suffixes) is specified by srd087-sizeparse, with the use case and test suite rel00.0-uc006-sizeparse, test-rel00.0. It has no code yet, and this story builds srd087-sizeparse R1 to R3.

<!-- field: goals -->
## Goals

- G1: pkg/sizeparse meets srd087-sizeparse R1 to R3.

<!-- req: R1 -->
## R1 - srd087-sizeparse R1 to R3

<!-- req: R1.1 -->
### R1.1

pkg/sizeparse meets srd087-sizeparse R1: Size parsing (4 items).

<!-- req: R1.2 -->
### R1.2

pkg/sizeparse meets srd087-sizeparse R2: Extended parsing options (2 items).

<!-- req: R1.3 -->
### R1.3

pkg/sizeparse meets srd087-sizeparse R3: Constraints (2 items).

<!-- field: non_goals -->
## Non-goals

- What srd087-sizeparse leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./pkg/sizeparse/... passes, covering srd087-sizeparse R1.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./pkg/sizeparse/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

go test ./pkg/sizeparse/... passes, covering srd087-sizeparse R2.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./pkg/sizeparse/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

go test ./pkg/sizeparse/... passes, covering srd087-sizeparse R3.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./pkg/sizeparse/...

<!-- field: applicability -->
#### Applicability

local
