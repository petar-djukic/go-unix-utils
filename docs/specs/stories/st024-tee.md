---
id: st024-tee
title: "tee meets srd017-tee R1 to R4: Core copy behavior; Append mode (-a) and SIGINT suppression (-i); Error handling and exit codes; Differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep010-tee
- as_a: user of GNU coreutils' tee
- i_want: a Go tee that behaves as gtee does for Core copy behavior; Append mode (-a) and SIGINT suppression (-i); Error handling and exit codes; Differential testing
- so_that: the Go tee replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 24
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd017-tee.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd017-tee.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd017-tee.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd017-tee.md#r4

<!-- field: problem -->
## Problem

srd017-tee specifies tee R1 to R4, and the use case and test suite (rel02.1-uc001-tee, test-rel02.1) give the flow and the differential cases. This story builds cmd/tee to meet srd017-tee R1 to R4, and its tests compare it with gtee.

<!-- field: goals -->
## Goals

- G1: cmd/tee matches gtee byte for byte on srd017-tee R1 to R4.

<!-- req: R1 -->
## R1 - srd017-tee R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/tee meets srd017-tee R1: Core copy behavior (5 items).

<!-- req: R1.2 -->
### R1.2

cmd/tee meets srd017-tee R2: Append mode (-a) and SIGINT suppression (-i) (3 items).

<!-- req: R1.3 -->
### R1.3

cmd/tee meets srd017-tee R3: Error handling and exit codes (4 items).

<!-- req: R1.4 -->
### R1.4

cmd/tee meets srd017-tee R4: Differential testing (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd017-tee leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/tee's differential tests for srd017-tee R1 pass against gtee.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/tee/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/tee's differential tests for srd017-tee R2 pass against gtee.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/tee/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/tee's differential tests for srd017-tee R3 pass against gtee.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/tee/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/tee's differential tests for srd017-tee R4 pass against gtee.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/tee/...

<!-- field: applicability -->
#### Applicability

local
