---
id: st061-mktemp-1
title: "mktemp meets srd036-mktemp R1 to R2: Default behavior; Directory mode (-d, --directory)"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep041-mktemp
- as_a: user of GNU coreutils' mktemp
- i_want: a Go mktemp that behaves as gmktemp does for Default behavior; Directory mode (-d, --directory)
- so_that: the Go mktemp replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 3
- rank: 61
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd036-mktemp.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd036-mktemp.md#r2

<!-- field: problem -->
## Problem

srd036-mktemp specifies mktemp R1 to R2, and the use case and test suite (rel06.0-uc003-mktemp, test-rel06.0) give the flow and the differential cases. This story builds cmd/mktemp to meet srd036-mktemp R1 to R2, and its tests compare it with gmktemp.

<!-- field: goals -->
## Goals

- G1: cmd/mktemp matches gmktemp byte for byte on srd036-mktemp R1 to R2.

<!-- req: R1 -->
## R1 - srd036-mktemp R1 to R2

<!-- req: R1.1 -->
### R1.1

cmd/mktemp meets srd036-mktemp R1: Default behavior (5 items).

<!-- req: R1.2 -->
### R1.2

cmd/mktemp meets srd036-mktemp R2: Directory mode (-d, --directory) (3 items).

<!-- field: non_goals -->
## Non-goals

- The requirement groups of srd036-mktemp outside R1 to R2, which mktemp's other stories hold.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/mktemp's differential tests for srd036-mktemp R1 pass against gmktemp.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/mktemp/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/mktemp's differential tests for srd036-mktemp R2 pass against gmktemp.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/mktemp/...

<!-- field: applicability -->
#### Applicability

local
