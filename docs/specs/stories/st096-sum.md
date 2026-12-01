---
id: st096-sum
title: "sum meets srd078-sum R1 to R3: Default checksum computation; Algorithm selection; Exit codes and SIGPIPE"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep073-sum
- as_a: user of GNU coreutils' sum
- i_want: a Go sum that behaves as gsum does for Default checksum computation; Algorithm selection; Exit codes and SIGPIPE
- so_that: the Go sum replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 3
- rank: 96
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd078-sum.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd078-sum.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd078-sum.md#r3

<!-- field: problem -->
## Problem

srd078-sum specifies sum R1 to R3, and the use case and test suite (rel09.0-uc005-sum, test-rel09.0) give the flow and the differential cases. This story builds cmd/sum to meet srd078-sum R1 to R3, and its tests compare it with gsum.

<!-- field: goals -->
## Goals

- G1: cmd/sum matches gsum byte for byte on srd078-sum R1 to R3.

<!-- req: R1 -->
## R1 - srd078-sum R1 to R3

<!-- req: R1.1 -->
### R1.1

cmd/sum meets srd078-sum R1: Default checksum computation (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/sum meets srd078-sum R2: Algorithm selection (2 items).

<!-- req: R1.3 -->
### R1.3

cmd/sum meets srd078-sum R3: Exit codes and SIGPIPE (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd078-sum leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/sum's differential tests for srd078-sum R1 pass against gsum.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/sum/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/sum's differential tests for srd078-sum R2 pass against gsum.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/sum/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/sum's differential tests for srd078-sum R3 pass against gsum.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/sum/...

<!-- field: applicability -->
#### Applicability

local
