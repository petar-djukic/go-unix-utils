---
id: st082-shuf
title: "shuf meets srd064-shuf R1 to R4: Default shuffle behavior; Range mode and output control; Random source and zero-delimiter; Exit codes and differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep059-shuf
- as_a: user of GNU coreutils' shuf
- i_want: a Go shuf that behaves as gshuf does for Default shuffle behavior; Range mode and output control; Random source and zero-delimiter; Exit codes and differential testing
- so_that: the Go shuf replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 82
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd064-shuf.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd064-shuf.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd064-shuf.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd064-shuf.md#r4

<!-- field: problem -->
## Problem

srd064-shuf specifies shuf R1 to R4, and the use case and test suite (rel08.0-uc005-shuf, test-rel08.0) give the flow and the differential cases. This story builds cmd/shuf to meet srd064-shuf R1 to R4, and its tests compare it with gshuf.

<!-- field: goals -->
## Goals

- G1: cmd/shuf matches gshuf byte for byte on srd064-shuf R1 to R4.

<!-- req: R1 -->
## R1 - srd064-shuf R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/shuf meets srd064-shuf R1: Default shuffle behavior (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/shuf meets srd064-shuf R2: Range mode and output control (4 items).

<!-- req: R1.3 -->
### R1.3

cmd/shuf meets srd064-shuf R3: Random source and zero-delimiter (4 items).

<!-- req: R1.4 -->
### R1.4

cmd/shuf meets srd064-shuf R4: Exit codes and differential testing (4 items).

<!-- field: non_goals -->
## Non-goals

- What srd064-shuf leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/shuf's differential tests for srd064-shuf R1 pass against gshuf.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/shuf/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/shuf's differential tests for srd064-shuf R2 pass against gshuf.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/shuf/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/shuf's differential tests for srd064-shuf R3 pass against gshuf.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/shuf/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/shuf's differential tests for srd064-shuf R4 pass against gshuf.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/shuf/...

<!-- field: applicability -->
#### Applicability

local
