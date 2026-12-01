// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

// Command importer is the srd059-version R1.5 test double: one other cmd/
// package that imports pkg/version and reports its Version, with no version
// variable of its own. The go tool skips testdata directories in pattern
// matching, so cmd/version's tests build it by explicit path only.
package main

import (
	"fmt"

	"github.com/petar-djukic/go-unix-utils/pkg/version"
)

func main() {
	fmt.Println(version.Version)
}
