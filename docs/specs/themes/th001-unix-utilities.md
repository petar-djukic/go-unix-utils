---
id: th001-unix-utilities
title: "Unix utilities in Go, byte for byte with GNU"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- horizon: 2026-W49..2027-W13

<!-- field: problem -->
## Problem

Scripts and pipelines lean on GNU coreutils, moreutils, grep, and findutils, whose behaviour is fixed by decades of use. go-unix-utils reimplements them in Go, and the only proof of a reimplementation is that it behaves as GNU does: the same stdout, stderr, and exit code on the same input. The specifications are written from the C and Perl sources, and the code is built from them by coding agents, so the program also measures which agents and models can build software from specifications alone.

<!-- field: goals -->
## Goals

- G1: Every utility in docs/utilities.yaml is a Go command that matches its GNU reference byte for byte.

<!-- req: R1 -->
## R1 - The utilities

<!-- req: R1.1 -->
### R1.1

Each catalog utility's work is planned and delivered under this theme, through in001-agent-built-parity.

<!-- field: non_goals -->
## Non-goals

- Utilities outside the four source repositories the catalog names.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

The planning hierarchy lists every catalog utility under an epic of the initiative.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- backlog-list

<!-- field: applicability -->
#### Applicability

local
