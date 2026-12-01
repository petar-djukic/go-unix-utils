---
id: st022-basename
title: "basename meets srd015-basename R1 to R4: Single-argument mode (default); Multi-argument mode (-a, --multiple); Output formatting and exit codes; Differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep008-basename
- as_a: user of GNU coreutils' basename
- i_want: a Go basename that behaves as gbasename does for Single-argument mode (default); Multi-argument mode (-a, --multiple); Output formatting and exit codes; Differential testing
- so_that: the Go basename replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 22
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd015-basename.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd015-basename.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd015-basename.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd015-basename.md#r4

<!-- field: problem -->
## Problem

srd015-basename specifies basename R1 to R4, and the use case and test suite (rel02.0-uc004-basename, test-rel02.0) give the flow and the differential cases. This story builds cmd/basename to meet srd015-basename R1 to R4, and its tests compare it with gbasename.

<!-- field: goals -->
## Goals

- G1: cmd/basename matches gbasename byte for byte on srd015-basename R1 to R4.

<!-- req: R1 -->
## R1 - srd015-basename R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/basename meets srd015-basename R1: Single-argument mode (default) (5 items).

<!-- req: R1.2 -->
### R1.2

cmd/basename meets srd015-basename R2: Multi-argument mode (-a, --multiple) (3 items).

<!-- req: R1.3 -->
### R1.3

cmd/basename meets srd015-basename R3: Output formatting and exit codes (4 items).

<!-- req: R1.4 -->
### R1.4

cmd/basename meets srd015-basename R4: Differential testing (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd015-basename leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/basename's differential tests for srd015-basename R1 pass against gbasename.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/basename/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/basename's differential tests for srd015-basename R2 pass against gbasename.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/basename/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/basename's differential tests for srd015-basename R3 pass against gbasename.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/basename/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/basename's differential tests for srd015-basename R4 pass against gbasename.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/basename/...

<!-- field: applicability -->
#### Applicability

local
