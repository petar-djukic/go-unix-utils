---
id: st119-test
title: "test meets srd104-test R1 to R4: File tests; String and integer tests; Logical operators; Exit codes and SIGPIPE"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep096-test
- as_a: user of GNU coreutils' test
- i_want: a Go test that behaves as gtest does for File tests; String and integer tests; Logical operators; Exit codes and SIGPIPE
- so_that: the Go test replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 3
- rank: 119
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd104-test.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd104-test.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd104-test.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd104-test.md#r4

<!-- field: problem -->
## Problem

srd104-test specifies test R1 to R4, and the use case and test suite (rel12.1-uc003-test, test-rel12.1) give the flow and the differential cases. This story builds cmd/test to meet srd104-test R1 to R4, and its tests compare it with gtest.

<!-- field: goals -->
## Goals

- G1: cmd/test matches gtest byte for byte on srd104-test R1 to R4.

<!-- req: R1 -->
## R1 - srd104-test R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/test meets srd104-test R1: File tests (2 items).

<!-- req: R1.2 -->
### R1.2

cmd/test meets srd104-test R2: String and integer tests (2 items).

<!-- req: R1.3 -->
### R1.3

cmd/test meets srd104-test R3: Logical operators (2 items).

<!-- req: R1.4 -->
### R1.4

cmd/test meets srd104-test R4: Exit codes and SIGPIPE (2 items).

<!-- field: non_goals -->
## Non-goals

- What srd104-test leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/test's differential tests for srd104-test R1 pass against gtest.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/test/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/test's differential tests for srd104-test R2 pass against gtest.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/test/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/test's differential tests for srd104-test R3 pass against gtest.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/test/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/test's differential tests for srd104-test R4 pass against gtest.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/test/...

<!-- field: applicability -->
#### Applicability

local
