---
id: st079-sleep
title: "sleep meets srd061-sleep R1 to R4: Core sleep behavior; Input validation and error handling; Signal handling and output; Exit codes and differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep056-sleep
- as_a: user of GNU coreutils' sleep
- i_want: a Go sleep that behaves as gsleep does for Core sleep behavior; Input validation and error handling; Signal handling and output; Exit codes and differential testing
- so_that: the Go sleep replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 79
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd061-sleep.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd061-sleep.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd061-sleep.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd061-sleep.md#r4

<!-- field: problem -->
## Problem

srd061-sleep specifies sleep R1 to R4, and the use case and test suite (rel08.0-uc002-sleep, test-rel08.0) give the flow and the differential cases. This story builds cmd/sleep to meet srd061-sleep R1 to R4, and its tests compare it with gsleep.

<!-- field: goals -->
## Goals

- G1: cmd/sleep matches gsleep byte for byte on srd061-sleep R1 to R4.

<!-- req: R1 -->
## R1 - srd061-sleep R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/sleep meets srd061-sleep R1: Core sleep behavior (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/sleep meets srd061-sleep R2: Input validation and error handling (4 items).

<!-- req: R1.3 -->
### R1.3

cmd/sleep meets srd061-sleep R3: Signal handling and output (4 items).

<!-- req: R1.4 -->
### R1.4

cmd/sleep meets srd061-sleep R4: Exit codes and differential testing (4 items).

<!-- field: non_goals -->
## Non-goals

- What srd061-sleep leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/sleep's differential tests for srd061-sleep R1 pass against gsleep.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/sleep/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/sleep's differential tests for srd061-sleep R2 pass against gsleep.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/sleep/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/sleep's differential tests for srd061-sleep R3 pass against gsleep.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/sleep/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/sleep's differential tests for srd061-sleep R4 pass against gsleep.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/sleep/...

<!-- field: applicability -->
#### Applicability

local
