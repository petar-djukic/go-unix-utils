---
id: st113-pinky
title: "pinky meets srd098-pinky R1 to R3: Short format (default); Long format and field control; Exit codes and SIGPIPE"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep090-pinky
- as_a: user of GNU coreutils' pinky
- i_want: a Go pinky that behaves as gpinky does for Short format (default); Long format and field control; Exit codes and SIGPIPE
- so_that: the Go pinky replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 3
- rank: 113
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd098-pinky.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd098-pinky.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd098-pinky.md#r3

<!-- field: problem -->
## Problem

srd098-pinky specifies pinky R1 to R3, and the use case and test suite (rel11.1-uc003-pinky, test-rel11.1) give the flow and the differential cases. This story builds cmd/pinky to meet srd098-pinky R1 to R3, and its tests compare it with gpinky.

<!-- field: goals -->
## Goals

- G1: cmd/pinky matches gpinky byte for byte on srd098-pinky R1 to R3.

<!-- req: R1 -->
## R1 - srd098-pinky R1 to R3

<!-- req: R1.1 -->
### R1.1

cmd/pinky meets srd098-pinky R1: Short format (default) (3 items).

<!-- req: R1.2 -->
### R1.2

cmd/pinky meets srd098-pinky R2: Long format and field control (3 items).

<!-- req: R1.3 -->
### R1.3

cmd/pinky meets srd098-pinky R3: Exit codes and SIGPIPE (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd098-pinky leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/pinky's differential tests for srd098-pinky R1 pass against gpinky.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/pinky/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/pinky's differential tests for srd098-pinky R2 pass against gpinky.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/pinky/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/pinky's differential tests for srd098-pinky R3 pass against gpinky.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/pinky/...

<!-- field: applicability -->
#### Applicability

local
