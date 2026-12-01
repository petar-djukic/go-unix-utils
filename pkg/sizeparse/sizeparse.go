// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

// Package sizeparse is the shared size-string parser for go-unix-utils
// (srd087-sizeparse): one parser that turns a size string — an optional sign,
// a decimal integer and an optional unit suffix — into a byte count
// (srd087-sizeparse R1.1), so the eight cmd/ utilities that read sizes (head,
// tail, split, truncate, numfmt, du, sort, od) do not each reimplement suffix
// multiplication. It carries the GNU coreutils suffix conventions: binary
// (IEC) powers under the K through Y letters and their KiB forms
// (srd087-sizeparse R1.2), decimal (SI) powers under the KB through YB forms
// (srd087-sizeparse R1.3), and the POSIX 512-byte block under b. A single K
// is binary and KB is decimal, as numfmt's --from=iec reads them, so the two
// systems never share a suffix. ParseWithOptions adds the per-call options,
// the sign prefix switch (srd087-sizeparse R2.1) and the unitless default
// multiplier that du's block counts ask for (srd087-sizeparse R2.2). The
// package parses only: formatting a size for output is pkg/format.HumanSize's
// work, and floating-point sizes are a non-goal (srd087-sizeparse non-goals).
package sizeparse

import (
	"errors"
	"fmt"
	"math"
	"math/bits"
	"strconv"
)

// ParseOptions selects ParseWithOptions behavior beyond Parse's grammar
// (srd087-sizeparse R2.1).
type ParseOptions struct {
	// AllowSign accepts a leading '+' or '-' and carries it into the result
	// (srd087-sizeparse R2.1). The field defaults to false — the zero value —
	// so a signed size is a syntax error unless a caller asks for it; Parse
	// allows the sign without options, because its grammar names the optional
	// prefix and preserves it in the result (srd087-sizeparse R1.1, R1.4).
	AllowSign bool

	// DefaultUnit scales the integer when the size string carries no unit
	// suffix (srd087-sizeparse R2.1). Zero or negative selects 1, the
	// documented default, so the zero ParseOptions counts bytes; du passes
	// 1024 to read block counts (srd087-sizeparse R2.2). A suffix always
	// wins over DefaultUnit.
	DefaultUnit int64
}

// The parser's sentinel errors, so a caller can tell what a bad size string
// got wrong with errors.Is: its syntax, its suffix, or its range.
var (
	// ErrSyntax reports a size string that is not an optional sign followed
	// by a decimal integer (srd087-sizeparse R1.1).
	ErrSyntax = errors.New("sizeparse: invalid size string")

	// ErrSuffix reports a unit suffix outside the GNU coreutils set
	// (srd087-sizeparse R3.2).
	ErrSuffix = errors.New("sizeparse: unrecognized unit suffix")

	// ErrRange reports a value beyond int64, in the digits the numeric part
	// holds or after the suffix multiplication (srd087-sizeparse R3.1).
	ErrRange = errors.New("sizeparse: size overflows int64")
)

// suffix is one unit suffix's multiplier: base raised to power. The Z and Y
// powers (1024^7 and 1024^8, srd087-sizeparse R1.2) exceed every 64-bit type,
// so the table holds base and power rather than a product it could not store.
type suffix struct {
	base  uint64
	power uint32
}

// unitSuffixes is the GNU coreutils suffix set srd087-sizeparse G2 names, each
// suffix's exact spelling and only that spelling: matching is case-sensitive,
// so kB and KiB's lowercase variants are unrecognized suffixes
// (srd087-sizeparse R3.2). The b block is POSIX dd's 512-byte unit.
var unitSuffixes = map[string]suffix{
	"b":   {512, 1},
	"K":   {1024, 1},
	"KiB": {1024, 1},
	"KB":  {1000, 1},
	"M":   {1024, 2},
	"MiB": {1024, 2},
	"MB":  {1000, 2},
	"G":   {1024, 3},
	"GiB": {1024, 3},
	"GB":  {1000, 3},
	"T":   {1024, 4},
	"TiB": {1024, 4},
	"TB":  {1000, 4},
	"P":   {1024, 5},
	"PiB": {1024, 5},
	"PB":  {1000, 5},
	"E":   {1024, 6},
	"EiB": {1024, 6},
	"EB":  {1000, 6},
	"Z":   {1024, 7},
	"ZiB": {1024, 7},
	"ZB":  {1000, 7},
	"Y":   {1024, 8},
	"YiB": {1024, 8},
	"YB":  {1000, 8},
}

// Parse parses s as a size string: an optional sign (+ or -), a decimal
// integer and an optional unit suffix, returning the size in bytes
// (srd087-sizeparse R1.1). A suffix multiplies the integer by its unit power:
// the binary (IEC) suffixes K through Y and their KiB forms (srd087-sizeparse
// R1.2), the decimal (SI) suffixes KB through YB (srd087-sizeparse R1.3), and
// the POSIX 512-byte block b. The sign is preserved in the returned value and
// no sign prefix means positive (srd087-sizeparse R1.4): Parse("+100K")
// returns 102400 and Parse("-50M") returns -52428800. A string with no suffix
// counts one unit per integer, and digits or a product beyond int64 are
// ErrRange (srd087-sizeparse R3.1) just as an unrecognized suffix is ErrSuffix
// (srd087-sizeparse R3.2) and anything else malformed is ErrSyntax.
func Parse(s string) (int64, error) {
	return ParseWithOptions(s, ParseOptions{AllowSign: true})
}

// ParseWithOptions parses s as a size string under the limits opts places on
// Parse's grammar (srd087-sizeparse R2.1): opts.AllowSign admits the leading
// sign prefix, and opts.DefaultUnit names the multiplier an integer without a
// suffix counts in — 1024 for du's block counts (srd087-sizeparse R2.2) —
// while a suffix in the string always wins. The zero ParseOptions parses
// unsigned byte counts, Parse's grammar minus the sign it does not allow.
func ParseWithOptions(s string, opts ParseOptions) (int64, error) {
	unit := int64(1)
	if opts.DefaultUnit > 0 {
		unit = opts.DefaultUnit
	}
	rest, negative, err := parseSign(s, opts.AllowSign)
	if err != nil {
		return 0, err
	}
	end := 0
	for end < len(rest) && rest[end] >= '0' && rest[end] <= '9' {
		end++
	}
	if end == 0 {
		return 0, sized(ErrSyntax, s)
	}
	mult := suffix{uint64(unit), 1}
	if tail := rest[end:]; tail != "" {
		sfx, ok := unitSuffixes[tail]
		if !ok {
			return 0, sized(ErrSuffix, tail)
		}
		mult = sfx
	}
	mag, err := strconv.ParseUint(rest[:end], 10, 64)
	if err != nil {
		// The digits hold only ASCII digits, so the failure is a range one:
		// the numeric part overflows (srd087-sizeparse R3.1).
		return 0, sized(ErrRange, s)
	}
	value, ok := scale(mag, mult, negative)
	if !ok {
		return 0, sized(ErrRange, s)
	}
	return value, nil
}

// parseSign takes the sign prefix off s when allow admits one, reporting
// whether what remains carries a minus (srd087-sizeparse R2.1). A sign on a
// string parsed without AllowSign, and any leading character that is not a
// sign of a digit, is a syntax error.
func parseSign(s string, allow bool) (rest string, negative bool, err error) {
	if s == "" || (s[0] != '+' && s[0] != '-') {
		return s, false, nil
	}
	if !allow {
		return "", false, sized(ErrSyntax, s)
	}
	return s[1:], s[0] == '-', nil
}

// scale multiplies mag by mult and returns the signed value, reporting
// failure — ok false — when the product passes int64's edge on the side
// negative selects (srd087-sizeparse R3.1). Positive values stop at
// MaxInt64; a negative one may reach MinInt64 exactly, as -9223372036854775808
// does, one byte past what the positive side accepts.
func scale(mag uint64, mult suffix, negative bool) (int64, bool) {
	limit := uint64(math.MaxInt64)
	if negative {
		limit = 1 << 63
	}
	out := mag
	for p := uint32(0); p < mult.power; p++ {
		hi, lo := bits.Mul64(out, mult.base)
		if hi != 0 {
			return 0, false
		}
		out = lo
	}
	if out > limit {
		return 0, false
	}
	if negative {
		return negate(out), true
	}
	return int64(out), true
}

// negate negates a magnitude that fits int64's negative edge, the way
// -9223372036854775808 fits while its positive twin does not.
func negate(mag uint64) int64 {
	if mag == 1<<63 {
		return math.MinInt64
	}
	return -int64(mag)
}

// sized attaches the offending text to err, so the message names the string
// or suffix a caller's size string got wrong.
func sized(err error, text string) error {
	return fmt.Errorf("%w: %q", err, text)
}
