---
id: st010-magefiles
title: "magefiles meets srd011-magefiles R1 to R5: Build target (scaffold-provided); Lint target (scaffold-provided); Clean target (scaffold-provided); Install target (scaffold-provided); Configuration contract (scaffold-provided)"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep001-foundation
- as_a: coding agent building a go-unix-utils utility
- i_want: magefiles built as srd011-magefiles R1 to R5 specifies
- so_that: the utilities build on one shared, tested implementation
- points: 2
- rank: 10
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd011-magefiles.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd011-magefiles.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd011-magefiles.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd011-magefiles.md#r4
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd011-magefiles.md#r5

<!-- field: problem -->
## Problem

magefiles (Build Lifecycle Targets (scaffold-provided)) is specified by srd011-magefiles, with the use case and test suite rel00.0-uc001-magefiles, test-rel00.0. It has no code yet, and this story builds srd011-magefiles R1 to R5.

<!-- field: goals -->
## Goals

- G1: magefiles meets srd011-magefiles R1 to R5.

<!-- req: R1 -->
## R1 - srd011-magefiles R1 to R5

<!-- req: R1.1 -->
### R1.1

magefiles meets srd011-magefiles R1: Build target (scaffold-provided) (1 items).

<!-- req: R1.2 -->
### R1.2

magefiles meets srd011-magefiles R2: Lint target (scaffold-provided) (1 items).

<!-- req: R1.3 -->
### R1.3

magefiles meets srd011-magefiles R3: Clean target (scaffold-provided) (1 items).

<!-- req: R1.4 -->
### R1.4

magefiles meets srd011-magefiles R4: Install target (scaffold-provided) (1 items).

<!-- req: R1.5 -->
### R1.5

magefiles meets srd011-magefiles R5: Configuration contract (scaffold-provided) (1 items).

<!-- field: non_goals -->
## Non-goals

- What srd011-magefiles leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./magefiles/... passes, covering srd011-magefiles R1.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./magefiles/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

go test ./magefiles/... passes, covering srd011-magefiles R2.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./magefiles/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

go test ./magefiles/... passes, covering srd011-magefiles R3.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./magefiles/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

go test ./magefiles/... passes, covering srd011-magefiles R4.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./magefiles/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC5 -->
### AC5

go test ./magefiles/... passes, covering srd011-magefiles R5.

<!-- field: traces -->
#### Traces

- [R1.5](#r15)

<!-- field: tests -->
#### Tests

- go test ./magefiles/...

<!-- field: applicability -->
#### Applicability

local
