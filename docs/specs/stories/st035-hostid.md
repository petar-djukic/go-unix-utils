---
id: st035-hostid
title: "hostid meets srd048-hostid R1 to R3: Default behavior; Error handling; Differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep018-hostid
- as_a: user of GNU coreutils' hostid
- i_want: a Go hostid that behaves as ghostid does for Default behavior; Error handling; Differential testing
- so_that: the Go hostid replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 3
- rank: 35
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd048-hostid.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd048-hostid.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd048-hostid.md#r3

<!-- field: problem -->
## Problem

srd048-hostid specifies hostid R1 to R3, and the use case and test suite (rel03.1-uc005-hostid, test-rel03.1) give the flow and the differential cases. This story builds cmd/hostid to meet srd048-hostid R1 to R3, and its tests compare it with ghostid.

<!-- field: goals -->
## Goals

- G1: cmd/hostid matches ghostid byte for byte on srd048-hostid R1 to R3.

<!-- req: R1 -->
## R1 - srd048-hostid R1 to R3

<!-- req: R1.1 -->
### R1.1

cmd/hostid meets srd048-hostid R1: Default behavior (2 items).

<!-- req: R1.2 -->
### R1.2

cmd/hostid meets srd048-hostid R2: Error handling (2 items).

<!-- req: R1.3 -->
### R1.3

cmd/hostid meets srd048-hostid R3: Differential testing (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd048-hostid leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/hostid's differential tests for srd048-hostid R1 pass against ghostid.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/hostid/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/hostid's differential tests for srd048-hostid R2 pass against ghostid.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/hostid/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/hostid's differential tests for srd048-hostid R3 pass against ghostid.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/hostid/...

<!-- field: applicability -->
#### Applicability

local
