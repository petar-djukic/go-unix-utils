---
id: ep036-sha1sum
title: "sha1sum matches GNU coreutils' sha1sum byte for byte"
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

GNU coreutils' sha1sum: Compute and check SHA-1 message digests. go-unix-utils' sha1sum is specified by srd031-sha1sum, with rel05.4-uc002-sha1sum, test-rel05.4, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/sha1sum's stdout, stderr, and exit code match gsha1sum's on every case srd031-sha1sum specifies.

<!-- req: R1 -->
## R1 - sha1sum

<!-- req: R1.1 -->
### R1.1

cmd/sha1sum meets srd031-sha1sum R1 to R4 (st056-sha1sum): Digest computation; Checksum verification (--check, -c); Binary and text mode flags; Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd031-sha1sum leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/sha1sum/... passes against gsha1sum.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/sha1sum/...

<!-- field: applicability -->
#### Applicability

local
