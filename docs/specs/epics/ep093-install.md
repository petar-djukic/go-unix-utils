---
id: ep093-install
title: "install matches GNU coreutils' install byte for byte"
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

GNU coreutils' install: Copy files and set attributes (permissions, owner, strip); used in Makefiles. go-unix-utils' install is specified by srd101-install, with rel12.0-uc003-install, test-rel12.0, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/install's stdout, stderr, and exit code match ginstall's on every case srd101-install specifies.

<!-- req: R1 -->
## R1 - install

<!-- req: R1.1 -->
### R1.1

cmd/install meets srd101-install R1 to R3 (st116-install): File installation; Directory creation and backup; Comparison and exit codes.

<!-- field: non_goals -->
## Non-goals

- What srd101-install leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/install/... passes against ginstall.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/install/...

<!-- field: applicability -->
#### Applicability

local
