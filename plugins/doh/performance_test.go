package doh

import (
	"context"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func BenchmarkMemoryCacheFull(b *testing.B) {
	for _, size := range []int{256, 4096} {
		b.Run(strconv.Itoa(size), func(b *testing.B) {
			cache := NewMemoryCache(size, 4<<20)
			keys := make([]string, size+1)
			entry := CacheEntry{Response: make([]byte, 256), ExpiresAt: 60}
			for n := range keys {
				keys[n] = "example.com/" + strconv.Itoa(n)
				if n < size {
					_ = cache.Put(b.Context(), keys[n], entry)
				}
			}
			n := size
			b.ReportAllocs()
			for b.Loop() {
				if err := cache.Put(b.Context(), keys[n], entry); err != nil {
					b.Fatal(err)
				}
				n = (n + 1) % len(keys)
			}
		})
	}
}

func BenchmarkDoHCacheHit(b *testing.B) {
	service, err := NewService(ConfigurationFromPlugin(PluginConfig{}), RuntimeAdapters{
		Resolver: ResolverFunc(func(_ context.Context, req ResolveRequest) ([]byte, error) {
			return homepagePositiveResponse(req.DNSMessage), nil
		}),
	})
	if err != nil {
		b.Fatal(err)
	}
	defer service.Close(context.Background())
	request := HTTPRequest{Method: "POST", ContentType: dnsMediaType, Accept: dnsMediaType, Body: homepageDNSQuery(19, "cache.example", 1)}
	if _, err := service.Serve(b.Context(), request); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		resp, err := service.Serve(b.Context(), request)
		if err != nil || !resp.CacheHit {
			b.Fatalf("hit=%v err=%v", resp.CacheHit, err)
		}
	}
}

// Each batch is cold. All callers want the same answer but own a different DNS ID.
func BenchmarkDoHSlowBurst(b *testing.B) {
	const requests = 16
	var calls atomic.Int64
	svc, err := NewService(Configuration{MaxConcurrency: requests * 2, Upstreams: []Upstream{{ID: "slow", Endpoint: "https://slow.example/dns-query", Enabled: true}}}, RuntimeAdapters{
		Clock: MonotonicClockFunc(func(context.Context) (uint64, error) { return 1, nil }),
		Resolver: ResolverFunc(func(_ context.Context, req ResolveRequest) ([]byte, error) {
			calls.Add(1)
			time.Sleep(10 * time.Millisecond)
			return homepagePositiveResponse(req.DNSMessage), nil
		}),
	})
	if err != nil {
		b.Fatal(err)
	}
	defer svc.Close(context.Background())
	inputs := make([]HTTPRequest, requests)
	for i := range inputs {
		inputs[i] = HTTPRequest{Method: "POST", ContentType: dnsMediaType, Accept: dnsMediaType, Body: homepageDNSQuery(uint16(i), "slow.example", 1)}
	}
	b.ReportAllocs()
	for b.Loop() {
		if err := svc.runtime.Cache.Reset(b.Context(), ""); err != nil {
			b.Fatal(err)
		}
		var wg sync.WaitGroup
		for i := range inputs {
			wg.Go(func() {
				if _, err := svc.Serve(b.Context(), inputs[i]); err != nil {
					b.Error(err)
				}
			})
		}
		wg.Wait()
	}
	b.ReportMetric(float64(calls.Load())/float64(b.N), "upstreams/batch")
}
