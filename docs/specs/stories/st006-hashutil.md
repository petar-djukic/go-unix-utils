---
id: st006-hashutil
title: "pkg/hashutil meets srd086-hashutil R1 to R3: Hash output formatting; Checksum verification; File processing"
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
- i_want: pkg/hashutil built as srd086-hashutil R1 to R3 specifies
- so_that: the utilities build on one shared, tested implementation
- points: 3
- rank: 6
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd086-hashutil.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd086-hashutil.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd086-hashutil.md#r3

<!-- field: problem -->
## Problem

pkg/hashutil (Shared Hash Output and Verification Library) is specified by srd086-hashutil, with the use case and test suite rel00.0-uc005-hashutil, test-rel00.0. It has no code yet, and this story builds srd086-hashutil R1 to R3.

<!-- field: goals -->
## Goals

- G1: pkg/hashutil meets srd086-hashutil R1 to R3.

<!-- req: R1 -->
## R1 - srd086-hashutil R1 to R3

<!-- req: R1.1 -->
### R1.1

pkg/hashutil meets srd086-hashutil R1: Hash output formatting (4 items).

<!-- req: R1.2 -->
### R1.2

pkg/hashutil meets srd086-hashutil R2: Checksum verification (3 items).

<!-- req: R1.3 -->
### R1.3

pkg/hashutil meets srd086-hashutil R3: File processing (2 items).

<!-- field: non_goals -->
## Non-goals

- What srd086-hashutil leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./pkg/hashutil/... passes, covering srd086-hashutil R1.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./pkg/hashutil/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

go test ./pkg/hashutil/... passes, covering srd086-hashutil R2.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./pkg/hashutil/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

go test ./pkg/hashutil/... passes, covering srd086-hashutil R3.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./pkg/hashutil/...

<!-- field: applicability -->
#### Applicability

local
