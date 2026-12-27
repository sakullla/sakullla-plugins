package dockerapp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestSlowNodeRefreshOrder(t *testing.T) {
	t.Run("forced reads share work and late ordinary responses cannot replace them", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			cache := newSWRCache[int](time.Minute, time.Second, 25*time.Second, nil, nil)
			var calls atomic.Int32
			fetch := func(context.Context) (int, error) {
				n := int(calls.Add(1))
				if n == 1 {
					time.Sleep(19 * time.Second)
				} else {
					time.Sleep(12 * time.Second)
				}
				return n, nil
			}
			var wg sync.WaitGroup
			wg.Go(func() { _, _ = cache.Get(t.Context(), "wan", false, fetch) })
			synctest.Wait()
			for range 16 {
				wg.Go(func() {
					got, err := cache.Get(t.Context(), "wan", true, fetch)
					if err != nil || got.Value < 2 {
						t.Errorf("refresh=%+v err=%v", got, err)
					}
				})
			}
			wg.Wait()
			got, err := cache.Get(t.Context(), "wan", false, fetch)
			if calls.Load() != 2 || err != nil || got.Value != 2 || !got.FromCache {
				t.Fatalf("latest snapshot=%+v calls=%d err=%v", got, calls.Load(), err)
			}
		})
	})
	t.Run("command invalidation starts a new read and retained bytes are immutable", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			c := &Controller{}
			cache := new(agentCommandCacheEntry)
			var calls atomic.Int32
			run := func(context.Context) ([]byte, error) {
				n := calls.Add(1)
				if n == 1 {
					time.Sleep(18 * time.Second)
				}
				return []byte{byte(n)}, nil
			}
			var wg sync.WaitGroup
			wg.Go(func() { _, _ = c.runCachedAgentCommand(t.Context(), cache, time.Minute, run) })
			synctest.Wait()
			invalidateAgentCommandCache(cache)
			got, err := c.runCachedAgentCommand(t.Context(), cache, time.Minute, run)
			if err != nil || !slices.Equal(got, []byte{2}) {
				t.Errorf("joined invalid command: output=%v err=%v", got, err)
			} else {
				got[0] = 42
			}
			wg.Wait()
			got, err = c.runCachedAgentCommand(t.Context(), cache, time.Minute, run)
			if err != nil || !slices.Equal(got, []byte{2}) || calls.Load() != 2 {
				t.Errorf("retained output=%v calls=%d err=%v", got, calls.Load(), err)
			}
		})
	})
	t.Run("engine probe invalidation isolates the next read", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			var calls atomic.Int32
			c := &Controller{engineCacheTTL: time.Minute, uiEngineSource: AgentEngineSourceFunc(func(context.Context, string) (AgentEngineReport, error) {
				n := calls.Add(1)
				if n == 1 {
					time.Sleep(18 * time.Second)
				} else {
					time.Sleep(12 * time.Second)
				}
				return AgentEngineReport{Online: true, Installed: true, Version: fmt.Sprint(n)}, nil
			})}
			var wg sync.WaitGroup
			wg.Go(func() { _, _ = c.observeAgentWithOptions(t.Context(), "wan", false) })
			synctest.Wait()
			c.invalidateEngineCache("wan")
			for range 16 {
				wg.Go(func() { _, _ = c.observeAgentWithOptions(t.Context(), "wan", true) })
			}
			wg.Wait()
			got, err := c.observeAgentWithOptions(t.Context(), "wan", false)
			if calls.Load() != 2 || err != nil || got.Version != "2" {
				t.Fatalf("engine version=%q calls=%d err=%v", got.Version, calls.Load(), err)
			}
		})
	})
	t.Run("one departed caller does not cancel a peer and the last one frees the worker", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			cache := newSWRCache[int](time.Minute, time.Second, 25*time.Second, nil, nil)
			var calls, stopped atomic.Int32
			fetch := func(ctx context.Context) (int, error) {
				calls.Add(1)
				<-ctx.Done()
				stopped.Add(1)
				return 0, ctx.Err()
			}
			a, cancelA := context.WithCancel(t.Context())
			defer cancelA()
			b, cancelB := context.WithCancel(t.Context())
			defer cancelB()
			for _, ctx := range []context.Context{a, b} {
				go func() { _, _ = cache.Get(ctx, "wan", false, fetch) }()
			}
			synctest.Wait()
			cancelA()
			synctest.Wait()
			if stopped.Load() != 0 || calls.Load() != 1 {
				t.Errorf("peer lost work: calls=%d stopped=%d", calls.Load(), stopped.Load())
			}
			cancelB()
			synctest.Wait()
			if stopped.Load() != 1 {
				t.Error("orphaned worker still polling")
			}
			fresh, err := cache.Get(t.Context(), "wan", false, func(context.Context) (int, error) { return 2, nil })
			if err != nil || fresh.Value != 2 {
				t.Errorf("orphaned probe blocked replacement: %+v %v", fresh, err)
			}
		})
	})
	t.Run("incompatible inventories never share a stats response", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			c := &Controller{}
			var calls atomic.Int32
			observer := NodeStatsObserverFunc(func(ctx context.Context, node string, apps []App) (NodeStatsSnapshot, error) {
				calls.Add(1)
				time.Sleep(15 * time.Second)
				app := apps[0]
				return NodeStatsSnapshot{Supported: true, Available: true, Apps: map[string]AppStatsSnapshot{app.ID: {AppID: app.ID}}}, nil
			})
			var wg sync.WaitGroup
			for _, id := range []string{"east", "west"} {
				wg.Go(func() {
					snap, err := c.ObserveNodeStatsCached(t.Context(), observer, "wan", []App{{AgentID: "wan", ID: id}}, false)
					if err != nil || len(snap.Apps) != 1 || snap.Apps[id].AppID != id {
						t.Errorf("%s received wrong inventory: %+v %v", id, snap, err)
					}
				})
				synctest.Wait()
			}
			wg.Wait()
			if calls.Load() != 2 {
				t.Errorf("stats calls=%d", calls.Load())
			}
		})
	})
}

func TestSlowNodePermanentErrorsAndCancellation(t *testing.T) {
	for _, err := range []error{ErrInvalidCompose, ErrBoundExceeded, ErrTypedHandlesUnavailable, errors.New("permission denied"), errors.New("unauthorized"), errors.New("forbidden"), context.Canceled} {
		if shouldRetryReadError(t.Context(), err, time.Second) {
			t.Errorf("would retry %v", err)
		}
	}
	denied := safeFailure(ErrTypedHandlesUnavailable, errors.New("permission denied: private detail"))
	if shouldRetryReadError(t.Context(), denied, time.Second) || denied.Error() != ErrTypedHandlesUnavailable.Error() {
		t.Errorf("permission classification or redaction lost: %v", denied)
	}
	lost := safeFailure(ErrTypedHandlesUnavailable, errors.New("transient packet loss"))
	if !shouldRetryReadError(t.Context(), lost, time.Second) {
		t.Error("transient errors should be eligible for a bounded retry")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var calls atomic.Int32
	ids := []string{"node-a", "node-b", "node-c", "node-d"}
	got := fanOutByAgent(ctx, ids, 1, time.Second, func(context.Context, string) (string, error) { calls.Add(1); return "", nil })
	if len(got) != len(ids) || calls.Load() != 0 {
		t.Errorf("canceled: %v calls=%d", got, calls.Load())
	}
	for _, id := range ids {
		if !errors.Is(got[id].Err, context.Canceled) {
			t.Errorf("missing cancellation for %s", id)
		}
	}
}

type slowBatchObserver struct {
	AppRuntimeObserverFunc
	BatchAppRuntimeObserverFunc
}

func TestSlowNodeRuntimeReplacesObsoleteBatch(t *testing.T) {
	for _, mode := range []string{"invalidate", "refresh", "stop"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var calls atomic.Int32
				obs := slowBatchObserver{BatchAppRuntimeObserverFunc: func(ctx context.Context, id string, apps []App) (map[string]AppRuntimeObservation, error) {
					n := calls.Add(1)
					if n == 1 {
						time.Sleep(20 * time.Second)
					} else {
						time.Sleep(12 * time.Second)
					}
					return map[string]AppRuntimeObservation{"demo": {Services: []ServiceRuntimeStatus{{Service: fmt.Sprint(n)}}}}, nil
				}}
				c := &Controller{uiRuntimeObserver: obs}
				apps := []App{{AgentID: "wan", ID: "demo"}}
				var group sync.WaitGroup
				group.Go(func() { c.observeAppsRuntime(t.Context(), apps, false) })
				synctest.Wait()
				switch mode {
				case "stop":
					if err := c.stop(t.Context(), nil); err != nil {
						t.Fatal(err)
					}
				case "invalidate":
					c.invalidateRuntimeCache("demo")
				}
				for range 16 {
					group.Go(func() { c.observeAppsRuntime(t.Context(), apps, mode == "refresh") })
				}
				group.Wait()
				got := c.runtimeCache["demo"]
				if calls.Load() != 2 || len(got.Observation.Services) != 1 || got.Observation.Services[0].Service != "2" {
					t.Fatalf("last runtime=%+v calls=%d", got, calls.Load())
				}
			})
		})
	}
}

func TestSlowNodeCacheBoundsAndInvalidation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cache := newSWRCache[int](time.Minute, time.Second, 25*time.Second, nil, nil)
		cache.maxEntries = 4
		for i := range 64 {
			key := fmt.Sprintf("node-%d", i)
			_, _ = cache.Get(t.Context(), key, false, func(context.Context) (int, error) {
				if i%3 == 0 {
					return 0, ErrAgentOffline
				}
				return i, nil
			})
			time.Sleep(time.Millisecond)
		}
		if len(cache.entries) != 4 || cache.entries["node-62"].value != 62 {
			t.Fatalf("cache retention=%d", len(cache.entries))
		}
		for _, id := range []string{"node-62", ""} {
			var reads atomic.Int32
			read := func(context.Context) (int, error) {
				if reads.Add(1) == 1 {
					time.Sleep(15 * time.Second)
					return 1, nil
				}
				return 2, nil
			}
			cache.Invalidate("node-62")
			go func() { _, _ = cache.Get(t.Context(), "node-62", false, read) }()
			synctest.Wait()
			cache.Invalidate(id)
			got, err := cache.Get(t.Context(), "node-62", false, read)
			if err != nil || got.Value != 2 {
				t.Fatalf("reused a detached read: %+v %v", got, err)
			}
			time.Sleep(16 * time.Second)
			if cache.entries["node-62"].value != 2 {
				t.Fatal("old read revived an invalid entry")
			}
		}
		cache.Reset()
		if len(cache.entries) != 0 || len(cache.inFlight) != 0 {
			t.Error("reset retained node state")
		}
	})
}

func TestSlowNodePartialBatches(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var seen sync.Map
		var calls atomic.Int32
		obs := slowBatchObserver{BatchAppRuntimeObserverFunc: func(ctx context.Context, id string, apps []App) (map[string]AppRuntimeObservation, error) {
			n := calls.Add(1)
			out := make(map[string]AppRuntimeObservation)
			for _, app := range apps {
				if _, dup := seen.LoadOrStore(app.ID, n); dup {
					t.Errorf("duplicate probe %s", app.ID)
				}
				out[app.ID] = AppRuntimeObservation{Services: []ServiceRuntimeStatus{{Service: app.ID}}}
			}
			time.Sleep(time.Duration(n) * 8 * time.Second)
			return out, nil
		}}
		c := &Controller{uiRuntimeObserver: obs}
		apps := []App{{AgentID: "wan", ID: "first"}, {AgentID: "wan", ID: "second"}, {AgentID: "wan", ID: "third"}}
		c.observeAppsRuntimeCachedOrSchedule(apps[:2])
		synctest.Wait()
		for range 16 {
			c.observeAppsRuntimeCachedOrSchedule(apps[:2])
		}
		read := c.observeAppsRuntime(t.Context(), apps[1:], false)
		if len(read) != 2 || !read["second"].OK || !read["third"].OK || calls.Load() != 2 {
			t.Fatalf("partial results=%v probes=%d", read, calls.Load())
		}
		read["second"].Observation.Services[0].Service = "changed"
		got := c.observeSingleAppRuntime(t.Context(), apps[1], false)
		if !got.OK || got.Observation.Services[0].Service != "second" {
			t.Fatalf("shared data modified: %v", got)
		}
	})
}

func BenchmarkSlowNodeRead(b *testing.B) {
	apps := make([]App, MaxApps)
	stats := NodeStatsSnapshot{Supported: true, Available: true, Apps: make(map[string]AppStatsSnapshot, MaxApps)}
	items := make([]composeRuntimeBatchItem, MaxApps)
	containers := make([]dockerPSContainer, 0, MaxApps*4)
	for i := range apps {
		id := fmt.Sprintf("app-%03d", i)
		apps[i] = App{AgentID: "wan", ID: id, Generation: "test", Compose: "services:\n  web:\n    image: nginx:latest\n  db:\n    image: postgres:16\n"}
		stats.Apps[id] = AppStatsSnapshot{AppID: id, Services: []ContainerResourceStat{{Service: "web"}, {Service: "db"}}}
		items[i] = composeRuntimeBatchItem{AppID: id, Services: []string{"web", "db"}}
		for j := range 4 {
			containers = append(containers, dockerPSContainer{
				ID: fmt.Sprintf("%012xabcdef", 4*i+j), Names: fmt.Sprintf("%s-web-%d", id, j),
				Labels: "com.docker.compose.project=" + id + ",com.docker.compose.service=web,com.docker.compose.project.working_dir=/work/" + id + "," + AppLabel + "=" + id,
			})
		}
	}
	b.Run("cached_stats_128", func(b *testing.B) {
		c := &Controller{}
		obs := NodeStatsObserverFunc(func(context.Context, string, []App) (NodeStatsSnapshot, error) { return stats, nil })
		_, _ = c.ObserveNodeStatsCached(b.Context(), obs, "wan", apps, false)
		b.ReportAllocs()
		for b.Loop() {
			snap, err := c.ObserveNodeStatsCached(b.Context(), obs, "wan", apps, false)
			if err != nil || len(snap.Apps) != len(apps) {
				b.Fatal(err)
			}
		}
	})
	b.Run("map_containers_512", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if got := mapDockerPSContainersToManagedApps("/work", items, containers); len(got) < len(containers) {
				b.Fatal(len(got))
			}
		}
	})
	b.Run("docker_ps_hot_512_rows", func(b *testing.B) {
		var rows strings.Builder
		encoder := json.NewEncoder(&rows)
		for _, c := range containers {
			if err := encoder.Encode(c); err != nil {
				b.Fatal(err)
			}
		}
		raw := []byte(rows.String())
		ctrl, err := NewController(ControllerConfig{CommandRunner: CommandRunnerFunc(func(context.Context, string, string, ...string) ([]byte, error) { return raw, nil }), AgentDockerPSCacheTTL: time.Minute})
		if err != nil {
			b.Fatal(err)
		}
		if _, _, err = ctrl.listAgentDockerPSContainers(b.Context()); err != nil {
			b.Fatal(err)
		}
		b.ReportAllocs()
		for b.Loop() {
			result, _, err := ctrl.listAgentDockerPSContainers(b.Context())
			if err != nil || len(result) != len(containers) {
				b.Fatal(err)
			}
		}
	})
	b.Run("docker_ps_cold_512KiB", func(b *testing.B) {
		c := &Controller{}
		cache := new(agentCommandCacheEntry)
		snapshot := make([]byte, 512<<10)
		run := func(context.Context) ([]byte, error) { return snapshot, nil }
		b.ReportAllocs()
		for b.Loop() {
			invalidateAgentCommandCache(cache)
			if output, err := c.runCachedAgentCommand(b.Context(), cache, time.Minute, run); err != nil || len(output) != len(snapshot) {
				b.Fatal(err)
			}
		}
	})
}
