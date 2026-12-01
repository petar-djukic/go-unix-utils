---
id: st126-pee
title: "pee meets srd113-pee R1 to R2: Pipe teeing; Exit codes and SIGPIPE"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep102-pee
- as_a: user of moreutils' pee
- i_want: a Go pee that behaves as pee does for Pipe teeing; Exit codes and SIGPIPE
- so_that: the Go pee replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 2
- rank: 126
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd113-pee.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd113-pee.md#r2

<!-- field: problem -->
## Problem

srd113-pee specifies pee R1 to R2, and the use case and test suite (rel14.0-uc002-pee, test-rel14.0) give the flow and the differential cases. This story builds cmd/pee to meet srd113-pee R1 to R2, and its tests compare it with pee.

<!-- field: goals -->
## Goals

- G1: cmd/pee matches pee byte for byte on srd113-pee R1 to R2.

<!-- req: R1 -->
## R1 - srd113-pee R1 to R2

<!-- req: R1.1 -->
### R1.1

cmd/pee meets srd113-pee R1: Pipe teeing (3 items).

<!-- req: R1.2 -->
### R1.2

cmd/pee meets srd113-pee R2: Exit codes and SIGPIPE (2 items).

<!-- field: non_goals -->
## Non-goals

- What srd113-pee leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/pee's differential tests for srd113-pee R1 pass against pee.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/pee/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/pee's differential tests for srd113-pee R2 pass against pee.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/pee/...

<!-- field: applicability -->
#### Applicability

local
