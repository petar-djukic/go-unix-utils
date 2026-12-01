---
id: st067-printenv
title: "printenv meets srd040-printenv R1 to R3: Default behavior; Output formatting and exit codes; Differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep045-printenv
- as_a: user of GNU coreutils' printenv
- i_want: a Go printenv that behaves as gprintenv does for Default behavior; Output formatting and exit codes; Differential testing
- so_that: the Go printenv replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 3
- rank: 67
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd040-printenv.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd040-printenv.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd040-printenv.md#r3

<!-- field: problem -->
## Problem

srd040-printenv specifies printenv R1 to R3, and the use case and test suite (rel06.1-uc002-printenv, test-rel06.1) give the flow and the differential cases. This story builds cmd/printenv to meet srd040-printenv R1 to R3, and its tests compare it with gprintenv.

<!-- field: goals -->
## Goals

- G1: cmd/printenv matches gprintenv byte for byte on srd040-printenv R1 to R3.

<!-- req: R1 -->
## R1 - srd040-printenv R1 to R3

<!-- req: R1.1 -->
### R1.1

cmd/printenv meets srd040-printenv R1: Default behavior (3 items).

<!-- req: R1.2 -->
### R1.2

cmd/printenv meets srd040-printenv R2: Output formatting and exit codes (4 items).

<!-- req: R1.3 -->
### R1.3

cmd/printenv meets srd040-printenv R3: Differential testing (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd040-printenv leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/printenv's differential tests for srd040-printenv R1 pass against gprintenv.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/printenv/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/printenv's differential tests for srd040-printenv R2 pass against gprintenv.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/printenv/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/printenv's differential tests for srd040-printenv R3 pass against gprintenv.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/printenv/...

<!-- field: applicability -->
#### Applicability

local
