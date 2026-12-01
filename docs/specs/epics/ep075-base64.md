---
id: ep075-base64
title: "base64 matches GNU coreutils' base64 byte for byte"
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

GNU coreutils' base64: Base64 Encode and Decode. go-unix-utils' base64 is specified by srd080-base64, with rel09.1-uc002-base64, test-rel09.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/base64's stdout, stderr, and exit code match gbase64's on every case srd080-base64 specifies.

<!-- req: R1 -->
## R1 - base64

<!-- req: R1.1 -->
### R1.1

cmd/base64 meets srd080-base64 R1 to R3 (st098-base64): Encoding; Decoding; Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd080-base64 leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/base64/... passes against gbase64.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/base64/...

<!-- field: applicability -->
#### Applicability

local
