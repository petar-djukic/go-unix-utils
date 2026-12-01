---
id: st040-realpath
title: "realpath meets srd049-realpath R1 to R4: Default behavior and existence modes; Relative path output; Error handling; Differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep020-realpath
- as_a: user of GNU coreutils' realpath
- i_want: a Go realpath that behaves as grealpath does for Default behavior and existence modes; Relative path output; Error handling; Differential testing
- so_that: the Go realpath replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 40
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd049-realpath.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd049-realpath.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd049-realpath.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd049-realpath.md#r4

<!-- field: problem -->
## Problem

srd049-realpath specifies realpath R1 to R4, and the use case and test suite (rel04.1-uc001-realpath, test-rel04.1) give the flow and the differential cases. This story builds cmd/realpath to meet srd049-realpath R1 to R4, and its tests compare it with grealpath.

<!-- field: goals -->
## Goals

- G1: cmd/realpath matches grealpath byte for byte on srd049-realpath R1 to R4.

<!-- req: R1 -->
## R1 - srd049-realpath R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/realpath meets srd049-realpath R1: Default behavior and existence modes (5 items).

<!-- req: R1.2 -->
### R1.2

cmd/realpath meets srd049-realpath R2: Relative path output (3 items).

<!-- req: R1.3 -->
### R1.3

cmd/realpath meets srd049-realpath R3: Error handling (3 items).

<!-- req: R1.4 -->
### R1.4

cmd/realpath meets srd049-realpath R4: Differential testing (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd049-realpath leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/realpath's differential tests for srd049-realpath R1 pass against grealpath.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/realpath/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/realpath's differential tests for srd049-realpath R2 pass against grealpath.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/realpath/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/realpath's differential tests for srd049-realpath R3 pass against grealpath.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/realpath/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/realpath's differential tests for srd049-realpath R4 pass against grealpath.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/realpath/...

<!-- field: applicability -->
#### Applicability

local
