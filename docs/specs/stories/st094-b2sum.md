---
id: st094-b2sum
title: "b2sum meets srd076-b2sum R1 to R4: Digest computation; Checksum verification (--check, -c); Output format and digest length; Exit codes and SIGPIPE"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep071-b2sum
- as_a: user of GNU coreutils' b2sum
- i_want: a Go b2sum that behaves as gb2sum does for Digest computation; Checksum verification (--check, -c); Output format and digest length; Exit codes and SIGPIPE
- so_that: the Go b2sum replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 94
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd076-b2sum.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd076-b2sum.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd076-b2sum.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd076-b2sum.md#r4

<!-- field: problem -->
## Problem

srd076-b2sum specifies b2sum R1 to R4, and the use case and test suite (rel09.0-uc003-b2sum, test-rel09.0) give the flow and the differential cases. This story builds cmd/b2sum to meet srd076-b2sum R1 to R4, and its tests compare it with gb2sum.

<!-- field: goals -->
## Goals

- G1: cmd/b2sum matches gb2sum byte for byte on srd076-b2sum R1 to R4.

<!-- req: R1 -->
## R1 - srd076-b2sum R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/b2sum meets srd076-b2sum R1: Digest computation (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/b2sum meets srd076-b2sum R2: Checksum verification (--check, -c) (3 items).

<!-- req: R1.3 -->
### R1.3

cmd/b2sum meets srd076-b2sum R3: Output format and digest length (3 items).

<!-- req: R1.4 -->
### R1.4

cmd/b2sum meets srd076-b2sum R4: Exit codes and SIGPIPE (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd076-b2sum leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/b2sum's differential tests for srd076-b2sum R1 pass against gb2sum.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/b2sum/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/b2sum's differential tests for srd076-b2sum R2 pass against gb2sum.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/b2sum/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/b2sum's differential tests for srd076-b2sum R3 pass against gb2sum.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/b2sum/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/b2sum's differential tests for srd076-b2sum R4 pass against gb2sum.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/b2sum/...

<!-- field: applicability -->
#### Applicability

local
