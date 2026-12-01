---
id: st122-dir
title: "dir meets srd107-dir R1 to R2: Default behavior and output format; Exit codes and signal handling"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep098-dir
- as_a: user of GNU coreutils' dir
- i_want: a Go dir that behaves as gdir does for Default behavior and output format; Exit codes and signal handling
- so_that: the Go dir replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 3
- rank: 122
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd107-dir.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd107-dir.md#r2

<!-- field: problem -->
## Problem

srd107-dir specifies dir R1 to R2, and the use case and test suite (rel13.0-uc002-dir, test-rel13.0) give the flow and the differential cases. This story builds cmd/dir to meet srd107-dir R1 to R2, and its tests compare it with gdir.

<!-- field: goals -->
## Goals

- G1: cmd/dir matches gdir byte for byte on srd107-dir R1 to R2.

<!-- req: R1 -->
## R1 - srd107-dir R1 to R2

<!-- req: R1.1 -->
### R1.1

cmd/dir meets srd107-dir R1: Default behavior and output format (5 items).

<!-- req: R1.2 -->
### R1.2

cmd/dir meets srd107-dir R2: Exit codes and signal handling (4 items).

<!-- field: non_goals -->
## Non-goals

- What srd107-dir leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/dir's differential tests for srd107-dir R1 pass against gdir.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/dir/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/dir's differential tests for srd107-dir R2 pass against gdir.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/dir/...

<!-- field: applicability -->
#### Applicability

local
