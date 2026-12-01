---
id: st088-fmt
title: "fmt meets srd070-fmt R1 to R13: Default formatting; Blank line handling; Indentation preservation; File and stdin input; Width control; Goal width; Word boundaries; Space collapsing; Split-only mode; Uniform spacing; Prefix mode; Tagged-paragraph mode; Exit codes and differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep065-fmt
- as_a: user of GNU coreutils' fmt
- i_want: a Go fmt that behaves as gfmt does for Default formatting; Blank line handling; Indentation preservation; File and stdin input; Width control; Goal width; Word boundaries; Space collapsing; Split-only mode; Uniform spacing; Prefix mode; Tagged-paragraph mode; Exit codes and differential testing
- so_that: the Go fmt replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 88
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd070-fmt.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd070-fmt.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd070-fmt.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd070-fmt.md#r4
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd070-fmt.md#r5
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd070-fmt.md#r6
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd070-fmt.md#r7
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd070-fmt.md#r8
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd070-fmt.md#r9
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd070-fmt.md#r10
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd070-fmt.md#r11
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd070-fmt.md#r12
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd070-fmt.md#r13

<!-- field: problem -->
## Problem

srd070-fmt specifies fmt R1 to R13, and the use case and test suite (rel08.1-uc004-fmt, test-rel08.1) give the flow and the differential cases. This story builds cmd/fmt to meet srd070-fmt R1 to R13, and its tests compare it with gfmt.

<!-- field: goals -->
## Goals

- G1: cmd/fmt matches gfmt byte for byte on srd070-fmt R1 to R13.

<!-- req: R1 -->
## R1 - srd070-fmt R1 to R13

<!-- req: R1.1 -->
### R1.1

cmd/fmt meets srd070-fmt R1: Default formatting (1 items).

<!-- req: R1.2 -->
### R1.2

cmd/fmt meets srd070-fmt R2: Blank line handling (1 items).

<!-- req: R1.3 -->
### R1.3

cmd/fmt meets srd070-fmt R3: Indentation preservation (1 items).

<!-- req: R1.4 -->
### R1.4

cmd/fmt meets srd070-fmt R4: File and stdin input (1 items).

<!-- req: R1.5 -->
### R1.5

cmd/fmt meets srd070-fmt R5: Width control (1 items).

<!-- req: R1.6 -->
### R1.6

cmd/fmt meets srd070-fmt R6: Goal width (1 items).

<!-- req: R1.7 -->
### R1.7

cmd/fmt meets srd070-fmt R7: Word boundaries (1 items).

<!-- req: R1.8 -->
### R1.8

cmd/fmt meets srd070-fmt R8: Space collapsing (1 items).

<!-- req: R1.9 -->
### R1.9

cmd/fmt meets srd070-fmt R9: Split-only mode (1 items).

<!-- req: R1.10 -->
### R1.10

cmd/fmt meets srd070-fmt R10: Uniform spacing (1 items).

<!-- req: R1.11 -->
### R1.11

cmd/fmt meets srd070-fmt R11: Prefix mode (1 items).

<!-- req: R1.12 -->
### R1.12

cmd/fmt meets srd070-fmt R12: Tagged-paragraph mode (1 items).

<!-- req: R1.13 -->
### R1.13

cmd/fmt meets srd070-fmt R13: Exit codes and differential testing (4 items).

<!-- field: non_goals -->
## Non-goals

- What srd070-fmt leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/fmt's differential tests for srd070-fmt R1 pass against gfmt.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/fmt/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/fmt's differential tests for srd070-fmt R2 pass against gfmt.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/fmt/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/fmt's differential tests for srd070-fmt R3 pass against gfmt.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/fmt/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/fmt's differential tests for srd070-fmt R4 pass against gfmt.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/fmt/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC5 -->
### AC5

cmd/fmt's differential tests for srd070-fmt R5 pass against gfmt.

<!-- field: traces -->
#### Traces

- [R1.5](#r15)

<!-- field: tests -->
#### Tests

- go test ./cmd/fmt/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC6 -->
### AC6

cmd/fmt's differential tests for srd070-fmt R6 pass against gfmt.

<!-- field: traces -->
#### Traces

- [R1.6](#r16)

<!-- field: tests -->
#### Tests

- go test ./cmd/fmt/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC7 -->
### AC7

cmd/fmt's differential tests for srd070-fmt R7 pass against gfmt.

<!-- field: traces -->
#### Traces

- [R1.7](#r17)

<!-- field: tests -->
#### Tests

- go test ./cmd/fmt/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC8 -->
### AC8

cmd/fmt's differential tests for srd070-fmt R8 pass against gfmt.

<!-- field: traces -->
#### Traces

- [R1.8](#r18)

<!-- field: tests -->
#### Tests

- go test ./cmd/fmt/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC9 -->
### AC9

cmd/fmt's differential tests for srd070-fmt R9 pass against gfmt.

<!-- field: traces -->
#### Traces

- [R1.9](#r19)

<!-- field: tests -->
#### Tests

- go test ./cmd/fmt/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC10 -->
### AC10

cmd/fmt's differential tests for srd070-fmt R10 pass against gfmt.

<!-- field: traces -->
#### Traces

- [R1.10](#r110)

<!-- field: tests -->
#### Tests

- go test ./cmd/fmt/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC11 -->
### AC11

cmd/fmt's differential tests for srd070-fmt R11 pass against gfmt.

<!-- field: traces -->
#### Traces

- [R1.11](#r111)

<!-- field: tests -->
#### Tests

- go test ./cmd/fmt/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC12 -->
### AC12

cmd/fmt's differential tests for srd070-fmt R12 pass against gfmt.

<!-- field: traces -->
#### Traces

- [R1.12](#r112)

<!-- field: tests -->
#### Tests

- go test ./cmd/fmt/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC13 -->
### AC13

cmd/fmt's differential tests for srd070-fmt R13 pass against gfmt.

<!-- field: traces -->
#### Traces

- [R1.13](#r113)

<!-- field: tests -->
#### Tests

- go test ./cmd/fmt/...

<!-- field: applicability -->
#### Applicability

local
