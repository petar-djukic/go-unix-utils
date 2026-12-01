// Copyright (c) 2026 Petar Djukic. All rights reserved.
// SPDX-License-Identifier: MIT

// Package hashutil is the shared hash output and verification library for
// go-unix-utils (srd086-hashutil): BSD tag and GNU text/binary digest
// formatting (srd086-hashutil R1), checksum file parsing and --check
// verification with the --warn, --quiet and --status behaviors (srd086-hashutil
// R2), and the digest-of-files loop that reports and keeps going past
// unreadable inputs (srd086-hashutil R3). It gives md5sum, the sha*sum family
// and b2sum one shared, tested implementation of everything they print and
// check, so a utility supplies only its algorithm name, hash factory and
// digest length. The package implements no hash algorithm itself: callers
// provide hash.Hash factories, and the binary marker is returned by the parser
// but never changes how a file is read, as on GNU Unix.
package hashutil

import (
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
)

// HashConfig parameterizes one hash utility: Algorithm is the name the BSD
// tag format prints, as GNU spells it ("MD5", "SHA256", "BLAKE2b"); NewHash
// is the factory for the algorithm's hash function; and DigestLen is the
// expected hex digest length — 32 for MD5, 64 for SHA-256 — with 0 or less
// leaving the length unbound, the way b2sum accepts any even-length BLAKE2b
// digest. A DigestLen above zero also guards ComputeDigest: a computed digest
// that long-mismatches the configured length is a misconfiguration, not a
// digest.
type HashConfig struct {
	Algorithm string           // e.g. "MD5", "SHA256", "BLAKE2b"
	NewHash   func() hash.Hash // factory for the hash function
	DigestLen int              // expected hex digest length (e.g., 32 for MD5, 64 for SHA-256)
}

// errNoHash is ComputeDigest's complaint when HashConfig lacks a NewHash
// factory.
var errNoHash = errors.New("hashutil: no hash function configured")

// FormatGNU renders one checksum file line in GNU text/binary format
// (srd086-hashutil R1.2), the format every GNU checksum utility prints:
// two spaces between digest and filename in text mode, " *" in binary mode.
func FormatGNU(digest, filename string, binary bool) string {
	if binary {
		return digest + " *" + filename
	}
	return digest + "  " + filename
}

// FormatBSDTag renders one checksum file line in BSD tag format
// (srd086-hashutil R1.3), the format GNU's checksum utilities print under
// --tag: "ALGORITHM (FILENAME) = DIGEST", which --check reads back.
func FormatBSDTag(algorithm, filename, digest string) string {
	return algorithm + " (" + filename + ") = " + digest
}

// ComputeDigest reads all bytes from r, computes the configured algorithm's
// digest of them (srd086-hashutil R1.4), and returns the lowercase
// hex-encoded digest. It fails when cfg has no NewHash factory, on a read
// error, and — when a configured DigestLen is above zero — when the digest's
// length disagrees with it.
func ComputeDigest(r io.Reader, cfg HashConfig) (string, error) {
	if cfg.NewHash == nil {
		return "", errNoHash
	}
	h := cfg.NewHash()
	if _, err := io.Copy(h, r); err != nil {
		return "", err
	}
	digest := hex.EncodeToString(h.Sum(nil))
	if cfg.DigestLen > 0 && len(digest) != cfg.DigestLen {
		return "", fmt.Errorf("hashutil: %s digest is %d hex characters, expected %d", cfg.Algorithm, len(digest), cfg.DigestLen)
	}
	return digest, nil
}
