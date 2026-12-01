---
id: st058-sha512sum
title: "sha512sum meets srd033-sha512sum R1 to R4: Digest computation; Checksum verification (--check, -c); Binary and text mode flags; Exit codes and SIGPIPE"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep038-sha512sum
- as_a: user of GNU coreutils' sha512sum
- i_want: a Go sha512sum that behaves as gsha512sum does for Digest computation; Checksum verification (--check, -c); Binary and text mode flags; Exit codes and SIGPIPE
- so_that: the Go sha512sum replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 58
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd033-sha512sum.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd033-sha512sum.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd033-sha512sum.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd033-sha512sum.md#r4

<!-- field: problem -->
## Problem

srd033-sha512sum specifies sha512sum R1 to R4, and the use case and test suite (rel05.4-uc004-sha512sum, test-rel05.4) give the flow and the differential cases. This story builds cmd/sha512sum to meet srd033-sha512sum R1 to R4, and its tests compare it with gsha512sum.

<!-- field: goals -->
## Goals

- G1: cmd/sha512sum matches gsha512sum byte for byte on srd033-sha512sum R1 to R4.

<!-- req: R1 -->
## R1 - srd033-sha512sum R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/sha512sum meets srd033-sha512sum R1: Digest computation (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/sha512sum meets srd033-sha512sum R2: Checksum verification (--check, -c) (3 items).

<!-- req: R1.3 -->
### R1.3

cmd/sha512sum meets srd033-sha512sum R3: Binary and text mode flags (2 items).

<!-- req: R1.4 -->
### R1.4

cmd/sha512sum meets srd033-sha512sum R4: Exit codes and SIGPIPE (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd033-sha512sum leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/sha512sum's differential tests for srd033-sha512sum R1 pass against gsha512sum.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/sha512sum/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/sha512sum's differential tests for srd033-sha512sum R2 pass against gsha512sum.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/sha512sum/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/sha512sum's differential tests for srd033-sha512sum R3 pass against gsha512sum.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/sha512sum/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/sha512sum's differential tests for srd033-sha512sum R4 pass against gsha512sum.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/sha512sum/...

<!-- field: applicability -->
#### Applicability

local
