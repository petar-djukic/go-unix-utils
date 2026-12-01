---
id: st032-arch
title: "arch meets srd045-arch R1 to R3: Default behavior; Error handling; Differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep015-arch
- as_a: user of GNU coreutils' arch
- i_want: a Go arch that behaves as garch does for Default behavior; Error handling; Differential testing
- so_that: the Go arch replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 3
- rank: 32
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd045-arch.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd045-arch.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd045-arch.md#r3

<!-- field: problem -->
## Problem

srd045-arch specifies arch R1 to R3, and the use case and test suite (rel03.1-uc002-arch, test-rel03.1) give the flow and the differential cases. This story builds cmd/arch to meet srd045-arch R1 to R3, and its tests compare it with garch.

<!-- field: goals -->
## Goals

- G1: cmd/arch matches garch byte for byte on srd045-arch R1 to R3.

<!-- req: R1 -->
## R1 - srd045-arch R1 to R3

<!-- req: R1.1 -->
### R1.1

cmd/arch meets srd045-arch R1: Default behavior (2 items).

<!-- req: R1.2 -->
### R1.2

cmd/arch meets srd045-arch R2: Error handling (2 items).

<!-- req: R1.3 -->
### R1.3

cmd/arch meets srd045-arch R3: Differential testing (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd045-arch leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/arch's differential tests for srd045-arch R1 pass against garch.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/arch/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/arch's differential tests for srd045-arch R2 pass against garch.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/arch/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/arch's differential tests for srd045-arch R3 pass against garch.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/arch/...

<!-- field: applicability -->
#### Applicability

local
