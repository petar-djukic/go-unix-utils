---
id: st092-sha224sum
title: "sha224sum meets srd074-sha224sum R1 to R4: Digest computation; Checksum verification (--check, -c); Binary and text mode flags; Exit codes and SIGPIPE"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep069-sha224sum
- as_a: user of GNU coreutils' sha224sum
- i_want: a Go sha224sum that behaves as gsha224sum does for Digest computation; Checksum verification (--check, -c); Binary and text mode flags; Exit codes and SIGPIPE
- so_that: the Go sha224sum replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 92
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd074-sha224sum.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd074-sha224sum.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd074-sha224sum.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd074-sha224sum.md#r4

<!-- field: problem -->
## Problem

srd074-sha224sum specifies sha224sum R1 to R4, and the use case and test suite (rel09.0-uc001-sha224sum, test-rel09.0) give the flow and the differential cases. This story builds cmd/sha224sum to meet srd074-sha224sum R1 to R4, and its tests compare it with gsha224sum.

<!-- field: goals -->
## Goals

- G1: cmd/sha224sum matches gsha224sum byte for byte on srd074-sha224sum R1 to R4.

<!-- req: R1 -->
## R1 - srd074-sha224sum R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/sha224sum meets srd074-sha224sum R1: Digest computation (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/sha224sum meets srd074-sha224sum R2: Checksum verification (--check, -c) (3 items).

<!-- req: R1.3 -->
### R1.3

cmd/sha224sum meets srd074-sha224sum R3: Binary and text mode flags (2 items).

<!-- req: R1.4 -->
### R1.4

cmd/sha224sum meets srd074-sha224sum R4: Exit codes and SIGPIPE (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd074-sha224sum leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/sha224sum's differential tests for srd074-sha224sum R1 pass against gsha224sum.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/sha224sum/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/sha224sum's differential tests for srd074-sha224sum R2 pass against gsha224sum.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/sha224sum/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/sha224sum's differential tests for srd074-sha224sum R3 pass against gsha224sum.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/sha224sum/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/sha224sum's differential tests for srd074-sha224sum R4 pass against gsha224sum.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/sha224sum/...

<!-- field: applicability -->
#### Applicability

local
