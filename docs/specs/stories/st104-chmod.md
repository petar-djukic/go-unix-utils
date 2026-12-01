---
id: st104-chmod
title: "chmod meets srd089-chmod R1 to R4: Mode specification; Recursive and output control; Special mode bits and reference; Exit codes and SIGPIPE"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep081-chmod
- as_a: user of GNU coreutils' chmod
- i_want: a Go chmod that behaves as gchmod does for Mode specification; Recursive and output control; Special mode bits and reference; Exit codes and SIGPIPE
- so_that: the Go chmod replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 104
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd089-chmod.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd089-chmod.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd089-chmod.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd089-chmod.md#r4

<!-- field: problem -->
## Problem

srd089-chmod specifies chmod R1 to R4, and the use case and test suite (rel10.1-uc001-chmod, test-rel10.1) give the flow and the differential cases. This story builds cmd/chmod to meet srd089-chmod R1 to R4, and its tests compare it with gchmod.

<!-- field: goals -->
## Goals

- G1: cmd/chmod matches gchmod byte for byte on srd089-chmod R1 to R4.

<!-- req: R1 -->
## R1 - srd089-chmod R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/chmod meets srd089-chmod R1: Mode specification (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/chmod meets srd089-chmod R2: Recursive and output control (4 items).

<!-- req: R1.3 -->
### R1.3

cmd/chmod meets srd089-chmod R3: Special mode bits and reference (2 items).

<!-- req: R1.4 -->
### R1.4

cmd/chmod meets srd089-chmod R4: Exit codes and SIGPIPE (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd089-chmod leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/chmod's differential tests for srd089-chmod R1 pass against gchmod.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/chmod/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/chmod's differential tests for srd089-chmod R2 pass against gchmod.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/chmod/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/chmod's differential tests for srd089-chmod R3 pass against gchmod.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/chmod/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/chmod's differential tests for srd089-chmod R4 pass against gchmod.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/chmod/...

<!-- field: applicability -->
#### Applicability

local
