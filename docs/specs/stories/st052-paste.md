---
id: st052-paste
title: "paste meets srd027-paste R1 to R4: Default parallel merge; Delimiter configuration (-d); Serial mode (-s); Exit codes and SIGPIPE"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep032-paste
- as_a: user of GNU coreutils' paste
- i_want: a Go paste that behaves as gpaste does for Default parallel merge; Delimiter configuration (-d); Serial mode (-s); Exit codes and SIGPIPE
- so_that: the Go paste replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 52
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd027-paste.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd027-paste.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd027-paste.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd027-paste.md#r4

<!-- field: problem -->
## Problem

srd027-paste specifies paste R1 to R4, and the use case and test suite (rel05.2-uc002-paste, test-rel05.2) give the flow and the differential cases. This story builds cmd/paste to meet srd027-paste R1 to R4, and its tests compare it with gpaste.

<!-- field: goals -->
## Goals

- G1: cmd/paste matches gpaste byte for byte on srd027-paste R1 to R4.

<!-- req: R1 -->
## R1 - srd027-paste R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/paste meets srd027-paste R1: Default parallel merge (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/paste meets srd027-paste R2: Delimiter configuration (-d) (3 items).

<!-- req: R1.3 -->
### R1.3

cmd/paste meets srd027-paste R3: Serial mode (-s) (3 items).

<!-- req: R1.4 -->
### R1.4

cmd/paste meets srd027-paste R4: Exit codes and SIGPIPE (4 items).

<!-- field: non_goals -->
## Non-goals

- What srd027-paste leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/paste's differential tests for srd027-paste R1 pass against gpaste.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/paste/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/paste's differential tests for srd027-paste R2 pass against gpaste.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/paste/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/paste's differential tests for srd027-paste R3 pass against gpaste.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/paste/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/paste's differential tests for srd027-paste R4 pass against gpaste.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/paste/...

<!-- field: applicability -->
#### Applicability

local
