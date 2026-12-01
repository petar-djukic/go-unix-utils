---
id: st025-head-1
title: "head meets srd018-head R1 to R2: Line-count mode (default and -n); Byte-count mode (-c)"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep011-head
- as_a: user of GNU coreutils' head
- i_want: a Go head that behaves as ghead does for Line-count mode (default and -n); Byte-count mode (-c)
- so_that: the Go head replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 3
- rank: 25
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd018-head.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd018-head.md#r2

<!-- field: problem -->
## Problem

srd018-head specifies head R1 to R2, and the use case and test suite (rel02.2-uc001-head, test-rel02.2) give the flow and the differential cases. This story builds cmd/head to meet srd018-head R1 to R2, and its tests compare it with ghead.

<!-- field: goals -->
## Goals

- G1: cmd/head matches ghead byte for byte on srd018-head R1 to R2.

<!-- req: R1 -->
## R1 - srd018-head R1 to R2

<!-- req: R1.1 -->
### R1.1

cmd/head meets srd018-head R1: Line-count mode (default and -n) (5 items).

<!-- req: R1.2 -->
### R1.2

cmd/head meets srd018-head R2: Byte-count mode (-c) (3 items).

<!-- field: non_goals -->
## Non-goals

- The requirement groups of srd018-head outside R1 to R2, which head's other stories hold.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/head's differential tests for srd018-head R1 pass against ghead.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/head/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/head's differential tests for srd018-head R2 pass against ghead.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/head/...

<!-- field: applicability -->
#### Applicability

local
