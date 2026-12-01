---
id: eng26-shared-protocols
title: Shared protocols and component dependencies
---

<!-- field: introduction -->
## Introduction

The protocols every utility follows, each with the Go pattern that realizes it, and the dependencies between the SRDs' packages. They moved here from ARCHITECTURE when the corpus became Markdown, as the architecture format has no field for them (GH-5693).

<!-- section: differential-testing -->
## Differential testing

Every cmd/ package verifies its implementation by running the Go binary and the
Homebrew GNU reference binary side by side and comparing stdout, stderr, and exit
code via pkg/testutils.RunDiffTests. Test cases are defined as []testutils.DiffTest
slices in <utility>_test.go files. The harness sets LC_ALL=C by default.

```go
func TestDiff(t *testing.T) {
    goBin := testutils.BuildBinary(t, ".")
    refBin, err := exec.LookPath("g<utility>")
    if err != nil { t.Skip("reference binary not found") }
    tests := []testutils.DiffTest{ ... }
    testutils.RunDiffTests(t, goBin, refBin, tests)
}
```

<!-- section: graceful-skip-on-missing-reference-binary -->
## Graceful skip on missing reference binary

All cmd/ test files call exec.LookPath for the Homebrew reference binary at the
start of TestDiff and call t.Skip if it is not found. This allows the test suite
to run on machines without Homebrew GNU binaries installed without reporting false
failures. The binary is never installed by the test itself.

```go
refBin, err := exec.LookPath("g<utility>")
if err != nil { t.Skipf("reference binary g<utility> not in PATH: %v", err) }
```

<!-- section: sigpipe-handling -->
## SIGPIPE handling

All cmd/ utilities that write to stdout call pkg/sys.InstallSIGPIPEHandler() at
the start of main. This ensures the process exits 0 when piped output is consumed
by a downstream consumer that closes its stdin (e.g., head, grep -q), matching GNU
coreutils behavior.

```go
func main() {
    sys.InstallSIGPIPEHandler()
    ...
}
```

<!-- section: component-dependencies -->
## Component dependencies

Each arrow runs from an SRD's package to a package it depends on.

```mermaid
graph LR
  srd003-format --> srd002-sys
  srd008-ls --> srd002-sys
  srd008-ls --> srd003-format
  srd009-du --> srd002-sys
  srd009-du --> srd003-format
```

<!-- field: references -->
## References

- docs/ARCHITECTURE.yaml -- The architecture these protocols and dependencies belong to
