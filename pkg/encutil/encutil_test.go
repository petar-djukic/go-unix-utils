// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

package encutil_test

import (
	"bytes"
	"encoding/base32"
	"encoding/base64"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/petar-djukic/go-unix-utils/pkg/encutil"
)

// The standard alphabets the test decoders treat as non-garbage: everything
// else in their input is a character the scheme cannot use.
const (
	b64Alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	b32Alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567"
)

// garbageAt is the OffsetError the test decoders return for a character
// outside their scheme's alphabet: it wraps the underlying decode error —
// so the message a strict decode fails with stays the scheme's own — and
// adds the offset naming the character, in the text encutil handed the
// decoder, that encutil's IgnoreGarbage consumes.
type garbageAt struct {
	offset int
	cause  error
}

func (e garbageAt) Error() string { return e.cause.Error() }

// Unwrap exposes the wrapped decode error, so errors.Is and errors.As read
// this error as the scheme failure it carries.
func (e garbageAt) Unwrap() error { return e.cause }

// Offset reports the failing character's position, the OffsetError part of
// the contract.
func (e garbageAt) Offset() int { return e.offset }

// offsetOf reports the input byte a stdlib base64 or base32 CorruptInputError
// points at, so the test decoders can tell a garbage character from the
// structural failures — misplaced padding, a truncated final group — that
// survive IgnoreGarbage.
func offsetOf(err error) (int, bool) {
	switch ci := err.(type) {
	case base64.CorruptInputError:
		return int(ci), true
	case base32.CorruptInputError:
		return int(ci), true
	}
	return 0, false
}

// ignoreAwareDecode wraps a strict stdlib decoder as a DecoderConfig decode
// function: a failing character outside the scheme's alphabet becomes
// garbageAt, the OffsetError encutil's IgnoreGarbage consumes, and every
// other failure — misplaced padding, truncated input, a non-corruption error
// — passes through unchanged. This is the wrapping the cmd/ base32 and
// base64 stories repeat for their schemes.
func ignoreAwareDecode(alphabet string, decode func(string) ([]byte, error)) func(string) ([]byte, error) {
	return func(src string) ([]byte, error) {
		dst, err := decode(src)
		if err == nil {
			return dst, nil
		}
		off, ok := offsetOf(err)
		if !ok || off < 0 || off >= len(src) || src[off] == '=' || strings.ContainsRune(alphabet, rune(src[off])) {
			return dst, err
		}
		return dst, garbageAt{offset: off, cause: err}
	}
}

// base64Decode decodes standard Base64 through ignoreAwareDecode.
var base64Decode = ignoreAwareDecode(b64Alphabet, base64.StdEncoding.DecodeString)

// base32Decode decodes standard Base32 through ignoreAwareDecode.
var base32Decode = ignoreAwareDecode(b32Alphabet, base32.StdEncoding.DecodeString)

// errRead and errWrite are the stream failures the failing reader and writer
// surface through Encode and Decode.
var (
	errRead  = errors.New("read failure")
	errWrite = errors.New("write failure")
)

// failReader is an io.Reader that fails every read.
type failReader struct{}

func (failReader) Read([]byte) (int, error) { return 0, errRead }

// failWriter is an io.Writer that fails every write.
type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, errWrite }

// TestEncodeWrapsAtSeventySix covers srd088-encutil R1.1, R1.2: Encode reads
// all of its reader, encodes it with the configured scheme — standard Base64
// here — and writes the encoded text wrapped at the wrap column, every line
// newline-terminated and none past 76 characters, the default column the
// wrapping utilities pass (AC1).
func TestEncodeWrapsAtSeventySix(t *testing.T) {
	src := bytes.Repeat([]byte("abcdefgh"), 25) // 200 bytes, a 268-character encoding
	encoded := base64.StdEncoding.EncodeToString(src)
	want := encoded[:76] + "\n" + encoded[76:152] + "\n" + encoded[152:228] + "\n" + encoded[228:268] + "\n"
	var out bytes.Buffer
	cfg := encutil.EncoderConfig{Encode: base64.StdEncoding.EncodeToString, WrapCol: 76}
	if err := encutil.Encode(bytes.NewReader(src), &out, cfg); err != nil {
		t.Fatalf("encoding 200 bytes with WrapCol 76: unexpected error %v", err)
	}
	if got := out.String(); got != want {
		t.Errorf("encoding 200 bytes with WrapCol 76 wrote %q, want %q", got, want)
	}
}

// TestEncodeNoWrapSingleLine covers srd088-encutil R1.3: WrapCol 0 disables
// the wrapping, the whole encoding going out as one line followed by a
// newline (AC2).
func TestEncodeNoWrapSingleLine(t *testing.T) {
	src := bytes.Repeat([]byte("abcdefgh"), 25)
	encoded := base64.StdEncoding.EncodeToString(src)
	var out bytes.Buffer
	cfg := encutil.EncoderConfig{Encode: base64.StdEncoding.EncodeToString, WrapCol: 0}
	if err := encutil.Encode(bytes.NewReader(src), &out, cfg); err != nil {
		t.Fatalf("encoding 200 bytes with WrapCol 0: unexpected error %v", err)
	}
	want := encoded + "\n"
	if got := out.String(); got != want {
		t.Errorf("encoding 200 bytes with WrapCol 0 wrote %q, want the single line %q", got, want)
	}
	if strings.Count(out.String(), "\n") != 1 {
		t.Errorf("encoding 200 bytes with WrapCol 0 wrote %d lines, want 1", strings.Count(out.String(), "\n"))
	}
}

// TestEncodeEmptyInput covers srd088-encutil R1.2, R1.3: input that encodes
// to nothing writes nothing at all, wrapped or not, so an encoding of an
// empty stream is an empty output as the reference utilities produce.
func TestEncodeEmptyInput(t *testing.T) {
	for name, cfg := range map[string]encutil.EncoderConfig{
		"wrapped":     {Encode: base64.StdEncoding.EncodeToString, WrapCol: 76},
		"not wrapped": {Encode: base64.StdEncoding.EncodeToString, WrapCol: 0},
	} {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			if err := encutil.Encode(strings.NewReader(""), &out, cfg); err != nil {
				t.Fatalf("encoding nothing: unexpected error %v", err)
			}
			if out.Len() != 0 {
				t.Errorf("encoding nothing wrote %q, want no bytes", out.String())
			}
		})
	}
}

// TestEncodeExactWrapMultiple covers srd088-encutil R1.2: an encoding that
// fills exactly two wrap columns goes out as two full lines, without a
// trailing empty one.
func TestEncodeExactWrapMultiple(t *testing.T) {
	src := append(bytes.Repeat([]byte("abcdefgh"), 14), 'a', 'b') // 114 bytes, a 152-character encoding
	encoded := base64.StdEncoding.EncodeToString(src)
	want := encoded[:76] + "\n" + encoded[76:152] + "\n"
	var out bytes.Buffer
	cfg := encutil.EncoderConfig{Encode: base64.StdEncoding.EncodeToString, WrapCol: 76}
	if err := encutil.Encode(bytes.NewReader(src), &out, cfg); err != nil {
		t.Fatalf("encoding 114 bytes with WrapCol 76: unexpected error %v", err)
	}
	if got := out.String(); got != want {
		t.Errorf("encoding 114 bytes with WrapCol 76 wrote %q, want %q", got, want)
	}
}

// TestEncodeWrapByCharacters covers srd088-encutil R1.2: the wrap column
// counts characters, so a scheme whose encoding emits multi-byte characters
// wraps between them, never through one.
func TestEncodeWrapByCharacters(t *testing.T) {
	tenÉ := strings.Repeat("é", 10)
	cfg := encutil.EncoderConfig{Encode: func([]byte) string { return tenÉ }, WrapCol: 4}
	var out bytes.Buffer
	if err := encutil.Encode(strings.NewReader("ignored"), &out, cfg); err != nil {
		t.Fatalf("encoding ten two-byte characters with WrapCol 4: unexpected error %v", err)
	}
	if got, want := out.String(), "éééé\néééé\néé\n"; got != want {
		t.Errorf("wrapping ten two-byte characters at 4 wrote %q, want %q", got, want)
	}
}

// TestEncodePropagatesErrors covers srd088-encutil R1.2: a failing input
// stream fails Encode, and so does a failing output stream.
func TestEncodePropagatesErrors(t *testing.T) {
	cfg := encutil.EncoderConfig{Encode: base64.StdEncoding.EncodeToString, WrapCol: 76}
	if err := encutil.Encode(failReader{}, &bytes.Buffer{}, cfg); !errors.Is(err, errRead) {
		t.Errorf("encoding from a failing reader: error %v, want %v", err, errRead)
	}
	cfg.Encode = func([]byte) string { return "YWFh" }
	if err := encutil.Encode(strings.NewReader("aaa"), failWriter{}, cfg); !errors.Is(err, errWrite) {
		t.Errorf("encoding into a failing writer: error %v, want %v", err, errWrite)
	}
}

// decodeCase is one decoding expectation: the input text, the IgnoreGarbage
// setting, the decoded bytes, and the error fragment a failure must carry.
type decodeCase struct {
	name   string
	in     string
	f      func(string) ([]byte, error)
	ignore bool
	want   string
	errMsg string
}

// checkDecode runs the cases, naming each subtest after its case.
func checkDecode(t *testing.T, cases []decodeCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := encutil.DecoderConfig{Decode: tc.f, IgnoreGarbage: tc.ignore}
			var out bytes.Buffer
			err := encutil.Decode(strings.NewReader(tc.in), &out, cfg)
			switch {
			case tc.errMsg != "":
				if err == nil {
					t.Fatalf("decoding %q with IgnoreGarbage %t: no error, want one mentioning %q", tc.in, tc.ignore, tc.errMsg)
				}
				if !strings.Contains(err.Error(), tc.errMsg) {
					t.Errorf("decoding %q with IgnoreGarbage %t: error %q, want one mentioning %q", tc.in, tc.ignore, err.Error(), tc.errMsg)
				}
			case err != nil:
				t.Errorf("decoding %q with IgnoreGarbage %t: unexpected error %v", tc.in, tc.ignore, err)
			case out.String() != tc.want:
				t.Errorf("decoding %q with IgnoreGarbage %t wrote %q, want %q", tc.in, tc.ignore, out.String(), tc.want)
			}
		})
	}
}

// TestDecodeStripsWhitespace covers srd088-encutil R2.2: Decode strips the
// whitespace out of its input before the scheme sees it, always — wrapped
// encodings decode as one text.
func TestDecodeStripsWhitespace(t *testing.T) {
	checkDecode(t, []decodeCase{
		{"newlines inside a wrapped encoding", "aGVs\nbG8=\n", base64Decode, false, "hello", ""},
		{"spaces and tabs strip out everywhere", "aGVs\tb G8= \n", base64Decode, false, "hello", ""},
		{"empty input decodes to no output", "", base64Decode, false, "", ""},
	})
}

// TestDecodeFailsWithoutIgnoreGarbage covers srd088-encutil R2.3: an invalid
// character fails the decode with the decode function's error when
// IgnoreGarbage is unset, and nothing is written (AC4).
func TestDecodeFailsWithoutIgnoreGarbage(t *testing.T) {
	checkDecode(t, []decodeCase{
		{"garbage fails the decode", "aG!VsbG8=", base64Decode, false, "", "illegal base64 data"},
		{"misplaced padding fails the decode", "aG=VsbG8=", base64Decode, false, "", "illegal base64 data"},
		{"truncated input fails the decode", "aGVsbG8", base64Decode, false, "", "illegal base64 data"},
	})
}

// TestDecodeIgnoreGarbage covers srd088-encutil R2.1, R2.2: with
// IgnoreGarbage set, the non-alphabet characters the decode function names
// drop out of the text and the decode succeeds — however many of them there
// are, wherever they sit (AC3).
func TestDecodeIgnoreGarbage(t *testing.T) {
	checkDecode(t, []decodeCase{
		{"garbage scattered through the text", "aG!V@s#bG8=", base64Decode, true, "hello", ""},
		{"garbage after the padding", "aGVsbG8=!&*", base64Decode, true, "hello", ""},
		{"nothing but garbage decodes to nothing", "!@#", base64Decode, true, "", ""},
	})
}

// TestDecodeStructuralFailuresSurviveIgnoreGarbage covers the
// srd088-encutil R2.2 contract behind OffsetError: only non-alphabet
// characters are garbage. Misplaced padding is padding, a truncated final
// group is structure, and both fail the decode even with IgnoreGarbage set,
// as the reference utilities' ignore-garbage mode does.
func TestDecodeStructuralFailuresSurviveIgnoreGarbage(t *testing.T) {
	checkDecode(t, []decodeCase{
		{"misplaced padding stays a failure", "aG=VsbG8=", base64Decode, true, "", "illegal base64 data"},
		{"truncated input stays a failure", "aGVsbG8", base64Decode, true, "", "illegal base64 data"},
	})
}

// TestDecodeOtherScheme covers srd088-encutil R2.2: the pipeline works for
// any scheme a decode function supplies — standard Base32 here, with its own
// alphabet and its own garbage.
func TestDecodeOtherScheme(t *testing.T) {
	checkDecode(t, []decodeCase{
		{"base32 garbage stripped with IgnoreGarbage", "N!BSWY3DP", base32Decode, true, "hello", ""},
		{"base32 garbage fails without IgnoreGarbage", "N!BSWY3DP", base32Decode, false, "", "illegal base32 data"},
	})
}

// TestDecodePropagatesErrors covers srd088-encutil R2.2: a failing input
// stream fails Decode, and so does a failing output stream.
func TestDecodePropagatesErrors(t *testing.T) {
	cfg := encutil.DecoderConfig{Decode: base64Decode}
	if err := encutil.Decode(failReader{}, &bytes.Buffer{}, cfg); !errors.Is(err, errRead) {
		t.Errorf("decoding from a failing reader: error %v, want %v", err, errRead)
	}
	if err := encutil.Decode(strings.NewReader("aGVs\nbG8=\n"), failWriter{}, cfg); !errors.Is(err, errWrite) {
		t.Errorf("decoding into a failing writer: error %v, want %v", err, errWrite)
	}
}

// TestOpenInputStdin covers srd088-encutil R3.1: OpenInput hands standard
// input back for "-" (AC5) and for an empty name, the two spellings of a
// missing file operand.
func TestOpenInputStdin(t *testing.T) {
	for _, name := range []string{"-", ""} {
		got, err := encutil.OpenInput(name)
		if err != nil {
			t.Fatalf("OpenInput(%q): unexpected error %v", name, err)
		}
		if got != os.Stdin {
			t.Errorf("OpenInput(%q) = %v, want os.Stdin", name, got)
		}
	}
}

// TestOpenInputFile covers srd088-encutil R3.1: OpenInput opens a named file
// for reading and hands its contents through.
func TestOpenInputFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "input")
	want := "encoded text to feed a pipeline\n"
	if err := os.WriteFile(path, []byte(want), 0o644); err != nil {
		t.Fatalf("writing the input file: %v", err)
	}
	in, err := encutil.OpenInput(path)
	if err != nil {
		t.Fatalf("OpenInput(%q): unexpected error %v", path, err)
	}
	defer func() { _ = in.Close() }()
	got, err := io.ReadAll(in)
	if err != nil {
		t.Fatalf("reading %q: %v", path, err)
	}
	if string(got) != want {
		t.Errorf("reading %q gave %q, want %q", path, got, want)
	}
}

// TestOpenInputMissingFile covers srd088-encutil R3.2: OpenInput returns the
// open error for a file it cannot open, the error the caller prints to
// standard error before exiting 1.
func TestOpenInputMissingFile(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "absent")
	_, err := encutil.OpenInput(missing)
	if err == nil {
		t.Fatalf("OpenInput(%q): no error, want the open failure the caller exits 1 on", missing)
	}
	if !strings.Contains(err.Error(), missing) {
		t.Errorf("OpenInput(%q): error %q, want one naming the path", missing, err.Error())
	}
}
