---
id: st060-rmdir
title: "rmdir meets srd035-rmdir R1 to R4: Basic empty directory removal; Parent removal (-p, --parents); Error handling and verbosity; Differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep040-rmdir
- as_a: user of GNU coreutils' rmdir
- i_want: a Go rmdir that behaves as grmdir does for Basic empty directory removal; Parent removal (-p, --parents); Error handling and verbosity; Differential testing
- so_that: the Go rmdir replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 60
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd035-rmdir.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd035-rmdir.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd035-rmdir.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd035-rmdir.md#r4

<!-- field: problem -->
## Problem

srd035-rmdir specifies rmdir R1 to R4, and the use case and test suite (rel06.0-uc002-rmdir, test-rel06.0) give the flow and the differential cases. This story builds cmd/rmdir to meet srd035-rmdir R1 to R4, and its tests compare it with grmdir.

<!-- field: goals -->
## Goals

- G1: cmd/rmdir matches grmdir byte for byte on srd035-rmdir R1 to R4.

<!-- req: R1 -->
## R1 - srd035-rmdir R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/rmdir meets srd035-rmdir R1: Basic empty directory removal (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/rmdir meets srd035-rmdir R2: Parent removal (-p, --parents) (3 items).

<!-- req: R1.3 -->
### R1.3

cmd/rmdir meets srd035-rmdir R3: Error handling and verbosity (4 items).

<!-- req: R1.4 -->
### R1.4

cmd/rmdir meets srd035-rmdir R4: Differential testing (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd035-rmdir leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/rmdir's differential tests for srd035-rmdir R1 pass against grmdir.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/rmdir/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/rmdir's differential tests for srd035-rmdir R2 pass against grmdir.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/rmdir/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/rmdir's differential tests for srd035-rmdir R3 pass against grmdir.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/rmdir/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/rmdir's differential tests for srd035-rmdir R4 pass against grmdir.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/rmdir/...

<!-- field: applicability -->
#### Applicability

local
