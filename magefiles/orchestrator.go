// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

//go:build mage

// Command magefiles is the go-unix-utils build (srd011-magefiles): the build,
// lint, clean and install lifecycle targets mage runs from the repository
// root, plus the configuration contract configuration.yaml holds. The target
// bodies live in magefiles/internal/targets so go test ./magefiles/... tests
// them like any other package; this file only carries the mage build tag,
// exports the targets, and imports the target package, because a magefile
// must be package main.
package main

import (
	"os"

	"github.com/petar-djukic/go-unix-utils/magefiles/internal/targets"
)

// Build compiles every package under cmd/ into the binary directory
// configuration.yaml names, with the repository's release tag injected the
// srd059-version R1.3 way (srd011-magefiles R1.1).
func Build() error {
	p, err := project()
	if err != nil {
		return err
	}
	return p.Build()
}

// Lint runs golangci-lint on the Go source directories configuration.yaml
// names (srd011-magefiles R2.1).
func Lint() error {
	p, err := project()
	if err != nil {
		return err
	}
	return p.Lint()
}

// Clean removes the binary directory and everything in it, succeeding
// silently when the directory does not exist (srd011-magefiles R3.1).
func Clean() error {
	p, err := project()
	if err != nil {
		return err
	}
	return p.Clean()
}

// Install runs go install for every package under cmd/ (srd011-magefiles
// R4.1).
func Install() error {
	p, err := project()
	if err != nil {
		return err
	}
	return p.Install()
}

// project resolves the checkout the targets act on: the nearest directory
// holding configuration.yaml, read with this process's environment.
func project() (targets.Project, error) {
	root, err := targets.ResolveRoot(".")
	if err != nil {
		return targets.Project{}, err
	}
	return targets.Load(root, os.Environ())
}
