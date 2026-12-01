// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

// Command version reports which go-unix-utils release it was built from
// (srd059-version): the tag the build resolves and injects at link time with
// -ldflags "-X main.version=<tag>", or "dev" when no tag was injected. It is
// the build pipeline's first concrete artifact, and pkg/version gives the
// other cmd/ utilities the version string they report.
package main

import (
	"fmt"
	"os"

	"github.com/petar-djukic/go-unix-utils/pkg/sys"
)

// version is the linker variable (srd059-version R1.2): a release build sets
// it with -ldflags "-X main.version=<tag>"; the "dev" default is what a
// development build without ldflags prints.
var version = "dev"

func main() {
	// Required first, like every cmd/ utility that writes to stdout
	// (eng26-shared-protocols): a consumer that closes the pipe ends the
	// process silently with exit 0 instead of a panic report.
	sys.InstallSIGPIPEHandler()

	args := os.Args[1:]
	if len(args) == 0 || args[0] == "--version" || args[0] == "-v" {
		fmt.Println(version)
		return
	}
	usage(args[0])
	os.Exit(2)
}

// usage prints the srd059-version R1.4 usage message for an unexpected
// argument to stderr; the caller exits 2.
func usage(arg string) {
	fmt.Fprintf(os.Stderr, "version: invalid argument %q\n", arg)
	fmt.Fprintf(os.Stderr, "usage: version [--version | -v]\n")
}
