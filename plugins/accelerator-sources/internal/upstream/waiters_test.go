package upstream

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestColdLoadStopsWithLastWaiterAndCannotReplaceNewData(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cache := NewCache[string](nil, 8, 1024)
		defer cache.Close()
		var calls atomic.Int32
		var stopped atomic.Bool
		release := make(chan struct{})
		load := func(ctx context.Context) (Loaded[string], error) {
			calls.Add(1)
			<-ctx.Done()
			stopped.Store(true)
			<-release
			return Loaded[string]{Value: "stale", Size: 5, TTL: time.Minute}, nil
		}
		first, stopFirst := context.WithCancel(t.Context())
		last, stopLast := context.WithCancel(t.Context())
		for _, ctx := range []context.Context{first, last} {
			go func() {
				_, err := cache.GetOrLoad(ctx, "item", load)
				if !errors.Is(err, context.Canceled) {
					t.Errorf("caller = %v", err)
				}
			}()
		}
		synctest.Wait()
		stopFirst()
		synctest.Wait()
		if stopped.Load() || calls.Load() != 1 {
			t.Error("one cancel stopped the shared load")
		}
		stopLast()
		synctest.Wait()
		if !stopped.Load() {
			t.Error("abandoned load is still running")
		}
		if _, err := cache.GetOrLoad(t.Context(), "item", func(context.Context) (Loaded[string], error) {
			return Loaded[string]{Value: "fresh", Size: 5, TTL: time.Minute}, nil
		}); err != nil {
			t.Error(err)
		}
		close(release)
		synctest.Wait()
		if got, ok := cache.Get("item"); !ok || got != "fresh" {
			t.Fatalf("late result overwritten: %q hit=%t", got, ok)
		}
	})
}
