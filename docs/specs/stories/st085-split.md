---
id: st085-split
title: "split meets srd067-split R1 to R4: Default behavior and line-based splitting; Byte-based and chunk-based splitting; Suffix control and additional options; Exit codes and differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep062-split
- as_a: user of GNU coreutils' split
- i_want: a Go split that behaves as gsplit does for Default behavior and line-based splitting; Byte-based and chunk-based splitting; Suffix control and additional options; Exit codes and differential testing
- so_that: the Go split replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 85
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd067-split.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd067-split.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd067-split.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd067-split.md#r4

<!-- field: problem -->
## Problem

srd067-split specifies split R1 to R4, and the use case and test suite (rel08.1-uc001-split, test-rel08.1) give the flow and the differential cases. This story builds cmd/split to meet srd067-split R1 to R4, and its tests compare it with gsplit.

<!-- field: goals -->
## Goals

- G1: cmd/split matches gsplit byte for byte on srd067-split R1 to R4.

<!-- req: R1 -->
## R1 - srd067-split R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/split meets srd067-split R1: Default behavior and line-based splitting (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/split meets srd067-split R2: Byte-based and chunk-based splitting (4 items).

<!-- req: R1.3 -->
### R1.3

cmd/split meets srd067-split R3: Suffix control and additional options (4 items).

<!-- req: R1.4 -->
### R1.4

cmd/split meets srd067-split R4: Exit codes and differential testing (4 items).

<!-- field: non_goals -->
## Non-goals

- What srd067-split leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/split's differential tests for srd067-split R1 pass against gsplit.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/split/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/split's differential tests for srd067-split R2 pass against gsplit.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/split/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/split's differential tests for srd067-split R3 pass against gsplit.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/split/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/split's differential tests for srd067-split R4 pass against gsplit.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/split/...

<!-- field: applicability -->
#### Applicability

local
