---
id: ep027-nl
title: "nl matches GNU coreutils' nl byte for byte"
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

GNU coreutils' nl: Number lines of files with configurable style and section delimiters. go-unix-utils' nl is specified by srd022-nl, with rel05.0-uc003-nl, test-rel05.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/nl's stdout, stderr, and exit code match gnl's on every case srd022-nl specifies.

<!-- req: R1 -->
## R1 - nl

<!-- req: R1.1 -->
### R1.1

cmd/nl meets srd022-nl R1 to R4 (st047-nl): Default line numbering; Numbering style flags (-b, -h, -f); Format and numbering options (-n, -w, -s, -v, -i, -l); Section delimiters and page reset (-d, -p, -l).

<!-- field: non_goals -->
## Non-goals

- What srd022-nl leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/nl/... passes against gnl.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/nl/...

<!-- field: applicability -->
#### Applicability

local
