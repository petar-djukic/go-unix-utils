---
id: st072-sort-2
title: "sort meets srd053-sort R3 to R4: Key fields and delimiters; Exit codes and differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep049-sort
- as_a: user of GNU coreutils' sort
- i_want: a Go sort that behaves as gsort does for Key fields and delimiters; Exit codes and differential testing
- so_that: the Go sort replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 3
- rank: 72
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd053-sort.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd053-sort.md#r4
- depends_on:
  1. st071-sort-1

<!-- field: problem -->
## Problem

srd053-sort specifies sort R3 to R4, and the use case and test suite (rel07.0-uc001-sort, test-rel07.0) give the flow and the differential cases. This story extends cmd/sort to meet srd053-sort R3 to R4, and its tests compare it with gsort.

<!-- field: goals -->
## Goals

- G1: cmd/sort matches gsort byte for byte on srd053-sort R3 to R4.

<!-- req: R1 -->
## R1 - srd053-sort R3 to R4

<!-- req: R1.1 -->
### R1.1

cmd/sort meets srd053-sort R3: Key fields and delimiters (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/sort meets srd053-sort R4: Exit codes and differential testing (4 items).

<!-- field: non_goals -->
## Non-goals

- The requirement groups of srd053-sort outside R3 to R4, which sort's other stories hold.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/sort's differential tests for srd053-sort R3 pass against gsort.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/sort/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/sort's differential tests for srd053-sort R4 pass against gsort.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/sort/...

<!-- field: applicability -->
#### Applicability

local
