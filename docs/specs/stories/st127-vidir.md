---
id: st127-vidir
title: "vidir meets srd114-vidir R1 to R2: Directory editing; Exit codes and SIGPIPE"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep103-vidir
- as_a: user of moreutils' vidir
- i_want: a Go vidir that behaves as vidir does for Directory editing; Exit codes and SIGPIPE
- so_that: the Go vidir replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 2
- rank: 127
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd114-vidir.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd114-vidir.md#r2

<!-- field: problem -->
## Problem

srd114-vidir specifies vidir R1 to R2, and the use case and test suite (rel14.0-uc003-vidir, test-rel14.0) give the flow and the differential cases. This story builds cmd/vidir to meet srd114-vidir R1 to R2, and its tests compare it with vidir.

<!-- field: goals -->
## Goals

- G1: cmd/vidir matches vidir byte for byte on srd114-vidir R1 to R2.

<!-- req: R1 -->
## R1 - srd114-vidir R1 to R2

<!-- req: R1.1 -->
### R1.1

cmd/vidir meets srd114-vidir R1: Directory editing (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/vidir meets srd114-vidir R2: Exit codes and SIGPIPE (2 items).

<!-- field: non_goals -->
## Non-goals

- What srd114-vidir leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/vidir's differential tests for srd114-vidir R1 pass against vidir.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/vidir/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/vidir's differential tests for srd114-vidir R2 pass against vidir.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/vidir/...

<!-- field: applicability -->
#### Applicability

local
