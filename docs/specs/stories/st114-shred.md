---
id: st114-shred
title: "shred meets srd099-shred R1 to R3: Overwrite behavior; Output and size control; Exit codes and SIGPIPE"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep091-shred
- as_a: user of GNU coreutils' shred
- i_want: a Go shred that behaves as gshred does for Overwrite behavior; Output and size control; Exit codes and SIGPIPE
- so_that: the Go shred replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 114
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd099-shred.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd099-shred.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd099-shred.md#r3

<!-- field: problem -->
## Problem

srd099-shred specifies shred R1 to R3, and the use case and test suite (rel12.0-uc001-shred, test-rel12.0) give the flow and the differential cases. This story builds cmd/shred to meet srd099-shred R1 to R3, and its tests compare it with gshred.

<!-- field: goals -->
## Goals

- G1: cmd/shred matches gshred byte for byte on srd099-shred R1 to R3.

<!-- req: R1 -->
## R1 - srd099-shred R1 to R3

<!-- req: R1.1 -->
### R1.1

cmd/shred meets srd099-shred R1: Overwrite behavior (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/shred meets srd099-shred R2: Output and size control (4 items).

<!-- req: R1.3 -->
### R1.3

cmd/shred meets srd099-shred R3: Exit codes and SIGPIPE (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd099-shred leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/shred's differential tests for srd099-shred R1 pass against gshred.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/shred/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/shred's differential tests for srd099-shred R2 pass against gshred.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/shred/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/shred's differential tests for srd099-shred R3 pass against gshred.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/shred/...

<!-- field: applicability -->
#### Applicability

local
