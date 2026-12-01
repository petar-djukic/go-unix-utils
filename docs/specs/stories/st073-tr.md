---
id: st073-tr
title: "tr meets srd054-tr R1 to R4: Character translation; Delete and squeeze modes; Character class translation pairs; Exit codes and differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep050-tr
- as_a: user of GNU coreutils' tr
- i_want: a Go tr that behaves as gtr does for Character translation; Delete and squeeze modes; Character class translation pairs; Exit codes and differential testing
- so_that: the Go tr replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 73
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd054-tr.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd054-tr.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd054-tr.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd054-tr.md#r4

<!-- field: problem -->
## Problem

srd054-tr specifies tr R1 to R4, and the use case and test suite (rel07.0-uc002-tr, test-rel07.0) give the flow and the differential cases. This story builds cmd/tr to meet srd054-tr R1 to R4, and its tests compare it with gtr.

<!-- field: goals -->
## Goals

- G1: cmd/tr matches gtr byte for byte on srd054-tr R1 to R4.

<!-- req: R1 -->
## R1 - srd054-tr R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/tr meets srd054-tr R1: Character translation (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/tr meets srd054-tr R2: Delete and squeeze modes (4 items).

<!-- req: R1.3 -->
### R1.3

cmd/tr meets srd054-tr R3: Character class translation pairs (3 items).

<!-- req: R1.4 -->
### R1.4

cmd/tr meets srd054-tr R4: Exit codes and differential testing (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd054-tr leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/tr's differential tests for srd054-tr R1 pass against gtr.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/tr/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/tr's differential tests for srd054-tr R2 pass against gtr.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/tr/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/tr's differential tests for srd054-tr R3 pass against gtr.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/tr/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/tr's differential tests for srd054-tr R4 pass against gtr.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/tr/...

<!-- field: applicability -->
#### Applicability

local
