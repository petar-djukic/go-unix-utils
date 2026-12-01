---
id: st080-touch
title: "touch meets srd062-touch R1 to R4: Default behavior and file creation; Timestamp selection and explicit times; Reference file and date string; Exit codes and differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep057-touch
- as_a: user of GNU coreutils' touch
- i_want: a Go touch that behaves as gtouch does for Default behavior and file creation; Timestamp selection and explicit times; Reference file and date string; Exit codes and differential testing
- so_that: the Go touch replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 80
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd062-touch.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd062-touch.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd062-touch.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd062-touch.md#r4

<!-- field: problem -->
## Problem

srd062-touch specifies touch R1 to R4, and the use case and test suite (rel08.0-uc003-touch, test-rel08.0) give the flow and the differential cases. This story builds cmd/touch to meet srd062-touch R1 to R4, and its tests compare it with gtouch.

<!-- field: goals -->
## Goals

- G1: cmd/touch matches gtouch byte for byte on srd062-touch R1 to R4.

<!-- req: R1 -->
## R1 - srd062-touch R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/touch meets srd062-touch R1: Default behavior and file creation (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/touch meets srd062-touch R2: Timestamp selection and explicit times (4 items).

<!-- req: R1.3 -->
### R1.3

cmd/touch meets srd062-touch R3: Reference file and date string (4 items).

<!-- req: R1.4 -->
### R1.4

cmd/touch meets srd062-touch R4: Exit codes and differential testing (4 items).

<!-- field: non_goals -->
## Non-goals

- What srd062-touch leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/touch's differential tests for srd062-touch R1 pass against gtouch.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/touch/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/touch's differential tests for srd062-touch R2 pass against gtouch.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/touch/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/touch's differential tests for srd062-touch R3 pass against gtouch.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/touch/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/touch's differential tests for srd062-touch R4 pass against gtouch.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/touch/...

<!-- field: applicability -->
#### Applicability

local
