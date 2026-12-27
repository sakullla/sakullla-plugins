package streaming

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func TestRegistryStreamingValidatesLengthAndDigest(t *testing.T) {
	body := bytes.Repeat([]byte("registry-layer-"), 128*1024)
	digest := fmt.Sprintf("sha256:%x", sha256.Sum256(body))
	var destination bytes.Buffer
	written, err := Copy(&destination, bytes.NewReader(body), CopyOptions{ExpectedLength: int64(len(body)), ExpectedDigest: digest})
	if err != nil {
		t.Fatalf("copy registry layer: %v", err)
	}
	if written != int64(len(body)) || !bytes.Equal(destination.Bytes(), body) {
		t.Fatal("streamed body was duplicated or truncated")
	}
}

func TestRegistryStreamingFailureDoesNotAppendErrorContent(t *testing.T) {
	const prefix = "partial-registry-layer"
	var destination bytes.Buffer
	_, err := Copy(&destination, strings.NewReader(prefix), CopyOptions{ExpectedLength: int64(len(prefix) + 10)})
	if !errors.Is(err, ErrLengthMismatch) {
		t.Fatalf("expected length mismatch, got %v", err)
	}
	if destination.String() != prefix {
		t.Fatalf("failure appended content: %q", destination.String())
	}
}

func TestBulkCopyFlushesFirstAndLastAndBoundsDelay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var calls int
		stream := &flushingWriter{writer: io.Discard, batch: true, flush: func() error { calls++; return nil }}
		if _, err := stream.Write([]byte("first")); err != nil || calls != 1 {
			t.Fatal("first write was delayed")
		}
		_, _ = stream.Write([]byte("next"))
		if calls != 1 {
			t.Fatal("short writes were not coalesced")
		}
		time.Sleep(100 * time.Millisecond)
		_, _ = stream.Write([]byte("slow"))
		if calls != 2 {
			t.Fatal("slow stream was not flushed")
		}
		var size int
		var dst bytes.Buffer
		body := bytes.Repeat([]byte("x"), 2*flushThreshold)
		var offsets []int
		_, err := Copy(&dst, chunkSource{bytes.NewReader(body)}, CopyOptions{ExpectedLength: int64(len(body)), Flush: func() error {
			size = dst.Len()
			offsets = append(offsets, size)
			return nil
		}})
		if err != nil || !bytes.Equal(dst.Bytes(), body) || len(offsets) != 3 || offsets[0] != 32<<10 || offsets[2] != len(body) {
			t.Fatalf("bulk copy flushes=%v err=%v", offsets, err)
		}
	})
}

func TestCopyPropagatesFinalFlushFailure(t *testing.T) {
	stopped := errors.New("client closed")
	body := bytes.Repeat([]byte("a"), flushThreshold)
	var writes int
	_, err := Copy(io.Discard, chunkSource{bytes.NewReader(body)}, CopyOptions{
		ExpectedLength: int64(len(body)), Flush: func() error {
			writes++
			if writes > 1 {
				return stopped
			}
			return nil
		},
	})
	if !errors.Is(err, stopped) {
		t.Fatalf("flush err=%v", err)
	}
}
