---
id: ep037-sha256sum
title: "sha256sum matches GNU coreutils' sha256sum byte for byte"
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

GNU coreutils' sha256sum: Compute and check SHA-256 message digests. go-unix-utils' sha256sum is specified by srd032-sha256sum, with rel05.4-uc003-sha256sum, test-rel05.4, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/sha256sum's stdout, stderr, and exit code match gsha256sum's on every case srd032-sha256sum specifies.

<!-- req: R1 -->
## R1 - sha256sum

<!-- req: R1.1 -->
### R1.1

cmd/sha256sum meets srd032-sha256sum R1 to R4 (st057-sha256sum): Digest computation; Checksum verification (--check, -c); Binary and text mode flags; Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd032-sha256sum leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/sha256sum/... passes against gsha256sum.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/sha256sum/...

<!-- field: applicability -->
#### Applicability

local
