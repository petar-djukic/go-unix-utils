---
id: st125-chronic
title: "chronic meets srd112-chronic R1 to R2: Command execution and output suppression; Exit codes and SIGPIPE"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep101-chronic
- as_a: user of moreutils' chronic
- i_want: a Go chronic that behaves as chronic does for Command execution and output suppression; Exit codes and SIGPIPE
- so_that: the Go chronic replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 2
- rank: 125
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd112-chronic.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd112-chronic.md#r2

<!-- field: problem -->
## Problem

srd112-chronic specifies chronic R1 to R2, and the use case and test suite (rel14.0-uc001-chronic, test-rel14.0) give the flow and the differential cases. This story builds cmd/chronic to meet srd112-chronic R1 to R2, and its tests compare it with chronic.

<!-- field: goals -->
## Goals

- G1: cmd/chronic matches chronic byte for byte on srd112-chronic R1 to R2.

<!-- req: R1 -->
## R1 - srd112-chronic R1 to R2

<!-- req: R1.1 -->
### R1.1

cmd/chronic meets srd112-chronic R1: Command execution and output suppression (3 items).

<!-- req: R1.2 -->
### R1.2

cmd/chronic meets srd112-chronic R2: Exit codes and SIGPIPE (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd112-chronic leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/chronic's differential tests for srd112-chronic R1 pass against chronic.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/chronic/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/chronic's differential tests for srd112-chronic R2 pass against chronic.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/chronic/...

<!-- field: applicability -->
#### Applicability

local
