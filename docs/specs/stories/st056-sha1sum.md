---
id: st056-sha1sum
title: "sha1sum meets srd031-sha1sum R1 to R4: Digest computation; Checksum verification (--check, -c); Binary and text mode flags; Exit codes and SIGPIPE"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep036-sha1sum
- as_a: user of GNU coreutils' sha1sum
- i_want: a Go sha1sum that behaves as gsha1sum does for Digest computation; Checksum verification (--check, -c); Binary and text mode flags; Exit codes and SIGPIPE
- so_that: the Go sha1sum replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 56
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd031-sha1sum.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd031-sha1sum.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd031-sha1sum.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd031-sha1sum.md#r4

<!-- field: problem -->
## Problem

srd031-sha1sum specifies sha1sum R1 to R4, and the use case and test suite (rel05.4-uc002-sha1sum, test-rel05.4) give the flow and the differential cases. This story builds cmd/sha1sum to meet srd031-sha1sum R1 to R4, and its tests compare it with gsha1sum.

<!-- field: goals -->
## Goals

- G1: cmd/sha1sum matches gsha1sum byte for byte on srd031-sha1sum R1 to R4.

<!-- req: R1 -->
## R1 - srd031-sha1sum R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/sha1sum meets srd031-sha1sum R1: Digest computation (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/sha1sum meets srd031-sha1sum R2: Checksum verification (--check, -c) (3 items).

<!-- req: R1.3 -->
### R1.3

cmd/sha1sum meets srd031-sha1sum R3: Binary and text mode flags (2 items).

<!-- req: R1.4 -->
### R1.4

cmd/sha1sum meets srd031-sha1sum R4: Exit codes and SIGPIPE (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd031-sha1sum leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/sha1sum's differential tests for srd031-sha1sum R1 pass against gsha1sum.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/sha1sum/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/sha1sum's differential tests for srd031-sha1sum R2 pass against gsha1sum.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/sha1sum/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/sha1sum's differential tests for srd031-sha1sum R3 pass against gsha1sum.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/sha1sum/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/sha1sum's differential tests for srd031-sha1sum R4 pass against gsha1sum.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/sha1sum/...

<!-- field: applicability -->
#### Applicability

local
