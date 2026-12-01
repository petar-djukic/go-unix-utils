---
id: st015-sponge-2
title: "sponge meets srd007-sponge R3 to R6: Append mode (-a); Passthrough mode (no output filename); Exit codes and error handling; Differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep003-sponge
- as_a: user of moreutils' sponge
- i_want: a Go sponge that behaves as sponge does for Append mode (-a); Passthrough mode (no output filename); Exit codes and error handling; Differential testing
- so_that: the Go sponge replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 15
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd007-sponge.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd007-sponge.md#r4
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd007-sponge.md#r5
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd007-sponge.md#r6
- depends_on:
  1. st014-sponge-1

<!-- field: problem -->
## Problem

srd007-sponge specifies sponge R3 to R6, and the use case and test suite (rel01.2-uc001-sponge, test-rel01.2) give the flow and the differential cases. This story extends cmd/sponge to meet srd007-sponge R3 to R6, and its tests compare it with sponge.

<!-- field: goals -->
## Goals

- G1: cmd/sponge matches sponge byte for byte on srd007-sponge R3 to R6.

<!-- req: R1 -->
## R1 - srd007-sponge R3 to R6

<!-- req: R1.1 -->
### R1.1

cmd/sponge meets srd007-sponge R3: Append mode (-a) (3 items).

<!-- req: R1.2 -->
### R1.2

cmd/sponge meets srd007-sponge R4: Passthrough mode (no output filename) (3 items).

<!-- req: R1.3 -->
### R1.3

cmd/sponge meets srd007-sponge R5: Exit codes and error handling (4 items).

<!-- req: R1.4 -->
### R1.4

cmd/sponge meets srd007-sponge R6: Differential testing (2 items).

<!-- field: non_goals -->
## Non-goals

- The requirement groups of srd007-sponge outside R3 to R6, which sponge's other stories hold.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/sponge's differential tests for srd007-sponge R3 pass against sponge.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/sponge/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/sponge's differential tests for srd007-sponge R4 pass against sponge.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/sponge/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/sponge's differential tests for srd007-sponge R5 pass against sponge.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/sponge/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/sponge's differential tests for srd007-sponge R6 pass against sponge.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/sponge/...

<!-- field: applicability -->
#### Applicability

local
