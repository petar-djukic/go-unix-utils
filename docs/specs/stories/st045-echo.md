---
id: st045-echo
title: "echo meets srd020-echo R1 to R4: Core output behavior; Escape sequence interpretation (-e, -E); Exit codes and SIGPIPE; Differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep025-echo
- as_a: user of GNU coreutils' echo
- i_want: a Go echo that behaves as gecho does for Core output behavior; Escape sequence interpretation (-e, -E); Exit codes and SIGPIPE; Differential testing
- so_that: the Go echo replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 45
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd020-echo.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd020-echo.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd020-echo.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd020-echo.md#r4

<!-- field: problem -->
## Problem

srd020-echo specifies echo R1 to R4, and the use case and test suite (rel05.0-uc001-echo, test-rel05.0) give the flow and the differential cases. This story builds cmd/echo to meet srd020-echo R1 to R4, and its tests compare it with gecho.

<!-- field: goals -->
## Goals

- G1: cmd/echo matches gecho byte for byte on srd020-echo R1 to R4.

<!-- req: R1 -->
## R1 - srd020-echo R1 to R4

<!-- req: R1.1 -->
### R1.1

cmd/echo meets srd020-echo R1: Core output behavior (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/echo meets srd020-echo R2: Escape sequence interpretation (-e, -E) (4 items).

<!-- req: R1.3 -->
### R1.3

cmd/echo meets srd020-echo R3: Exit codes and SIGPIPE (3 items).

<!-- req: R1.4 -->
### R1.4

cmd/echo meets srd020-echo R4: Differential testing (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd020-echo leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/echo's differential tests for srd020-echo R1 pass against gecho.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/echo/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/echo's differential tests for srd020-echo R2 pass against gecho.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/echo/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/echo's differential tests for srd020-echo R3 pass against gecho.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/echo/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/echo's differential tests for srd020-echo R4 pass against gecho.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/echo/...

<!-- field: applicability -->
#### Applicability

local
