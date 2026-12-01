---
id: st046-tac
title: "tac meets srd021-tac R1 to R4: Core reversal behavior; Separator options (-s, -b, -r); Exit codes and SIGPIPE; Differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep026-tac
- as_a: user of GNU coreutils' tac
- i_want: a Go tac that behaves as gtac does for Core reversal behavior; Separator options (-s, -b, -r); Exit codes and SIGPIPE; Differential testing
- so_that: the Go tac replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 46
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd021-tac.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd021-tac.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd021-tac.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd021-tac.md#r4

<!-- field: problem -->
## Problem

srd021-tac specifies tac R1 to R4, and the use case and test suite (rel05.0-uc002-tac, test-rel05.0) give the flow and the differential cases. This story builds cmd/tac to meet srd021-tac R1 to R4, and its tests compare it with gtac.

<!-- field: goals -->
## Goals

- G1: cmd/tac matches gtac byte for byte on srd021-tac R1 to R4.

<!-- req: R1 -->
## R1 - srd021-tac R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/tac meets srd021-tac R1: Core reversal behavior (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/tac meets srd021-tac R2: Separator options (-s, -b, -r) (4 items).

<!-- req: R1.3 -->
### R1.3

cmd/tac meets srd021-tac R3: Exit codes and SIGPIPE (4 items).

<!-- req: R1.4 -->
### R1.4

cmd/tac meets srd021-tac R4: Differential testing (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd021-tac leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/tac's differential tests for srd021-tac R1 pass against gtac.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/tac/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/tac's differential tests for srd021-tac R2 pass against gtac.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/tac/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/tac's differential tests for srd021-tac R3 pass against gtac.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/tac/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/tac's differential tests for srd021-tac R4 pass against gtac.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/tac/...

<!-- field: applicability -->
#### Applicability

local
