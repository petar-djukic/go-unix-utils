---
id: st023-dirname
title: "dirname meets srd016-dirname R1 to R4: Core path stripping behavior; Output formatting; Exit codes and error handling; Differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep009-dirname
- as_a: user of GNU coreutils' dirname
- i_want: a Go dirname that behaves as gdirname does for Core path stripping behavior; Output formatting; Exit codes and error handling; Differential testing
- so_that: the Go dirname replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 23
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd016-dirname.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd016-dirname.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd016-dirname.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd016-dirname.md#r4

<!-- field: problem -->
## Problem

srd016-dirname specifies dirname R1 to R4, and the use case and test suite (rel02.0-uc005-dirname, test-rel02.0) give the flow and the differential cases. This story builds cmd/dirname to meet srd016-dirname R1 to R4, and its tests compare it with gdirname.

<!-- field: goals -->
## Goals

- G1: cmd/dirname matches gdirname byte for byte on srd016-dirname R1 to R4.

<!-- req: R1 -->
## R1 - srd016-dirname R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/dirname meets srd016-dirname R1: Core path stripping behavior (5 items).

<!-- req: R1.2 -->
### R1.2

cmd/dirname meets srd016-dirname R2: Output formatting (2 items).

<!-- req: R1.3 -->
### R1.3

cmd/dirname meets srd016-dirname R3: Exit codes and error handling (3 items).

<!-- req: R1.4 -->
### R1.4

cmd/dirname meets srd016-dirname R4: Differential testing (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd016-dirname leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/dirname's differential tests for srd016-dirname R1 pass against gdirname.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/dirname/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/dirname's differential tests for srd016-dirname R2 pass against gdirname.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/dirname/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/dirname's differential tests for srd016-dirname R3 pass against gdirname.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/dirname/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/dirname's differential tests for srd016-dirname R4 pass against gdirname.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/dirname/...

<!-- field: applicability -->
#### Applicability

local
