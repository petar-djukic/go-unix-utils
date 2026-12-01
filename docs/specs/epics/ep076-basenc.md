---
id: ep076-basenc
title: "basenc matches GNU coreutils' basenc byte for byte"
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

GNU coreutils' basenc: Encode or decode data in base64, base32, base16, and other encodings. go-unix-utils' basenc is specified by srd081-basenc, with rel09.1-uc003-basenc, test-rel09.1, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/basenc's stdout, stderr, and exit code match gbasenc's on every case srd081-basenc specifies.

<!-- req: R1 -->
## R1 - basenc

<!-- req: R1.1 -->
### R1.1

cmd/basenc meets srd081-basenc R1 to R3 (st099-basenc): Encoding schemes; Additional encodings and options; Input handling and error cases.

<!-- field: non_goals -->
## Non-goals

- What srd081-basenc leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/basenc/... passes against gbasenc.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/basenc/...

<!-- field: applicability -->
#### Applicability

local
