// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	pkgversion "github.com/petar-djukic/go-unix-utils/pkg/version"
)

// versionPackagePath is the pkg/version import path the R1.5 test injects a
// tag into, the same identifier the mage build names in its -ldflags value.
const versionPackagePath = "github.com/petar-djukic/go-unix-utils/pkg/version.Version"

// tagFixture is a release-tag-shaped version string (v1.YYYYMMDD.N) the ldflags
// tests inject, exercising the exact srd059-version R1.2 linker mechanism.
const tagFixture = "v1.20260612.0"

// runResult is one binary invocation's captured output.
type runResult struct {
	stdout   string
	stderr   string
	exitCode int
}

// checkResult fails t when res's stdout is not want, its stderr is not empty,
// or its exit code is not code: the srd059-version R1 behavior contract.
func checkResult(t *testing.T, res runResult, wantStdout string, wantExitCode int) {
	t.Helper()
	if res.stdout != wantStdout {
		t.Errorf("stdout = %q, want %q", res.stdout, wantStdout)
	}
	if res.stderr != "" {
		t.Errorf("stderr = %q, want empty", res.stderr)
	}
	if res.exitCode != wantExitCode {
		t.Errorf("exit code = %d, want %d", res.exitCode, wantExitCode)
	}
}

// buildVersion compiles the main package in this directory into a
// test-managed binary and returns its path. The optional ldflags value is
// passed the R1.2 way: "-X main.version=<tag>".
func buildVersion(t *testing.T, ldflags string) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "version")
	args := []string{"build", "-o", out}
	if ldflags != "" {
		args = append(args, "-ldflags", ldflags)
	}
	args = append(args, ".")
	cmd := exec.Command("go", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("go build .: %v\n%s", err, strings.TrimSpace(stderr.String()))
	}
	return out
}

// runVersion runs the binary at path with args (stdin at EOF) and captures
// stdout, stderr, and the exit code.
func runVersion(t *testing.T, path string, args ...string) runResult {
	t.Helper()
	cmd := exec.Command(path, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	exitCode := 0
	if err := cmd.Run(); err != nil {
		exitErr, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("run %s %q: %v", path, args, err)
		}
		exitCode = exitErr.ExitCode()
	}
	return runResult{stdout: stdout.String(), stderr: stderr.String(), exitCode: exitCode}
}

// describeTag resolves the release tag the srd059-version R1.3 build step
// does: git describe --tags --abbrev=0 --match "v[0-9]*". It reports whether
// the lookup succeeded.
func describeTag() (string, bool) {
	cmd := exec.Command("git", "describe", "--tags", "--abbrev=0", "--match", "v[0-9]*")
	out, err := cmd.Output()
	if err != nil {
		return "", false
	}
	tag := strings.TrimSpace(string(out))
	return tag, tag != ""
}

// TestVersionNoArgs covers srd059-version R1.1 (a version string and a
// newline on stdout, exit 0) and R1.2's dev default: a build without ldflags
// prints "dev".
func TestVersionNoArgs(t *testing.T) {
	bin := buildVersion(t, "")
	checkResult(t, runVersion(t, bin), "dev\n", 0)
}

// TestVersionLdflagsTag covers srd059-version R1.2: the build sets the version
// string with -ldflags "-X main.version=<tag>", and the binary prints the
// injected tag followed by a newline.
func TestVersionLdflagsTag(t *testing.T) {
	bin := buildVersion(t, "-X main.version="+tagFixture)
	checkResult(t, runVersion(t, bin), tagFixture+"\n", 0)
}

// TestVersionGitDescribeTag covers srd059-version R1.3: the tag the build
// resolves with git describe --tags --abbrev=0 --match "v[0-9]*" reaches the
// binary's output through the linker. When the lookup fails (no tags, not a
// git repository), the build still succeeds and reports "dev".
func TestVersionGitDescribeTag(t *testing.T) {
	tag, ok := describeTag()
	var bin string
	var want string
	if ok {
		bin = buildVersion(t, "-X main.version="+tag)
		want = tag + "\n"
	} else {
		bin = buildVersion(t, "")
		want = "dev\n"
	}
	checkResult(t, runVersion(t, bin), want, 0)
}

// TestVersionFlagIdentical covers srd059-version R1.4's version flags:
// --version and -v print the same version string as a no-argument invocation.
func TestVersionFlagIdentical(t *testing.T) {
	bin := buildVersion(t, "-X main.version="+tagFixture)
	for _, flags := range [][]string{{"--version"}, {"-v"}} {
		t.Run(flags[0], func(t *testing.T) {
			checkResult(t, runVersion(t, bin, flags...), tagFixture+"\n", 0)
		})
	}
}

// TestVersionUnknownArgument covers srd059-version R1.4's usage path: any
// other argument prints a usage message to stderr, nothing to stdout, and
// exits 2.
func TestVersionUnknownArgument(t *testing.T) {
	bin := buildVersion(t, "")
	for _, arg := range []string{"--bogus", "--help", "-V", "operand"} {
		t.Run(arg, func(t *testing.T) {
			res := runVersion(t, bin, arg)
			if !strings.Contains(res.stderr, "usage") {
				t.Errorf("stderr = %q, want it to contain a usage message", res.stderr)
			}
			if res.stdout != "" {
				t.Errorf("stdout = %q, want empty", res.stdout)
			}
			if res.exitCode != 2 {
				t.Errorf("exit code = %d, want 2", res.exitCode)
			}
		})
	}
}

// TestVersionPackageImports covers srd059-version R1.5: pkg/version exports
// the version variable other cmd/ packages import — this package main's test
// imports it — and a binary that imports pkg/version reports the same version
// string the mage build injects into it, with no version variable of its own.
func TestVersionPackageImports(t *testing.T) {
	if pkgversion.Version != "dev" {
		t.Errorf("pkg/version.Version = %q, want the \"dev\" default", pkgversion.Version)
	}

	out := filepath.Join(t.TempDir(), "importer")
	cmd := exec.Command("go", "build", "-o", out, "-ldflags", "-X "+versionPackagePath+"="+tagFixture, "./testdata/importer")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("go build ./testdata/importer: %v\n%s", err, strings.TrimSpace(stderr.String()))
	}
	checkResult(t, runVersion(t, out), tagFixture+"\n", 0)
}
