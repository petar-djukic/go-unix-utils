---
id: st099-basenc
title: "basenc meets srd081-basenc R1 to R3: Encoding schemes; Additional encodings and options; Input handling and error cases"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep076-basenc
- as_a: user of GNU coreutils' basenc
- i_want: a Go basenc that behaves as gbasenc does for Encoding schemes; Additional encodings and options; Input handling and error cases
- so_that: the Go basenc replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 99
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd081-basenc.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd081-basenc.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd081-basenc.md#r3

<!-- field: problem -->
## Problem

srd081-basenc specifies basenc R1 to R3, and the use case and test suite (rel09.1-uc003-basenc, test-rel09.1) give the flow and the differential cases. This story builds cmd/basenc to meet srd081-basenc R1 to R3, and its tests compare it with gbasenc.

<!-- field: goals -->
## Goals

- G1: cmd/basenc matches gbasenc byte for byte on srd081-basenc R1 to R3.

<!-- req: R1 -->
## R1 - srd081-basenc R1 to R3

<!-- req: R1.1 -->
### R1.1

cmd/basenc meets srd081-basenc R1: Encoding schemes (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/basenc meets srd081-basenc R2: Additional encodings and options (4 items).

<!-- req: R1.3 -->
### R1.3

cmd/basenc meets srd081-basenc R3: Input handling and error cases (4 items).

<!-- field: non_goals -->
## Non-goals

- What srd081-basenc leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/basenc's differential tests for srd081-basenc R1 pass against gbasenc.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/basenc/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/basenc's differential tests for srd081-basenc R2 pass against gbasenc.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/basenc/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/basenc's differential tests for srd081-basenc R3 pass against gbasenc.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/basenc/...

<!-- field: applicability -->
#### Applicability

local
