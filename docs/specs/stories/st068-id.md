---
id: st068-id
title: "id meets srd041-id R1 to R4: Default output; Selection flags; Modifier flags and named user support; Differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep046-id
- as_a: user of GNU coreutils' id
- i_want: a Go id that behaves as gid does for Default output; Selection flags; Modifier flags and named user support; Differential testing
- so_that: the Go id replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 68
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd041-id.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd041-id.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd041-id.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd041-id.md#r4

<!-- field: problem -->
## Problem

srd041-id specifies id R1 to R4, and the use case and test suite (rel06.1-uc003-id, test-rel06.1) give the flow and the differential cases. This story builds cmd/id to meet srd041-id R1 to R4, and its tests compare it with gid.

<!-- field: goals -->
## Goals

- G1: cmd/id matches gid byte for byte on srd041-id R1 to R4.

<!-- req: R1 -->
## R1 - srd041-id R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/id meets srd041-id R1: Default output (3 items).

<!-- req: R1.2 -->
### R1.2

cmd/id meets srd041-id R2: Selection flags (4 items).

<!-- req: R1.3 -->
### R1.3

cmd/id meets srd041-id R3: Modifier flags and named user support (3 items).

<!-- req: R1.4 -->
### R1.4

cmd/id meets srd041-id R4: Differential testing (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd041-id leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/id's differential tests for srd041-id R1 pass against gid.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/id/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/id's differential tests for srd041-id R2 pass against gid.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/id/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/id's differential tests for srd041-id R3 pass against gid.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/id/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/id's differential tests for srd041-id R4 pass against gid.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/id/...

<!-- field: applicability -->
#### Applicability

local
