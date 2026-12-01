---
id: eng25-risks
title: Risks
---

<!-- field: introduction -->
## Introduction

The risks the vision named for go-unix-utils, each with its impact, likelihood, and mitigation. They moved here from VISION when the corpus became Markdown, as the vision format has no field for risks (GH-5693).

<!-- section: platform-divergence-between-gnu-and-macos-behavior -->
## Platform divergence between GNU and macOS behavior

Impact: high. Likelihood: medium.

We target Homebrew-installed GNU binaries (gls, gts, etc.) as the reference,
not the macOS BSD built-ins. All tests run against the GNU reference binary,
which is built from the same C source we use for spec extraction.

<!-- section: c-source-complexity-makes-full-behavioral-extraction-impractical-for-some-utilities -->
## C source complexity makes full behavioral extraction impractical for some utilities

Impact: medium. Likelihood: medium.

We combine C source analysis with behavioral testing of the reference binary
for edge cases. Specs note where behavior is observed rather than source-derived,
and we include those observations as test inputs in the differential harness.

<!-- section: go-standard-library-lacks-posix-syscall-coverage-on-macos -->
## Go standard library lacks POSIX syscall coverage on macOS

Impact: medium. Likelihood: low.

We build pkg/sys/ as an abstraction layer over Darwin and Linux syscalls and
use golang.org/x/sys for extended coverage where the standard library falls short.

<!-- section: ai-synthesis-produces-code-that-passes-common-cases-but-fails-edge-cases -->
## AI synthesis produces code that passes common cases but fails edge cases

Impact: high. Likelihood: medium.

Differential testing is the gating check. Code cannot pass review until
differential tests pass. Edge cases are explicit in the SRD and exercised
as named test inputs in pkg/testutils/.

<!-- section: go-has-no-locale-aware-string-collation-strcoll-equivalent -->
## Go has no locale-aware string collation (strcoll equivalent)

Impact: high. Likelihood: high.

The current roadmap (rel01.0 through rel02.1) avoids locale-sensitive utilities.
All differential tests run with LC_ALL=C so Go and reference binary outputs agree.
When locale-sensitive utilities (sort, join, comm) are scheduled, we will evaluate
golang.org/x/text/collate as the implementation path. If it does not cover the
required POSIX LC_COLLATE semantics, those utilities will be deferred or scoped
to LC_ALL=C only.

<!-- field: references -->
## References

- docs/VISION.yaml -- The vision these risks bear on
