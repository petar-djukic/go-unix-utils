---
id: st074-tail
title: "tail meets srd055-tail R1 to R4: Line-count mode (default and -n); Byte-count mode (-c); Multi-file output and headers; Exit codes and differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep051-tail
- as_a: user of GNU coreutils' tail
- i_want: a Go tail that behaves as gtail does for Line-count mode (default and -n); Byte-count mode (-c); Multi-file output and headers; Exit codes and differential testing
- so_that: the Go tail replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 74
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd055-tail.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd055-tail.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd055-tail.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd055-tail.md#r4

<!-- field: problem -->
## Problem

srd055-tail specifies tail R1 to R4, and the use case and test suite (rel07.0-uc003-tail, test-rel07.0) give the flow and the differential cases. This story builds cmd/tail to meet srd055-tail R1 to R4, and its tests compare it with gtail.

<!-- field: goals -->
## Goals

- G1: cmd/tail matches gtail byte for byte on srd055-tail R1 to R4.

<!-- req: R1 -->
## R1 - srd055-tail R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/tail meets srd055-tail R1: Line-count mode (default and -n) (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/tail meets srd055-tail R2: Byte-count mode (-c) (3 items).

<!-- req: R1.3 -->
### R1.3

cmd/tail meets srd055-tail R3: Multi-file output and headers (4 items).

<!-- req: R1.4 -->
### R1.4

cmd/tail meets srd055-tail R4: Exit codes and differential testing (4 items).

<!-- field: non_goals -->
## Non-goals

- What srd055-tail leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/tail's differential tests for srd055-tail R1 pass against gtail.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/tail/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/tail's differential tests for srd055-tail R2 pass against gtail.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/tail/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/tail's differential tests for srd055-tail R3 pass against gtail.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/tail/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/tail's differential tests for srd055-tail R4 pass against gtail.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/tail/...

<!-- field: applicability -->
#### Applicability

local
