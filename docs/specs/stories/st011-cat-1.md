---
id: st011-cat-1
title: "cat meets srd006-cat R1 to R3: Default behavior (no flags); Line numbering (-n, -b); Blank-line squeezing (-s)"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep002-cat
- as_a: user of GNU coreutils' cat
- i_want: a Go cat that behaves as gcat does for Default behavior (no flags); Line numbering (-n, -b); Blank-line squeezing (-s)
- so_that: the Go cat replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 11
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd006-cat.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd006-cat.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd006-cat.md#r3

<!-- field: problem -->
## Problem

srd006-cat specifies cat R1 to R3, and the use case and test suite (rel01.1-uc001-cat, test-rel01.1) give the flow and the differential cases. This story builds cmd/cat to meet srd006-cat R1 to R3, and its tests compare it with gcat.

<!-- field: goals -->
## Goals

- G1: cmd/cat matches gcat byte for byte on srd006-cat R1 to R3.

<!-- req: R1 -->
## R1 - srd006-cat R1 to R3

<!-- req: R1.1 -->
### R1.1

cmd/cat meets srd006-cat R1: Default behavior (no flags) (5 items).

<!-- req: R1.2 -->
### R1.2

cmd/cat meets srd006-cat R2: Line numbering (-n, -b) (4 items).

<!-- req: R1.3 -->
### R1.3

cmd/cat meets srd006-cat R3: Blank-line squeezing (-s) (3 items).

<!-- field: non_goals -->
## Non-goals

- The requirement groups of srd006-cat outside R1 to R3, which cat's other stories hold.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/cat's differential tests for srd006-cat R1 pass against gcat.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/cat/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/cat's differential tests for srd006-cat R2 pass against gcat.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/cat/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/cat's differential tests for srd006-cat R3 pass against gcat.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/cat/...

<!-- field: applicability -->
#### Applicability

local
