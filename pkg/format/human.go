// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

package format

import "strconv"

// HumanSizeOpts selects the unit system HumanSize scales byte counts with
// (srd003-format R3.1).
type HumanSizeOpts struct {
	Binary bool // true = 1024-based with suffixes K/M/G/T/P/E; false = SI 1000-based with suffixes kB/MB/GB/TB
}

// The unit suffixes HumanSize appends, one per power of the unit base
// (srd003-format R3.2): nothing for plain bytes, then one suffix per scaling
// power. The SI table stops at TB, the greatest suffix the spec's SI list
// names, so SI byte counts from one quadrillion render as that many TB.
var (
	binarySuffixes = [7]string{"", "K", "M", "G", "T", "P", "E"}
	siSuffixes     = [5]string{"", "kB", "MB", "GB", "TB"}
)

// HumanSize converts bytes to a human-readable string in the unit system opts
// selects (srd003-format R3.1): Binary true — the conversion ls -h and du -h
// ask for (srd003-format R3.5, R3.6) — scales by 1024 under the K through E
// suffixes, and Binary false scales by 1000 under the SI kB through TB
// suffixes (srd003-format R3.2). Zero renders "0" whatever the unit is
// (srd003-format R3.4), and a negative count renders a minus sign before the
// absolute count.
//
// The rendering is GNU coreutils human_readable()'s as ls and du request it
// (du.c:153, du.c:442): the count takes the greatest unit whose base it fills;
// a one-digit integer part always shows its first decimal digit, exact or not
// (1.0K, 1.5K, srd003-format R3.3); a two-or-more-digit integer part rounds up
// to a whole number of the unit and shows no decimal (977K); and a rounding
// carry at the base steps the result to the next unit (1048063 → 1.0M). Any
// remainder past the shown digit rounds up — human_readable()'s default
// ceiling style, the one ls -h and du -h get by passing it no rounding option.
func HumanSize(bytes int64, opts HumanSizeOpts) string {
	amt := uint64(bytes)
	sign := ""
	if bytes < 0 {
		amt, sign = -uint64(bytes), "-"
	}
	if amt == 0 {
		return "0"
	}
	base, suffixes := uint64(1000), siSuffixes[:]
	if opts.Binary {
		base, suffixes = 1024, binarySuffixes[:]
	}
	pw, exponent := uint64(1), 0
	for exponent < len(suffixes)-1 && base <= amt/pw {
		pw *= base
		exponent++
	}
	integer, remainder := amt/pw, amt%pw
	frac := ""
	if exponent > 0 && integer < 10 {
		// One integer digit: show the first decimal digit, the way
		// 1.5K renders, carrying a rounding bump over the base and
		// dropping the decimal if the bump reaches a second integer
		// digit.
		integer, frac = fracOneDigit(integer, remainder, pw)
	} else if exponent > 0 && remainder > 0 {
		// Two or more integer digits: round the whole count up and show
		// no decimal, the way 999961 renders 977K; a carry over the base
		// steps to the next unit, the way 1048063 renders 1.0M.
		integer++
		if integer == base && exponent < len(suffixes)-1 {
			exponent, integer, frac = exponent+1, 1, ".0"
		}
	}
	out := sign + strconv.FormatUint(integer, 10)
	if exponent > 0 {
		return out + frac + suffixes[exponent]
	}
	return out
}

// fracOneDigit renders the decimal part of human_readable's
// one-integer-digit form (srd003-format R3.3): the first decimal digit under a
// one-digit integer part, carrying a rounding bump over the base the way 2047
// renders 2.0K, and dropping the decimal when the bump reaches a second
// integer digit, the way 9999 renders 10k.
func fracOneDigit(integer, remainder, power uint64) (uint64, string) {
	digit := ceilTenth(remainder, power)
	if digit == 10 {
		integer, digit = integer+1, 0
	}
	if integer >= 10 {
		return integer, ""
	}
	return integer, "." + strconv.Itoa(digit)
}

// ceilTenth returns the ceiling of ten times remainder over power, the first
// decimal digit a scale renders for the count that follows integer. It returns
// 0 through 10; a 10 signals the rounding bump human_readable walks onto the
// next integer.
func ceilTenth(remainder, power uint64) int {
	// remainder*10 fits uint64: remainder is under power, which peaks at
	// 1024^6 for the byte counts an int64 holds.
	return int((remainder*10 + power - 1) / power)
}
