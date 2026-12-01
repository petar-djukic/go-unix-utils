---
id: st124-dircolors
title: "dircolors meets srd109-dircolors R1 to R3: Shell output format; Database parsing; Print database, exit codes, and signal handling"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep100-dircolors
- as_a: user of GNU coreutils' dircolors
- i_want: a Go dircolors that behaves as gdircolors does for Shell output format; Database parsing; Print database, exit codes, and signal handling
- so_that: the Go dircolors replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 124
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd109-dircolors.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd109-dircolors.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd109-dircolors.md#r3

<!-- field: problem -->
## Problem

srd109-dircolors specifies dircolors R1 to R3, and the use case and test suite (rel13.0-uc004-dircolors, test-rel13.0) give the flow and the differential cases. This story builds cmd/dircolors to meet srd109-dircolors R1 to R3, and its tests compare it with gdircolors.

<!-- field: goals -->
## Goals

- G1: cmd/dircolors matches gdircolors byte for byte on srd109-dircolors R1 to R3.

<!-- req: R1 -->
## R1 - srd109-dircolors R1 to R3

<!-- req: R1.1 -->
### R1.1

cmd/dircolors meets srd109-dircolors R1: Shell output format (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/dircolors meets srd109-dircolors R2: Database parsing (5 items).

<!-- req: R1.3 -->
### R1.3

cmd/dircolors meets srd109-dircolors R3: Print database, exit codes, and signal handling (5 items).

<!-- field: non_goals -->
## Non-goals

- What srd109-dircolors leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/dircolors's differential tests for srd109-dircolors R1 pass against gdircolors.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/dircolors/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/dircolors's differential tests for srd109-dircolors R2 pass against gdircolors.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/dircolors/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/dircolors's differential tests for srd109-dircolors R3 pass against gdircolors.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/dircolors/...

<!-- field: applicability -->
#### Applicability

local
