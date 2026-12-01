---
id: ep106-pr
title: "pr matches GNU coreutils' pr byte for byte"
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

GNU coreutils' pr: Paginate text files for printing; multi-column output; headers and footers. go-unix-utils' pr is specified by srd110-pr, with rel15.0-uc003-pr, test-rel15.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/pr's stdout, stderr, and exit code match gpr's on every case srd110-pr specifies.

<!-- req: R1 -->
## R1 - pr

<!-- req: R1.1 -->
### R1.1

cmd/pr meets srd110-pr R1 to R5 (st132-pr): Page layout; Page options; Multi-column output; Formatting options; Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd110-pr leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/pr/... passes against gpr.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/pr/...

<!-- field: applicability -->
#### Applicability

local
