---
id: st053-uniq
title: "uniq meets srd028-uniq R1 to R4: Default deduplication; Output selection (-d, -D, -u, -c); Comparison options (-i, -f, -s, -w); Exit codes and SIGPIPE"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep033-uniq
- as_a: user of GNU coreutils' uniq
- i_want: a Go uniq that behaves as guniq does for Default deduplication; Output selection (-d, -D, -u, -c); Comparison options (-i, -f, -s, -w); Exit codes and SIGPIPE
- so_that: the Go uniq replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 53
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd028-uniq.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd028-uniq.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd028-uniq.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd028-uniq.md#r4

<!-- field: problem -->
## Problem

srd028-uniq specifies uniq R1 to R4, and the use case and test suite (rel05.3-uc001-uniq, test-rel05.3) give the flow and the differential cases. This story builds cmd/uniq to meet srd028-uniq R1 to R4, and its tests compare it with guniq.

<!-- field: goals -->
## Goals

- G1: cmd/uniq matches guniq byte for byte on srd028-uniq R1 to R4.

<!-- req: R1 -->
## R1 - srd028-uniq R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/uniq meets srd028-uniq R1: Default deduplication (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/uniq meets srd028-uniq R2: Output selection (-d, -D, -u, -c) (4 items).

<!-- req: R1.3 -->
### R1.3

cmd/uniq meets srd028-uniq R3: Comparison options (-i, -f, -s, -w) (4 items).

<!-- req: R1.4 -->
### R1.4

cmd/uniq meets srd028-uniq R4: Exit codes and SIGPIPE (4 items).

<!-- field: non_goals -->
## Non-goals

- What srd028-uniq leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/uniq's differential tests for srd028-uniq R1 pass against guniq.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/uniq/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/uniq's differential tests for srd028-uniq R2 pass against guniq.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/uniq/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/uniq's differential tests for srd028-uniq R3 pass against guniq.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/uniq/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/uniq's differential tests for srd028-uniq R4 pass against guniq.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/uniq/...

<!-- field: applicability -->
#### Applicability

local
