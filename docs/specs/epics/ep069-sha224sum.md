---
id: ep069-sha224sum
title: "sha224sum matches GNU coreutils' sha224sum byte for byte"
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

GNU coreutils' sha224sum: Compute and Check SHA-224 Message Digests. go-unix-utils' sha224sum is specified by srd074-sha224sum, with rel09.0-uc001-sha224sum, test-rel09.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/sha224sum's stdout, stderr, and exit code match gsha224sum's on every case srd074-sha224sum specifies.

<!-- req: R1 -->
## R1 - sha224sum

<!-- req: R1.1 -->
### R1.1

cmd/sha224sum meets srd074-sha224sum R1 to R4 (st092-sha224sum): Digest computation; Checksum verification (--check, -c); Binary and text mode flags; Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd074-sha224sum leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/sha224sum/... passes against gsha224sum.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/sha224sum/...

<!-- field: applicability -->
#### Applicability

local
