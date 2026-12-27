package doh

import (
	"context"
	"encoding/binary"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func slowRequest(id uint16, forwarded string) HTTPRequest {
	return HTTPRequest{Method: "POST", ContentType: dnsMediaType, Accept: dnsMediaType,
		Body: homepageDNSQuery(id, "slow.example", 1), Forwarded: forwarded}
}

func TestSlowMissSharesOneLookupAndKeepsCallerIDs(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var calls atomic.Int32
		config := ConfigurationFromPlugin(PluginConfig{})
		config.RequestTimeoutMS, config.UpstreamTimeoutMS = 10000, 9000
		service, err := NewService(config, RuntimeAdapters{Resolver: ResolverFunc(func(ctx context.Context, req ResolveRequest) ([]byte, error) {
			calls.Add(1)
			select {
			case <-time.After(7 * time.Second):
				return homepagePositiveResponse(req.DNSMessage), nil
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		})})
		if err != nil {
			t.Fatal(err)
		}
		defer service.Close(context.Background())
		first, cancel := context.WithCancel(t.Context())
		defer cancel()
		failed := make(chan error, 1)
		go func() { _, err := service.Serve(first, slowRequest(1, "for=203.0.113.10")); failed <- err }()
		synctest.Wait()
		results := make(chan HTTPResponse, 4)
		for id := uint16(2); id <= 5; id++ {
			go func() {
				request := slowRequest(id, "for=203.0.113.120")
				if id == 4 {
					request.Forwarded = "for=203.0.114.120"
				}
				if id == 5 {
					request.Body[3] |= 0x10
				} // CD flag
				response, err := service.Serve(t.Context(), request)
				if err != nil {
					t.Errorf("caller %d: %v", id, err)
				}
				results <- response
			}()
		}
		synctest.Wait()
		if calls.Load() != 3 {
			t.Errorf("got %d calls; expected one per subnet and flag set", calls.Load())
		}
		cancel()
		if err := <-failed; !errors.Is(err, context.Canceled) {
			t.Errorf("first caller = %v", err)
		}
		got := map[uint16][]byte{}
		for range 4 {
			resp := <-results
			if len(resp.Body) < 2 || resp.CacheHit {
				t.Fatalf("miss = %#v", resp)
			}
			got[binary.BigEndian.Uint16(resp.Body)] = resp.Body
		}
		for id := uint16(2); id <= 5; id++ {
			if len(got[id]) == 0 {
				t.Fatalf("lost caller ID %d", id)
			}
		}
		got[2][len(got[2])-1] = 42
		cached, err := service.Serve(t.Context(), slowRequest(6, "for=203.0.113.20"))
		if err != nil || !cached.CacheHit || binary.BigEndian.Uint16(cached.Body) != 6 || cached.Body[len(cached.Body)-1] != 1 || got[3][len(got[3])-1] != 1 {
			t.Fatalf("shared response leaked bytes: %#v, %v", cached, err)
		}
		synctest.Wait()
		if len(service.flights) != 0 || len(service.semaphore) != 0 || calls.Load() != 3 {
			t.Fatalf("calls=%d pending=%d slots=%d", calls.Load(), len(service.flights), len(service.semaphore))
		}
	})
}

func TestLastWaiterCancelsWorkAndNextLookupRecovers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var calls atomic.Int32
		var stopped atomic.Bool
		service, err := NewService(ConfigurationFromPlugin(PluginConfig{}), RuntimeAdapters{Resolver: ResolverFunc(func(ctx context.Context, req ResolveRequest) ([]byte, error) {
			if calls.Add(1) == 1 {
				<-ctx.Done()
				stopped.Store(true)
				return nil, ctx.Err()
			}
			return homepagePositiveResponse(req.DNSMessage), nil
		})})
		if err != nil {
			t.Fatal(err)
		}
		defer service.Close(context.Background())
		ctx, cancel := context.WithCancel(t.Context())
		for id := range 2 {
			go func() {
				if _, err := service.Serve(ctx, slowRequest(uint16(id), "")); !errors.Is(err, context.Canceled) {
					t.Errorf("err=%v", err)
				}
			}()
		}
		synctest.Wait()
		cancel()
		synctest.Wait()
		if !stopped.Load() || len(service.flights) != 0 || len(service.semaphore) != 0 || service.Statuses()[0].Failures != 0 {
			t.Fatalf("cancellation: stopped=%v pending=%d slots=%d status=%v", stopped.Load(), len(service.flights), len(service.semaphore), service.Statuses())
		}
		if _, err := service.Serve(t.Context(), slowRequest(42, "")); err != nil || calls.Load() != 2 {
			t.Fatalf("recovery calls=%d error=%v", calls.Load(), err)
		}
	})
}

func TestParallelLoserDoesNotCountAsFailedUpstream(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		config := Configuration{UpstreamMode: UpstreamModeParallel, Upstreams: []Upstream{
			{ID: "slow", Endpoint: "https://slow.example/dns-query", Enabled: true},
			{ID: "fast", Endpoint: "https://fast.example/dns-query", Enabled: true},
		}}
		service, err := NewService(config, RuntimeAdapters{Resolver: ResolverFunc(func(ctx context.Context, req ResolveRequest) ([]byte, error) {
			if req.Endpoint == config.Upstreams[0].Endpoint {
				<-ctx.Done()
				return nil, ctx.Err()
			}
			time.Sleep(30 * time.Millisecond)
			return homepagePositiveResponse(req.DNSMessage), nil
		})})
		if err != nil {
			t.Fatal(err)
		}
		defer service.Close(context.Background())
		if _, err := service.Serve(t.Context(), slowRequest(1, "")); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		for _, status := range service.Statuses() {
			if status.Failures != 0 {
				t.Errorf("unexpected failure: %#v", status)
			}
		}
		if len(service.semaphore) != 0 {
			t.Fatal("slot leaked after cancellation")
		}
	})
}

func TestMemoryCacheBudgetFIFOAndCopyIsolation(t *testing.T) {
	cache := NewMemoryCache(3, 9)
	store := func(key string, body string, expires uint64) {
		data := []byte(body)
		if err := cache.Put(t.Context(), key, CacheEntry{Response: data, ExpiresAt: expires}); err != nil {
			t.Fatal(err)
		}
		data[0] = '!'
	}
	check := func(key, want string) {
		t.Helper()
		entry, hit, err := cache.Get(t.Context(), key, 5)
		if err != nil || hit != (want != "") || string(entry.Response) != want {
			t.Fatalf("%q got %q hit=%v err=%v", key, entry.Response, hit, err)
		}
		if hit {
			entry.Response[0] = '!'
		}
	}
	store("a", "aa", 10)
	store("b", "bb", 5)
	store("c", "cc", 10)
	check("a", "aa")
	check("a", "aa")
	check("b", "")
	store("d", "dd", 10)
	store("c", "zz", 10)
	store("e", "ee", 10)
	check("a", "")
	check("c", "zz")
	if err := cache.Put(t.Context(), "e", CacheEntry{Response: []byte("123456789")}); !errors.Is(err, ErrCacheUnavailable) {
		t.Fatalf("oversize=%v", err)
	}
	check("e", "ee")
	store("f", "12345678", 10)
	if n, size := cache.Stats(); n != 1 || size != 9 {
		t.Fatalf("entries=%d size=%d", n, size)
	}
	check("f", "12345678")
	if err := cache.Reset(t.Context(), ""); err != nil {
		t.Fatal(err)
	}
	if n, size := cache.Stats(); n != 0 || size != 0 || cache.newest != nil || cache.oldest != nil {
		t.Fatal("reset retained records")
	}
}
