// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

// Package format is the output-formatting layer for go-unix-utils
// (srd003-format): column layout and padding for tabular output
// (srd003-format R1), ANSI file-type colorization with automatic suppression
// on non-terminal writers (srd003-format R2), and human-readable size
// conversion matching GNU coreutils human_readable(), the rendering ls -h and
// du -h ask for (srd003-format R3). It gives the cmd/
// utilities one shared, tested implementation of ls's multi-column layout and
// GNU ls's default color assignments, so no utility hand-rolls column widths
// or escape sequences, and differential test normalization stays consistent.
package format

import (
	"strings"
	"unicode/utf8"
)

// columnGutter is the number of display cells separating two columns of a
// row: the two spaces GNU ls prints after every entry but the last on a line,
// which count against the terminal width when it fits columns.
const columnGutter = 2

// Columns distributes entries into the greatest number of columns that fit
// within termWidth display cells (srd003-format R1.1), laid out the way GNU
// ls --format=across lays filenames out (srd003-format R1.4): the entries
// fill the grid across the rows in order, each column is as wide as the
// longest entry it holds rather than the global maximum, and neighboring
// columns share columnGutter cells of separation. It returns one row per grid
// row; the caller renders a row by padding each entry but the row's last with
// PadRight to its column's width and joining them with spaces. A termWidth
// that fits no multi-column layout, including a non-positive one, degenerates
// to one column per entry.
func Columns(entries []string, termWidth int) [][]string {
	if len(entries) == 0 {
		return nil
	}
	widths := make([]int, len(entries))
	for i, entry := range entries {
		widths[i] = displayWidth(entry)
	}
	cols := fittingColumns(widths, termWidth)
	rows := (len(entries) + cols - 1) / cols
	grid := make([][]string, rows)
	for r := range grid {
		lo := r * cols
		hi := min(lo+cols, len(entries))
		grid[r] = append([]string(nil), entries[lo:hi]...)
	}
	return grid
}

// fittingColumns returns the greatest column count, at least one, whose full
// row fits within termWidth display cells (srd003-format R1.1): scanning
// counts downward from the highest candidate returns the first, and so
// greatest, count that fits. A candidate is skipped up front when even its
// narrowest possible row — every column at least its shortest entry wide,
// plus columnGutter cells of separation between columns — cannot fit, which
// keeps the scan short for a wide terminal or a long listing.
func fittingColumns(widths []int, termWidth int) int {
	if termWidth <= 0 {
		return 1
	}
	shortest := widths[0]
	for _, w := range widths {
		if w < shortest {
			shortest = w
		}
	}
	highest := len(widths)
	if bound := (termWidth + columnGutter) / (shortest + columnGutter); bound < highest {
		highest = bound
	}
	for cols := highest; cols > 1; cols-- {
		if rowWidth(widths, cols) <= termWidth {
			return cols
		}
	}
	return 1
}

// rowWidth returns the display width of one full row of cols columns: column
// j takes the greatest width among the entries whose index is j modulo cols,
// the way ls assigns filenames to columns across the grid (srd003-format
// R1.4), and the row sums the columns plus columnGutter cells of separation
// after each but the last.
func rowWidth(widths []int, cols int) int {
	maxima := make([]int, cols)
	for i, w := range widths {
		if j := i % cols; w > maxima[j] {
			maxima[j] = w
		}
	}
	total := 0
	for _, w := range maxima {
		total += w + columnGutter
	}
	return total - columnGutter
}

// PadRight pads s with trailing spaces to width display cells, returning s
// unchanged when it already occupies at least that many (srd003-format
// R1.2): the left-aligned field rendering a column entry uses.
func PadRight(s string, width int) string {
	if pad := width - displayWidth(s); pad > 0 {
		return s + strings.Repeat(" ", pad)
	}
	return s
}

// PadLeft pads s with leading spaces to width display cells, returning s
// unchanged when it already occupies at least that many (srd003-format
// R1.2): the right-aligned field rendering, such as a size column, uses.
func PadLeft(s string, width int) string {
	if pad := width - displayWidth(s); pad > 0 {
		return strings.Repeat(" ", pad) + s
	}
	return s
}

// displayWidth returns the number of display cells s occupies: the rune
// count (utf8.RuneCountInString), not the byte count, so multi-byte Unicode
// names align by what they show rather than what they store (srd003-format
// R1.3). East-asian full-width character handling is deferred; rune count is
// the agreed approximation for the ASCII-dominant utility output in the
// current roadmap.
func displayWidth(s string) int {
	return utf8.RuneCountInString(s)
}
