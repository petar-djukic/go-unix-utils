---
id: st003-sys
title: "pkg/sys meets srd002-sys R1 to R3: Terminal width and TTY detection; Extended file metadata; SIGWINCH handling"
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
- i_want: pkg/sys built as srd002-sys R1 to R3 specifies
- so_that: the utilities build on one shared, tested implementation
- points: 5
- rank: 3
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd002-sys.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd002-sys.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd002-sys.md#r3

<!-- field: problem -->
## Problem

pkg/sys (Syscall Abstractions) is specified by srd002-sys, with the use case and test suite rel00.0-uc003-sys, test-rel00.0. It has no code yet, and this story builds srd002-sys R1 to R3.

<!-- field: goals -->
## Goals

- G1: pkg/sys meets srd002-sys R1 to R3.

<!-- req: R1 -->
## R1 - srd002-sys R1 to R3

<!-- req: R1.1 -->
### R1.1

pkg/sys meets srd002-sys R1: Terminal width and TTY detection (7 items).

<!-- req: R1.2 -->
### R1.2

pkg/sys meets srd002-sys R2: Extended file metadata (6 items).

<!-- req: R1.3 -->
### R1.3

pkg/sys meets srd002-sys R3: SIGWINCH handling (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd002-sys leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./pkg/sys/... passes, covering srd002-sys R1.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./pkg/sys/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

go test ./pkg/sys/... passes, covering srd002-sys R2.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./pkg/sys/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

go test ./pkg/sys/... passes, covering srd002-sys R3.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./pkg/sys/...

<!-- field: applicability -->
#### Applicability

local
