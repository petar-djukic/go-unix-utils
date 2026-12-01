---
id: st051-cut
title: "cut meets srd026-cut R1 to R4: Byte and character selection (-b, -c); Field selection (-f, -d, -s); Complement mode (--complement); Exit codes and SIGPIPE"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep031-cut
- as_a: user of GNU coreutils' cut
- i_want: a Go cut that behaves as gcut does for Byte and character selection (-b, -c); Field selection (-f, -d, -s); Complement mode (--complement); Exit codes and SIGPIPE
- so_that: the Go cut replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 51
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd026-cut.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd026-cut.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd026-cut.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd026-cut.md#r4

<!-- field: problem -->
## Problem

srd026-cut specifies cut R1 to R4, and the use case and test suite (rel05.2-uc001-cut, test-rel05.2) give the flow and the differential cases. This story builds cmd/cut to meet srd026-cut R1 to R4, and its tests compare it with gcut.

<!-- field: goals -->
## Goals

- G1: cmd/cut matches gcut byte for byte on srd026-cut R1 to R4.

<!-- req: R1 -->
## R1 - srd026-cut R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/cut meets srd026-cut R1: Byte and character selection (-b, -c) (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/cut meets srd026-cut R2: Field selection (-f, -d, -s) (4 items).

<!-- req: R1.3 -->
### R1.3

cmd/cut meets srd026-cut R3: Complement mode (--complement) (3 items).

<!-- req: R1.4 -->
### R1.4

cmd/cut meets srd026-cut R4: Exit codes and SIGPIPE (4 items).

<!-- field: non_goals -->
## Non-goals

- What srd026-cut leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/cut's differential tests for srd026-cut R1 pass against gcut.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/cut/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/cut's differential tests for srd026-cut R2 pass against gcut.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/cut/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/cut's differential tests for srd026-cut R3 pass against gcut.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/cut/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/cut's differential tests for srd026-cut R4 pass against gcut.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/cut/...

<!-- field: applicability -->
#### Applicability

local
