---
id: st089-numfmt
title: "numfmt meets srd071-numfmt R1 to R4: Default behavior and output conversion; Format control; Field selection and header; Exit codes and differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep066-numfmt
- as_a: user of GNU coreutils' numfmt
- i_want: a Go numfmt that behaves as gnumfmt does for Default behavior and output conversion; Format control; Field selection and header; Exit codes and differential testing
- so_that: the Go numfmt replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 89
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd071-numfmt.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd071-numfmt.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd071-numfmt.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd071-numfmt.md#r4

<!-- field: problem -->
## Problem

srd071-numfmt specifies numfmt R1 to R4, and the use case and test suite (rel08.1-uc005-numfmt, test-rel08.1) give the flow and the differential cases. This story builds cmd/numfmt to meet srd071-numfmt R1 to R4, and its tests compare it with gnumfmt.

<!-- field: goals -->
## Goals

- G1: cmd/numfmt matches gnumfmt byte for byte on srd071-numfmt R1 to R4.

<!-- req: R1 -->
## R1 - srd071-numfmt R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/numfmt meets srd071-numfmt R1: Default behavior and output conversion (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/numfmt meets srd071-numfmt R2: Format control (4 items).

<!-- req: R1.3 -->
### R1.3

cmd/numfmt meets srd071-numfmt R3: Field selection and header (4 items).

<!-- req: R1.4 -->
### R1.4

cmd/numfmt meets srd071-numfmt R4: Exit codes and differential testing (4 items).

<!-- field: non_goals -->
## Non-goals

- What srd071-numfmt leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/numfmt's differential tests for srd071-numfmt R1 pass against gnumfmt.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/numfmt/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/numfmt's differential tests for srd071-numfmt R2 pass against gnumfmt.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/numfmt/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/numfmt's differential tests for srd071-numfmt R3 pass against gnumfmt.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/numfmt/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/numfmt's differential tests for srd071-numfmt R4 pass against gnumfmt.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/numfmt/...

<!-- field: applicability -->
#### Applicability

local
