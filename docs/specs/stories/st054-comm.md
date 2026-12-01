---
id: st054-comm
title: "comm meets srd029-comm R1 to R4: Three-column comparison output; Column suppression flags (-1, -2, -3); Order checking and output delimiter; Exit codes and SIGPIPE"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep034-comm
- as_a: user of GNU coreutils' comm
- i_want: a Go comm that behaves as gcomm does for Three-column comparison output; Column suppression flags (-1, -2, -3); Order checking and output delimiter; Exit codes and SIGPIPE
- so_that: the Go comm replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 54
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd029-comm.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd029-comm.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd029-comm.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd029-comm.md#r4

<!-- field: problem -->
## Problem

srd029-comm specifies comm R1 to R4, and the use case and test suite (rel05.3-uc002-comm, test-rel05.3) give the flow and the differential cases. This story builds cmd/comm to meet srd029-comm R1 to R4, and its tests compare it with gcomm.

<!-- field: goals -->
## Goals

- G1: cmd/comm matches gcomm byte for byte on srd029-comm R1 to R4.

<!-- req: R1 -->
## R1 - srd029-comm R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/comm meets srd029-comm R1: Three-column comparison output (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/comm meets srd029-comm R2: Column suppression flags (-1, -2, -3) (4 items).

<!-- req: R1.3 -->
### R1.3

cmd/comm meets srd029-comm R3: Order checking and output delimiter (4 items).

<!-- req: R1.4 -->
### R1.4

cmd/comm meets srd029-comm R4: Exit codes and SIGPIPE (4 items).

<!-- field: non_goals -->
## Non-goals

- What srd029-comm leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/comm's differential tests for srd029-comm R1 pass against gcomm.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/comm/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/comm's differential tests for srd029-comm R2 pass against gcomm.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/comm/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/comm's differential tests for srd029-comm R3 pass against gcomm.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/comm/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/comm's differential tests for srd029-comm R4 pass against gcomm.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/comm/...

<!-- field: applicability -->
#### Applicability

local
