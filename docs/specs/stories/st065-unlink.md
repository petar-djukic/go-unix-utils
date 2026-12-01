---
id: st065-unlink
title: "unlink meets srd038-unlink R1 to R3: Basic operation; Error handling; Differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep043-unlink
- as_a: user of GNU coreutils' unlink
- i_want: a Go unlink that behaves as gunlink does for Basic operation; Error handling; Differential testing
- so_that: the Go unlink replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 3
- rank: 65
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd038-unlink.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd038-unlink.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd038-unlink.md#r3

<!-- field: problem -->
## Problem

srd038-unlink specifies unlink R1 to R3, and the use case and test suite (rel06.0-uc005-unlink, test-rel06.0) give the flow and the differential cases. This story builds cmd/unlink to meet srd038-unlink R1 to R3, and its tests compare it with gunlink.

<!-- field: goals -->
## Goals

- G1: cmd/unlink matches gunlink byte for byte on srd038-unlink R1 to R3.

<!-- req: R1 -->
## R1 - srd038-unlink R1 to R3

<!-- req: R1.1 -->
### R1.1

cmd/unlink meets srd038-unlink R1: Basic operation (3 items).

<!-- req: R1.2 -->
### R1.2

cmd/unlink meets srd038-unlink R2: Error handling (4 items).

<!-- req: R1.3 -->
### R1.3

cmd/unlink meets srd038-unlink R3: Differential testing (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd038-unlink leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/unlink's differential tests for srd038-unlink R1 pass against gunlink.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/unlink/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/unlink's differential tests for srd038-unlink R2 pass against gunlink.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/unlink/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/unlink's differential tests for srd038-unlink R3 pass against gunlink.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/unlink/...

<!-- field: applicability -->
#### Applicability

local
