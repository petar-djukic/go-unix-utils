---
id: st083-factor
title: "factor meets srd065-factor R1 to R4: Core factorization behavior; Stdin mode and input handling; Help, version, and output; Exit codes and differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep060-factor
- as_a: user of GNU coreutils' factor
- i_want: a Go factor that behaves as gfactor does for Core factorization behavior; Stdin mode and input handling; Help, version, and output; Exit codes and differential testing
- so_that: the Go factor replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 83
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd065-factor.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd065-factor.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd065-factor.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd065-factor.md#r4

<!-- field: problem -->
## Problem

srd065-factor specifies factor R1 to R4, and the use case and test suite (rel08.0-uc006-factor, test-rel08.0) give the flow and the differential cases. This story builds cmd/factor to meet srd065-factor R1 to R4, and its tests compare it with gfactor.

<!-- field: goals -->
## Goals

- G1: cmd/factor matches gfactor byte for byte on srd065-factor R1 to R4.

<!-- req: R1 -->
## R1 - srd065-factor R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/factor meets srd065-factor R1: Core factorization behavior (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/factor meets srd065-factor R2: Stdin mode and input handling (4 items).

<!-- req: R1.3 -->
### R1.3

cmd/factor meets srd065-factor R3: Help, version, and output (4 items).

<!-- req: R1.4 -->
### R1.4

cmd/factor meets srd065-factor R4: Exit codes and differential testing (4 items).

<!-- field: non_goals -->
## Non-goals

- What srd065-factor leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/factor's differential tests for srd065-factor R1 pass against gfactor.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/factor/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/factor's differential tests for srd065-factor R2 pass against gfactor.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/factor/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/factor's differential tests for srd065-factor R3 pass against gfactor.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/factor/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/factor's differential tests for srd065-factor R4 pass against gfactor.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/factor/...

<!-- field: applicability -->
#### Applicability

local
