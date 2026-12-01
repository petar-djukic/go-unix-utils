---
id: st055-md5sum
title: "md5sum meets srd030-md5sum R1 to R4: Digest computation; Checksum verification (--check, -c); Binary and text mode flags; Exit codes and SIGPIPE"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep035-md5sum
- as_a: user of GNU coreutils' md5sum
- i_want: a Go md5sum that behaves as gmd5sum does for Digest computation; Checksum verification (--check, -c); Binary and text mode flags; Exit codes and SIGPIPE
- so_that: the Go md5sum replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 55
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd030-md5sum.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd030-md5sum.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd030-md5sum.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd030-md5sum.md#r4

<!-- field: problem -->
## Problem

srd030-md5sum specifies md5sum R1 to R4, and the use case and test suite (rel05.4-uc001-md5sum, test-rel05.4) give the flow and the differential cases. This story builds cmd/md5sum to meet srd030-md5sum R1 to R4, and its tests compare it with gmd5sum.

<!-- field: goals -->
## Goals

- G1: cmd/md5sum matches gmd5sum byte for byte on srd030-md5sum R1 to R4.

<!-- req: R1 -->
## R1 - srd030-md5sum R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/md5sum meets srd030-md5sum R1: Digest computation (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/md5sum meets srd030-md5sum R2: Checksum verification (--check, -c) (4 items).

<!-- req: R1.3 -->
### R1.3

cmd/md5sum meets srd030-md5sum R3: Binary and text mode flags (3 items).

<!-- req: R1.4 -->
### R1.4

cmd/md5sum meets srd030-md5sum R4: Exit codes and SIGPIPE (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd030-md5sum leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/md5sum's differential tests for srd030-md5sum R1 pass against gmd5sum.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/md5sum/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/md5sum's differential tests for srd030-md5sum R2 pass against gmd5sum.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/md5sum/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/md5sum's differential tests for srd030-md5sum R3 pass against gmd5sum.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/md5sum/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/md5sum's differential tests for srd030-md5sum R4 pass against gmd5sum.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/md5sum/...

<!-- field: applicability -->
#### Applicability

local
