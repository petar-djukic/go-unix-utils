---
id: st131-stty
title: "stty meets srd105-stty R1 to R7: Default display; All settings display; Save/restore and device; Change settings; Special characters; Combination and speed settings; Exit codes and SIGPIPE"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep105-stty
- as_a: user of GNU coreutils' stty
- i_want: a Go stty that behaves as gstty does for Default display; All settings display; Save/restore and device; Change settings; Special characters; Combination and speed settings; Exit codes and SIGPIPE
- so_that: the Go stty replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 131
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd105-stty.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd105-stty.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd105-stty.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd105-stty.md#r4
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd105-stty.md#r5
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd105-stty.md#r6
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd105-stty.md#r7

<!-- field: problem -->
## Problem

srd105-stty specifies stty R1 to R7, and the use case and test suite (rel15.0-uc002-stty, test-rel15.0) give the flow and the differential cases. This story builds cmd/stty to meet srd105-stty R1 to R7, and its tests compare it with gstty.

<!-- field: goals -->
## Goals

- G1: cmd/stty matches gstty byte for byte on srd105-stty R1 to R7.

<!-- req: R1 -->
## R1 - srd105-stty R1 to R7

<!-- req: R1.1 -->
### R1.1

cmd/stty meets srd105-stty R1: Default display (1 items).

<!-- req: R1.2 -->
### R1.2

cmd/stty meets srd105-stty R2: All settings display (1 items).

<!-- req: R1.3 -->
### R1.3

cmd/stty meets srd105-stty R3: Save/restore and device (2 items).

<!-- req: R1.4 -->
### R1.4

cmd/stty meets srd105-stty R4: Change settings (1 items).

<!-- req: R1.5 -->
### R1.5

cmd/stty meets srd105-stty R5: Special characters (1 items).

<!-- req: R1.6 -->
### R1.6

cmd/stty meets srd105-stty R6: Combination and speed settings (2 items).

<!-- req: R1.7 -->
### R1.7

cmd/stty meets srd105-stty R7: Exit codes and SIGPIPE (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd105-stty leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/stty's differential tests for srd105-stty R1 pass against gstty.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/stty/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/stty's differential tests for srd105-stty R2 pass against gstty.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/stty/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/stty's differential tests for srd105-stty R3 pass against gstty.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/stty/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/stty's differential tests for srd105-stty R4 pass against gstty.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/stty/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC5 -->
### AC5

cmd/stty's differential tests for srd105-stty R5 pass against gstty.

<!-- field: traces -->
#### Traces

- [R1.5](#r15)

<!-- field: tests -->
#### Tests

- go test ./cmd/stty/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC6 -->
### AC6

cmd/stty's differential tests for srd105-stty R6 pass against gstty.

<!-- field: traces -->
#### Traces

- [R1.6](#r16)

<!-- field: tests -->
#### Tests

- go test ./cmd/stty/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC7 -->
### AC7

cmd/stty's differential tests for srd105-stty R7 pass against gstty.

<!-- field: traces -->
#### Traces

- [R1.7](#r17)

<!-- field: tests -->
#### Tests

- go test ./cmd/stty/...

<!-- field: applicability -->
#### Applicability

local
