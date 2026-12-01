---
id: st076-mv
title: "mv meets srd057-mv R1 to R4: Basic move and rename; Overwrite control; Output control and target directory; Exit codes and differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep053-mv
- as_a: user of GNU coreutils' mv
- i_want: a Go mv that behaves as gmv does for Basic move and rename; Overwrite control; Output control and target directory; Exit codes and differential testing
- so_that: the Go mv replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 76
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd057-mv.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd057-mv.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd057-mv.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd057-mv.md#r4

<!-- field: problem -->
## Problem

srd057-mv specifies mv R1 to R4, and the use case and test suite (rel07.1-uc002-mv, test-rel07.1) give the flow and the differential cases. This story builds cmd/mv to meet srd057-mv R1 to R4, and its tests compare it with gmv.

<!-- field: goals -->
## Goals

- G1: cmd/mv matches gmv byte for byte on srd057-mv R1 to R4.

<!-- req: R1 -->
## R1 - srd057-mv R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/mv meets srd057-mv R1: Basic move and rename (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/mv meets srd057-mv R2: Overwrite control (4 items).

<!-- req: R1.3 -->
### R1.3

cmd/mv meets srd057-mv R3: Output control and target directory (3 items).

<!-- req: R1.4 -->
### R1.4

cmd/mv meets srd057-mv R4: Exit codes and differential testing (4 items).

<!-- field: non_goals -->
## Non-goals

- What srd057-mv leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/mv's differential tests for srd057-mv R1 pass against gmv.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/mv/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/mv's differential tests for srd057-mv R2 pass against gmv.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/mv/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/mv's differential tests for srd057-mv R3 pass against gmv.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/mv/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/mv's differential tests for srd057-mv R4 pass against gmv.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/mv/...

<!-- field: applicability -->
#### Applicability

local
