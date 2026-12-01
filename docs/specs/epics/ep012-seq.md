---
id: ep012-seq
title: "seq matches GNU coreutils' seq byte for byte"
status: to_be_agreed
authors: petar-djukic
---
<!-- Copyright (c) 2026 Petar Djukic. All rights reserved. -->
<!-- SPDX-License-Identifier: MIT -->

<!-- field: context | form: "tree" -->
## Context

- owner: technical program manager
- horizon: 2026-W50..2027-W13
- parent: in001-agent-built-parity

<!-- field: problem -->
## Problem

GNU coreutils' seq: Print a sequence of numbers with configurable step and format. go-unix-utils' seq is specified by srd019-seq, with rel02.2-uc002-seq, test-rel02.2, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/seq's stdout, stderr, and exit code match gseq's on every case srd019-seq specifies.

<!-- req: R1 -->
## R1 - seq

<!-- req: R1.1 -->
### R1.1

cmd/seq meets srd019-seq R1 to R2 (st027-seq-1): Argument forms and sequence generation; Output formatting.

<!-- req: R1.2 -->
### R1.2

cmd/seq meets srd019-seq R3 to R4 (st028-seq-2): Format string (-f) and equal-width (-w); Exit codes and differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd019-seq leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/seq/... passes against gseq.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/seq/...

<!-- field: applicability -->
#### Applicability

local
