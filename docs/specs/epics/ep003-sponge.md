---
id: ep003-sponge
title: "sponge matches moreutils' sponge byte for byte"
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

moreutils' sponge: Soak up stdin before writing to a file; safe for in-place pipeline rewriting. go-unix-utils' sponge is specified by srd007-sponge, with rel01.2-uc001-sponge, test-rel01.2, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/sponge's stdout, stderr, and exit code match sponge's on every case srd007-sponge specifies.

<!-- req: R1 -->
## R1 - sponge

<!-- req: R1.1 -->
### R1.1

cmd/sponge meets srd007-sponge R1 to R2 (st014-sponge-1): Core soak-before-write contract; Output file handling.

<!-- req: R1.2 -->
### R1.2

cmd/sponge meets srd007-sponge R3 to R6 (st015-sponge-2): Append mode (-a); Passthrough mode (no output filename); Exit codes and error handling; Differential testing.

<!-- field: non_goals -->
## Non-goals

- What srd007-sponge leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/sponge/... passes against sponge.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)
- [R1.2](#r12)

<!-- field: tests -->
#### Tests

- go test ./cmd/sponge/...

<!-- field: applicability -->
#### Applicability

local
