// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

// Package version is the version identity package for go-unix-utils
// (srd059-version R1.5): the one exported variable every cmd/ package imports
// and reports, so no binary duplicates the ldflags mechanism with a version
// variable of its own.
package version

// Version is the version string the cmd/ utilities report: the release tag
// (v0.YYYYMMDD.N or v1.YYYYMMDD.N) the mage build injects at link time with
// -ldflags "-X github.com/petar-djukic/go-unix-utils/pkg/version.Version=<tag>".
// Development builds link no tag and report the "dev" default.
var Version = "dev"
