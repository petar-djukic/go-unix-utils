---
id: ep028-fold
title: "fold matches GNU coreutils' fold byte for byte"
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

GNU coreutils' fold: Wrap long lines to a specified width. go-unix-utils' fold is specified by srd023-fold, with rel05.0-uc004-fold, test-rel05.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/fold's stdout, stderr, and exit code match gfold's on every case srd023-fold specifies.

<!-- req: R1 -->
## R1 - fold

<!-- req: R1.1 -->
### R1.1

cmd/fold meets srd023-fold R1 to R4 (st048-fold): Core line wrapping; Width and byte-mode flags (-w, -b); Space-break mode (-s); Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd023-fold leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/fold/... passes against gfold.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/fold/...

<!-- field: applicability -->
#### Applicability

local
