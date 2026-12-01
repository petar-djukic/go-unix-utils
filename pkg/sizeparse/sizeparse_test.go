// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

package sizeparse_test

import (
	"errors"
	"math"
	"testing"

	"github.com/petar-djukic/go-unix-utils/pkg/sizeparse"
)

// parseCase is one size-string expectation: the string and, when opts is
// non-nil, the options it parses under, the byte count it must return, or the
// sentinel error it must fail with.
type parseCase struct {
	name string
	in   string
	opts *sizeparse.ParseOptions
	want int64
	err  error
}

// parseOptions copies an options literal, so a case table can pass a
// ParseOptions value without repeating the type name.
func parseOptions(opts sizeparse.ParseOptions) *sizeparse.ParseOptions {
	return &opts
}

// checkParse runs the cases, through Parse when opts is nil and through
// ParseWithOptions when it is set, naming each subtest after its case.
func checkParse(t *testing.T, cases []parseCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := sizeparse.Parse(tc.in)
			if tc.opts != nil {
				got, err = sizeparse.ParseWithOptions(tc.in, *tc.opts)
			}
			switch {
			case tc.err != nil:
				if got != 0 {
					t.Errorf("parsing %q options %+v = %d with error %v, want 0", tc.in, tc.opts, got, err)
				}
				if !errors.Is(err, tc.err) {
					t.Errorf("parsing %q options %+v error = %v, want %v", tc.in, tc.opts, err, tc.err)
				}
			case err != nil:
				t.Errorf("parsing %q options %+v unexpected error: %v", tc.in, tc.opts, err)
			case got != tc.want:
				t.Errorf("parsing %q options %+v = %d, want %d", tc.in, tc.opts, got, tc.want)
			}
		})
	}
}

// TestParsePlain covers srd087-sizeparse R1.1: Parse reads a decimal integer
// without a suffix as that many bytes — one byte per unit, leading zeros
// included — and int64's greatest count as itself.
func TestParsePlain(t *testing.T) {
	checkParse(t, []parseCase{
		{"zero", "0", nil, 0, nil},
		{"one byte", "1", nil, 1, nil},
		{"plain integer", "100", nil, 100, nil},
		{"leading zeros", "007", nil, 7, nil},
		{"largest int64", "9223372036854775807", nil, 9223372036854775807, nil},
	})
}

// TestParseBinarySuffixes covers srd087-sizeparse R1.2: the binary (IEC)
// suffixes K, M, G, T, P and E scale by their power of 1024, each letter's
// KiB spelling scales the same, and the POSIX b block scales by 512 — the one
// suffix the SI powers never take. Z's and Y's powers pass int64 for any
// positive count, so their values surface as ErrRange in TestParseOverflow.
func TestParseBinarySuffixes(t *testing.T) {
	checkParse(t, []parseCase{
		{"100K returns 102400 (AC1)", "100K", nil, 102400, nil},
		{"one kilo", "1K", nil, 1024, nil},
		{"KiB spells the same kilo", "1KiB", nil, 1024, nil},
		{"five kilo", "5K", nil, 5120, nil},
		{"one mebi", "1M", nil, 1024 * 1024, nil},
		{"MiB spells the same mebi", "1MiB", nil, 1024 * 1024, nil},
		{"one gibi", "1G", nil, 1073741824, nil},
		{"GiB spells the same gibi", "1GiB", nil, 1073741824, nil},
		{"five gibi", "5G", nil, 5 * 1073741824, nil},
		{"one tebi", "1T", nil, 1099511627776, nil},
		{"TiB spells the same tebi", "1TiB", nil, 1099511627776, nil},
		{"five tebi", "5T", nil, 5 * 1099511627776, nil},
		{"one pebi", "1P", nil, 1125899906842624, nil},
		{"PiB spells the same pebi", "1PiB", nil, 1125899906842624, nil},
		{"six pebi", "6P", nil, 6 * 1125899906842624, nil},
		{"one exbi", "1E", nil, 1152921504606846976, nil},
		{"EiB spells the same exbi", "1EiB", nil, 1152921504606846976, nil},
		{"seven exbi, int64's largest power count", "7E", nil, 7 * 1152921504606846976, nil},
		{"POSIX block scales by 512", "1b", nil, 512, nil},
		{"two blocks", "2b", nil, 1024, nil},
		{"twenty blocks", "20b", nil, 10240, nil},
		{"block with leading zeros", "007b", nil, 7 * 512, nil},
	})
}

// TestParseSISuffixes covers srd087-sizeparse R1.3: the decimal (SI) suffixes
// KB, MB, GB, TB, PB and EB scale by their power of 1000 — 5MB returns
// 5000000, the SI reading AC2 checks, where 5M would return 5242880.
func TestParseSISuffixes(t *testing.T) {
	checkParse(t, []parseCase{
		{"5MB returns 5000000 (AC2)", "5MB", nil, 5000000, nil},
		{"one kilobyte scales by 1000", "1KB", nil, 1000, nil},
		{"KB and K differ", "100KB", nil, 100000, nil},
		{"one megabyte", "1MB", nil, 1000000, nil},
		{"one gigabyte", "1GB", nil, 1000000000, nil},
		{"one terabyte", "1TB", nil, 1000000000000, nil},
		{"one petabyte", "1PB", nil, 1000000000000000, nil},
		{"one exabyte, SI's largest int64 power", "1EB", nil, 1000000000000000000, nil},
		{"three exabytes", "3EB", nil, 3 * 1000000000000000000, nil},
	})
}

// TestParseSigns covers srd087-sizeparse R1.1, R1.4: Parse takes the optional
// sign prefix and preserves it in the returned value — "+100K" returns
// +102400 and "-50M" returns -52428800 — while no sign prefix means positive.
func TestParseSigns(t *testing.T) {
	checkParse(t, []parseCase{
		{"plus one hundred kilo returns +102400", "+100K", nil, 102400, nil},
		{"minus fifty mega returns -52428800", "-50M", nil, -52428800, nil},
		{"no sign prefix means positive", "50M", nil, 52428800, nil},
		{"plus on a plain integer", "+5", nil, 5, nil},
		{"minus on a plain integer", "-5", nil, -5, nil},
		{"sign before leading zeros", "-007K", nil, -7 * 1024, nil},
		{"minus zero is zero", "-0", nil, 0, nil},
		{"plus zero is zero", "+0", nil, 0, nil},
		{"negative exbi", "-7E", nil, -7 * 1152921504606846976, nil},
		{"negative block count", "-3b", nil, -1536, nil},
		{"int64's greatest negative, reached exactly", "-9223372036854775808", nil, math.MinInt64, nil},
		{"negative overflow boundary through a suffix", "-8589934592G", nil, math.MinInt64, nil},
	})
}

// TestParseWithOptions covers srd087-sizeparse R2.1, R2.2: ParseWithOptions
// admits the sign prefix only under AllowSign — the zero options parse
// unsigned strings, so a sign is ErrSyntax — and multiplies a suffixless
// integer by DefaultUnit, whose zero or negative value selects the documented
// default 1. A suffix in the string always wins over DefaultUnit.
func TestParseWithOptions(t *testing.T) {
	unsigned := parseOptions(sizeparse.ParseOptions{})
	signed := parseOptions(sizeparse.ParseOptions{AllowSign: true})
	blocks := parseOptions(sizeparse.ParseOptions{DefaultUnit: 1024})
	blocksSigned := parseOptions(sizeparse.ParseOptions{AllowSign: true, DefaultUnit: 1024})
	checkParse(t, []parseCase{
		{"+50M with AllowSign returns 52428800 (AC3)", "+50M", signed, 52428800, nil},
		{"default unit counts bytes", "5", unsigned, 5, nil},
		{"zero value DefaultUnit selects the default 1", "5", unsigned, 5, nil},
		{"negative DefaultUnit selects the default 1", "5",
			parseOptions(sizeparse.ParseOptions{DefaultUnit: -1024}), 5, nil},
		{"DefaultUnit 1024 reads block counts (R2.2)", "5", blocks, 5120, nil},
		{"DefaultUnit 1000 scales the unitless integer", "5",
			parseOptions(sizeparse.ParseOptions{DefaultUnit: 1000}), 5000, nil},
		{"a suffix wins over DefaultUnit", "5K", blocks, 5120, nil},
		{"the b suffix wins over DefaultUnit", "3b", blocks, 1536, nil},
		{"DefaultUnit applies to the digits the sign carries", "-5", blocksSigned, -5120, nil},
		{"AllowSign admits plus", "+5", signed, 5, nil},
		{"AllowSign admits minus with a suffix", "-5K", signed, -5120, nil},
		{"the zero options reject a plus prefix", "+50M", unsigned, 0, sizeparse.ErrSyntax},
		{"the zero options reject a minus prefix", "-50M", unsigned, 0, sizeparse.ErrSyntax},
		{"the zero options reject a sign before a suffix", "+5K", unsigned, 0, sizeparse.ErrSyntax},
		{"the zero options keep the unsigned suffixes", "50M", unsigned, 52428800, nil},
	})
}

// TestParseOverflow covers srd087-sizeparse R3.1: a value beyond int64, in the
// digits the numeric part holds or after the suffix multiplication, is
// ErrRange — on both sides of the edge, the positive stopping at MaxInt64 and
// the negative reaching MinInt64 exactly.
func TestParseOverflow(t *testing.T) {
	checkParse(t, []parseCase{
		{"digits past int64", "9223372036854775808", nil, 0, sizeparse.ErrRange},
		{"digits far past int64", "99999999999999999999", nil, 0, sizeparse.ErrRange},
		{"digits past uint64", "18446744073709551616", nil, 0, sizeparse.ErrRange},
		{"digits past int64 with a suffix", "9223372036854775807K", nil, 0, sizeparse.ErrRange},
		{"one exbi over MaxInt64's power count", "8E", nil, 0, sizeparse.ErrRange},
		{"negative exbi past the edge", "-9E", nil, 0, sizeparse.ErrRange},
		{"one zebi cannot fit int64", "1Z", nil, 0, sizeparse.ErrRange},
		{"one yobibyte cannot fit int64", "1YiB", nil, 0, sizeparse.ErrRange},
		{"one SI zettabyte cannot fit int64", "1ZB", nil, 0, sizeparse.ErrRange},
		{"one SI yottabyte cannot fit int64", "1YB", nil, 0, sizeparse.ErrRange},
		{"one zebi negative cannot fit int64", "-1Z", nil, 0, sizeparse.ErrRange},
		{"one past int64's negative edge", "-9223372036854775809", nil, 0, sizeparse.ErrRange},
		{"DefaultUnit multiplication overflows", "9",
			parseOptions(sizeparse.ParseOptions{DefaultUnit: 9223372036854775807}), 0, sizeparse.ErrRange},
		{"a zero count fits under any suffix power", "0Z", nil, 0, nil},
		{"a zero SI count fits under yottabyte", "0YB", nil, 0, nil},
	})
}

// TestParseBadSuffix covers srd087-sizeparse R3.2: a suffix outside the GNU
// coreutils set, in spelling, case or shape, is ErrSuffix — the suffix set is
// exact, so K's lowercase k, KiB's lowercase forms and a bare iB are all
// unrecognized.
func TestParseBadSuffix(t *testing.T) {
	checkParse(t, []parseCase{
		{"unknown letter", "5Q", nil, 0, sizeparse.ErrSuffix},
		{"uppercase B", "5B", nil, 0, sizeparse.ErrSuffix},
		{"binary letter lowercase k", "5k", nil, 0, sizeparse.ErrSuffix},
		{"KiB in lowercase", "5kib", nil, 0, sizeparse.ErrSuffix},
		{"KiB in mixed case", "5Kib", nil, 0, sizeparse.ErrSuffix},
		{"SI suffix lowercase", "5kb", nil, 0, sizeparse.ErrSuffix},
		{"SI suffix without the B", "5Mi", nil, 0, sizeparse.ErrSuffix},
		{"bare iB", "5iB", nil, 0, sizeparse.ErrSuffix},
		{"suffix doubled", "5KiBB", nil, 0, sizeparse.ErrSuffix},
		{"two suffixes chained", "5KBK", nil, 0, sizeparse.ErrSuffix},
		{"space before the suffix", "5 KB", nil, 0, sizeparse.ErrSuffix},
		{"trailing space", "5K ", nil, 0, sizeparse.ErrSuffix},
		{"trailing minus", "5-", nil, 0, sizeparse.ErrSuffix},
		{"trailing plus", "5+", nil, 0, sizeparse.ErrSuffix},
		{"suffix with stray text", "5Kbyte", nil, 0, sizeparse.ErrSuffix},
	})
}

// TestParseInvalidSyntax covers srd087-sizeparse R1.1, R3.2 and AC4: a string
// with no decimal integer where one must sit is ErrSyntax, and 'invalid' —
// nothing about it being a size — returns an error.
func TestParseInvalidSyntax(t *testing.T) {
	checkParse(t, []parseCase{
		{"invalid returns an error (AC4)", "invalid", nil, 0, sizeparse.ErrSyntax},
		{"empty string", "", nil, 0, sizeparse.ErrSyntax},
		{"bare sign", "+", nil, 0, sizeparse.ErrSyntax},
		{"bare minus", "-", nil, 0, sizeparse.ErrSyntax},
		{"suffix without a count", "K", nil, 0, sizeparse.ErrSyntax},
		{"sign doubled", "+-5", nil, 0, sizeparse.ErrSyntax},
		{"sign after spaces", " 5", nil, 0, sizeparse.ErrSyntax},
		{"sign plus text", "+K", nil, 0, sizeparse.ErrSyntax},
		{"text before the digits", "x5K", nil, 0, sizeparse.ErrSyntax},
		{"digits interrupted by text", "5X2", nil, 0, sizeparse.ErrSuffix},
		{"digits separated by a space", "1 2", nil, 0, sizeparse.ErrSuffix},
		{"floating point is a non-goal", "2.5K", nil, 0, sizeparse.ErrSuffix},
		{"hex is a non-goal", "0x10", nil, 0, sizeparse.ErrSuffix},
	})
}
