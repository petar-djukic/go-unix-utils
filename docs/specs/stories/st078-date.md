---
id: st078-date
title: "date meets srd060-date R1 to R4: Default behavior and format strings; Date string parsing (-d/--date); UTC mode and reference time; Exit codes and differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep055-date
- as_a: user of GNU coreutils' date
- i_want: a Go date that behaves as gdate does for Default behavior and format strings; Date string parsing (-d/--date); UTC mode and reference time; Exit codes and differential testing
- so_that: the Go date replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 78
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd060-date.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd060-date.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd060-date.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd060-date.md#r4

<!-- field: problem -->
## Problem

srd060-date specifies date R1 to R4, and the use case and test suite (rel08.0-uc001-date, test-rel08.0) give the flow and the differential cases. This story builds cmd/date to meet srd060-date R1 to R4, and its tests compare it with gdate.

<!-- field: goals -->
## Goals

- G1: cmd/date matches gdate byte for byte on srd060-date R1 to R4.

<!-- req: R1 -->
## R1 - srd060-date R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/date meets srd060-date R1: Default behavior and format strings (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/date meets srd060-date R2: Date string parsing (-d/--date) (4 items).

<!-- req: R1.3 -->
### R1.3

cmd/date meets srd060-date R3: UTC mode and reference time (4 items).

<!-- req: R1.4 -->
### R1.4

cmd/date meets srd060-date R4: Exit codes and differential testing (4 items).

<!-- field: non_goals -->
## Non-goals

- What srd060-date leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/date's differential tests for srd060-date R1 pass against gdate.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/date/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/date's differential tests for srd060-date R2 pass against gdate.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/date/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/date's differential tests for srd060-date R3 pass against gdate.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/date/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/date's differential tests for srd060-date R4 pass against gdate.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/date/...

<!-- field: applicability -->
#### Applicability

local
