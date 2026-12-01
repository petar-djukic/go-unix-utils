---
id: st008-encutil
title: "pkg/encutil meets srd088-encutil R1 to R3: Encoding pipeline; Decoding pipeline; File handling"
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
- i_want: pkg/encutil built as srd088-encutil R1 to R3 specifies
- so_that: the utilities build on one shared, tested implementation
- points: 3
- rank: 8
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd088-encutil.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd088-encutil.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd088-encutil.md#r3

<!-- field: problem -->
## Problem

pkg/encutil (Shared Encoding and Decoding Library) is specified by srd088-encutil, with the use case and test suite rel00.0-uc007-encutil, test-rel00.0. It has no code yet, and this story builds srd088-encutil R1 to R3.

<!-- field: goals -->
## Goals

- G1: pkg/encutil meets srd088-encutil R1 to R3.

<!-- req: R1 -->
## R1 - srd088-encutil R1 to R3

<!-- req: R1.1 -->
### R1.1

pkg/encutil meets srd088-encutil R1: Encoding pipeline (3 items).

<!-- req: R1.2 -->
### R1.2

pkg/encutil meets srd088-encutil R2: Decoding pipeline (3 items).

<!-- req: R1.3 -->
### R1.3

pkg/encutil meets srd088-encutil R3: File handling (2 items).

<!-- field: non_goals -->
## Non-goals

- What srd088-encutil leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./pkg/encutil/... passes, covering srd088-encutil R1.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./pkg/encutil/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

go test ./pkg/encutil/... passes, covering srd088-encutil R2.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./pkg/encutil/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

go test ./pkg/encutil/... passes, covering srd088-encutil R3.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./pkg/encutil/...

<!-- field: applicability -->
#### Applicability

local
