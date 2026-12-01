// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

package format_test

import (
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/petar-djukic/go-unix-utils/pkg/format"
)

// columnGutter is the two-space separation test-rel00.0 columns cases accept
// between columns of a rendered row, counted against the term width.
const columnGutter = 2

// columnWidths returns the display width of each column of a grid: the
// greatest rune count among the entries the column holds, the width
// srd003-format R1.4 says each column is as wide as.
func columnWidths(grid [][]string) []int {
	var widths []int
	for _, row := range grid {
		for j, entry := range row {
			for j >= len(widths) {
				widths = append(widths, 0)
			}
			if w := utf8.RuneCountInString(entry); w > widths[j] {
				widths[j] = w
			}
		}
	}
	return widths
}

// rowSpan returns the display width rendering row spans: every entry but the
// row's last padded to its column's width and separated by the two-space
// gutter, the row's last neither padded nor separated, the way ls ends a
// line. A one-column row is therefore only as wide as its own entry.
func rowSpan(widths []int, row []string) int {
	total := 0
	for j, entry := range row {
		if j == len(row)-1 {
			total += utf8.RuneCountInString(entry)
			break
		}
		total += widths[j] + columnGutter
	}
	return total
}

// layoutSpan returns the display width of one full row when entries are laid
// out in cols columns: the sum of the per-column maxima plus a gutter between
// columns. It is the fit a candidate column count needs, so the tests measure
// maximality against it.
func layoutSpan(entries []string, cols int) int {
	maxima := make([]int, cols)
	for i, entry := range entries {
		j := i % cols
		if w := utf8.RuneCountInString(entry); w > maxima[j] {
			maxima[j] = w
		}
	}
	total := 0
	for _, w := range maxima {
		total += w
	}
	return total + columnGutter*(cols-1)
}

// checkGrid asserts the properties test-rel00.0 columns_20_entries_80_width
// demands of a Columns layout for entries at termWidth: the entries come back
// in order, every row fits within termWidth, and the column count is the
// greatest — no larger count fits.
func checkGrid(t *testing.T, entries []string, termWidth int, grid [][]string) {
	t.Helper()
	var flat []string
	for _, row := range grid {
		flat = append(flat, row...)
	}
	if len(flat) != len(entries) {
		t.Fatalf("Columns(%d entries) returned %d entries", len(entries), len(flat))
	}
	for i := range flat {
		if flat[i] != entries[i] {
			t.Fatalf("Columns lost entry order: flat[%d] = %q, want %q", i, flat[i], entries[i])
		}
	}
	widths := columnWidths(grid)
	// The row-fit property holds wherever a multi-column layout was chosen:
	// the widths of its columns all fit the term width. The one-column
	// fallback overflows by design (srd003-format R1.1's floor: never drop
	// an entry), so its rows are exempt.
	if len(widths) > 1 {
		for r, row := range grid {
			if span := rowSpan(widths, row); span > termWidth {
				t.Fatalf("row %d spans %d cells, over the %d-column term width: %q", r, span, termWidth, row)
			}
		}
	}
	for extra := len(widths) + 1; extra <= len(entries); extra++ {
		if span := layoutSpan(entries, extra); span <= termWidth {
			t.Fatalf("Columns chose %d columns, but %d columns span %d cells and also fit", len(widths), extra, span)
		}
	}
}

// TestColumnsTwentyEntriesEighty covers test-rel00.0
// columns_20_entries_80_width and srd003-format R1.1, R1.4: twenty filenames
// of varying lengths go into the grid, at several term widths, each row
// fitting the width with the greatest column count that fits.
func TestColumnsTwentyEntriesEighty(t *testing.T) {
	entries := []string{
		"README.md", "Makefile", "docs", "src", "a", "longer-filename.txt",
		"notes", "setup.cfg", "main.go", "b", "config.yaml", "utilities",
		"format_test.go", "x", "columns.go", "color.go", "LICENSE",
		"very-long-directory-name", "y", "zz",
	}
	for _, termWidth := range []int{80, 40, 132, 20} {
		t.Run("width_"+strconv.Itoa(termWidth), func(t *testing.T) {
			checkGrid(t, entries, termWidth, format.Columns(entries, termWidth))
		})
	}
}

// TestColumnsEmpty covers test-rel00.0 columns_empty_input and srd003-format
// R1.1: no entries, no grid.
func TestColumnsEmpty(t *testing.T) {
	if grid := format.Columns(nil, 80); grid != nil {
		t.Fatalf("Columns(nil, 80) = %v, want nil", grid)
	}
	if grid := format.Columns([]string{}, 80); grid != nil {
		t.Fatalf("Columns(no entries, 80) = %v, want nil", grid)
	}
}

// TestColumnsOneColumnFallback covers srd003-format R1.1's floor: when even
// one entry overflows the term width, or no multi-column layout can fit, the
// grid degenerates to one column and never drops an entry.
func TestColumnsOneColumnFallback(t *testing.T) {
	for _, termWidth := range []int{8, 0, -1} {
		grid := format.Columns([]string{"one-very-long-entry", "b"}, termWidth)
		if len(grid) != 2 || len(grid[0]) != 1 || len(grid[1]) != 1 ||
			grid[0][0] != "one-very-long-entry" || grid[1][0] != "b" {
			t.Fatalf("Columns(2 entries, %d) = %v, want one column per entry", termWidth, grid)
		}
	}
	if grid := format.Columns([]string{"solo"}, 4); len(grid) != 1 || len(grid[0]) != 1 || grid[0][0] != "solo" {
		t.Fatalf(`Columns(one entry, 4) = %v, want [["solo"]]`, grid)
	}
}

// TestColumnsMultibyte covers srd003-format R1.3 through Columns: entries
// with multi-byte Unicode align by rune count, so the grid's fit check works
// on what the names show, not what they store.
func TestColumnsMultibyte(t *testing.T) {
	entries := []string{"café", "naïve", "日本語", "blåbær", "ok", "ü"}
	checkGrid(t, entries, 20, format.Columns(entries, 20))
}

// TestPadRight covers test-rel00.0 pad_right and srd003-format R1.2: trailing
// spaces fill to the width, and an entry already at or over the width is
// returned unchanged, never truncated.
func TestPadRight(t *testing.T) {
	if got := format.PadRight("abc", 10); got != "abc"+strings.Repeat(" ", 7) {
		t.Errorf("PadRight(%q, 10) = %q, want %q", "abc", got, "abc"+strings.Repeat(" ", 7))
	}
	if got := format.PadRight("abc", 3); got != "abc" {
		t.Errorf("PadRight(%q, 3) = %q, want %q", "abc", got, "abc")
	}
	if got := format.PadRight("abcdef", 5); got != "abcdef" {
		t.Errorf("PadRight(%q, 5) = %q, want %q", "abcdef", got, "abcdef")
	}
	if got := format.PadRight("", 3); got != "   " {
		t.Errorf("PadRight(%q, 3) = %q, want %q", "", got, "   ")
	}
}

// TestPadLeft covers test-rel00.0 pad_left and srd003-format R1.2: leading
// spaces fill to the width, and an entry already at or over the width is
// returned unchanged, never truncated.
func TestPadLeft(t *testing.T) {
	if got := format.PadLeft("abc", 10); got != strings.Repeat(" ", 7)+"abc" {
		t.Errorf("PadLeft(%q, 10) = %q, want %q", "abc", got, strings.Repeat(" ", 7)+"abc")
	}
	if got := format.PadLeft("abc", 3); got != "abc" {
		t.Errorf("PadLeft(%q, 3) = %q, want %q", "abc", got, "abc")
	}
	if got := format.PadLeft("abcdef", 5); got != "abcdef" {
		t.Errorf("PadLeft(%q, 5) = %q, want %q", "abcdef", got, "abcdef")
	}
}

// TestPadMultibyte covers test-rel00.0 display_width_multibyte and
// srd003-format R1.3: padding counts runes, not bytes, so "café" — four
// runes, five bytes — pads by six cells to width 10.
func TestPadMultibyte(t *testing.T) {
	if got := format.PadRight("café", 10); got != "café"+strings.Repeat(" ", 6) {
		t.Errorf("PadRight(%q, 10) = %q, want %q", "café", got, "café"+strings.Repeat(" ", 6))
	}
	if got := format.PadLeft("café", 10); got != strings.Repeat(" ", 6)+"café" {
		t.Errorf("PadLeft(%q, 10) = %q, want %q", "café", got, strings.Repeat(" ", 6)+"café")
	}
}
