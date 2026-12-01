---
id: st049-expand
title: "expand meets srd024-expand R1 to R4: Default tab expansion (tab stop every 8 columns); Custom tab stops (-t); Exit codes and SIGPIPE; Differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep029-expand
- as_a: user of GNU coreutils' expand
- i_want: a Go expand that behaves as gexpand does for Default tab expansion (tab stop every 8 columns); Custom tab stops (-t); Exit codes and SIGPIPE; Differential testing
- so_that: the Go expand replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 49
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd024-expand.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd024-expand.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd024-expand.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd024-expand.md#r4

<!-- field: problem -->
## Problem

srd024-expand specifies expand R1 to R4, and the use case and test suite (rel05.1-uc001-expand, test-rel05.1) give the flow and the differential cases. This story builds cmd/expand to meet srd024-expand R1 to R4, and its tests compare it with gexpand.

<!-- field: goals -->
## Goals

- G1: cmd/expand matches gexpand byte for byte on srd024-expand R1 to R4.

<!-- req: R1 -->
## R1 - srd024-expand R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/expand meets srd024-expand R1: Default tab expansion (tab stop every 8 columns) (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/expand meets srd024-expand R2: Custom tab stops (-t) (4 items).

<!-- req: R1.3 -->
### R1.3

cmd/expand meets srd024-expand R3: Exit codes and SIGPIPE (4 items).

<!-- req: R1.4 -->
### R1.4

cmd/expand meets srd024-expand R4: Differential testing (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd024-expand leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/expand's differential tests for srd024-expand R1 pass against gexpand.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/expand/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/expand's differential tests for srd024-expand R2 pass against gexpand.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/expand/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/expand's differential tests for srd024-expand R3 pass against gexpand.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/expand/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/expand's differential tests for srd024-expand R4 pass against gexpand.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/expand/...

<!-- field: applicability -->
#### Applicability

local
