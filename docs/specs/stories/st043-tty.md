---
id: st043-tty
title: "tty meets srd052-tty R1 to R3: Default behavior and silent mode; Error handling; Differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep023-tty
- as_a: user of GNU coreutils' tty
- i_want: a Go tty that behaves as gtty does for Default behavior and silent mode; Error handling; Differential testing
- so_that: the Go tty replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 3
- rank: 43
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd052-tty.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd052-tty.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd052-tty.md#r3

<!-- field: problem -->
## Problem

srd052-tty specifies tty R1 to R3, and the use case and test suite (rel04.1-uc004-tty, test-rel04.1) give the flow and the differential cases. This story builds cmd/tty to meet srd052-tty R1 to R3, and its tests compare it with gtty.

<!-- field: goals -->
## Goals

- G1: cmd/tty matches gtty byte for byte on srd052-tty R1 to R3.

<!-- req: R1 -->
## R1 - srd052-tty R1 to R3

<!-- req: R1.1 -->
### R1.1

cmd/tty meets srd052-tty R1: Default behavior and silent mode (3 items).

<!-- req: R1.2 -->
### R1.2

cmd/tty meets srd052-tty R2: Error handling (2 items).

<!-- req: R1.3 -->
### R1.3

cmd/tty meets srd052-tty R3: Differential testing (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd052-tty leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/tty's differential tests for srd052-tty R1 pass against gtty.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/tty/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/tty's differential tests for srd052-tty R2 pass against gtty.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/tty/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/tty's differential tests for srd052-tty R3 pass against gtty.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/tty/...

<!-- field: applicability -->
#### Applicability

local
