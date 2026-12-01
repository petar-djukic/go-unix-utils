---
id: st091-printf
title: "printf meets srd073-printf R1 to R4: Format string and conversion specifiers; Width, precision, and flags; Escape sequences and argument handling; Exit codes and differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep068-printf
- as_a: user of GNU coreutils' printf
- i_want: a Go printf that behaves as gprintf does for Format string and conversion specifiers; Width, precision, and flags; Escape sequences and argument handling; Exit codes and differential testing
- so_that: the Go printf replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 91
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd073-printf.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd073-printf.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd073-printf.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd073-printf.md#r4

<!-- field: problem -->
## Problem

srd073-printf specifies printf R1 to R4, and the use case and test suite (rel08.1-uc007-printf, test-rel08.1) give the flow and the differential cases. This story builds cmd/printf to meet srd073-printf R1 to R4, and its tests compare it with gprintf.

<!-- field: goals -->
## Goals

- G1: cmd/printf matches gprintf byte for byte on srd073-printf R1 to R4.

<!-- req: R1 -->
## R1 - srd073-printf R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/printf meets srd073-printf R1: Format string and conversion specifiers (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/printf meets srd073-printf R2: Width, precision, and flags (4 items).

<!-- req: R1.3 -->
### R1.3

cmd/printf meets srd073-printf R3: Escape sequences and argument handling (4 items).

<!-- req: R1.4 -->
### R1.4

cmd/printf meets srd073-printf R4: Exit codes and differential testing (4 items).

<!-- field: non_goals -->
## Non-goals

- What srd073-printf leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/printf's differential tests for srd073-printf R1 pass against gprintf.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/printf/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/printf's differential tests for srd073-printf R2 pass against gprintf.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/printf/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/printf's differential tests for srd073-printf R3 pass against gprintf.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/printf/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/printf's differential tests for srd073-printf R4 pass against gprintf.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/printf/...

<!-- field: applicability -->
#### Applicability

local
