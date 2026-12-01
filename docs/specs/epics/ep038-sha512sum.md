---
id: ep038-sha512sum
title: "sha512sum matches GNU coreutils' sha512sum byte for byte"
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

GNU coreutils' sha512sum: Compute and check SHA-512 message digests. go-unix-utils' sha512sum is specified by srd033-sha512sum, with rel05.4-uc004-sha512sum, test-rel05.4, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/sha512sum's stdout, stderr, and exit code match gsha512sum's on every case srd033-sha512sum specifies.

<!-- req: R1 -->
## R1 - sha512sum

<!-- req: R1.1 -->
### R1.1

cmd/sha512sum meets srd033-sha512sum R1 to R4 (st058-sha512sum): Digest computation; Checksum verification (--check, -c); Binary and text mode flags; Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd033-sha512sum leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/sha512sum/... passes against gsha512sum.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/sha512sum/...

<!-- field: applicability -->
#### Applicability

local
