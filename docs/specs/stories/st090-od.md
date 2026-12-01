---
id: st090-od
title: "od meets srd072-od R1 to R4: Default behavior and type specifiers; Address format and byte range; Output width and traditional options; Exit codes and differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep067-od
- as_a: user of GNU coreutils' od
- i_want: a Go od that behaves as god does for Default behavior and type specifiers; Address format and byte range; Output width and traditional options; Exit codes and differential testing
- so_that: the Go od replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 90
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd072-od.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd072-od.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd072-od.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd072-od.md#r4

<!-- field: problem -->
## Problem

srd072-od specifies od R1 to R4, and the use case and test suite (rel08.1-uc006-od, test-rel08.1) give the flow and the differential cases. This story builds cmd/od to meet srd072-od R1 to R4, and its tests compare it with god.

<!-- field: goals -->
## Goals

- G1: cmd/od matches god byte for byte on srd072-od R1 to R4.

<!-- req: R1 -->
## R1 - srd072-od R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/od meets srd072-od R1: Default behavior and type specifiers (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/od meets srd072-od R2: Address format and byte range (4 items).

<!-- req: R1.3 -->
### R1.3

cmd/od meets srd072-od R3: Output width and traditional options (4 items).

<!-- req: R1.4 -->
### R1.4

cmd/od meets srd072-od R4: Exit codes and differential testing (4 items).

<!-- field: non_goals -->
## Non-goals

- What srd072-od leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/od's differential tests for srd072-od R1 pass against god.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/od/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/od's differential tests for srd072-od R2 pass against god.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/od/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/od's differential tests for srd072-od R3 pass against god.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/od/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/od's differential tests for srd072-od R4 pass against god.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/od/...

<!-- field: applicability -->
#### Applicability

local
