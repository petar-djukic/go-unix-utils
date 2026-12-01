---
id: ep066-numfmt
title: "numfmt matches GNU coreutils' numfmt byte for byte"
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

GNU coreutils' numfmt: Reformat numbers from/to human-readable representations (K/M/G/T). go-unix-utils' numfmt is specified by srd071-numfmt, with rel08.1-uc005-numfmt, test-rel08.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/numfmt's stdout, stderr, and exit code match gnumfmt's on every case srd071-numfmt specifies.

<!-- req: R1 -->
## R1 - numfmt

<!-- req: R1.1 -->
### R1.1

cmd/numfmt meets srd071-numfmt R1 to R4 (st089-numfmt): Default behavior and output conversion; Format control; Field selection and header; Exit codes and differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd071-numfmt leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/numfmt/... passes against gnumfmt.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/numfmt/...

<!-- field: applicability -->
#### Applicability

local
