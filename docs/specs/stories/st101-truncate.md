---
id: st101-truncate
title: "truncate meets srd083-truncate R1 to R3: Size specification; Reference file; Exit codes and SIGPIPE"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep078-truncate
- as_a: user of GNU coreutils' truncate
- i_want: a Go truncate that behaves as gtruncate does for Size specification; Reference file; Exit codes and SIGPIPE
- so_that: the Go truncate replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 3
- rank: 101
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd083-truncate.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd083-truncate.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd083-truncate.md#r3

<!-- field: problem -->
## Problem

srd083-truncate specifies truncate R1 to R3, and the use case and test suite (rel10.0-uc002-truncate, test-rel10.0) give the flow and the differential cases. This story builds cmd/truncate to meet srd083-truncate R1 to R3, and its tests compare it with gtruncate.

<!-- field: goals -->
## Goals

- G1: cmd/truncate matches gtruncate byte for byte on srd083-truncate R1 to R3.

<!-- req: R1 -->
## R1 - srd083-truncate R1 to R3

<!-- req: R1.1 -->
### R1.1

cmd/truncate meets srd083-truncate R1: Size specification (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/truncate meets srd083-truncate R2: Reference file (2 items).

<!-- req: R1.3 -->
### R1.3

cmd/truncate meets srd083-truncate R3: Exit codes and SIGPIPE (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd083-truncate leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/truncate's differential tests for srd083-truncate R1 pass against gtruncate.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/truncate/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/truncate's differential tests for srd083-truncate R2 pass against gtruncate.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/truncate/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/truncate's differential tests for srd083-truncate R3 pass against gtruncate.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/truncate/...

<!-- field: applicability -->
#### Applicability

local
