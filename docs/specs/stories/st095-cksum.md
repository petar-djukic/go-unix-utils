---
id: st095-cksum
title: "cksum meets srd077-cksum R1 to R3: Default CRC checksum; Algorithm selection and output format; Exit codes and SIGPIPE"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep072-cksum
- as_a: user of GNU coreutils' cksum
- i_want: a Go cksum that behaves as gcksum does for Default CRC checksum; Algorithm selection and output format; Exit codes and SIGPIPE
- so_that: the Go cksum replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 3
- rank: 95
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd077-cksum.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd077-cksum.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd077-cksum.md#r3

<!-- field: problem -->
## Problem

srd077-cksum specifies cksum R1 to R3, and the use case and test suite (rel09.0-uc004-cksum, test-rel09.0) give the flow and the differential cases. This story builds cmd/cksum to meet srd077-cksum R1 to R3, and its tests compare it with gcksum.

<!-- field: goals -->
## Goals

- G1: cmd/cksum matches gcksum byte for byte on srd077-cksum R1 to R3.

<!-- req: R1 -->
## R1 - srd077-cksum R1 to R3

<!-- req: R1.1 -->
### R1.1

cmd/cksum meets srd077-cksum R1: Default CRC checksum (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/cksum meets srd077-cksum R2: Algorithm selection and output format (3 items).

<!-- req: R1.3 -->
### R1.3

cmd/cksum meets srd077-cksum R3: Exit codes and SIGPIPE (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd077-cksum leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/cksum's differential tests for srd077-cksum R1 pass against gcksum.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/cksum/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/cksum's differential tests for srd077-cksum R2 pass against gcksum.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/cksum/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/cksum's differential tests for srd077-cksum R3 pass against gcksum.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/cksum/...

<!-- field: applicability -->
#### Applicability

local
