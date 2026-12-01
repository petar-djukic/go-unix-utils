---
id: go-unix-utils-vision
title: "go-unix-utils: Specification-Driven Regeneration of Unix Utilities in Go"
---

<!-- field: executive_summary -->
## Executive summary

go-unix-utils is an experiment in specification-driven development using classic Unix
utilities as the test bed. We derive formal specifications from C source code, generate
Go implementations from those specs using an AI coding agent, and verify parity against
reference binaries through differential testing. The goal is not to ship utilities; it
is to find where the methodology breaks down.

<!-- field: problem -->
## Problem

Classic Unix utilities have no formal specifications accessible to implementers. Man
pages omit edge cases, flag interactions, and exit-code contracts. Re-implementations
built from documentation alone diverge in observable behavior -- they break scripts,
pipelines, and tools that depend on precise semantics.

Existing Go re-implementations treat utilities as isolated exercises. They lack shared
infrastructure, behavioral contracts, and systematic verification. The result is
utilities that work for common cases but fail on edge cases that production users
encounter.

<!-- field: what_this_does -->
## What this does

We run a four-stage pipeline for each utility. In the extraction stage, we clone the
C source (coreutils, moreutils, grep, findutils) and analyze behavior directly from
the source of truth. In the specification stage, a human operator uses the make-work
and do-work Claude Code skills to produce two artifacts: a SRD (numbered requirements
and acceptance criteria covering all flags, exit codes, and stream behaviors) and a
use case (concrete end-to-end execution path through the system). Shared library
components (pkg/) also receive SRDs when their requirements span multiple utilities.
In the synthesis stage, the mage-claude-orchestrator library drives a Claude agent to
generate idiomatic Go from the SRD. In the verification stage, a differential testing
harness runs the Go binary and the Homebrew reference binary side by side and compares
outputs.

<!-- field: why_we_build_this -->
## Why we build this

We use GNU utilities as a stress test for the mage-claude-orchestrator code generation
system. GNU utilities are an ideal subject: their behavior is authoritative (C source
is public), their correctness is verifiable (differential testing against reference
binaries), and they span a wide range of complexity -- from ts (trivial) to ls
(hundreds of flags and edge cases). The human operator guides spec development through
make-work and do-work skills; the orchestrator then takes over and generates Go code
autonomously. We want to know where the system holds and where it fails: how much
spec detail the orchestrator needs, how it handles complex flag interactions, and
whether differential testing catches the gaps. The shared Go library (pkg/) is a
by-product, not the goal.

<!-- field: construction_sequence -->
## Construction sequence

<!-- construction_sequence_entry: phase-1 -->
### phase-1

<!-- field: step -->
#### Step

Foundation: pipeline infrastructure, first utility (ts), shared pkg/ skeleton.

<!-- field: guidance -->
#### Guidance

Differential testing harness in pkg/testutils/, pkg/sys/ and pkg/format/ initial implementations, cmd/ts/ with SRD and passing differential tests.

<!-- construction_sequence_entry: phase-2 -->
### phase-2

<!-- field: step -->
#### Step

Moreutils: remaining moreutils tools (sponge, vidir, pee, chronic).

<!-- field: guidance -->
#### Guidance

SRD and Go implementation for sponge, vidir, pee, and chronic. Differential tests for each moreutils utility.

<!-- construction_sequence_entry: phase-3 -->
### phase-3

<!-- field: step -->
#### Step

Coreutils: high-complexity coreutils tools (ls, cat, cp, mv, wc, du).

<!-- field: guidance -->
#### Guidance

SRD and Go implementation for each coreutils utility. Shared formatting and syscall logic promoted to pkg/.

<!-- construction_sequence_entry: phase-4 -->
### phase-4

<!-- field: step -->
#### Step

Search Utilities: grep, egrep, fgrep (grep package) and find, xargs (findutils).

<!-- field: guidance -->
#### Guidance

SRD and Go implementations for all grep and findutils tools. Full differential test coverage for the search utility suite.

<!-- field: success_criteria -->
## Success criteria

- sc1: Every utility passes differential tests against its Homebrew reference binary with 100% output parity on exit code, stdout, and stderr.
- sc2: Every utility has a SRD that covers all flags, exit codes, and stream behaviors derived from C source.
- sc3: Go binaries are idiomatic and compile with no warnings under standard linting (golangci-lint).
- sc4: The shared pkg/ library is used by at least two utilities for common logic, with no duplication of syscall or formatting code across cmd/ packages.
- sc5: mage analyze passes with no broken references or missing fields.
- sc6: We can characterize where mage-claude-orchestrator succeeds and fails: which utility complexity levels it handles autonomously, which require spec refinement by the human operator, and which it cannot complete without manual intervention.

<!-- field: not -->
## Not

- This project is not a general-purpose Unix toolkit for production deployment.
- We do not target BSD utilities or macOS built-ins as reference binaries.
- We do not implement utilities outside coreutils, moreutils, grep, and findutils.
- We do not implement stdbuf. It requires injecting a shared library via LD_PRELOAD, which is not possible in pure Go. stdbuf is the only moreutils utility excluded.
- We do not target Windows.
- Specs are not replacements for man pages; they capture implementer-relevant behavior.
- We do not produce a drop-in replacement binary at a system path; binaries live in bin/.
- We do not implement full POSIX locale-aware collation (LC_COLLATE) in the current roadmap. Utilities that require strcoll() semantics (sort, join, comm, uniq) are constrained to LC_ALL=C behavior for now. golang.org/x/text/collate is the planned path when locale-sensitive utilities are scheduled.
