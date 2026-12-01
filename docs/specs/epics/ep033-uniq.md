---
id: ep033-uniq
title: "uniq matches GNU coreutils' uniq byte for byte"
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

GNU coreutils' uniq: Report or omit repeated adjacent lines; count occurrences with -c. go-unix-utils' uniq is specified by srd028-uniq, with rel05.3-uc001-uniq, test-rel05.3, and has no code yet. Coding agents build it story by story through the issue orchestrator, and the merge checks decide what lands.

<!-- field: goals -->
## Goals

- G1: cmd/uniq's stdout, stderr, and exit code match guniq's on every case srd028-uniq specifies.

<!-- req: R1 -->
## R1 - uniq

<!-- req: R1.1 -->
### R1.1

cmd/uniq meets srd028-uniq R1 to R4 (st053-uniq): Default deduplication; Output selection (-d, -D, -u, -c); Comparison options (-i, -f, -s, -w); Exit codes and SIGPIPE.

<!-- field: non_goals -->
## Non-goals

- What srd028-uniq leaves out.

<!-- field: acceptance_criteria -->
## Acceptance criteria

<!-- ac: AC1 -->
### AC1

go test ./cmd/uniq/... passes against guniq.

<!-- field: traces -->
#### Traces

- [R1.1](#r11)

<!-- field: tests -->
#### Tests

- go test ./cmd/uniq/...

<!-- field: applicability -->
#### Applicability

local
