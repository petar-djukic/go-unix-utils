---
id: st070-groups
title: "groups meets srd043-groups R1 to R3: Default behavior; Output format; Differential testing"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- parent: ep048-groups
- as_a: user of GNU coreutils' groups
- i_want: a Go groups that behaves as ggroups does for Default behavior; Output format; Differential testing
- so_that: the Go groups replaces GNU's in scripts and pipelines, with the same output, errors, and exit codes
- points: 3
- rank: 70
- cites:
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd043-groups.md#r1
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd043-groups.md#r2
  1. https://github.com/petar-djukic/go-unix-utils/blob/cobbler-baseline/docs/specs/software-requirements/srd043-groups.md#r3

<!-- field: problem -->
## Problem

srd043-groups specifies groups R1 to R3, and the use case and test suite (rel06.1-uc005-groups, test-rel06.1) give the flow and the differential cases. This story builds cmd/groups to meet srd043-groups R1 to R3, and its tests compare it with ggroups.

<!-- field: goals -->
## Goals

- G1: cmd/groups matches ggroups byte for byte on srd043-groups R1 to R3.

<!-- req: R1 -->
## R1 - srd043-groups R1 to R3

<!-- req: R1.1 -->
### R1.1

cmd/groups meets srd043-groups R1: Default behavior (3 items).

<!-- req: R1.2 -->
### R1.2

cmd/groups meets srd043-groups R2: Output format (3 items).

<!-- req: R1.3 -->
### R1.3

cmd/groups meets srd043-groups R3: Differential testing (3 items).

<!-- field: non_goals -->
## Non-goals

- What srd043-groups leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

cmd/groups's differential tests for srd043-groups R1 pass against ggroups.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/groups/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC2 -->
### AC2

cmd/groups's differential tests for srd043-groups R2 pass against ggroups.

<!-- field: traces -->
#### Traces

- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/groups/...

<!-- field: applicability -->
#### Applicability

local

<!-- ac: AC3 -->
### AC3

cmd/groups's differential tests for srd043-groups R3 pass against ggroups.

<!-- field: traces -->
#### Traces

- [R1.3](#r13)

<!-- field: tests -->
#### Tests

- go test ./cmd/groups/...

<!-- field: applicability -->
#### Applicability

local
