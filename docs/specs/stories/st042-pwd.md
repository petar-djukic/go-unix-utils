---
id: st042-pwd
title: "pwd meets srd051-pwd R1 to R3: Default behavior and modes; Error handling; Differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep022-pwd
- as_a: user of GNU coreutils' pwd
- i_want: a Go pwd that behaves as gpwd does for Default behavior and modes; Error handling; Differential testing
- so_that: the Go pwd replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 3
- rank: 42
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd051-pwd.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd051-pwd.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd051-pwd.md#r3

<!-- field: problem -->
## Problem

srd051-pwd specifies pwd R1 to R3, and the use case and test suite (rel04.1-uc003-pwd, test-rel04.1) give the flow and the differential cases. This story builds cmd/pwd to meet srd051-pwd R1 to R3, and its tests compare it with gpwd.

<!-- field: goals -->
## Goals

- G1: cmd/pwd matches gpwd byte for byte on srd051-pwd R1 to R3.

<!-- req: R1 -->
## R1 - srd051-pwd R1 to R3

<!-- req: R1.1 -->
### R1.1

cmd/pwd meets srd051-pwd R1: Default behavior and modes (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/pwd meets srd051-pwd R2: Error handling (2 items).

<!-- req: R1.3 -->
### R1.3

cmd/pwd meets srd051-pwd R3: Differential testing (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd051-pwd leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/pwd's differential tests for srd051-pwd R1 pass against gpwd.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/pwd/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/pwd's differential tests for srd051-pwd R2 pass against gpwd.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/pwd/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/pwd's differential tests for srd051-pwd R3 pass against gpwd.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/pwd/...

<!-- field: applicability -->
#### Applicability

local
