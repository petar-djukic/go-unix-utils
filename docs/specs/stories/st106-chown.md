---
id: st106-chown
title: "chown meets srd091-chown R1 to R3: Ownership specification; Recursive and symlink handling; Output control and exit codes"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep083-chown
- as_a: user of GNU coreutils' chown
- i_want: a Go chown that behaves as gchown does for Ownership specification; Recursive and symlink handling; Output control and exit codes
- so_that: the Go chown replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 3
- rank: 106
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd091-chown.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd091-chown.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd091-chown.md#r3

<!-- field: problem -->
## Problem

srd091-chown specifies chown R1 to R3, and the use case and test suite (rel10.1-uc003-chown, test-rel10.1) give the flow and the differential cases. This story builds cmd/chown to meet srd091-chown R1 to R3, and its tests compare it with gchown.

<!-- field: goals -->
## Goals

- G1: cmd/chown matches gchown byte for byte on srd091-chown R1 to R3.

<!-- req: R1 -->
## R1 - srd091-chown R1 to R3

<!-- req: R1.1 -->
### R1.1

cmd/chown meets srd091-chown R1: Ownership specification (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/chown meets srd091-chown R2: Recursive and symlink handling (3 items).

<!-- req: R1.3 -->
### R1.3

cmd/chown meets srd091-chown R3: Output control and exit codes (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd091-chown leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/chown's differential tests for srd091-chown R1 pass against gchown.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/chown/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/chown's differential tests for srd091-chown R2 pass against gchown.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/chown/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/chown's differential tests for srd091-chown R3 pass against gchown.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/chown/...

<!-- field: applicability -->
#### Applicability

local
