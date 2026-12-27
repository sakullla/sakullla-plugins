package streaming

import (
	"bytes"
	"io"
	"testing"
)

type chunkSource struct{ io.Reader }
type chunkTarget struct{ io.Writer }

func BenchmarkStream(b *testing.B) {
	body := bytes.Repeat([]byte("content."), 128*1024)
	var flushes int64
	b.SetBytes(int64(len(body)))
	b.ReportAllocs()
	for b.Loop() {
		_, err := Copy(chunkTarget{io.Discard}, chunkSource{bytes.NewReader(body)}, CopyOptions{
			ExpectedLength: int64(len(body)), Flush: func() error { flushes++; return nil },
		})
		if err != nil {
			b.Fatal(err)
		}
	}
	b.ReportMetric(float64(flushes)/float64(b.N), "flushes/MiB")
}
