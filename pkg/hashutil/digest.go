// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

package hashutil

import (
	"fmt"
	"io"
	"os"
)

// DigestFiles computes each file's digest with ComputeDigest and prints one
// GNU-format or BSD tag-format line per file, through stdout or stderr
// (srd086-hashutil R3.1). A file name of "-" digests standard input, and an
// empty file list degenerates to "-" alone, as GNU md5sum reads stdin when
// given no arguments; the binary flag renders the " *" separator and a true
// tag takes precedence, as --tag and --binary read together in GNU. Each
// failure prints one error to stderr and the pass goes on to the remaining
// files (srd086-hashutil R3.2), returning the exit code: 0 when every file
// printed and 1 when any failed.
func DigestFiles(files []string, cfg HashConfig, binary bool, tag bool, stdout, stderr io.Writer) int {
	exitCode := 0
	names := files
	if len(names) == 0 {
		names = []string{"-"}
	}
	for _, name := range names {
		digest, err := digestNamed(name, cfg)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "%s: %v\n", name, err)
			exitCode = 1
			continue
		}
		printDigest(stdout, cfg, digest, name, binary, tag)
	}
	return exitCode
}

// digestNamed computes one file's digest, standard input's when the name is
// "-", failing with the open or read error a DigestFiles failure line
// prints.
func digestNamed(name string, cfg HashConfig) (string, error) {
	if name == "-" {
		return ComputeDigest(os.Stdin, cfg)
	}
	f, err := os.Open(name)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	return ComputeDigest(f, cfg)
}

// printDigest renders one file's digest line through stdout in tag format
// when tag is true and GNU text/binary format otherwise.
func printDigest(stdout io.Writer, cfg HashConfig, digest, name string, binary, tag bool) {
	if tag {
		_, _ = fmt.Fprintln(stdout, FormatBSDTag(cfg.Algorithm, name, digest))
		return
	}
	_, _ = fmt.Fprintln(stdout, FormatGNU(digest, name, binary))
}
