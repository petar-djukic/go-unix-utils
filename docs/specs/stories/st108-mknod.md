---
id: st108-mknod
title: "mknod meets srd093-mknod R1 to R2: Special file creation; Exit codes and SIGPIPE"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep085-mknod
- as_a: user of GNU coreutils' mknod
- i_want: a Go mknod that behaves as gmknod does for Special file creation; Exit codes and SIGPIPE
- so_that: the Go mknod replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 2
- rank: 108
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd093-mknod.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd093-mknod.md#r2

<!-- field: problem -->
## Problem

srd093-mknod specifies mknod R1 to R2, and the use case and test suite (rel11.0-uc002-mknod, test-rel11.0) give the flow and the differential cases. This story builds cmd/mknod to meet srd093-mknod R1 to R2, and its tests compare it with gmknod.

<!-- field: goals -->
## Goals

- G1: cmd/mknod matches gmknod byte for byte on srd093-mknod R1 to R2.

<!-- req: R1 -->
## R1 - srd093-mknod R1 to R2

<!-- req: R1.1 -->
### R1.1

cmd/mknod meets srd093-mknod R1: Special file creation (3 items).

<!-- req: R1.2 -->
### R1.2

cmd/mknod meets srd093-mknod R2: Exit codes and SIGPIPE (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd093-mknod leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/mknod's differential tests for srd093-mknod R1 pass against gmknod.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/mknod/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/mknod's differential tests for srd093-mknod R2 pass against gmknod.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/mknod/...

<!-- field: applicability -->
#### Applicability

local
