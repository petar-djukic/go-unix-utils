---
id: st034-hostname
title: "hostname meets srd047-hostname R1 to R3: Default behavior; Error handling; Differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep017-hostname
- as_a: user of GNU coreutils' hostname
- i_want: a Go hostname that behaves as ghostname does for Default behavior; Error handling; Differential testing
- so_that: the Go hostname replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 3
- rank: 34
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd047-hostname.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd047-hostname.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd047-hostname.md#r3

<!-- field: problem -->
## Problem

srd047-hostname specifies hostname R1 to R3, and the use case and test suite (rel03.1-uc004-hostname, test-rel03.1) give the flow and the differential cases. This story builds cmd/hostname to meet srd047-hostname R1 to R3, and its tests compare it with ghostname.

<!-- field: goals -->
## Goals

- G1: cmd/hostname matches ghostname byte for byte on srd047-hostname R1 to R3.

<!-- req: R1 -->
## R1 - srd047-hostname R1 to R3

<!-- req: R1.1 -->
### R1.1

cmd/hostname meets srd047-hostname R1: Default behavior (2 items).

<!-- req: R1.2 -->
### R1.2

cmd/hostname meets srd047-hostname R2: Error handling (2 items).

<!-- req: R1.3 -->
### R1.3

cmd/hostname meets srd047-hostname R3: Differential testing (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd047-hostname leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/hostname's differential tests for srd047-hostname R1 pass against ghostname.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/hostname/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/hostname's differential tests for srd047-hostname R2 pass against ghostname.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/hostname/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/hostname's differential tests for srd047-hostname R3 pass against ghostname.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/hostname/...

<!-- field: applicability -->
#### Applicability

local
