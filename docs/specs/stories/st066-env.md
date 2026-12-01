---
id: st066-env
title: "env meets srd039-env R1 to R4: Default behavior; Environment modification; Output formatting and exit codes; Differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep044-env
- as_a: user of GNU coreutils' env
- i_want: a Go env that behaves as genv does for Default behavior; Environment modification; Output formatting and exit codes; Differential testing
- so_that: the Go env replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 66
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd039-env.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd039-env.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd039-env.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd039-env.md#r4

<!-- field: problem -->
## Problem

srd039-env specifies env R1 to R4, and the use case and test suite (rel06.1-uc001-env, test-rel06.1) give the flow and the differential cases. This story builds cmd/env to meet srd039-env R1 to R4, and its tests compare it with genv.

<!-- field: goals -->
## Goals

- G1: cmd/env matches genv byte for byte on srd039-env R1 to R4.

<!-- req: R1 -->
## R1 - srd039-env R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/env meets srd039-env R1: Default behavior (3 items).

<!-- req: R1.2 -->
### R1.2

cmd/env meets srd039-env R2: Environment modification (3 items).

<!-- req: R1.3 -->
### R1.3

cmd/env meets srd039-env R3: Output formatting and exit codes (3 items).

<!-- req: R1.4 -->
### R1.4

cmd/env meets srd039-env R4: Differential testing (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd039-env leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/env's differential tests for srd039-env R1 pass against genv.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/env/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/env's differential tests for srd039-env R2 pass against genv.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/env/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/env's differential tests for srd039-env R3 pass against genv.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/env/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/env's differential tests for srd039-env R4 pass against genv.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/env/...

<!-- field: applicability -->
#### Applicability

local
