---
id: st081-timeout
title: "timeout meets srd063-timeout R1 to R4: Core timeout behavior; Signal selection and kill-after; Exit codes; Differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep058-timeout
- as_a: user of GNU coreutils' timeout
- i_want: a Go timeout that behaves as gtimeout does for Core timeout behavior; Signal selection and kill-after; Exit codes; Differential testing
- so_that: the Go timeout replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 81
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd063-timeout.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd063-timeout.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd063-timeout.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd063-timeout.md#r4

<!-- field: problem -->
## Problem

srd063-timeout specifies timeout R1 to R4, and the use case and test suite (rel08.0-uc004-timeout, test-rel08.0) give the flow and the differential cases. This story builds cmd/timeout to meet srd063-timeout R1 to R4, and its tests compare it with gtimeout.

<!-- field: goals -->
## Goals

- G1: cmd/timeout matches gtimeout byte for byte on srd063-timeout R1 to R4.

<!-- req: R1 -->
## R1 - srd063-timeout R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/timeout meets srd063-timeout R1: Core timeout behavior (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/timeout meets srd063-timeout R2: Signal selection and kill-after (4 items).

<!-- req: R1.3 -->
### R1.3

cmd/timeout meets srd063-timeout R3: Exit codes (4 items).

<!-- req: R1.4 -->
### R1.4

cmd/timeout meets srd063-timeout R4: Differential testing (4 items).

<!-- field: non_goals -->
## Non-goals

- What srd063-timeout leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/timeout's differential tests for srd063-timeout R1 pass against gtimeout.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/timeout/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/timeout's differential tests for srd063-timeout R2 pass against gtimeout.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/timeout/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/timeout's differential tests for srd063-timeout R3 pass against gtimeout.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/timeout/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/timeout's differential tests for srd063-timeout R4 pass against gtimeout.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/timeout/...

<!-- field: applicability -->
#### Applicability

local
