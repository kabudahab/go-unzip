// maybe-unzip.go
//
// Reads from stdin. If the input is compressed (gzip, zlib, bzip2) it
// decompresses to stdout. If not compressed, it writes stdin through to stdout.

package main

import (
	"bufio"
	"compress/gzip"
	"compress/zlib"
	"errors"
	"fmt"
	"io"
	"os"

	// bzip2 reader is in the stdlib package
	"compress/bzip2"
)

func main() {
	if err := run(os.Stdin, os.Stdout); err != nil {
		// Print error to stderr and exit non-zero
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(r io.Reader, w io.Writer) error {
	br := bufio.NewReader(r)

	// Peek up to 6 bytes (enough for gzip/zlib/bzip2/xz magic)
	peekSize := 6
	hdr, err := br.Peek(peekSize)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, bufio.ErrBufferFull) {
		return fmt.Errorf("peek: %w", err)
	}

	// Detect format by magic bytes / signatures
	switch {
	case isGzip(hdr):
		gr, err := gzip.NewReader(br)
		if err != nil {
			return fmt.Errorf("gzip.NewReader: %w", err)
		}
		defer gr.Close()
		_, err = io.Copy(w, gr)
		if err != nil {
			return fmt.Errorf("copy gzip -> stdout: %w", err)
		}
		return nil

	case isZlib(hdr):
		zr, err := zlib.NewReader(br)
		if err != nil {
			return fmt.Errorf("zlib.NewReader: %w", err)
		}
		defer zr.Close()
		_, err = io.Copy(w, zr)
		if err != nil {
			return fmt.Errorf("copy zlib -> stdout: %w", err)
		}
		return nil

	case isBzip2(hdr):
		// bzip2 reader doesn't need Close()
		bz := bzip2.NewReader(br)
		_, err = io.Copy(w, bz)
		if err != nil {
			return fmt.Errorf("copy bzip2 -> stdout: %w", err)
		}
		return nil

	default:
		// Not a supported compressed type; pass-through
		_, err = io.Copy(w, br)
		if err != nil {
			return fmt.Errorf("passthrough copy: %w", err)
		}
		return nil
	}
}

// isGzip returns true when header starts with gzip magic 0x1f 0x8b
func isGzip(hdr []byte) bool {
	if len(hdr) < 2 {
		return false
	}
	return hdr[0] == 0x1f && hdr[1] == 0x8b
}

// isZlib does a basic check for common zlib header bytes.
// zlib header can vary; typical first byte is 0x78 and second byte
// indicates compression level/flags; we do a conservative check.
func isZlib(hdr []byte) bool {
	if len(hdr) < 2 {
		return false
	}
	// Common zlib headers: 0x78 0x01, 0x78 0x5E, 0x78 0x9C, 0x78 0xDA
	if hdr[0] != 0x78 {
		return false
	}
	switch hdr[1] {
	case 0x01, 0x5e, 0x9c, 0xda:
		return true
	default:
		// Could be zlib but uncommon; be conservative and only match these
		return false
	}
}

// isBzip2 checks for "BZh" magic
func isBzip2(hdr []byte) bool {
	if len(hdr) < 3 {
		return false
	}
	return string(hdr[:3]) == "BZh"
}

// If you want to extend to more formats (xz, lz4, lzma, etc.) you can
// add detection here and use third-party libraries to handle decompression.
// Example xz magic: 0xFD 0x37 0x7A 0x58 0x5A 0x00  (but xz isn't in stdlib)
