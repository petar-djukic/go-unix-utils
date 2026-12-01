---
id: st109-nice
title: "nice meets srd094-nice R1 to R2: Priority adjustment; Exit codes"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep086-nice
- as_a: user of GNU coreutils' nice
- i_want: a Go nice that behaves as gnice does for Priority adjustment; Exit codes
- so_that: the Go nice replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 3
- rank: 109
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd094-nice.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd094-nice.md#r2

<!-- field: problem -->
## Problem

srd094-nice specifies nice R1 to R2, and the use case and test suite (rel11.0-uc003-nice, test-rel11.0) give the flow and the differential cases. This story builds cmd/nice to meet srd094-nice R1 to R2, and its tests compare it with gnice.

<!-- field: goals -->
## Goals

- G1: cmd/nice matches gnice byte for byte on srd094-nice R1 to R2.

<!-- req: R1 -->
## R1 - srd094-nice R1 to R2

<!-- req: R1.1 -->
### R1.1

cmd/nice meets srd094-nice R1: Priority adjustment (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/nice meets srd094-nice R2: Exit codes (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd094-nice leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/nice's differential tests for srd094-nice R1 pass against gnice.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/nice/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/nice's differential tests for srd094-nice R2 pass against gnice.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/nice/...

<!-- field: applicability -->
#### Applicability

local
