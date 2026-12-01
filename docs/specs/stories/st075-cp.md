---
id: st075-cp
title: "cp meets srd056-cp R1 to R4: Basic file copying; Recursive copying and symlinks; Attribute preservation; Exit codes and differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep052-cp
- as_a: user of GNU coreutils' cp
- i_want: a Go cp that behaves as gcp does for Basic file copying; Recursive copying and symlinks; Attribute preservation; Exit codes and differential testing
- so_that: the Go cp replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 75
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd056-cp.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd056-cp.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd056-cp.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd056-cp.md#r4

<!-- field: problem -->
## Problem

srd056-cp specifies cp R1 to R4, and the use case and test suite (rel07.1-uc001-cp, test-rel07.1) give the flow and the differential cases. This story builds cmd/cp to meet srd056-cp R1 to R4, and its tests compare it with gcp.

<!-- field: goals -->
## Goals

- G1: cmd/cp matches gcp byte for byte on srd056-cp R1 to R4.

<!-- req: R1 -->
## R1 - srd056-cp R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/cp meets srd056-cp R1: Basic file copying (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/cp meets srd056-cp R2: Recursive copying and symlinks (4 items).

<!-- req: R1.3 -->
### R1.3

cmd/cp meets srd056-cp R3: Attribute preservation (4 items).

<!-- req: R1.4 -->
### R1.4

cmd/cp meets srd056-cp R4: Exit codes and differential testing (4 items).

<!-- field: non_goals -->
## Non-goals

- What srd056-cp leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/cp's differential tests for srd056-cp R1 pass against gcp.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/cp/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/cp's differential tests for srd056-cp R2 pass against gcp.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/cp/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/cp's differential tests for srd056-cp R3 pass against gcp.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/cp/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/cp's differential tests for srd056-cp R4 pass against gcp.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/cp/...

<!-- field: applicability -->
#### Applicability

local
