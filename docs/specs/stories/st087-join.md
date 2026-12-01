---
id: st087-join
title: "join meets srd069-join R1 to R4: Default join behavior; Field selection and output format; Unpairable lines and header mode; Exit codes and differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep064-join
- as_a: user of GNU coreutils' join
- i_want: a Go join that behaves as gjoin does for Default join behavior; Field selection and output format; Unpairable lines and header mode; Exit codes and differential testing
- so_that: the Go join replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 87
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd069-join.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd069-join.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd069-join.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd069-join.md#r4

<!-- field: problem -->
## Problem

srd069-join specifies join R1 to R4, and the use case and test suite (rel08.1-uc003-join, test-rel08.1) give the flow and the differential cases. This story builds cmd/join to meet srd069-join R1 to R4, and its tests compare it with gjoin.

<!-- field: goals -->
## Goals

- G1: cmd/join matches gjoin byte for byte on srd069-join R1 to R4.

<!-- req: R1 -->
## R1 - srd069-join R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/join meets srd069-join R1: Default join behavior (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/join meets srd069-join R2: Field selection and output format (4 items).

<!-- req: R1.3 -->
### R1.3

cmd/join meets srd069-join R3: Unpairable lines and header mode (4 items).

<!-- req: R1.4 -->
### R1.4

cmd/join meets srd069-join R4: Exit codes and differential testing (4 items).

<!-- field: non_goals -->
## Non-goals

- What srd069-join leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/join's differential tests for srd069-join R1 pass against gjoin.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/join/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/join's differential tests for srd069-join R2 pass against gjoin.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/join/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/join's differential tests for srd069-join R3 pass against gjoin.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/join/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/join's differential tests for srd069-join R4 pass against gjoin.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/join/...

<!-- field: applicability -->
#### Applicability

local
