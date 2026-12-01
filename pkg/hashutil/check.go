// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

package hashutil

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// CheckOptions carries the --check mode flags' behavior (srd086-hashutil
// R2.2), the way GNU md5sum --check's -w, -q and -s shape its reporting:
// Warn prints each malformed line it sees, Quiet suppresses the OK lines but
// not the failure lines, and Status suppresses all ordinary output so only
// the exit code speaks. Status also silences the warning footers and the
// Warn messages, while keeping the no properly formatted checksum lines
// error, as GNU does.
type CheckOptions struct {
	Warn   bool // print warning for malformed lines
	Quiet  bool // suppress OK lines
	Status bool // suppress all output, report only via exit code
}

// ErrBadChecksumLine is ParseChecksumLine's error for a line that matches
// neither checksum format, wrapped for its particular cause so callers can
// ask errors.Is(err, ErrBadChecksumLine).
var ErrBadChecksumLine = errors.New("hashutil: improperly formatted checksum line")

// maxCheckLineLen bounds one checksum file line at a megabyte, far over the
// longest name any real pathname fits, so bufio.Scanner never reports a
// token that is too long.
const maxCheckLineLen = 1 << 20

// ParseChecksumLine parses one checksum file line (srd086-hashutil R2.1) and
// returns its filename, expected digest and binary marker. It accepts the
// GNU format "DIGEST[ *]FILENAME" and the BSD tag format
// "ALGORITHM (FILENAME) = DIGEST", reads digits freely past the digest's
// case, strips a trailing newline or carriage return, and returns
// ErrBadChecksumLine, wrapped naming the cause, for a line in neither
// format. The line's tag algorithm must equal cfg.Algorithm, plus a
// "-<length>" suffix when cfg.DigestLen leaves the length unbound, the way
// b2sum reads "BLAKE2b-128 (FILENAME) = DIGEST" lines back.
func ParseChecksumLine(line string, cfg HashConfig) (filename string, expectedDigest string, binary bool, err error) {
	line = strings.TrimSuffix(line, "\n")
	line = strings.TrimSuffix(line, "\r")
	if name, digest, binary, ok := parseGNUChecksum(line, cfg.DigestLen); ok {
		return name, digest, binary, nil
	}
	return parseTagChecksum(line, cfg)
}

// parseTagChecksum parses the BSD tag format "ALGORITHM (FILENAME) = DIGEST",
// which parses past optional leading whitespace only when the line's
// algorithm is the configured one, and takes the filename between the line's
// opening "(" and its last ") = " — so a filename carrying its own parens
// reads back, as GNU md5sum --check reads its --tag output. Tag format
// carries no binary marker.
func parseTagChecksum(line string, cfg HashConfig) (filename, expectedDigest string, binary bool, err error) {
	line = strings.TrimLeft(line, " \t\v\f\r")
	openAt := strings.Index(line, " (")
	if openAt <= 0 {
		return "", "", false, badLine("missing tag header")
	}
	rest := line[openAt+2:]
	closeAt := strings.LastIndex(rest, ") = ")
	if closeAt < 0 {
		return "", "", false, badLine("missing \") = \"")
	}
	filename = rest[:closeAt]
	digest := rest[closeAt+4:]
	if !tagAlgorithmMatches(line[:openAt], cfg) {
		return "", "", false, badLine(fmt.Sprintf("algorithm %q does not match %q", line[:openAt], cfg.Algorithm))
	}
	if filename == "" {
		return "", "", false, badLine("empty tag filename")
	}
	if !isHexDigest(digest, cfg.DigestLen) {
		return "", "", false, badLine("digest " + digest + " is not the expected hex length")
	}
	return filename, digest, false, nil
}

// tagAlgorithmMatches reports whether the line's algorithm names the
// configured one, with a "-<length>" suffix allowed only for a length-unbound
// configuration, since that is how GNU's variable-length BLAKE2b tags read
// back and a length-bound name like "MD5" admits no suffixes.
func tagAlgorithmMatches(lineAlgorithm string, cfg HashConfig) bool {
	if lineAlgorithm == cfg.Algorithm {
		return true
	}
	if cfg.DigestLen > 0 {
		return false
	}
	digits, suffix := strings.CutPrefix(lineAlgorithm, cfg.Algorithm+"-")
	return digits != "" && suffix && isDecimal(digits)
}

// badLine wraps a cause with ErrBadChecksumLine for ParseChecksumLine's
// errors.Is callers.
func badLine(cause string) error {
	return fmt.Errorf("%w: %s", ErrBadChecksumLine, cause)
}

// parseGNUChecksum parses the GNU format "DIGEST[ *]FILENAME": any leading
// whitespace, then the digest — a hex run whose length is the configured one,
// or free even length when the config leaves it unbound — then exactly a "
// " or " *" separator, then the filename verbatim. The filename may be empty,
// which GNU keeps rather than rejecting.
func parseGNUChecksum(line string, digestLen int) (filename, digest string, binary bool, ok bool) {
	rest := strings.TrimLeft(line, " \t\v\f\r")
	n := hexPrefixLen(rest)
	if !digestLengthOk(n, digestLen) {
		return "", "", false, false
	}
	sep := rest[n:]
	if len(sep) < 2 || sep[0] != ' ' || (sep[1] != ' ' && sep[1] != '*') {
		return "", "", false, false
	}
	binary = sep[1] == '*'
	return sep[2:], rest[:n], binary, true
}

// digestLengthOk reports whether a hex run counted at n is a digest of the
// expected length: n equals the length when one is configured, and any
// nonempty even count when it is left at 0 or less, b2sum-style, since a
// hex digest is a whole number of bytes.
func digestLengthOk(n, digestLen int) bool {
	if digestLen > 0 {
		return n == digestLen
	}
	return n >= 2 && n%2 == 0
}

// isHexDigest reports whether digest is a hex string of the expected digest
// length, digits of either case, by the digestLengthOk rule.
func isHexDigest(digest string, digestLen int) bool {
	return digestLengthOk(len(digest), digestLen) && strings.IndexFunc(digest, nonHexRune) < 0
}

// hexPrefixLen counts the leading hex digits of s, the digest a GNU-format
// line carries.
func hexPrefixLen(s string) int {
	for i := 0; i < len(s); i++ {
		if nonHexRune(rune(s[i])) {
			return i
		}
	}
	return len(s)
}

// nonHexRune reports whether r is not a hex digit of either case, the
// strings.IndexFunc predicate isHexDigest scans with and hexPrefixLen's
// stopping test.
func nonHexRune(r rune) bool {
	switch {
	case r >= '0' && r <= '9':
		return false
	case r >= 'a' && r <= 'f':
		return false
	case r >= 'A' && r <= 'F':
		return false
	default:
		return true
	}
}

// isDecimal reports whether s is a nonempty run of decimal digits, the tag
// "-<length>" suffix's digits.
func isDecimal(s string) bool {
	return strings.IndexFunc(s, func(r rune) bool { return r < '0' || r > '9' }) < 0 && s != ""
}

// checkStats counts what one checksum file's --check pass saw, over all its
// lines.
type checkStats struct {
	lines      int // lines seen, blank ones included, so warnings name them
	improper   int // lines that parsed as neither format
	checked    int // lines parsed, including entries whose file failed to open
	unreadable int // entries whose file could not be read
	mismatched int // entries whose file read but disagreed
}

// verify checks one parsed entry: reads the named file, compares its digest
// against the expected one, and reports like GNU md5sum --check — "FILE: OK"
// on stdout unless Quiet or Status, "FILE: FAILED" on stdout unless Status,
// and "FILE: FAILED open or read" on stdout plus the read error on stderr
// unless Status, the error going out even under Status so --status keeps
// naming unreadable files.
func (s *checkStats) verify(name, expectedDigest string, cfg HashConfig, opts CheckOptions, stdout, stderr io.Writer) {
	s.checked++
	var actual string
	f, err := os.Open(name)
	if err == nil {
		defer func() { _ = f.Close() }()
		actual, err = ComputeDigest(f, cfg)
	}
	switch {
	case err != nil:
		s.unreadable++
		_, _ = fmt.Fprintf(stderr, "%s: %v\n", name, err)
		if !opts.Status {
			_, _ = fmt.Fprintf(stdout, "%s: FAILED open or read\n", name)
		}
	case strings.EqualFold(actual, expectedDigest):
		if !opts.Status && !opts.Quiet {
			_, _ = fmt.Fprintf(stdout, "%s: OK\n", name)
		}
	default:
		s.mismatched++
		if !opts.Status {
			_, _ = fmt.Fprintf(stdout, "%s: FAILED\n", name)
		}
	}
}

// printFooters reports the pass's warnings after all lines, in GNU order —
// improperly formatted lines, unreadable listed files, mismatched digests —
// unless Status silenced them. The improperly formatted footer joins footers
// as GNU does: when no line parsed, the no properly formatted checksum lines
// error speaks for the file and the count stays silent.
func (s *checkStats) printFooters(opts CheckOptions, stderr io.Writer) {
	if opts.Status {
		return
	}
	if s.improper > 0 && s.checked > 0 {
		warnCount(stderr, s.improper, "1 line is improperly formatted", "%d lines are improperly formatted")
	}
	if s.unreadable > 0 {
		warnCount(stderr, s.unreadable, "1 listed file could not be read", "%d listed files could not be read")
	}
	if s.mismatched > 0 {
		warnCount(stderr, s.mismatched, "1 computed checksum did NOT match", "%d computed checksums did NOT match")
	}
}

// warnCount prints one WARNING footer to stderr, its singular GNU text when
// n is one and the plural format n-filled otherwise.
func warnCount(stderr io.Writer, n int, singular, plural string) {
	text := singular
	if n != 1 {
		text = fmt.Sprintf(plural, n)
	}
	_, _ = fmt.Fprintf(stderr, "WARNING: %s\n", text)
}

// VerifyChecksums reads checksumFile line by line, parses each with
// ParseChecksumLine, verifies each entry against the file it names, and
// prints its results per CheckOptions as GNU md5sum --check does
// (srd086-hashutil R2.3): OK and FAILED lines on stdout, read errors and
// warning footers on stderr, malformed lines counted and warned only under
// Warn, blank lines skipped while numbering stays true. It reports by return
// value, not output: ok is false when any entry failed, open failed, or no
// line parsed — in the last case it also errors to stderr that the file
// found no properly formatted checksum lines — and err is non-nil only when
// checksumFile itself could not be read, leaving the reporting to the
// caller, as a program prefix around it is each command's own.
func VerifyChecksums(checksumFile string, cfg HashConfig, opts CheckOptions, stdout, stderr io.Writer) (ok bool, err error) {
	f, openErr := os.Open(checksumFile)
	if openErr != nil {
		return false, openErr
	}
	defer func() { _ = f.Close() }()

	var stats checkStats
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), maxCheckLineLen)
	for scanner.Scan() {
		stats.lines++
		line := scanner.Text()
		if line == "" {
			continue // blank lines are ignored; the numbering still advances
		}
		if name, digest, _, parseErr := ParseChecksumLine(line, cfg); parseErr == nil {
			stats.verify(name, digest, cfg, opts, stdout, stderr)
		} else {
			stats.improper++
			if opts.Warn && !opts.Status {
				_, _ = fmt.Fprintf(stderr, "%s: %d: improperly formatted %s checksum line\n", checksumFile, stats.lines, cfg.Algorithm)
			}
		}
	}
	if scanErr := scanner.Err(); scanErr != nil {
		return false, scanErr
	}
	if stats.checked == 0 {
		_, _ = fmt.Fprintf(stderr, "%s: no properly formatted checksum lines found\n", checksumFile)
		return false, nil
	}
	stats.printFooters(opts, stderr)
	return stats.mismatched == 0 && stats.unreadable == 0, nil
}
