---
id: st098-base64
title: "base64 meets srd080-base64 R1 to R3: Encoding; Decoding; Exit codes and SIGPIPE"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep075-base64
- as_a: user of GNU coreutils' base64
- i_want: a Go base64 that behaves as gbase64 does for Encoding; Decoding; Exit codes and SIGPIPE
- so_that: the Go base64 replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 98
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd080-base64.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd080-base64.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd080-base64.md#r3

<!-- field: problem -->
## Problem

srd080-base64 specifies base64 R1 to R3, and the use case and test suite (rel09.1-uc002-base64, test-rel09.1) give the flow and the differential cases. This story builds cmd/base64 to meet srd080-base64 R1 to R3, and its tests compare it with gbase64.

<!-- field: goals -->
## Goals

- G1: cmd/base64 matches gbase64 byte for byte on srd080-base64 R1 to R3.

<!-- req: R1 -->
## R1 - srd080-base64 R1 to R3

<!-- req: R1.1 -->
### R1.1

cmd/base64 meets srd080-base64 R1: Encoding (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/base64 meets srd080-base64 R2: Decoding (4 items).

<!-- req: R1.3 -->
### R1.3

cmd/base64 meets srd080-base64 R3: Exit codes and SIGPIPE (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd080-base64 leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/base64's differential tests for srd080-base64 R1 pass against gbase64.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/base64/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/base64's differential tests for srd080-base64 R2 pass against gbase64.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/base64/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/base64's differential tests for srd080-base64 R3 pass against gbase64.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/base64/...

<!-- field: applicability -->
#### Applicability

local
