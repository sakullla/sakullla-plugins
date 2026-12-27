// Package streaming owns the response-copy boundary shared by accelerator
// handlers. It deliberately does not buffer response bodies.
package streaming

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

var (
	ErrLengthMismatch = errors.New("stream length mismatch")
	ErrDigestMismatch = errors.New("stream digest mismatch")
	ErrDigestInvalid  = errors.New("stream digest is invalid")
)

// CopyOptions declares integrity information known before a stream starts.
// ExpectedLength may be -1 when the upstream did not advertise a length.
type CopyOptions struct {
	ExpectedLength int64
	ExpectedDigest string
	Flush          func() error
}

const flushThreshold = 256 << 10

// Do not retain a large scratch allocation per response or buffer bodies.
var copyBuffers = sync.Pool{New: func() any { return new([32 << 10]byte) }}

// Copy copies src once, hashing bytes while they are written. It never writes
// an error representation to dst, so a failed binary response cannot have a
// JSON or text error concatenated to it.
func Copy(dst io.Writer, src io.Reader, options CopyOptions) (int64, error) {
	hasher, expected, err := digestHasher(options.ExpectedDigest)
	if err != nil {
		return 0, err
	}
	writer := dst
	if hasher != nil {
		writer = io.MultiWriter(dst, hasher)
	}
	var stream *flushingWriter
	if options.Flush != nil {
		stream = &flushingWriter{writer: writer, flush: options.Flush, batch: options.ExpectedLength >= flushThreshold}
		writer = stream
	}
	var written int64
	if direct, ok := src.(io.WriterTo); ok {
		written, err = direct.WriteTo(writer)
	} else {
		scratch := copyBuffers.Get().(*[32 << 10]byte)
		written, err = io.CopyBuffer(writer, src, scratch[:])
		copyBuffers.Put(scratch)
	}
	if err != nil {
		return written, err
	}
	if stream != nil && stream.pending > 0 {
		if err := stream.flushPending(); err != nil {
			return written, err
		}
	}
	if options.ExpectedLength >= 0 && written != options.ExpectedLength {
		return written, fmt.Errorf("%w: got %d bytes, want %d", ErrLengthMismatch, written, options.ExpectedLength)
	}
	if hasher != nil && !strings.EqualFold(hex.EncodeToString(hasher.Sum(nil)), expected) {
		return written, ErrDigestMismatch
	}
	return written, nil
}

// FlushFunc returns a best-effort response flush operation.
func FlushFunc(writer http.ResponseWriter) func() error {
	return http.NewResponseController(writer).Flush
}

type flushingWriter struct {
	writer  io.Writer
	flush   func() error
	batch   bool
	pending int
	last    time.Time
}

// Flush the first write immediately. Coalesce large, known-length transfers
// while keeping interactive and unknown-length streams responsive.
func (writer *flushingWriter) Write(value []byte) (int, error) {
	written, err := writer.writer.Write(value)
	if err != nil {
		return written, err
	}
	writer.pending += written
	if writer.batch && writer.pending < flushThreshold && !writer.last.IsZero() && time.Since(writer.last) < 75*time.Millisecond {
		return written, nil
	}
	return written, writer.flushPending()
}

func (writer *flushingWriter) flushPending() error {
	if err := writer.flush(); err != nil && !errors.Is(err, http.ErrNotSupported) {
		return err
	}
	if writer.batch {
		writer.last = time.Now()
	}
	writer.pending = 0
	return nil
}

func digestHasher(value string) (hash.Hash, string, error) {
	if value == "" {
		return nil, "", nil
	}
	algorithm, encoded, found := strings.Cut(value, ":")
	if !found || algorithm != "sha256" || len(encoded) != sha256.Size*2 {
		return nil, "", ErrDigestInvalid
	}
	if _, err := hex.DecodeString(encoded); err != nil {
		return nil, "", ErrDigestInvalid
	}
	return sha256.New(), encoded, nil
}
