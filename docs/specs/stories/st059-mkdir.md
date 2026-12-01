---
id: st059-mkdir
title: "mkdir meets srd034-mkdir R1 to R4: Basic directory creation; Parent directory creation (-p, --parents); Mode setting (-m, --mode); Differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep039-mkdir
- as_a: user of GNU coreutils' mkdir
- i_want: a Go mkdir that behaves as gmkdir does for Basic directory creation; Parent directory creation (-p, --parents); Mode setting (-m, --mode); Differential testing
- so_that: the Go mkdir replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 59
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd034-mkdir.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd034-mkdir.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd034-mkdir.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd034-mkdir.md#r4

<!-- field: problem -->
## Problem

srd034-mkdir specifies mkdir R1 to R4, and the use case and test suite (rel06.0-uc001-mkdir, test-rel06.0) give the flow and the differential cases. This story builds cmd/mkdir to meet srd034-mkdir R1 to R4, and its tests compare it with gmkdir.

<!-- field: goals -->
## Goals

- G1: cmd/mkdir matches gmkdir byte for byte on srd034-mkdir R1 to R4.

<!-- req: R1 -->
## R1 - srd034-mkdir R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/mkdir meets srd034-mkdir R1: Basic directory creation (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/mkdir meets srd034-mkdir R2: Parent directory creation (-p, --parents) (3 items).

<!-- req: R1.3 -->
### R1.3

cmd/mkdir meets srd034-mkdir R3: Mode setting (-m, --mode) (4 items).

<!-- req: R1.4 -->
### R1.4

cmd/mkdir meets srd034-mkdir R4: Differential testing (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd034-mkdir leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/mkdir's differential tests for srd034-mkdir R1 pass against gmkdir.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/mkdir/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/mkdir's differential tests for srd034-mkdir R2 pass against gmkdir.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/mkdir/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/mkdir's differential tests for srd034-mkdir R3 pass against gmkdir.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/mkdir/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/mkdir's differential tests for srd034-mkdir R4 pass against gmkdir.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/mkdir/...

<!-- field: applicability -->
#### Applicability

local
