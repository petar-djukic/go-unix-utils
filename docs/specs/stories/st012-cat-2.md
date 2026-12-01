---
id: st012-cat-2
title: "cat meets srd006-cat R4: Non-printing display (-v, -E, -T, -A, -e, -t)"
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
- i_want: a Go cat that behaves as gcat does for Non-printing display (-v, -E, -T, -A, -e, -t)
- so_that: the Go cat replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 3
- rank: 12
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd006-cat.md#r4
- depends_on:
  1. st011-cat-1

<!-- field: problem -->
## Problem

srd006-cat specifies cat R4, and the use case and test suite (rel01.1-uc001-cat, test-rel01.1) give the flow and the differential cases. This story extends cmd/cat to meet srd006-cat R4, and its tests compare it with gcat.

<!-- field: goals -->
## Goals

- G1: cmd/cat matches gcat byte for byte on srd006-cat R4.

<!-- req: R1 -->
## R1 - srd006-cat R4

<!-- req: R1.1 -->
### R1.1

cmd/cat meets srd006-cat R4: Non-printing display (-v, -E, -T, -A, -e, -t) (9 items).

<!-- field: non_goals -->
## Non-goals

- The requirement groups of srd006-cat outside R4, which cat's other stories hold.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/cat's differential tests for srd006-cat R4 pass against gcat.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/cat/...

<!-- field: applicability -->
#### Applicability

local
