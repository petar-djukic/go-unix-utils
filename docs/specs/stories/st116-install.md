---
id: st116-install
title: "install meets srd101-install R1 to R3: File installation; Directory creation and backup; Comparison and exit codes"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep093-install
- as_a: user of GNU coreutils' install
- i_want: a Go install that behaves as ginstall does for File installation; Directory creation and backup; Comparison and exit codes
- so_that: the Go install replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 5
- rank: 116
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd101-install.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd101-install.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd101-install.md#r3

<!-- field: problem -->
## Problem

srd101-install specifies install R1 to R3, and the use case and test suite (rel12.0-uc003-install, test-rel12.0) give the flow and the differential cases. This story builds cmd/install to meet srd101-install R1 to R3, and its tests compare it with ginstall.

<!-- field: goals -->
## Goals

- G1: cmd/install matches ginstall byte for byte on srd101-install R1 to R3.

<!-- req: R1 -->
## R1 - srd101-install R1 to R3

<!-- req: R1.1 -->
### R1.1

cmd/install meets srd101-install R1: File installation (4 items).

<!-- req: R1.2 -->
### R1.2

cmd/install meets srd101-install R2: Directory creation and backup (4 items).

<!-- req: R1.3 -->
### R1.3

cmd/install meets srd101-install R3: Comparison and exit codes (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd101-install leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/install's differential tests for srd101-install R1 pass against ginstall.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/install/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/install's differential tests for srd101-install R2 pass against ginstall.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/install/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/install's differential tests for srd101-install R3 pass against ginstall.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/install/...

<!-- field: applicability -->
#### Applicability

local
