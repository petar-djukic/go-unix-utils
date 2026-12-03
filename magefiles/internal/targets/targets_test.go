// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

package targets

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// releaseTagPattern is the stdout shape test-rel00.0 expects the built
// binary to print (build_produces_version_binary, version_prints_tag):
// a release tag (v1.YYYYMMDD.N or v0.YYYYMMDD.N).
const releaseTagPattern = `v[0-9]+\.[0-9]+\.[0-9]+`

// regReleaseTag matches the release tag pattern.
var regReleaseTag = regexp.MustCompile(releaseTagPattern)

// repoRoot resolves the checkout the test tree is part of, the way the mage
// targets resolve configuration.yaml from any working directory.
func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := ResolveRoot(".")
	if err != nil {
		t.Fatalf("resolve the test tree's checkout: %v", err)
	}
	return root
}

// testProject loads the checkout's configuration with env extended by the
// caller's extra entries, the way the mage targets run their commands.
func testProject(t *testing.T, extraEnv ...string) Project {
	t.Helper()
	env := append(os.Environ(), extraEnv...)
	p, err := Load(repoRoot(t), env)
	if err != nil {
		t.Fatalf("load configuration.yaml: %v", err)
	}
	return p
}

// assertExecutable fails t when path holds no executable file, the
// postcondition test-rel00.0 asks of the produced binaries.
func assertExecutable(t *testing.T, path, label string) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("%s (%s): %v", label, path, err)
	}
	if info.IsDir() || info.Mode()&0o111 == 0 {
		t.Errorf("%s (%s) mode %s: want an executable file", label, path, info.Mode())
	}
}

// assertGone fails t when dir still exists.
func assertGone(t *testing.T, dir string) {
	t.Helper()
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("%s still exists: %v", dir, err)
	}
}

// runBinary runs the executable at path and returns its stdout.
func runBinary(t *testing.T, path string) string {
	t.Helper()
	out, err := exec.Command(path).Output()
	if err != nil {
		t.Fatalf("run %s: %v", path, err)
	}
	return string(out)
}

// runMage runs one mage target from the checkout under env and reports its
// captured output on failure. The environment local runs (AC1 to AC5) have
// mage on the PATH; machines without it skip.
func runMage(t *testing.T, extraEnv []string, target string) {
	t.Helper()
	if _, err := exec.LookPath("mage"); err != nil {
		t.Skipf("mage: %v; install it to run the real mage targets", err)
	}
	env := append(os.Environ(), extraEnv...)
	cmd := exec.Command("mage", target)
	cmd.Dir = repoRoot(t)
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("mage %s: %v\n%s", target, err, out)
	}
}

// TestLintPasses covers srd011-magefiles R2.1's test-rel00.0 lint_passes
// case: golangci-lint runs on the configured Go source directories with no
// warnings.
func TestLintPasses(t *testing.T) {
	if _, err := exec.LookPath("golangci-lint"); err != nil {
		t.Skipf("golangci-lint: %v; install it to run the lint target", err)
	}
	if err := testProject(t).Lint(); err != nil {
		t.Fatalf("lint the configured Go source dirs: %v", err)
	}
}

// TestLintNeedsSourceDirs keeps the lint target from running golangci-lint
// with no path arguments, which would lint far more than the configuration
// names.
func TestLintNeedsSourceDirs(t *testing.T) {
	if err := (Project{}).Lint(); err == nil {
		t.Error("Lint with no go_source_dirs wants an error, got none")
	}
}

// TestBuildProducesVersionBinary covers srd011-magefiles R1.1 and the
// test-rel00.0 build_produces_version_binary case: go-unix-utils's build
// compiles every package under cmd/ into the configured binary dir, and the
// binary it produced runs and prints the release tag (srd059-version R1.3).
func TestBuildProducesVersionBinary(t *testing.T) {
	p := testProject(t)
	if err := p.Build(); err != nil {
		t.Fatalf("build: %v", err)
	}
	path := filepath.Join(repoRoot(t), "bin", "version")
	assertExecutable(t, path, "bin/version")
	out := runBinary(t, path)
	tag, ok := p.versionTag()
	if !ok {
		// No tag resolves in this checkout: the build links no version
		// (srd059-version R1.3) and the binary prints its dev default.
		if out != "dev\n" {
			t.Errorf("bin/version = %q, want the dev default without a tag", out)
		}
		return
	}
	if want := tag + "\n"; out != want {
		t.Errorf("bin/version = %q, want %q, the tag git describe resolved", out, want)
	}
	if printed := strings.TrimSuffix(out, "\n"); !regReleaseTag.MatchString(printed) {
		t.Errorf("bin/version = %q, want it to match the release tag pattern %q", printed, releaseTagPattern)
	}
}

// TestLdflagsComposition covers the -ldflags mechanism the build injects
// (srd059-version R1.2, R1.5): the cmd/version binary's main.version and the
// pkg/version variable the other cmd/ binaries import, and no version linked
// when the tag is empty.
func TestLdflagsComposition(t *testing.T) {
	p := testProject(t)
	want := "-X main.version=v1.20260612.0 -X " +
		"github.com/petar-djukic/go-unix-utils/pkg/version.Version=v1.20260612.0"
	if got := p.ldflags("v1.20260612.0"); got != want {
		t.Errorf("ldflags = %q, want the version-package link variables %q", got, want)
	}
	if got := p.ldflags(""); got != "" {
		t.Errorf("ldflags with no tag = %q, want no linker value", got)
	}
}

// TestVersionTagResolvesReleaseTag covers srd059-version R1.3's lookup: the
// build's tag is the latest tag matching v[0-9]*, the shape the release
// scheme cuts.
func TestVersionTagResolvesReleaseTag(t *testing.T) {
	tag, ok := testProject(t).versionTag()
	if !ok {
		t.Skip("this checkout names no v[0-9]* tag")
	}
	if !regReleaseTag.MatchString(tag) {
		t.Errorf("version tag = %q, want it to match the release tag pattern %q", tag, releaseTagPattern)
	}
}

// TestVersionTagOutsideRepository covers srd059-version R1.3's fallback: a
// checkout git cannot name a tag for resolves no tag, and the build carries
// on (Build links no version for it).
func TestVersionTagOutsideRepository(t *testing.T) {
	p := Project{root: t.TempDir(), env: os.Environ()}
	if tag, ok := p.versionTag(); ok {
		t.Errorf("version tag outside the checkout = %q, want no tag", tag)
	}
}

// TestPackagesAreTheCmdUtilities covers srd011-magefiles R1.1's "every
// package under cmd/": one name per cmd/ subdirectory with Go source, and
// testdata directories are not utilities.
func TestPackagesAreTheCmdUtilities(t *testing.T) {
	names, err := testProject(t).packages()
	if err != nil {
		t.Fatalf("list cmd: %v", err)
	}
	if want := []string{"cat", "version"}; !reflect.DeepEqual(names, want) {
		t.Errorf("packages = %v, want the cmd/ utilities %v", names, want)
	}
}

// TestInstallRespectsGoBin covers srd011-magefiles R4.1: the install target
// runs go install for every package under cmd/, and the installed binaries
// land where GOBIN points.
func TestInstallRespectsGoBin(t *testing.T) {
	gobin := filepath.Join(t.TempDir(), "gobin")
	if err := os.MkdirAll(gobin, 0o755); err != nil {
		t.Fatalf("create the test GOBIN: %v", err)
	}
	if err := testProject(t, "GOBIN="+gobin).Install(); err != nil {
		t.Fatalf("install: %v", err)
	}
	assertExecutable(t, filepath.Join(gobin, "version"), "the installed GOBIN binary")
}

// TestCleanLifecycle covers srd011-magefiles R3.1 and its test-rel00.0 cases:
// clean removes what the build produced, and a clean with nothing to remove
// succeeds, once and again.
func TestCleanLifecycle(t *testing.T) {
	p := testProject(t)
	binDir := filepath.Join(repoRoot(t), "bin")

	// The clean_idempotent case runs with no bin/ present.
	if err := p.Clean(); err != nil {
		t.Fatalf("clean with no binary dir: %v", err)
	}
	assertGone(t, binDir)

	// The clean_removes_bin case builds first, then removes.
	if err := p.Build(); err != nil {
		t.Fatalf("build: %v", err)
	}
	if _, err := os.Stat(binDir); err != nil {
		t.Fatalf("bin/ after the build: %v", err)
	}
	if err := p.Clean(); err != nil {
		t.Fatalf("clean after the build: %v", err)
	}
	assertGone(t, binDir)
}

// TestOrchestratorFileCompiles checks the mage-tagged targets compile: the
// magefile never reaches go build ./..., which tags it out, so the check
// carries it (srd011-magefiles R1.1 to R4.1).
func TestOrchestratorFileCompiles(t *testing.T) {
	root := repoRoot(t)
	cmd := exec.Command("go", "vet", "-tags", "mage", "./magefiles/")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go vet -tags mage ./magefiles/: %v\n%s", err, out)
	}
}

// TestMageBuildProducesVersionBinary runs the real mage build and checks the
// literal test-rel00.0 command case: mage build exits 0 with bin/version
// built (srd011-magefiles R1.1).
func TestMageBuildProducesVersionBinary(t *testing.T) {
	runMage(t, nil, "build")
	assertExecutable(t, filepath.Join(repoRoot(t), "bin", "version"), "bin/version")
}

// TestMageInstallRespectsGoBin runs the real mage install with GOBIN pointed
// into a test directory (srd011-magefiles R4.1).
func TestMageInstallRespectsGoBin(t *testing.T) {
	gobin := filepath.Join(t.TempDir(), "gobin")
	if err := os.MkdirAll(gobin, 0o755); err != nil {
		t.Fatalf("create the test GOBIN: %v", err)
	}
	runMage(t, []string{"GOBIN=" + gobin}, "install")
	assertExecutable(t, filepath.Join(gobin, "version"), "the installed GOBIN binary")
}

// TestMageCleanLifecycle runs the real mage clean over what mage build left,
// then once more for the idempotent case (srd011-magefiles R3.1).
func TestMageCleanLifecycle(t *testing.T) {
	runMage(t, nil, "build")
	runMage(t, nil, "clean")
	assertGone(t, filepath.Join(repoRoot(t), "bin"))
	runMage(t, nil, "clean")
}
