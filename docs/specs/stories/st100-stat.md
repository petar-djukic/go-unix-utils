---
id: st100-stat
title: "stat meets srd082-stat R1 to R7: Default file status; File listing options; Format strings; Printf and terse output; Filesystem status; Filesystem format directives; Exit codes and SIGPIPE"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep077-stat
- as_a: user of GNU coreutils' stat
- i_want: a Go stat that behaves as gstat does for Default file status; File listing options; Format strings; Printf and terse output; Filesystem status; Filesystem format directives; Exit codes and SIGPIPE
- so_that: the Go stat replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 100
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd082-stat.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd082-stat.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd082-stat.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd082-stat.md#r4
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd082-stat.md#r5
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd082-stat.md#r6
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd082-stat.md#r7

<!-- field: problem -->
## Problem

srd082-stat specifies stat R1 to R7, and the use case and test suite (rel10.0-uc001-stat, test-rel10.0) give the flow and the differential cases. This story builds cmd/stat to meet srd082-stat R1 to R7, and its tests compare it with gstat.

<!-- field: goals -->
## Goals

- G1: cmd/stat matches gstat byte for byte on srd082-stat R1 to R7.

<!-- req: R1 -->
## R1 - srd082-stat R1 to R7

<!-- req: R1.1 -->
### R1.1

cmd/stat meets srd082-stat R1: Default file status (1 items).

<!-- req: R1.2 -->
### R1.2

cmd/stat meets srd082-stat R2: File listing options (3 items).

<!-- req: R1.3 -->
### R1.3

cmd/stat meets srd082-stat R3: Format strings (1 items).

<!-- req: R1.4 -->
### R1.4

cmd/stat meets srd082-stat R4: Printf and terse output (2 items).

<!-- req: R1.5 -->
### R1.5

cmd/stat meets srd082-stat R5: Filesystem status (1 items).

<!-- req: R1.6 -->
### R1.6

cmd/stat meets srd082-stat R6: Filesystem format directives (1 items).

<!-- req: R1.7 -->
### R1.7

cmd/stat meets srd082-stat R7: Exit codes and SIGPIPE (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd082-stat leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/stat's differential tests for srd082-stat R1 pass against gstat.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/stat/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/stat's differential tests for srd082-stat R2 pass against gstat.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/stat/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/stat's differential tests for srd082-stat R3 pass against gstat.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/stat/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/stat's differential tests for srd082-stat R4 pass against gstat.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/stat/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC5 -->
### AC5

cmd/stat's differential tests for srd082-stat R5 pass against gstat.

<!-- field: traces -->
#### Traces

- [R1.5](#r15)

<!-- field: tests -->
#### Tests

- go test ./cmd/stat/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC6 -->
### AC6

cmd/stat's differential tests for srd082-stat R6 pass against gstat.

<!-- field: traces -->
#### Traces

- [R1.6](#r16)

<!-- field: tests -->
#### Tests

- go test ./cmd/stat/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC7 -->
### AC7

cmd/stat's differential tests for srd082-stat R7 pass against gstat.

<!-- field: traces -->
#### Traces

- [R1.7](#r17)

<!-- field: tests -->
#### Tests

- go test ./cmd/stat/...

<!-- field: applicability -->
#### Applicability

local
