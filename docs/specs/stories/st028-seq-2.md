---
id: st028-seq-2
title: "seq meets srd019-seq R3 to R4: Format string (-f) and equal-width (-w); Exit codes and differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep012-seq
- as_a: user of GNU coreutils' seq
- i_want: a Go seq that behaves as gseq does for Format string (-f) and equal-width (-w); Exit codes and differential testing
- so_that: the Go seq replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 3
- rank: 28
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd019-seq.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd019-seq.md#r4
- depends_on:
  1. st027-seq-1

<!-- field: problem -->
## Problem

srd019-seq specifies seq R3 to R4, and the use case and test suite (rel02.2-uc002-seq, test-rel02.2) give the flow and the differential cases. This story extends cmd/seq to meet srd019-seq R3 to R4, and its tests compare it with gseq.

<!-- field: goals -->
## Goals

- G1: cmd/seq matches gseq byte for byte on srd019-seq R3 to R4.

<!-- req: R1 -->
## R1 - srd019-seq R3 to R4

<!-- req: R1.1 -->
### R1.1

cmd/seq meets srd019-seq R3: Format string (-f) and equal-width (-w) (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/seq meets srd019-seq R4: Exit codes and differential testing (4 items).

<!-- field: non_goals -->
## Non-goals

- The requirement groups of srd019-seq outside R3 to R4, which seq's other stories hold.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/seq's differential tests for srd019-seq R3 pass against gseq.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/seq/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/seq's differential tests for srd019-seq R4 pass against gseq.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/seq/...

<!-- field: applicability -->
#### Applicability

local
