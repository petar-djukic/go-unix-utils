---
id: st014-sponge-1
title: "sponge meets srd007-sponge R1 to R2: Core soak-before-write contract; Output file handling"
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
- i_want: a Go sponge that behaves as sponge does for Core soak-before-write contract; Output file handling
- so_that: the Go sponge replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 3
- rank: 14
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd007-sponge.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd007-sponge.md#r2

<!-- field: problem -->
## Problem

srd007-sponge specifies sponge R1 to R2, and the use case and test suite (rel01.2-uc001-sponge, test-rel01.2) give the flow and the differential cases. This story builds cmd/sponge to meet srd007-sponge R1 to R2, and its tests compare it with sponge.

<!-- field: goals -->
## Goals

- G1: cmd/sponge matches sponge byte for byte on srd007-sponge R1 to R2.

<!-- req: R1 -->
## R1 - srd007-sponge R1 to R2

<!-- req: R1.1 -->
### R1.1

cmd/sponge meets srd007-sponge R1: Core soak-before-write contract (5 items).

<!-- req: R1.2 -->
### R1.2

cmd/sponge meets srd007-sponge R2: Output file handling (5 items).

<!-- field: non_goals -->
## Non-goals

- The requirement groups of srd007-sponge outside R1 to R2, which sponge's other stories hold.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/sponge's differential tests for srd007-sponge R1 pass against sponge.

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

cmd/sponge's differential tests for srd007-sponge R2 pass against sponge.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/sponge/...

<!-- field: applicability -->
#### Applicability

local
