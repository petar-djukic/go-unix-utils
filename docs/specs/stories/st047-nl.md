---
id: st047-nl
title: "nl meets srd022-nl R1 to R4: Default line numbering; Numbering style flags (-b, -h, -f); Format and numbering options (-n, -w, -s, -v, -i, -l); Section delimiters and page reset (-d, -p, -l)"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep027-nl
- as_a: user of GNU coreutils' nl
- i_want: a Go nl that behaves as gnl does for Default line numbering; Numbering style flags (-b, -h, -f); Format and numbering options (-n, -w, -s, -v, -i, -l); Section delimiters and page reset (-d, -p, -l)
- so_that: the Go nl replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 47
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd022-nl.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd022-nl.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd022-nl.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd022-nl.md#r4

<!-- field: problem -->
## Problem

srd022-nl specifies nl R1 to R4, and the use case and test suite (rel05.0-uc003-nl, test-rel05.0) give the flow and the differential cases. This story builds cmd/nl to meet srd022-nl R1 to R4, and its tests compare it with gnl.

<!-- field: goals -->
## Goals

- G1: cmd/nl matches gnl byte for byte on srd022-nl R1 to R4.

<!-- req: R1 -->
## R1 - srd022-nl R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/nl meets srd022-nl R1: Default line numbering (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/nl meets srd022-nl R2: Numbering style flags (-b, -h, -f) (4 items).

<!-- req: R1.3 -->
### R1.3

cmd/nl meets srd022-nl R3: Format and numbering options (-n, -w, -s, -v, -i, -l) (4 items).

<!-- req: R1.4 -->
### R1.4

cmd/nl meets srd022-nl R4: Section delimiters and page reset (-d, -p, -l) (4 items).

<!-- field: non_goals -->
## Non-goals

- What srd022-nl leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/nl's differential tests for srd022-nl R1 pass against gnl.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/nl/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/nl's differential tests for srd022-nl R2 pass against gnl.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/nl/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/nl's differential tests for srd022-nl R3 pass against gnl.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/nl/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/nl's differential tests for srd022-nl R4 pass against gnl.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/nl/...

<!-- field: applicability -->
#### Applicability

local
