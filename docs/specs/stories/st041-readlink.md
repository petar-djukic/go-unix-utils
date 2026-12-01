---
id: st041-readlink
title: "readlink meets srd050-readlink R1 to R4: Default behavior and canonicalization; Multiple operands; Error handling; Differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep021-readlink
- as_a: user of GNU coreutils' readlink
- i_want: a Go readlink that behaves as greadlink does for Default behavior and canonicalization; Multiple operands; Error handling; Differential testing
- so_that: the Go readlink replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 41
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd050-readlink.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd050-readlink.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd050-readlink.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd050-readlink.md#r4

<!-- field: problem -->
## Problem

srd050-readlink specifies readlink R1 to R4, and the use case and test suite (rel04.1-uc002-readlink, test-rel04.1) give the flow and the differential cases. This story builds cmd/readlink to meet srd050-readlink R1 to R4, and its tests compare it with greadlink.

<!-- field: goals -->
## Goals

- G1: cmd/readlink matches greadlink byte for byte on srd050-readlink R1 to R4.

<!-- req: R1 -->
## R1 - srd050-readlink R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/readlink meets srd050-readlink R1: Default behavior and canonicalization (6 items).

<!-- req: R1.2 -->
### R1.2

cmd/readlink meets srd050-readlink R2: Multiple operands (2 items).

<!-- req: R1.3 -->
### R1.3

cmd/readlink meets srd050-readlink R3: Error handling (2 items).

<!-- req: R1.4 -->
### R1.4

cmd/readlink meets srd050-readlink R4: Differential testing (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd050-readlink leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/readlink's differential tests for srd050-readlink R1 pass against greadlink.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/readlink/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/readlink's differential tests for srd050-readlink R2 pass against greadlink.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/readlink/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/readlink's differential tests for srd050-readlink R3 pass against greadlink.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/readlink/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/readlink's differential tests for srd050-readlink R4 pass against greadlink.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/readlink/...

<!-- field: applicability -->
#### Applicability

local
