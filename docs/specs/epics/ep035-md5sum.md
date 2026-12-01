---
id: ep035-md5sum
title: "md5sum matches GNU coreutils' md5sum byte for byte"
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

GNU coreutils' md5sum: Compute and check MD5 message digests. go-unix-utils' md5sum is specified by srd030-md5sum, with rel05.4-uc001-md5sum, test-rel05.4, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/md5sum's stdout, stderr, and exit code match gmd5sum's on every case srd030-md5sum specifies.

<!-- req: R1 -->
## R1 - md5sum

<!-- req: R1.1 -->
### R1.1

cmd/md5sum meets srd030-md5sum R1 to R4 (st055-md5sum): Digest computation; Checksum verification (--check, -c); Binary and text mode flags; Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd030-md5sum leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/md5sum/... passes against gmd5sum.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/md5sum/...

<!-- field: applicability -->
#### Applicability

local
