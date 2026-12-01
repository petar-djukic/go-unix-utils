---
id: st107-mkfifo
title: "mkfifo meets srd092-mkfifo R1 to R2: FIFO creation; Exit codes and SIGPIPE"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep084-mkfifo
- as_a: user of GNU coreutils' mkfifo
- i_want: a Go mkfifo that behaves as gmkfifo does for FIFO creation; Exit codes and SIGPIPE
- so_that: the Go mkfifo replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 3
- rank: 107
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd092-mkfifo.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd092-mkfifo.md#r2

<!-- field: problem -->
## Problem

srd092-mkfifo specifies mkfifo R1 to R2, and the use case and test suite (rel11.0-uc001-mkfifo, test-rel11.0) give the flow and the differential cases. This story builds cmd/mkfifo to meet srd092-mkfifo R1 to R2, and its tests compare it with gmkfifo.

<!-- field: goals -->
## Goals

- G1: cmd/mkfifo matches gmkfifo byte for byte on srd092-mkfifo R1 to R2.

<!-- req: R1 -->
## R1 - srd092-mkfifo R1 to R2

<!-- req: R1.1 -->
### R1.1

cmd/mkfifo meets srd092-mkfifo R1: FIFO creation (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/mkfifo meets srd092-mkfifo R2: Exit codes and SIGPIPE (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd092-mkfifo leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/mkfifo's differential tests for srd092-mkfifo R1 pass against gmkfifo.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/mkfifo/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/mkfifo's differential tests for srd092-mkfifo R2 pass against gmkfifo.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/mkfifo/...

<!-- field: applicability -->
#### Applicability

local
