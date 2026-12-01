---
id: st050-unexpand
title: "unexpand meets srd025-unexpand R1 to R4: Default behavior (leading whitespace only); Convert all whitespace (-a); Custom tab stops (-t); Exit codes and SIGPIPE"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep030-unexpand
- as_a: user of GNU coreutils' unexpand
- i_want: a Go unexpand that behaves as gunexpand does for Default behavior (leading whitespace only); Convert all whitespace (-a); Custom tab stops (-t); Exit codes and SIGPIPE
- so_that: the Go unexpand replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 50
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd025-unexpand.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd025-unexpand.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd025-unexpand.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd025-unexpand.md#r4

<!-- field: problem -->
## Problem

srd025-unexpand specifies unexpand R1 to R4, and the use case and test suite (rel05.1-uc002-unexpand, test-rel05.1) give the flow and the differential cases. This story builds cmd/unexpand to meet srd025-unexpand R1 to R4, and its tests compare it with gunexpand.

<!-- field: goals -->
## Goals

- G1: cmd/unexpand matches gunexpand byte for byte on srd025-unexpand R1 to R4.

<!-- req: R1 -->
## R1 - srd025-unexpand R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/unexpand meets srd025-unexpand R1: Default behavior (leading whitespace only) (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/unexpand meets srd025-unexpand R2: Convert all whitespace (-a) (3 items).

<!-- req: R1.3 -->
### R1.3

cmd/unexpand meets srd025-unexpand R3: Custom tab stops (-t) (3 items).

<!-- req: R1.4 -->
### R1.4

cmd/unexpand meets srd025-unexpand R4: Exit codes and SIGPIPE (4 items).

<!-- field: non_goals -->
## Non-goals

- What srd025-unexpand leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/unexpand's differential tests for srd025-unexpand R1 pass against gunexpand.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/unexpand/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/unexpand's differential tests for srd025-unexpand R2 pass against gunexpand.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/unexpand/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/unexpand's differential tests for srd025-unexpand R3 pass against gunexpand.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/unexpand/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/unexpand's differential tests for srd025-unexpand R4 pass against gunexpand.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/unexpand/...

<!-- field: applicability -->
#### Applicability

local
