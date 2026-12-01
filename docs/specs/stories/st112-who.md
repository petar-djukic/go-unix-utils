---
id: st112-who
title: "who meets srd097-who R1 to R3: Default user listing; Display options; Exit codes and SIGPIPE"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep089-who
- as_a: user of GNU coreutils' who
- i_want: a Go who that behaves as gwho does for Default user listing; Display options; Exit codes and SIGPIPE
- so_that: the Go who replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 112
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd097-who.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd097-who.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd097-who.md#r3

<!-- field: problem -->
## Problem

srd097-who specifies who R1 to R3, and the use case and test suite (rel11.1-uc002-who, test-rel11.1) give the flow and the differential cases. This story builds cmd/who to meet srd097-who R1 to R3, and its tests compare it with gwho.

<!-- field: goals -->
## Goals

- G1: cmd/who matches gwho byte for byte on srd097-who R1 to R3.

<!-- req: R1 -->
## R1 - srd097-who R1 to R3

<!-- req: R1.1 -->
### R1.1

cmd/who meets srd097-who R1: Default user listing (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/who meets srd097-who R2: Display options (4 items).

<!-- req: R1.3 -->
### R1.3

cmd/who meets srd097-who R3: Exit codes and SIGPIPE (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd097-who leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/who's differential tests for srd097-who R1 pass against gwho.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/who/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/who's differential tests for srd097-who R2 pass against gwho.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/who/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/who's differential tests for srd097-who R3 pass against gwho.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/who/...

<!-- field: applicability -->
#### Applicability

local
