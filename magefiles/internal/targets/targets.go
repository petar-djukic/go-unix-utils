// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

package targets

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Build compiles every package under cmd/ into the project's binary directory
// (srd011-magefiles R1.1), one binary named after its cmd/ package. The build
// resolves the repository's release tag and injects it through -ldflags
// (srd059-version R1.3); when no tag resolves, it links no version and the
// binaries report dev.
func (p Project) Build() error {
	names, err := p.packages()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(p.root, p.binaryDir), 0o755); err != nil {
		return fmt.Errorf("create %s: %w", p.binaryDir, err)
	}
	tag, _ := p.versionTag()
	ldflags := p.ldflags(tag)
	for _, name := range names {
		args := []string{"build", "-o", filepath.Join(p.binaryDir, name)}
		if ldflags != "" {
			args = append(args, "-ldflags", ldflags)
		}
		args = append(args, "./cmd/"+name)
		if err := p.run("go", args...); err != nil {
			return err
		}
	}
	return nil
}

// Lint runs golangci-lint on the project's Go source directories
// (srd011-magefiles R2.1), one <dir>/... package pattern per directory, so a
// directory holding only build-tagged files (the magefiles directory itself)
// cannot fail the run.
func (p Project) Lint() error {
	if len(p.goSourceDirs) == 0 {
		return fmt.Errorf(
			"configuration.yaml project.go_source_dirs lists no directories to lint (srd011-magefiles R2.1)")
	}
	args := make([]string, 0, 1+len(p.goSourceDirs))
	args = append(args, "run")
	for _, dir := range p.goSourceDirs {
		args = append(args, dir+"/...")
	}
	return p.run("golangci-lint", args...)
}

// Clean removes the project's binary directory and everything in it,
// succeeding silently when the directory does not exist
// (srd011-magefiles R3.1).
func (p Project) Clean() error {
	if err := os.RemoveAll(filepath.Join(p.root, p.binaryDir)); err != nil {
		return fmt.Errorf("remove %s: %w", p.binaryDir, err)
	}
	return nil
}

// Install runs go install for every package under cmd/
// (srd011-magefiles R4.1); go puts each binary in GOBIN, so a caller chooses
// the destination by setting it in the project's environment.
func (p Project) Install() error {
	names, err := p.packages()
	if err != nil {
		return err
	}
	for _, name := range names {
		if err := p.run("go", "install", "./cmd/"+name); err != nil {
			return err
		}
	}
	return nil
}

// packages lists the utility packages the build and install targets act on:
// every cmd/ subdirectory holding Go source. One subdirectory per utility
// (cmd/<name>/), and testdata directories hold fixtures, not utilities.
func (p Project) packages() ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(p.root, "cmd"))
	if err != nil {
		return nil, fmt.Errorf("list cmd: %w", err)
	}
	var names []string
	for _, entry := range entries {
		if !entry.IsDir() || entry.Name() == "testdata" {
			continue
		}
		hasGo, err := hasGoSource(filepath.Join(p.root, "cmd", entry.Name()))
		if err != nil {
			return nil, err
		}
		if hasGo {
			names = append(names, entry.Name())
		}
	}
	if len(names) == 0 {
		return nil, fmt.Errorf(
			"no utility packages under cmd/ (every cmd/<name> directory with Go source is one go-unix-utils utility)")
	}
	return names, nil
}

// hasGoSource reports whether dir holds at least one .go file.
func hasGoSource(dir string) (bool, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false, fmt.Errorf("list %s: %w", dir, err)
	}
	for _, entry := range entries {
		if filepath.Ext(entry.Name()) == ".go" {
			return true, nil
		}
	}
	return false, nil
}

// versionTag resolves the release tag the build injects at link time
// (srd059-version R1.3): git describe --tags --abbrev=0 --match "v[0-9]*" in
// the checkout. When the git command cannot name a tag, it reports false and
// the build links no version.
func (p Project) versionTag() (string, bool) {
	cmd := exec.Command("git", "describe", "--tags", "--abbrev=0", "--match", "v[0-9]*")
	cmd.Dir = p.root
	cmd.Env = p.env
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	if err := cmd.Run(); err != nil {
		return "", false
	}
	tag := strings.TrimSpace(stdout.String())
	return tag, tag != ""
}

// ldflags is the -ldflags value the build passes every cmd/ binary, naming
// both link variables the version mechanism (srd059-version R1.2, R1.5)
// reaches: the cmd/version binary's linker variable, and the pkg/version
// variable the other cmd/ binaries import. An empty tag links no version.
func (p Project) ldflags(tag string) string {
	if tag == "" {
		return ""
	}
	return strings.Join([]string{
		"-X main.version=" + tag,
		"-X " + p.modulePath + "/pkg/version.Version=" + tag,
	}, " ")
}

// run runs name with args in the checkout under the project's environment and
// reports its captured output with the error when it exits non-zero. The go
// and golangci-lint commands the targets run must start in the checkout for
// their relative package paths to resolve.
func (p Project) run(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir = p.root
	cmd.Env = p.env
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s %s: %w\n%s", name, strings.Join(args, " "),
			err, strings.TrimRight(string(out), "\n"))
	}
	return nil
}
