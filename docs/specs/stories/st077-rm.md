---
id: st077-rm
title: "rm meets srd058-rm R1 to R4: Basic file removal; Recursive removal and force mode; Interactive modes and verbose output; Exit codes and differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep054-rm
- as_a: user of GNU coreutils' rm
- i_want: a Go rm that behaves as grm does for Basic file removal; Recursive removal and force mode; Interactive modes and verbose output; Exit codes and differential testing
- so_that: the Go rm replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 77
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd058-rm.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd058-rm.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd058-rm.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd058-rm.md#r4

<!-- field: problem -->
## Problem

srd058-rm specifies rm R1 to R4, and the use case and test suite (rel07.1-uc003-rm, test-rel07.1) give the flow and the differential cases. This story builds cmd/rm to meet srd058-rm R1 to R4, and its tests compare it with grm.

<!-- field: goals -->
## Goals

- G1: cmd/rm matches grm byte for byte on srd058-rm R1 to R4.

<!-- req: R1 -->
## R1 - srd058-rm R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/rm meets srd058-rm R1: Basic file removal (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/rm meets srd058-rm R2: Recursive removal and force mode (4 items).

<!-- req: R1.3 -->
### R1.3

cmd/rm meets srd058-rm R3: Interactive modes and verbose output (4 items).

<!-- req: R1.4 -->
### R1.4

cmd/rm meets srd058-rm R4: Exit codes and differential testing (4 items).

<!-- field: non_goals -->
## Non-goals

- What srd058-rm leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/rm's differential tests for srd058-rm R1 pass against grm.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/rm/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/rm's differential tests for srd058-rm R2 pass against grm.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/rm/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/rm's differential tests for srd058-rm R3 pass against grm.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/rm/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/rm's differential tests for srd058-rm R4 pass against grm.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/rm/...

<!-- field: applicability -->
#### Applicability

local
