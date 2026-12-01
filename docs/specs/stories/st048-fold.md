---
id: st048-fold
title: "fold meets srd023-fold R1 to R4: Core line wrapping; Width and byte-mode flags (-w, -b); Space-break mode (-s); Exit codes and SIGPIPE"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep028-fold
- as_a: user of GNU coreutils' fold
- i_want: a Go fold that behaves as gfold does for Core line wrapping; Width and byte-mode flags (-w, -b); Space-break mode (-s); Exit codes and SIGPIPE
- so_that: the Go fold replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 48
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd023-fold.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd023-fold.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd023-fold.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd023-fold.md#r4

<!-- field: problem -->
## Problem

srd023-fold specifies fold R1 to R4, and the use case and test suite (rel05.0-uc004-fold, test-rel05.0) give the flow and the differential cases. This story builds cmd/fold to meet srd023-fold R1 to R4, and its tests compare it with gfold.

<!-- field: goals -->
## Goals

- G1: cmd/fold matches gfold byte for byte on srd023-fold R1 to R4.

<!-- req: R1 -->
## R1 - srd023-fold R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/fold meets srd023-fold R1: Core line wrapping (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/fold meets srd023-fold R2: Width and byte-mode flags (-w, -b) (3 items).

<!-- req: R1.3 -->
### R1.3

cmd/fold meets srd023-fold R3: Space-break mode (-s) (4 items).

<!-- req: R1.4 -->
### R1.4

cmd/fold meets srd023-fold R4: Exit codes and SIGPIPE (4 items).

<!-- field: non_goals -->
## Non-goals

- What srd023-fold leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/fold's differential tests for srd023-fold R1 pass against gfold.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/fold/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/fold's differential tests for srd023-fold R2 pass against gfold.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/fold/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/fold's differential tests for srd023-fold R3 pass against gfold.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/fold/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/fold's differential tests for srd023-fold R4 pass against gfold.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/fold/...

<!-- field: applicability -->
#### Applicability

local
