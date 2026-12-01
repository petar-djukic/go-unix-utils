---
id: ep071-b2sum
title: "b2sum matches GNU coreutils' b2sum byte for byte"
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

GNU coreutils' b2sum: Compute and check BLAKE2 message digests. go-unix-utils' b2sum is specified by srd076-b2sum, with rel09.0-uc003-b2sum, test-rel09.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/b2sum's stdout, stderr, and exit code match gb2sum's on every case srd076-b2sum specifies.

<!-- req: R1 -->
## R1 - b2sum

<!-- req: R1.1 -->
### R1.1

cmd/b2sum meets srd076-b2sum R1 to R4 (st094-b2sum): Digest computation; Checksum verification (--check, -c); Output format and digest length; Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd076-b2sum leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/b2sum/... passes against gb2sum.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/b2sum/...

<!-- field: applicability -->
#### Applicability

local
