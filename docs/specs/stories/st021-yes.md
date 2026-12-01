---
id: st021-yes
title: "yes meets srd012-yes R1 to R4: Core output behavior; Output buffering and performance; Exit codes and signal handling; Differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep007-yes
- as_a: user of GNU coreutils' yes
- i_want: a Go yes that behaves as gyes does for Core output behavior; Output buffering and performance; Exit codes and signal handling; Differential testing
- so_that: the Go yes replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 21
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd012-yes.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd012-yes.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd012-yes.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd012-yes.md#r4

<!-- field: problem -->
## Problem

srd012-yes specifies yes R1 to R4, and the use case and test suite (rel02.0-uc003-yes, test-rel02.0) give the flow and the differential cases. This story builds cmd/yes to meet srd012-yes R1 to R4, and its tests compare it with gyes.

<!-- field: goals -->
## Goals

- G1: cmd/yes matches gyes byte for byte on srd012-yes R1 to R4.

<!-- req: R1 -->
## R1 - srd012-yes R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/yes meets srd012-yes R1: Core output behavior (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/yes meets srd012-yes R2: Output buffering and performance (2 items).

<!-- req: R1.3 -->
### R1.3

cmd/yes meets srd012-yes R3: Exit codes and signal handling (3 items).

<!-- req: R1.4 -->
### R1.4

cmd/yes meets srd012-yes R4: Differential testing (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd012-yes leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/yes's differential tests for srd012-yes R1 pass against gyes.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/yes/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/yes's differential tests for srd012-yes R2 pass against gyes.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/yes/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/yes's differential tests for srd012-yes R3 pass against gyes.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/yes/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/yes's differential tests for srd012-yes R4 pass against gyes.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/yes/...

<!-- field: applicability -->
#### Applicability

local
