---
id: ep074-base32
title: "base32 matches GNU coreutils' base32 byte for byte"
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

GNU coreutils' base32: Base32 Encode and Decode. go-unix-utils' base32 is specified by srd079-base32, with rel09.1-uc001-base32, test-rel09.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/base32's stdout, stderr, and exit code match gbase32's on every case srd079-base32 specifies.

<!-- req: R1 -->
## R1 - base32

<!-- req: R1.1 -->
### R1.1

cmd/base32 meets srd079-base32 R1 to R3 (st097-base32): Encoding; Decoding; Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd079-base32 leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/base32/... passes against gbase32.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/base32/...

<!-- field: applicability -->
#### Applicability

local
