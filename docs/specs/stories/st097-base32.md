---
id: st097-base32
title: "base32 meets srd079-base32 R1 to R3: Encoding; Decoding; Exit codes and SIGPIPE"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep074-base32
- as_a: user of GNU coreutils' base32
- i_want: a Go base32 that behaves as gbase32 does for Encoding; Decoding; Exit codes and SIGPIPE
- so_that: the Go base32 replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 97
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd079-base32.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd079-base32.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd079-base32.md#r3

<!-- field: problem -->
## Problem

srd079-base32 specifies base32 R1 to R3, and the use case and test suite (rel09.1-uc001-base32, test-rel09.1) give the flow and the differential cases. This story builds cmd/base32 to meet srd079-base32 R1 to R3, and its tests compare it with gbase32.

<!-- field: goals -->
## Goals

- G1: cmd/base32 matches gbase32 byte for byte on srd079-base32 R1 to R3.

<!-- req: R1 -->
## R1 - srd079-base32 R1 to R3

<!-- req: R1.1 -->
### R1.1

cmd/base32 meets srd079-base32 R1: Encoding (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/base32 meets srd079-base32 R2: Decoding (4 items).

<!-- req: R1.3 -->
### R1.3

cmd/base32 meets srd079-base32 R3: Exit codes and SIGPIPE (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd079-base32 leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/base32's differential tests for srd079-base32 R1 pass against gbase32.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/base32/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/base32's differential tests for srd079-base32 R2 pass against gbase32.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/base32/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/base32's differential tests for srd079-base32 R3 pass against gbase32.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/base32/...

<!-- field: applicability -->
#### Applicability

local
