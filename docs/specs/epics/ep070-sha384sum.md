---
id: ep070-sha384sum
title: "sha384sum matches GNU coreutils' sha384sum byte for byte"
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

GNU coreutils' sha384sum: Compute and Check SHA-384 Message Digests. go-unix-utils' sha384sum is specified by srd075-sha384sum, with rel09.0-uc002-sha384sum, test-rel09.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/sha384sum's stdout, stderr, and exit code match gsha384sum's on every case srd075-sha384sum specifies.

<!-- req: R1 -->
## R1 - sha384sum

<!-- req: R1.1 -->
### R1.1

cmd/sha384sum meets srd075-sha384sum R1 to R4 (st093-sha384sum): Digest computation; Checksum verification (--check, -c); Binary and text mode flags; Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd075-sha384sum leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/sha384sum/... passes against gsha384sum.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/sha384sum/...

<!-- field: applicability -->
#### Applicability

local
