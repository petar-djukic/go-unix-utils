---
id: st004-format-1
title: "pkg/format meets srd003-format R1 to R2: Column alignment; ANSI color"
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
- i_want: pkg/format built as srd003-format R1 to R2 specifies
- so_that: the utilities build on one shared, tested implementation
- points: 5
- rank: 4
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd003-format.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd003-format.md#r2

<!-- field: problem -->
## Problem

pkg/format (Output Formatting) is specified by srd003-format, with the use case and test suite rel00.0-uc002-format, test-rel00.0. It has no code yet, and this story builds srd003-format R1 to R2, part of the package's 2 stories.

<!-- field: goals -->
## Goals

- G1: pkg/format meets srd003-format R1 to R2.

<!-- req: R1 -->
## R1 - srd003-format R1 to R2

<!-- req: R1.1 -->
### R1.1

pkg/format meets srd003-format R1: Column alignment (4 items).

<!-- req: R1.2 -->
### R1.2

pkg/format meets srd003-format R2: ANSI color (7 items).

<!-- field: non_goals -->
## Non-goals

- The requirement groups of srd003-format outside R1 to R2, which the package's other stories hold.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./pkg/format/... passes, covering srd003-format R1.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./pkg/format/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

go test ./pkg/format/... passes, covering srd003-format R2.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./pkg/format/...

<!-- field: applicability -->
#### Applicability

local
