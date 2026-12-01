---
id: st133-ptx
title: "ptx meets srd111-ptx R1 to R5: KWIC index generation; Index options; Word regexp; Reference control; Exit codes and SIGPIPE"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep107-ptx
- as_a: user of GNU coreutils' ptx
- i_want: a Go ptx that behaves as gptx does for KWIC index generation; Index options; Word regexp; Reference control; Exit codes and SIGPIPE
- so_that: the Go ptx replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 3
- rank: 133
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd111-ptx.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd111-ptx.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd111-ptx.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd111-ptx.md#r4
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd111-ptx.md#r5

<!-- field: problem -->
## Problem

srd111-ptx specifies ptx R1 to R5, and the use case and test suite (rel15.0-uc004-ptx, test-rel15.0) give the flow and the differential cases. This story builds cmd/ptx to meet srd111-ptx R1 to R5, and its tests compare it with gptx.

<!-- field: goals -->
## Goals

- G1: cmd/ptx matches gptx byte for byte on srd111-ptx R1 to R5.

<!-- req: R1 -->
## R1 - srd111-ptx R1 to R5

<!-- req: R1.1 -->
### R1.1

cmd/ptx meets srd111-ptx R1: KWIC index generation (1 items).

<!-- req: R1.2 -->
### R1.2

cmd/ptx meets srd111-ptx R2: Index options (3 items).

<!-- req: R1.3 -->
### R1.3

cmd/ptx meets srd111-ptx R3: Word regexp (1 items).

<!-- req: R1.4 -->
### R1.4

cmd/ptx meets srd111-ptx R4: Reference control (2 items).

<!-- req: R1.5 -->
### R1.5

cmd/ptx meets srd111-ptx R5: Exit codes and SIGPIPE (2 items).

<!-- field: non_goals -->
## Non-goals

- What srd111-ptx leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/ptx's differential tests for srd111-ptx R1 pass against gptx.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/ptx/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/ptx's differential tests for srd111-ptx R2 pass against gptx.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/ptx/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/ptx's differential tests for srd111-ptx R3 pass against gptx.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/ptx/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/ptx's differential tests for srd111-ptx R4 pass against gptx.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/ptx/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC5 -->
### AC5

cmd/ptx's differential tests for srd111-ptx R5 pass against gptx.

<!-- field: traces -->
#### Traces

- [R1.5](#r15)

<!-- field: tests -->
#### Tests

- go test ./cmd/ptx/...

<!-- field: applicability -->
#### Applicability

local
