---
id: st086-csplit
title: "csplit meets srd068-csplit R1 to R4: Pattern-based splitting; Repeat counts and offset; Output control and prefix options; Exit codes and differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep063-csplit
- as_a: user of GNU coreutils' csplit
- i_want: a Go csplit that behaves as gcsplit does for Pattern-based splitting; Repeat counts and offset; Output control and prefix options; Exit codes and differential testing
- so_that: the Go csplit replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 86
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd068-csplit.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd068-csplit.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd068-csplit.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd068-csplit.md#r4

<!-- field: problem -->
## Problem

srd068-csplit specifies csplit R1 to R4, and the use case and test suite (rel08.1-uc002-csplit, test-rel08.1) give the flow and the differential cases. This story builds cmd/csplit to meet srd068-csplit R1 to R4, and its tests compare it with gcsplit.

<!-- field: goals -->
## Goals

- G1: cmd/csplit matches gcsplit byte for byte on srd068-csplit R1 to R4.

<!-- req: R1 -->
## R1 - srd068-csplit R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/csplit meets srd068-csplit R1: Pattern-based splitting (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/csplit meets srd068-csplit R2: Repeat counts and offset (4 items).

<!-- req: R1.3 -->
### R1.3

cmd/csplit meets srd068-csplit R3: Output control and prefix options (4 items).

<!-- req: R1.4 -->
### R1.4

cmd/csplit meets srd068-csplit R4: Exit codes and differential testing (4 items).

<!-- field: non_goals -->
## Non-goals

- What srd068-csplit leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/csplit's differential tests for srd068-csplit R1 pass against gcsplit.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/csplit/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/csplit's differential tests for srd068-csplit R2 pass against gcsplit.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/csplit/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/csplit's differential tests for srd068-csplit R3 pass against gcsplit.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/csplit/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/csplit's differential tests for srd068-csplit R4 pass against gcsplit.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/csplit/...

<!-- field: applicability -->
#### Applicability

local
