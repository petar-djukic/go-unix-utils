---
id: st132-pr
title: "pr meets srd110-pr R1 to R5: Page layout; Page options; Multi-column output; Formatting options; Exit codes and SIGPIPE"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep106-pr
- as_a: user of GNU coreutils' pr
- i_want: a Go pr that behaves as gpr does for Page layout; Page options; Multi-column output; Formatting options; Exit codes and SIGPIPE
- so_that: the Go pr replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 3
- rank: 132
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd110-pr.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd110-pr.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd110-pr.md#r3
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd110-pr.md#r4
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd110-pr.md#r5

<!-- field: problem -->
## Problem

srd110-pr specifies pr R1 to R5, and the use case and test suite (rel15.0-uc003-pr, test-rel15.0) give the flow and the differential cases. This story builds cmd/pr to meet srd110-pr R1 to R5, and its tests compare it with gpr.

<!-- field: goals -->
## Goals

- G1: cmd/pr matches gpr byte for byte on srd110-pr R1 to R5.

<!-- req: R1 -->
## R1 - srd110-pr R1 to R5

<!-- req: R1.1 -->
### R1.1

cmd/pr meets srd110-pr R1: Page layout (1 items).

<!-- req: R1.2 -->
### R1.2

cmd/pr meets srd110-pr R2: Page options (3 items).

<!-- req: R1.3 -->
### R1.3

cmd/pr meets srd110-pr R3: Multi-column output (1 items).

<!-- req: R1.4 -->
### R1.4

cmd/pr meets srd110-pr R4: Formatting options (3 items).

<!-- req: R1.5 -->
### R1.5

cmd/pr meets srd110-pr R5: Exit codes and SIGPIPE (2 items).

<!-- field: non_goals -->
## Non-goals

- What srd110-pr leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/pr's differential tests for srd110-pr R1 pass against gpr.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/pr/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/pr's differential tests for srd110-pr R2 pass against gpr.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/pr/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/pr's differential tests for srd110-pr R3 pass against gpr.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/pr/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC4 -->
### AC4

cmd/pr's differential tests for srd110-pr R4 pass against gpr.

<!-- field: traces -->
#### Traces

- [R1.4](#r14)

<!-- field: tests -->
#### Tests

- go test ./cmd/pr/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC5 -->
### AC5

cmd/pr's differential tests for srd110-pr R5 pass against gpr.

<!-- field: traces -->
#### Traces

- [R1.5](#r15)

<!-- field: tests -->
#### Tests

- go test ./cmd/pr/...

<!-- field: applicability -->
#### Applicability

local
