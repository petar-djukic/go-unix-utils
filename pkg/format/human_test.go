// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

package format_test

import (
	"testing"

	"github.com/petar-djukic/go-unix-utils/pkg/format"
)

// humanSizeCase is one HumanSize expectation: the byte count and the string
// the conversion renders for it.
type humanSizeCase struct {
	name  string
	bytes int64
	want  string
}

// checkHumanSize runs the cases against HumanSize in the unit system opts
// selects, naming each subtest after its case.
func checkHumanSize(t *testing.T, opts format.HumanSizeOpts, cases []humanSizeCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := format.HumanSize(tc.bytes, opts); got != tc.want {
				t.Errorf("HumanSize(%d, %+v) = %q, want %q", tc.bytes, opts, got, tc.want)
			}
		})
	}
}

// TestHumanSizeBinary covers test-rel00.0 human_size_binary and srd003-format
// R3.1, R3.2, R3.3: the 1024-based rendering of ls -h and du -h — 1.5K for
// 1536, one decimal digit under a one-digit integer part, whole units beyond,
// no suffix below the base, and rounding carries stepping to the next unit —
// through the whole suffix table and over int64's range.
func TestHumanSizeBinary(t *testing.T) {
	opts := format.HumanSizeOpts{Binary: true}
	checkHumanSize(t, opts, []humanSizeCase{
		{"byte", 1, "1"},
		{"plain bytes", 512, "512"},
		{"count under the base", 999, "999"},
		{"count at a round SI kilo", 1000, "1000"},
		{"largest unsuffixed count", 1023, "1023"},
		{"one kilobyte", 1024, "1.0K"},
		{"one kilo and a bit", 1025, "1.1K"},
		{"one and a half kilo", 1500, "1.5K"},
		{"1536 bytes (AC4)", 1536, "1.5K"},
		{"just under two kilo", 2047, "2.0K"},
		{"two kilobytes", 2048, "2.0K"},
		{"a kilo over two kilo", 3072, "3.0K"},
		{"block-aligned size", 4096, "4.0K"},
		{"five kilo", 5000, "4.9K"},
		{"near ten kilo", 9999, "9.8K"},
		{"near ten kilo once more", 10234, "10K"},
		{"ten kilobytes", 10240, "10K"},
		{"near a hundred kilo", 102351, "100K"},
		{"under a mega in KBs", 999961, "977K"},
		{"one under a mega rounds up", 1048063, "1.0M"},
		{"count one under a mebibyte", 1048575, "1.0M"},
		{"one mebibyte", 1048576, "1.0M"},
		{"one and a half mebi", 1572864, "1.5M"},
		{"one under two mebi", 2097151, "2.0M"},
		{"2.5 million bytes", 2500000, "2.4M"},
		{"ten mebibytes", 10485760, "10M"},
		{"one under a gibi", 1073741823, "1.0G"},
		{"one gibibyte", 1073741824, "1.0G"},
		{"one gibi and a bit", 1073741825, "1.1G"},
		{"one and a half gibi", 1610612736, "1.5G"},
		{"a billion bytes", 1000000000, "954M"},
		{"one tebi", 1099511627776, "1.0T"},
		{"one pebi", 1125899906842624, "1.0P"},
		{"one exbi", 1152921504606846976, "1.0E"},
		{"largest int64", 9223372036854775807, "8.0E"},
		{"negative count", -1536, "-1.5K"},
	})
}

// TestHumanSizeSI covers test-rel00.0 human_size_si and srd003-format R3.1,
// R3.2: the 1000-based SI rendering — kB through TB — over the suffix table.
// The table stops at TB, so byte counts from one quadrillion render as that
// many TB; 1000000 renders 1.0MB for AC4.
func TestHumanSizeSI(t *testing.T) {
	opts := format.HumanSizeOpts{}
	checkHumanSize(t, opts, []humanSizeCase{
		{"largest unsuffixed count", 999, "999"},
		{"one kilobyte", 1000, "1.0kB"},
		{"one kilo and a bit", 1023, "1.1kB"},
		{"one and a half kilo", 1500, "1.5kB"},
		{"1536 bytes rounds up", 1536, "1.6kB"},
		{"one over one and a half kilo", 1501, "1.6kB"},
		{"near two kilo", 2047, "2.1kB"},
		{"two kilobytes", 2048, "2.1kB"},
		{"one mebi in kB", 1048576, "1.1MB"},
		{"count under a mega in kB", 999961, "1.0MB"},
		{"one million bytes (AC4)", 1000000, "1.0MB"},
		{"one and a half mega", 1572864, "1.6MB"},
		{"2.5 million bytes", 2500000, "2.5MB"},
		{"a billion bytes", 1000000000, "1.0GB"},
		{"one under a quintillion in TB", 999999999999999, "1000TB"},
		{"a quadrillion bytes", 1000000000000000, "1000TB"},
		{"just over a quadrillion", 1125899906842624, "1126TB"},
		{"largest int64", 9223372036854775807, "9223373TB"},
	})
}

// TestHumanSizeZero covers test-rel00.0 human_size_zero and srd003-format
// R3.4: a zero count renders "0" whatever the unit system.
func TestHumanSizeZero(t *testing.T) {
	if got := format.HumanSize(0, format.HumanSizeOpts{Binary: true}); got != "0" {
		t.Errorf(`HumanSize(0, Binary) = %q, want "0"`, got)
	}
	if got := format.HumanSize(0, format.HumanSizeOpts{}); got != "0" {
		t.Errorf(`HumanSize(0, SI) = %q, want "0"`, got)
	}
}
