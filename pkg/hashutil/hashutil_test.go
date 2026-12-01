// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

package hashutil_test

import (
	"bytes"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"errors"
	"hash"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/petar-djukic/go-unix-utils/pkg/hashutil"
)

// The reference digests the tests assert and mismatch against, produced by
// GNU coreutils 9.12's own checksum utilities: the exact strings the GNU
// format prints and --check reads back.
const (
	digestMD5Hello = "b1946ac92492d2347c6235b4d2611184"
	digestMD5Abc   = "900150983cd24fb0d6963f7d28e17f72"

	// digestMD5Zero is a well-formed 32-character digest no fixture content
	// hashes to, the mismatch the --check tests seed.
	digestMD5Zero = "00000000000000000000000000000000"

	// The names the tag-format entries carry, as GNU spells them.
	nameMD5     = "MD5"
	nameBLAKE2b = "BLAKE2b"

	// digestLenMD5 is MD5's 32-hex-character digest length.
	digestLenMD5 = 32
)

// algocases pairs one algorithm's configuration, spelled like a caller
// builds it, with the GNU digest of "hello\n" the algorithm computes.
var algocases = []struct {
	name  string
	cfg   hashutil.HashConfig
	input string
	want  string
}{
	{"MD5", hashutil.HashConfig{Algorithm: "MD5", NewHash: func() hash.Hash { return md5.New() }, DigestLen: 32}, "hello\n", "b1946ac92492d2347c6235b4d2611184"},
	{"SHA1", hashutil.HashConfig{Algorithm: "SHA1", NewHash: func() hash.Hash { return sha1.New() }, DigestLen: 40}, "hello\n", "f572d396fae9206628714fb2ce00f72e94f2258f"},
	{"SHA256", hashutil.HashConfig{Algorithm: "SHA256", NewHash: func() hash.Hash { return sha256.New() }, DigestLen: 64}, "hello\n", "5891b5b522d5df086d0ff0b110fbd9d21bb4fc7163af34d08286a2e846f6be03"},
	{"SHA512", hashutil.HashConfig{Algorithm: "SHA512", NewHash: func() hash.Hash { return sha512.New() }, DigestLen: 128}, "hello\n", "e7c22b994c59d9cf2b48e549b1e24666636045930d3da7c1acb299d1c3b7f931f94aae41edda2c2b207a36e10f8bcb8d45223e54878f5b316e7ce3b6bc019629"},
}

// md5Config is the MD5 configuration the GNU-format and --check tests share:
// the algorithm, factory and 32-hex-character digest length a checksum file
// line's MD5 digest verifies against.
func md5Config() hashutil.HashConfig {
	return hashutil.HashConfig{Algorithm: nameMD5, NewHash: func() hash.Hash { return md5.New() }, DigestLen: digestLenMD5}
}

// unboundConfig is the BLAKE2b configuration with the digest length left
// unbound, the way b2sum reads back any even-length BLAKE2b digest.
func unboundConfig() hashutil.HashConfig {
	return hashutil.HashConfig{Algorithm: nameBLAKE2b, DigestLen: 0}
}

// writeFile writes content to dir/name, the tests' fixture helper.
func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// openErrText returns the Go error text opening path reports, so tests can
// spell VerifyChecksums's and DigestFiles's read-failure lines with the
// exact strings of this platform rather than quoting the error by hand.
func openErrText(path string) string {
	_, err := os.Open(path)
	if err == nil {
		return ""
	}
	return err.Error()
}

// TestComputeDigest covers test-rel00.0's rel00.0-uc005-hashutil over
// srd086-hashutil R1.1 and R1.4 and AC1: the digest of "hello\n" returns the
// lowercase hex string GNU's own utilities print, under several algorithms.
func TestComputeDigest(t *testing.T) {
	for _, algo := range algocases {
		t.Run(algo.name, func(t *testing.T) {
			got, err := hashutil.ComputeDigest(strings.NewReader(algo.input), algo.cfg)
			if err != nil {
				t.Fatalf("ComputeDigest(%q) error = %v, want none", algo.input, err)
			}
			if got != algo.want {
				t.Errorf("ComputeDigest(%q) = %q, want %q", algo.input, got, algo.want)
			}
		})
	}
}

// TestComputeDigestEmpty covers srd086-hashutil R1.4 over the empty stream:
// the MD5 of nothing, the digest an empty checksum file entry verifies.
func TestComputeDigestEmpty(t *testing.T) {
	cfg := md5Config()
	got, err := hashutil.ComputeDigest(strings.NewReader(""), cfg)
	if err != nil {
		t.Fatalf("ComputeDigest(empty) error = %v, want none", err)
	}
	if want := "d41d8cd98f00b204e9800998ecf8427e"; got != want {
		t.Errorf("ComputeDigest(empty) = %q, want %q", got, want)
	}
}

// TestComputeDigestNoFactory covers srd086-hashutil R1.4 misconfiguration: a
// config without a NewHash factory is an error, not a digest.
func TestComputeDigestNoFactory(t *testing.T) {
	cfg := hashutil.HashConfig{Algorithm: nameMD5}
	if got, err := hashutil.ComputeDigest(strings.NewReader("hello\n"), cfg); err == nil {
		t.Errorf("ComputeDigest with nil NewHash = %q, want an error", got)
	}
}

// TestComputeDigestLength covers srd086-hashutil R1.1's DigestLen guard: a
// configured length the digest disagrees with is an error, one it agrees
// with is not, and an unbound length accepts anything.
func TestComputeDigestLength(t *testing.T) {
	cfg := md5Config()
	cfg.DigestLen = 33
	if got, err := hashutil.ComputeDigest(strings.NewReader("hello\n"), cfg); err == nil {
		t.Errorf("ComputeDigest with wrong DigestLen = %q, want an error", got)
	}
	cfg.DigestLen = digestLenMD5
	if _, err := hashutil.ComputeDigest(strings.NewReader("hello\n"), cfg); err != nil {
		t.Errorf("ComputeDigest with right DigestLen error = %v, want none", err)
	}
	cfg.DigestLen = 0
	if _, err := hashutil.ComputeDigest(strings.NewReader("hello\n"), cfg); err != nil {
		t.Errorf("ComputeDigest with unbound DigestLen error = %v, want none", err)
	}
}

// TestFormatGNU covers test-rel00.0's srd086-hashutil R1.2 and AC2: GNU text
// mode separates digest and filename with two spaces and GNU binary mode
// with " *".
func TestFormatGNU(t *testing.T) {
	if got := hashutil.FormatGNU(digestMD5Abc, "file", false); got != digestMD5Abc+"  file" {
		t.Errorf("FormatGNU(text) = %q, want %q", got, digestMD5Abc+"  file")
	}
	if got := hashutil.FormatGNU(digestMD5Abc, "file", true); got != digestMD5Abc+" *file" {
		t.Errorf("FormatGNU(binary) = %q, want %q", got, digestMD5Abc+" *file")
	}
}

// TestFormatBSDTag covers test-rel00.0's srd086-hashutil R1.3 and AC3: "MD5
// (file) = HASH", with a longer algorithm's name carried unchanged.
func TestFormatBSDTag(t *testing.T) {
	if got := hashutil.FormatBSDTag(nameMD5, "file", digestMD5Abc); got != nameMD5+" (file) = "+digestMD5Abc {
		t.Errorf("FormatBSDTag(MD5) = %q, want %q", got, nameMD5+" (file) = "+digestMD5Abc)
	}
	if got := hashutil.FormatBSDTag(nameBLAKE2b, "file", "f60ce"); got != nameBLAKE2b+" (file) = f60ce" {
		t.Errorf("FormatBSDTag(BLAKE2b) = %q, want %q", got, nameBLAKE2b+" (file) = f60ce")
	}
}

// parsecase is one ParseChecksumLine expectation: the line and its
// configuration, and the fields a success parses or the error a malformed
// line gives.
type parsecase struct {
	name    string
	line    string
	cfg     hashutil.HashConfig
	file    string
	digest  string
	fbinary bool
	fails   bool
}

// checkParse runs one ParseChecksumLine case, asserting the parse against it.
func checkParse(t *testing.T, tc parsecase) {
	t.Helper()
	file, digest, binary, err := hashutil.ParseChecksumLine(tc.line, tc.cfg)
	switch {
	case tc.fails && err == nil:
		t.Errorf("ParseChecksumLine(%q) error = nil, want an error", tc.line)
	case tc.fails:
		if !errors.Is(err, hashutil.ErrBadChecksumLine) {
			t.Errorf("ParseChecksumLine(%q) error = %v, want errors.Is ErrBadChecksumLine", tc.line, err)
		}
	case err != nil:
		t.Errorf("ParseChecksumLine(%q) error = %v, want none", tc.line, err)
	case file != tc.file || digest != tc.digest || binary != tc.fbinary:
		t.Errorf("ParseChecksumLine(%q) = (%q, %q, %v), want (%q, %q, %v)", tc.line, file, digest, binary, tc.file, tc.digest, tc.fbinary)
	}
}

// TestParseChecksumLineGNU covers test-rel00.0's rel00.0-uc005-hashutil over
// srd086-hashutil R2.1 and AC4's GNU-format half, as GNU md5sum --check
// reads it back: the exact digest length, the one-or-two-character
// separator after it, the filename verbatim past the separator, leading
// whitespace skipped, newline and trailing carriage return stripped, and the
// digest's case read freely.
func TestParseChecksumLineGNU(t *testing.T) {
	m := md5Config()
	h := digestMD5Hello
	cases := []parsecase{
		{"text", h + "  f", m, "f", h, false, false},
		{"binary", h + " *f", m, "f", h, true, false},
		{"leading spaces", " " + h + "  f", m, "f", h, false, false},
		{"leading tab", "\t" + h + "  f", m, "f", h, false, false},
		{"newline stripped", h + "  f\n", m, "f", h, false, false},
		{"carriage return stripped", h + "  f\r\n", m, "f", h, false, false},
		{"uppercase digest", "B1946AC92492D2347C6235B4D2611184  f", m, "f", "B1946AC92492D2347C6235B4D2611184", false, false},
		{"filename verbatim past three spaces", h + "   f", m, " f", h, false, false},
		{"star space separator", h + " * f", m, " f", h, true, false},
		{"empty filename", h + "  ", m, "", h, false, false},
		{"filename with paren", h + "  f (1)", m, "f (1)", h, false, false},
		{"filename with parens and equals", h + "  f (x) = y", m, "f (x) = y", h, false, false},
		{"short digest", h[:31] + "  f", m, "", "", false, true},
		{"long digest", h + "f  f", m, "", "", false, true},
		{"non-hex digest", "b1946ac92492d2347c6235b4d26111g  f", m, "", "", false, true},
		{"single space separator", h + " f", m, "", "", false, true},
		{"no separator", h, m, "", "", false, true},
		{"single trailing space", h + " ", m, "", "", false, true},
		{"star right after digest", h + "*  f", m, "", "", false, true},
		{"empty line", "", m, "", "", false, true},
		{"blank line", "\n", m, "", "", false, true},
		{"garbage", "garbage line", m, "", "", false, true},
		{"tag suffix on fixed-length config", "MD5-1 (f) = " + h, m, "", "", false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checkParse(t, tc)
		})
	}
}

// TestParseChecksumLineTag covers srd086-hashutil R2.1 and AC4's BSD tag
// half, as GNU md5sum --check reads its own --tag output back: the exact
// algorithm name at optional leading whitespace, the parenthesized filename
// read to the outermost close, and errors for the lines GNU calls
// improperly formatted.
func TestParseChecksumLineTag(t *testing.T) {
	m := md5Config()
	h := digestMD5Hello
	cases := []parsecase{
		{"tag", "MD5 (f) = " + h, m, "f", h, false, false},
		{"tag spaced filename", "MD5 (my file.txt) = " + h, m, "my file.txt", h, false, false},
		{"tag nested parens", "MD5 (my (file).txt) = " + h, m, "my (file).txt", h, false, false},
		{"tag leading whitespace", " MD5 (f) = " + h, m, "f", h, false, false},
		{"tag uppercase digest", "MD5 (f) = B1946AC92492D2347C6235B4D2611184", m, "f", "B1946AC92492D2347C6235B4D2611184", false, false},
		{"tag lowercase algorithm", "md5 (f) = " + h, m, "", "", false, true},
		{"tag wrong algorithm", "SHA256 (f) = " + h, m, "", "", false, true},
		{"tag empty filename", "MD5 () = " + h, m, "", "", false, true},
		{"tag empty digest", "MD5 (f) = ", m, "", "", false, true},
		{"tag short digest", "MD5 (f) = b1946", m, "", "", false, true},
		{"tag non-hex digest", "MD5 (f) = zz46ac92492d2347c6235b4d26111zz", m, "", "", false, true},
		{"tag missing digest", "MD5 (f)", m, "", "", false, true},
		{"tag missing equals", "MD5 (f) " + h, m, "", "", false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checkParse(t, tc)
		})
	}
}

// TestParseChecksumLineUnbound covers srd086-hashutil R2.1 under a
// length-unbound config, the way b2sum reads back any even-length BLAKE2b
// digest and its "BLAKE2b-<length>" tags, while odd-length digests stay
// malformed.
func TestParseChecksumLineUnbound(t *testing.T) {
	u := unboundConfig()
	cases := []parsecase{
		{"gnu text free length", "ea41b4de6c03f13a95758b28dd75693e  f", u, "f", "ea41b4de6c03f13a95758b28dd75693e", false, false},
		{"tag with length suffix", "BLAKE2b-128 (f) = ea41b4de6c03f13a95758b28dd75693e", u, "f", "ea41b4de6c03f13a95758b28dd75693e", false, false},
		{"tag without suffix", "BLAKE2b (f) = f60ce482e5cc1229f39d71313171a8d9f4ca3a87d066bf4b205effb528192a75f14f3271e2c1a90e1de53f275b4d4793eef2f5e31ea90d2ce29d2e481c36435f", u, "f", "f60ce482e5cc1229f39d71313171a8d9f4ca3a87d066bf4b205effb528192a75f14f3271e2c1a90e1de53f275b4d4793eef2f5e31ea90d2ce29d2e481c36435f", false, false},
		{"tag other length suffix", "BLAKE2b-256 (f) = f60ce482", u, "f", "f60ce482", false, false},
		{"odd-length gnu digest", "ea4  f", u, "", "", false, true},
		{"one-char digest", "e  f", u, "", "", false, true},
		{"odd-length tag digest", "BLAKE2b-128 (f) = ea4", u, "", "", false, true},
		{"empty tag digest", "BLAKE2b (f) = ", u, "", "", false, true},
		{"non-digits suffix", "BLAKE2b-1x (f) = ea41", u, "", "", false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checkParse(t, tc)
		})
	}
}

// checkRun is one --check pass's expectation: the checksum file body, the
// options, ok, and the exact stdout and stderr strings the option set
// prints, with the read errors spelled the platform's way by the caller.
type checkRun struct {
	body   string
	opts   hashutil.CheckOptions
	ok     bool
	stdout string
	stderr string
}

// checkCase runs one --check pass against its expectation: the fixtures a.txt
// ("hello\n") and b.txt ("abc") under the test's working directory, the
// checksum file at chk.md5, then VerifyChecksums' returns and printed output.
func checkCase(t *testing.T, run checkRun) {
	t.Helper()
	writeFile(t, ".", "a.txt", "hello\n")
	writeFile(t, ".", "b.txt", "abc")
	path := filepath.Join(".", "chk.md5")
	if err := os.WriteFile(path, []byte(run.body), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	ok, err := hashutil.VerifyChecksums(path, md5Config(), run.opts, &out, &errOut)
	if err != nil {
		t.Fatalf("VerifyChecksums error = %v, want none", err)
	}
	if ok != run.ok {
		t.Errorf("VerifyChecksums ok = %v, want %v", ok, run.ok)
	}
	if out.String() != run.stdout {
		t.Errorf("stdout = %q, want %q", out.String(), run.stdout)
	}
	if errOut.String() != run.stderr {
		t.Errorf("stderr = %q, want %q", errOut.String(), run.stderr)
	}
}

// TestVerifyChecksumsOK covers test-rel00.0's rel00.0-uc005-hashutil over
// srd086-hashutil R2.1 and R2.3: every entry verifies, each prints "FILE:
// OK" on stdout in line order, and the pass is a success — however the line
// was formatted, and however the digest's case was spelled.
func TestVerifyChecksumsOK(t *testing.T) {
	t.Run("text format", func(t *testing.T) {
		t.Chdir(t.TempDir())
		checkCase(t, checkRun{
			body:   "b1946ac92492d2347c6235b4d2611184  a.txt\n" + digestMD5Abc + "  b.txt\n",
			stdout: "a.txt: OK\nb.txt: OK\n",
			ok:     true,
		})
	})
	t.Run("binary format", func(t *testing.T) {
		t.Chdir(t.TempDir())
		checkCase(t, checkRun{
			body:   "b1946ac92492d2347c6235b4d2611184 *a.txt\n",
			stdout: "a.txt: OK\n",
			ok:     true,
		})
	})
	t.Run("tag format", func(t *testing.T) {
		t.Chdir(t.TempDir())
		checkCase(t, checkRun{
			body:   "MD5 (a.txt) = b1946ac92492d2347c6235b4d2611184\n",
			stdout: "a.txt: OK\n",
			ok:     true,
		})
	})
	t.Run("uppercase digest", func(t *testing.T) {
		t.Chdir(t.TempDir())
		checkCase(t, checkRun{
			body:   "B1946AC92492D2347C6235B4D2611184  a.txt\n",
			stdout: "a.txt: OK\n",
			ok:     true,
		})
	})
	t.Run("carriage return line endings", func(t *testing.T) {
		t.Chdir(t.TempDir())
		checkCase(t, checkRun{
			body:   "b1946ac92492d2347c6235b4d2611184  a.txt\r\n900150983cd24fb0d6963f7d28e17f72  b.txt\r\n",
			stdout: "a.txt: OK\nb.txt: OK\n",
			ok:     true,
		})
	})
}

// TestVerifyChecksumsMismatch covers srd086-hashutil R2.3 and AC5: a digest
// that disagrees prints "FILE: FAILED" on stdout and marks the pass failed,
// with Quiet keeping the failures and the warning footers while silencing
// the OK lines alone, and Status keeping the exit code alone.
func TestVerifyChecksumsMismatch(t *testing.T) {
	t.Run("reports and fails", func(t *testing.T) {
		t.Chdir(t.TempDir())
		checkCase(t, checkRun{
			body:   "b1946ac92492d2347c6235b4d2611184  a.txt\n" + digestMD5Zero + "  b.txt\n",
			stdout: "a.txt: OK\nb.txt: FAILED\n",
			stderr: "WARNING: 1 computed checksum did NOT match\n",
		})
	})
	t.Run("quiet keeps failures", func(t *testing.T) {
		t.Chdir(t.TempDir())
		checkCase(t, checkRun{
			body:   digestMD5Zero + "  a.txt\n" + digestMD5Zero + "  b.txt\n",
			opts:   hashutil.CheckOptions{Quiet: true},
			stdout: "a.txt: FAILED\nb.txt: FAILED\n",
			stderr: "WARNING: 2 computed checksums did NOT match\n",
		})
	})
	t.Run("quiet hides ok", func(t *testing.T) {
		t.Chdir(t.TempDir())
		checkCase(t, checkRun{
			body: "b1946ac92492d2347c6235b4d2611184  a.txt\n",
			opts: hashutil.CheckOptions{Quiet: true},
			ok:   true,
		})
	})
	t.Run("status is silent", func(t *testing.T) {
		t.Chdir(t.TempDir())
		checkCase(t, checkRun{
			body: "b1946ac92492d2347c6235b4d2611184  a.txt\n" + digestMD5Zero + "  b.txt\n",
			opts: hashutil.CheckOptions{Status: true},
		})
	})
}

// TestVerifyChecksumsUnreadable covers srd086-hashutil R2.3 over an entry
// whose file cannot be read: "FILE: FAILED open or read" on stdout, the read
// error on stderr even under Status so --status keeps naming unreadable
// files, the listed-file warning footer counting it, and the pass failed.
func TestVerifyChecksumsUnreadable(t *testing.T) {
	t.Run("reports and fails", func(t *testing.T) {
		t.Chdir(t.TempDir())
		checkCase(t, checkRun{
			body:   "b1946ac92492d2347c6235b4d2611184  a.txt\nb1946ac92492d2347c6235b4d2611184  missing.txt\n",
			stdout: "a.txt: OK\nmissing.txt: FAILED open or read\n",
			stderr: "missing.txt: " + openErrText("missing.txt") + "\nWARNING: 1 listed file could not be read\n",
		})
	})
	t.Run("status names the file", func(t *testing.T) {
		t.Chdir(t.TempDir())
		checkCase(t, checkRun{
			body:   "b1946ac92492d2347c6235b4d2611184  missing.txt\n",
			opts:   hashutil.CheckOptions{Status: true},
			stderr: "missing.txt: " + openErrText("missing.txt") + "\n",
		})
	})
	t.Run("plural footer", func(t *testing.T) {
		t.Chdir(t.TempDir())
		checkCase(t, checkRun{
			body:   "b1946ac92492d2347c6235b4d2611184  missing.txt\nb1946ac92492d2347c6235b4d2611184  absent.txt\n",
			stdout: "missing.txt: FAILED open or read\nabsent.txt: FAILED open or read\n",
			stderr: "missing.txt: " + openErrText("missing.txt") + "\nabsent.txt: " + openErrText("absent.txt") + "\nWARNING: 2 listed files could not be read\n",
		})
	})
}

// TestVerifyChecksumsImproper covers srd086-hashutil R2.3 over malformed
// lines: each is counted, warned per line with its number under Warn, footed
// with a count while the pass still succeeds over its parsed entries, and —
// when no line parses — reported with GNU's no-properly-formatted message,
// the one output --status does not silence.
func TestVerifyChecksumsImproper(t *testing.T) {
	t.Run("warned and counted, over a pass that succeeds", func(t *testing.T) {
		t.Chdir(t.TempDir())
		checkCase(t, checkRun{
			body:   "garbage line\nb1946ac92492d2347c6235b4d2611184  a.txt\n",
			opts:   hashutil.CheckOptions{Warn: true},
			stdout: "a.txt: OK\n",
			stderr: "chk.md5: 1: improperly formatted MD5 checksum line\nWARNING: 1 line is improperly formatted\n",
			ok:     true,
		})
	})
	t.Run("footer without warn", func(t *testing.T) {
		t.Chdir(t.TempDir())
		checkCase(t, checkRun{
			body:   "garbage line\nb1946ac92492d2347c6235b4d2611184  a.txt\n",
			stdout: "a.txt: OK\n",
			stderr: "WARNING: 1 line is improperly formatted\n",
			ok:     true,
		})
	})
	t.Run("blank lines carry line numbers", func(t *testing.T) {
		t.Chdir(t.TempDir())
		checkCase(t, checkRun{
			body:   "b1946ac92492d2347c6235b4d2611184  a.txt\n\ngarbage\n\n",
			opts:   hashutil.CheckOptions{Warn: true},
			stdout: "a.txt: OK\n",
			stderr: "chk.md5: 3: improperly formatted MD5 checksum line\nWARNING: 1 line is improperly formatted\n",
			ok:     true,
		})
	})
	t.Run("plural footer", func(t *testing.T) {
		t.Chdir(t.TempDir())
		checkCase(t, checkRun{
			body:   "garbage one\n\ngarbage two\nb1946ac92492d2347c6235b4d2611184  a.txt\n",
			stdout: "a.txt: OK\n",
			stderr: "WARNING: 2 lines are improperly formatted\n",
			ok:     true,
		})
	})
	t.Run("no properly formatted lines", func(t *testing.T) {
		t.Chdir(t.TempDir())
		checkCase(t, checkRun{
			body:   "garbage line\nmore garbage\n",
			stderr: "chk.md5: no properly formatted checksum lines found\n",
		})
	})
	t.Run("empty checksum file", func(t *testing.T) {
		t.Chdir(t.TempDir())
		checkCase(t, checkRun{
			body:   "",
			stderr: "chk.md5: no properly formatted checksum lines found\n",
		})
	})
	t.Run("status keeps the error and drops the warnings", func(t *testing.T) {
		t.Chdir(t.TempDir())
		checkCase(t, checkRun{
			body:   "garbage line\n",
			opts:   hashutil.CheckOptions{Warn: true, Status: true},
			stderr: "chk.md5: no properly formatted checksum lines found\n",
		})
	})
	t.Run("status silences warn and footers over parsed entries", func(t *testing.T) {
		t.Chdir(t.TempDir())
		checkCase(t, checkRun{
			body: "garbage line\nb1946ac92492d2347c6235b4d2611184  a.txt\n",
			opts: hashutil.CheckOptions{Warn: true, Status: true},
			ok:   true,
		})
	})
}

// TestVerifyChecksumsFooters covers srd086-hashutil R2.3's footer block over
// a pass with one entry of each outcome: the warnings print in GNU order —
// improperly formatted lines, unreadable listed files, mismatched digests —
// after the per-line reporting, and the pass fails.
func TestVerifyChecksumsFooters(t *testing.T) {
	t.Chdir(t.TempDir())
	errText := openErrText("missing.txt")
	checkCase(t, checkRun{
		body:   "garbage line\nb1946ac92492d2347c6235b4d2611184  a.txt\n" + digestMD5Zero + "  b.txt\nb1946ac92492d2347c6235b4d2611184  missing.txt\n",
		opts:   hashutil.CheckOptions{Warn: true},
		stdout: "a.txt: OK\nb.txt: FAILED\nmissing.txt: FAILED open or read\n",
		stderr: "chk.md5: 1: improperly formatted MD5 checksum line\nmissing.txt: " + errText + "\n" +
			"WARNING: 1 line is improperly formatted\n" +
			"WARNING: 1 listed file could not be read\n" +
			"WARNING: 1 computed checksum did NOT match\n",
	})
}

// TestVerifyChecksumsBadFile covers srd086-hashutil R2.3's error half: a
// checksum file that cannot be opened leaves the reporting to the caller,
// returning a failed pass and the open error rather than printing anything.
func TestVerifyChecksumsBadFile(t *testing.T) {
	var out, errOut bytes.Buffer
	ok, err := hashutil.VerifyChecksums("no-such.chk", md5Config(), hashutil.CheckOptions{}, &out, &errOut)
	if ok || err == nil {
		t.Errorf("VerifyChecksums(missing file) = (%v, %v), want (false, error)", ok, err)
	}
	if out.Len() != 0 || errOut.Len() != 0 {
		t.Errorf("VerifyChecksums(missing file) printed %q / %q, want nothing", out.String(), errOut.String())
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Errorf("VerifyChecksums(missing file) error = %v, want an os.ErrNotExist wrap", err)
	}
}

// digestCase is one DigestFiles expectation: the arguments, the exit code,
// and the exact stdout and stderr outputs the pass prints, with the read
// errors spelled the platform's way at the call site.
type digestCase struct {
	files   []string
	cfg     hashutil.HashConfig
	binary  bool
	tag     bool
	exit    int
	stdout  string
	stderr  string
	stdin   string
	stdinOK bool
}

// digestFiles runs one DigestFiles expectation, swapping standard input when
// the case reads it, and asserts the exit code and printed output.
func digestFiles(t *testing.T, run digestCase) {
	t.Helper()
	if run.stdinOK {
		path := filepath.Join(t.TempDir(), "stdin.txt")
		if err := os.WriteFile(path, []byte(run.stdin), 0o644); err != nil {
			t.Fatal(err)
		}
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = f.Close() }()
		old := os.Stdin
		os.Stdin = f
		defer func() { os.Stdin = old }()
	}
	var out, errOut bytes.Buffer
	if exit := hashutil.DigestFiles(run.files, run.cfg, run.binary, run.tag, &out, &errOut); exit != run.exit {
		t.Errorf("DigestFiles exit code = %d, want %d", exit, run.exit)
	}
	if out.String() != run.stdout {
		t.Errorf("stdout = %q, want %q", out.String(), run.stdout)
	}
	if errOut.String() != run.stderr {
		t.Errorf("stderr = %q, want %q", errOut.String(), run.stderr)
	}
}

// TestDigestFiles covers test-rel00.0's rel00.0-uc005-hashutil over
// srd086-hashutil R3.1 and AC6: every present file prints one GNU-format
// line in argument order and the exit code is 0.
func TestDigestFiles(t *testing.T) {
	t.Chdir(t.TempDir())
	writeFile(t, ".", "a.txt", "hello\n")
	writeFile(t, ".", "b.txt", "abc")
	digestFiles(t, digestCase{
		files:  []string{"a.txt", "b.txt"},
		cfg:    md5Config(),
		exit:   0,
		stdout: digestMD5Hello + "  a.txt\n" + digestMD5Abc + "  b.txt\n",
	})
}

// TestDigestFilesMissing covers srd086-hashutil R3.2: a file that cannot be
// opened prints one error to stderr and the pass continues over the
// remaining files, returning 1 for the run.
func TestDigestFilesMissing(t *testing.T) {
	t.Chdir(t.TempDir())
	writeFile(t, ".", "a.txt", "hello\n")
	writeFile(t, ".", "b.txt", "abc")
	digestFiles(t, digestCase{
		files:  []string{"a.txt", "missing.txt", "b.txt"},
		cfg:    md5Config(),
		exit:   1,
		stdout: digestMD5Hello + "  a.txt\n" + digestMD5Abc + "  b.txt\n",
		stderr: "missing.txt: " + openErrText("missing.txt") + "\n",
	})
}

// TestDigestFilesBinaryAndTag covers srd086-hashutil R3.1's formats: the
// binary flag renders " *" and a true tag renders "ALGORITHM (FILENAME) =
// DIGEST", taking precedence over the binary flag as GNU's --tag and
// --binary read together.
func TestDigestFilesBinaryAndTag(t *testing.T) {
	t.Chdir(t.TempDir())
	writeFile(t, ".", "a.txt", "hello\n")
	t.Run("binary", func(t *testing.T) {
		digestFiles(t, digestCase{
			files:  []string{"a.txt"},
			cfg:    md5Config(),
			binary: true,
			exit:   0,
			stdout: digestMD5Hello + " *a.txt\n",
		})
	})
	t.Run("tag", func(t *testing.T) {
		digestFiles(t, digestCase{
			files:  []string{"a.txt"},
			cfg:    md5Config(),
			tag:    true,
			exit:   0,
			stdout: nameMD5 + " (a.txt) = " + digestMD5Hello + "\n",
		})
	})
	t.Run("tag over binary", func(t *testing.T) {
		digestFiles(t, digestCase{
			files:  []string{"a.txt"},
			cfg:    md5Config(),
			binary: true,
			tag:    true,
			exit:   0,
			stdout: nameMD5 + " (a.txt) = " + digestMD5Hello + "\n",
		})
	})
}

// TestDigestFilesStdin covers srd086-hashutil R3.1's stdin half: no files
// degenerates to "-", a "-" among files digests standard input at its
// position, and the binary flag renders " *-" there.
func TestDigestFilesStdin(t *testing.T) {
	t.Run("no files", func(t *testing.T) {
		digestFiles(t, digestCase{
			cfg:     md5Config(),
			exit:    0,
			stdout:  digestMD5Hello + "  -\n",
			stdin:   "hello\n",
			stdinOK: true,
		})
	})
	t.Run("dash with binary", func(t *testing.T) {
		digestFiles(t, digestCase{
			files:   []string{"-"},
			cfg:     md5Config(),
			binary:  true,
			exit:    0,
			stdout:  digestMD5Hello + " *-\n",
			stdin:   "hello\n",
			stdinOK: true,
		})
	})
	t.Run("dash among files", func(t *testing.T) {
		t.Chdir(t.TempDir())
		writeFile(t, ".", "a.txt", "hello\n")
		digestFiles(t, digestCase{
			files:   []string{"-", "a.txt", "missing.txt"},
			cfg:     md5Config(),
			exit:    1,
			stdout:  digestMD5Hello + "  -\n" + digestMD5Hello + "  a.txt\n",
			stderr:  "missing.txt: " + openErrText("missing.txt") + "\n",
			stdin:   "hello\n",
			stdinOK: true,
		})
	})
}

// TestDigestFilesNoFactory covers srd086-hashutil R1.4's factory guard at
// R3.1's loop: a config without a NewHash factory prints one error per file
// and fails the run. The dash names standard input, the one input that needs
// no open for an error to surface from ComputeDigest alone.
func TestDigestFilesNoFactory(t *testing.T) {
	digestFiles(t, digestCase{
		files:  []string{"-", "-"},
		cfg:    hashutil.HashConfig{Algorithm: nameMD5},
		exit:   1,
		stderr: "-: hashutil: no hash function configured\n-: hashutil: no hash function configured\n",
	})
}
