package dockerapp

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"hash/maphash"
	"io/fs"
	"strings"
	"sync"
	"time"
)

const (
	defaultProductionEngineCacheTTL   = 5 * time.Minute
	defaultEngineFailureCacheTTL      = 15 * time.Second
	defaultEngineProbeTimeout         = 20 * time.Second
	defaultEngineRetryDelay           = 500 * time.Millisecond
	defaultEngineRetryMinBudget       = 4 * time.Second
	defaultRuntimeWarmupInterval      = 45 * time.Second
	defaultRuntimeWarmupInitialDelay  = 2 * time.Second
	defaultRuntimeWarmupMaxBackoff    = 5 * time.Minute
	defaultAgentDockerPSCacheTTL      = 3 * time.Second
	defaultAgentEngineVersionCacheTTL = 30 * time.Second
	defaultAgentStatsCacheTTL         = 5 * time.Second
	defaultAgentSystemDFCacheTTL      = 10 * time.Second
	defaultAgentInfoCacheTTL          = 10 * time.Minute

	defaultStatsCacheTTL        = 30 * time.Second
	defaultStatsFailureCacheTTL = 15 * time.Second
	defaultStatsProbeTimeout    = 20 * time.Second

	defaultResourcesCacheTTL        = 60 * time.Second
	defaultResourcesFailureCacheTTL = 15 * time.Second
	defaultResourcesProbeTimeout    = 25 * time.Second

	defaultUnmanagedCacheTTL        = 45 * time.Second
	defaultUnmanagedFailureCacheTTL = 15 * time.Second
	defaultUnmanagedProbeTimeout    = 25 * time.Second

	defaultReadRetryDelay      = 500 * time.Millisecond
	defaultReadRetryMinBudget  = 4 * time.Second
	defaultFleetPerNodeTimeout = 15 * time.Second
	defaultFleetMaxConcurrency = 4
)

type cachedEngineReport struct {
	Report     AgentEngineReport
	ObservedAt time.Time
	HasSuccess bool
	FailedAt   time.Time
	LastErr    error
}

// A slow read has its own timeout. Losing one caller must not cancel its
// peers. The owning cache lock protects waiters and background. Closing done
// publishes an immutable result to the remaining callers.
type sharedRead struct {
	done       chan struct{}
	cancel     context.CancelFunc
	waiters    int
	background bool
	forced     bool
}

func newSharedRead(timeout time.Duration, forced bool) (sharedRead, context.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	return sharedRead{done: make(chan struct{}), cancel: cancel, forced: forced}, ctx
}

func (r *sharedRead) wait(ctx context.Context, mu *sync.Mutex, removeLocked func()) error {
	select {
	case <-r.done:
		return nil
	case <-ctx.Done():
		mu.Lock()
		r.waiters--
		if r.waiters == 0 && !r.background {
			removeLocked()
			r.cancel()
		}
		mu.Unlock()
		return ctx.Err()
	}
}

type engineProbeFlight struct {
	sharedRead
	report AgentEngineReport
	err    error
}

type agentCommandCacheEntry = agentReadCache[[]byte]

type agentReadCache[T any] struct {
	mu       sync.Mutex
	inFlight *agentReadFlight[T]
	output   T
	cachedAt time.Time
	hasValue bool
}

type agentReadFlight[T any] struct {
	sharedRead
	output T
	err    error
}

func (controller *Controller) observeAgentWithOptions(ctx context.Context, agentID string, forceRefresh bool) (AgentEngineReport, error) {
	if !validAgentID(agentID) {
		return AgentEngineReport{}, errors.New("agent id is invalid")
	}
	if err := ctx.Err(); err != nil {
		return AgentEngineReport{}, err
	}
	if controller.uiEngineSource == nil {
		return AgentEngineReport{AgentID: agentID}, nil
	}
	if controller.engineCacheTTL <= 0 {
		report, err := controller.uiEngineSource.Report(ctx, agentID)
		if err != nil {
			return AgentEngineReport{}, err
		}
		report.AgentID = agentID
		return normalizeAgentEngineReport(report), nil
	}
	now := controller.runtimeClock()
	controller.mu.Lock()
	cached := controller.engineCache[agentID]
	if !forceRefresh {
		if cached.HasSuccess && now.Sub(cached.ObservedAt) < controller.engineCacheTTL {
			controller.mu.Unlock()
			return cached.Report, nil
		}
		failed := !cached.FailedAt.IsZero() && now.Sub(cached.FailedAt) < defaultEngineFailureCacheTTL
		if cached.HasSuccess && cached.Report.Online && cached.Report.Installed {
			if !failed {
				controller.engineProbeLocked(agentID, false).background = true
			}
			controller.mu.Unlock()
			return cached.Report, nil
		}
		if failed {
			controller.mu.Unlock()
			return AgentEngineReport{}, cached.LastErr
		}
	}
	flight := controller.engineProbeLocked(agentID, forceRefresh)
	flight.waiters++
	controller.mu.Unlock()
	if err := flight.wait(ctx, &controller.mu, func() {
		if controller.engineInFlight[agentID] == flight {
			delete(controller.engineInFlight, agentID)
		}
	}); err != nil {
		return AgentEngineReport{}, err
	}
	return flight.report, flight.err
}

// A manual refresh supersedes an ordinary probe but joins a concurrent
// manual refresh. Only the current flight may update the cache.
func (controller *Controller) engineProbeLocked(agentID string, forceRefresh bool) *engineProbeFlight {
	if controller.engineInFlight == nil {
		controller.engineInFlight = make(map[string]*engineProbeFlight)
	}
	if prev := controller.engineInFlight[agentID]; prev != nil {
		if !forceRefresh || prev.forced {
			return prev
		}
		if prev.waiters == 0 {
			prev.cancel()
		}
	}
	read, ctx := newSharedRead(defaultEngineProbeTimeout, forceRefresh)
	flight := &engineProbeFlight{sharedRead: read}
	controller.engineInFlight[agentID] = flight
	source := controller.uiEngineSource
	go func() {
		defer flight.cancel()
		report, err := probeEngineWithRetry(ctx, source, agentID)
		observedAt := controller.runtimeClock()
		if err == nil {
			report.AgentID = agentID
			report = normalizeAgentEngineReport(report)
		}
		flight.report, flight.err = report, err
		controller.mu.Lock()
		if controller.engineInFlight[agentID] == flight {
			if controller.engineCache == nil {
				controller.engineCache = make(map[string]cachedEngineReport)
			}
			entry := controller.engineCache[agentID]
			if err == nil {
				entry = cachedEngineReport{Report: report, ObservedAt: observedAt, HasSuccess: true}
			} else {
				entry.FailedAt, entry.LastErr = observedAt, err
			}
			pruneSnapshotCache(controller.engineCache, agentID, MaxApps, func(e cachedEngineReport) time.Time {
				if !e.FailedAt.IsZero() {
					return e.FailedAt
				}
				return e.ObservedAt
			})
			controller.engineCache[agentID] = entry
			delete(controller.engineInFlight, agentID)
		}
		close(flight.done)
		controller.mu.Unlock()
	}()
	return flight
}

func probeEngineWithRetry(ctx context.Context, source AgentEngineSource, agentID string) (AgentEngineReport, error) {
	return callReadWithBoundedRetry(ctx, defaultEngineRetryDelay, defaultEngineRetryMinBudget, func(ctx context.Context) (AgentEngineReport, error) {
		return source.Report(ctx, agentID)
	})
}

func hasRemainingRetryBudget(ctx context.Context, minBudget time.Duration) bool {
	if ctx == nil {
		return true
	}
	if ctx.Err() != nil {
		return false
	}
	deadline, ok := ctx.Deadline()
	if !ok {
		return true
	}
	return time.Until(deadline) >= minBudget
}

func (controller *Controller) invalidateEngineCache(agentID string) {
	if controller == nil {
		return
	}
	agentID = strings.TrimSpace(agentID)
	controller.mu.Lock()
	if agentID == "" {
		controller.resetEngineProbesLocked()
	} else {
		delete(controller.engineCache, agentID)
		if flight := controller.engineInFlight[agentID]; flight != nil {
			delete(controller.engineInFlight, agentID)
			flight.cancel()
		}
	}
	controller.mu.Unlock()
}

func (controller *Controller) resetEngineProbesLocked() {
	for _, f := range controller.engineInFlight {
		f.cancel()
	}
	clear(controller.engineInFlight)
	clear(controller.engineCache)
}

func (controller *Controller) startRuntimeWarmupLocked(epoch *commitEpoch) {
	if controller.runtimeWarmupInterval <= 0 || controller.uiRuntimeObserver == nil || epoch == nil {
		return
	}
	controller.stopRuntimeWarmupLocked()
	warmupCtx, cancel := context.WithCancel(context.Background())
	controller.runtimeWarmupCancel = cancel
	interval := controller.runtimeWarmupInterval
	initialDelay := controller.runtimeWarmupInitialDelay
	if initialDelay <= 0 {
		initialDelay = defaultRuntimeWarmupInitialDelay
	}
	go controller.runRuntimeWarmupLoop(warmupCtx, epoch, interval, initialDelay)
}

func (controller *Controller) stopRuntimeWarmupLocked() {
	if controller.runtimeWarmupCancel != nil {
		controller.runtimeWarmupCancel()
		controller.runtimeWarmupCancel = nil
	}
}

func (controller *Controller) runRuntimeWarmupLoop(ctx context.Context, epoch *commitEpoch, interval, initialDelay time.Duration) {
	backoffUntil := map[string]time.Time{}
	consecutiveFailures := map[string]int{}

	runPass := func() {
		if !epoch.live.Load() || ctx.Err() != nil {
			return
		}
		apps := controller.Apps()
		if len(apps) == 0 {
			return
		}
		now := controller.runtimeClock()
		agentOrder, byAgent := groupAppsByAgent(apps)
		ready := agentOrder[:0]
		for _, agentID := range agentOrder {
			if !validAgentID(agentID) || now.Before(backoffUntil[agentID]) || controller.allAppsRuntimeFresh(byAgent[agentID], now) {
				continue
			}
			ready = append(ready, agentID)
		}
		// Bound concurrent warmup reads so one slow node cannot delay all others.
		observed := fanOutByAgent(ctx, ready, defaultFleetMaxConcurrency, runtimeListProbeTimeout, func(nodeCtx context.Context, id string) (bool, error) {
			if !epoch.live.Load() {
				return false, context.Canceled
			}
			results := controller.readAgentRuntime(nodeCtx, id, byAgent[id], runtimeReadOptions{warmup: true})
			for _, res := range results {
				if res.OK {
					return true, nil
				}
			}
			return false, nodeCtx.Err()
		})
		for agentID, result := range observed {
			anyOK := result.Value
			if anyOK {
				delete(consecutiveFailures, agentID)
				delete(backoffUntil, agentID)
			} else {
				fails := consecutiveFailures[agentID] + 1
				consecutiveFailures[agentID] = fails
				delay := interval
				for step := 1; step < fails && delay < defaultRuntimeWarmupMaxBackoff; step++ {
					delay *= 2
				}
				if delay > defaultRuntimeWarmupMaxBackoff {
					delay = defaultRuntimeWarmupMaxBackoff
				}
				backoffUntil[agentID] = controller.runtimeClock().Add(delay)
			}
		}
	}

	initialTimer := time.NewTimer(initialDelay)
	select {
	case <-ctx.Done():
		initialTimer.Stop()
		return
	case <-initialTimer.C:
		runPass()
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			runPass()
		}
	}
}

func (controller *Controller) allAppsRuntimeFresh(apps []App, now time.Time) bool {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	for _, app := range apps {
		cached, ok := controller.runtimeCachedLocked(app)
		if !ok || !cached.HasSuccess || now.Sub(cached.ObservedAt) >= runtimeObservationTTL/2 {
			return false
		}
	}
	return true
}

func (controller *Controller) runCachedAgentCommand(ctx context.Context, cache *agentCommandCacheEntry, ttl time.Duration, execFn func(context.Context) ([]byte, error)) ([]byte, error) {
	if cache == nil || ttl <= 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return execFn(ctx)
	}
	output, err := cachedAgentRead(ctx, controller, cache, ttl, func(ctx context.Context) ([]byte, error) {
		data, err := execFn(ctx)
		return append([]byte(nil), data...), err
	})
	return append([]byte(nil), output...), err
}

// The value returned by the loader and handed to all callers is immutable.
// Byte-oriented commands copy at the boundary. Docker PS readers share the
// parsed rows so the raw JSON does not need to stay resident as well.
func cachedAgentRead[T any](ctx context.Context, controller *Controller, cache *agentReadCache[T], ttl time.Duration, execFn func(context.Context) (T, error)) (T, error) {
	var zero T

	if err := ctx.Err(); err != nil {
		return zero, err
	}
	if cache == nil || ttl <= 0 {
		return execFn(ctx)
	}
	now := controller.runtimeClock()
	cache.mu.Lock()
	if cache.hasValue && now.Sub(cache.cachedAt) < ttl {
		output := cache.output
		cache.mu.Unlock()
		return output, nil
	}
	flight := cache.inFlight
	if flight == nil {
		read, runCtx := newSharedRead(runtimeListProbeTimeout, false)
		flight = &agentReadFlight[T]{sharedRead: read}
		cache.inFlight = flight
		go func() {
			defer flight.cancel()
			output, err := execFn(runCtx)
			completedAt := controller.runtimeClock()
			flight.output = output
			flight.err = err
			cache.mu.Lock()
			if cache.inFlight == flight {
				if err == nil {
					cache.output = flight.output
					cache.cachedAt = completedAt
					cache.hasValue = true
				}
				cache.inFlight = nil
			}
			close(flight.done)
			cache.mu.Unlock()
		}()
	}
	flight.waiters++
	cache.mu.Unlock()
	if err := flight.wait(ctx, &cache.mu, func() {
		if cache.inFlight == flight {
			cache.inFlight = nil
		}
	}); err != nil {
		return zero, err
	}
	return flight.output, flight.err
}

func invalidateAgentCommandCache[T any](entry *agentReadCache[T]) {
	if entry == nil {
		return
	}
	entry.mu.Lock()
	if entry.inFlight != nil {
		entry.inFlight.cancel()
		entry.inFlight = nil
	}
	entry.hasValue = false
	var zero T
	entry.output = zero
	entry.cachedAt = time.Time{}
	entry.mu.Unlock()
}

func (controller *Controller) invalidateAgentDockerPSCache() {
	if controller == nil {
		return
	}
	invalidateAgentCommandCache(&controller.agentDockerPSCache)
}

func (controller *Controller) invalidateAgentStatsCache() {
	if controller == nil {
		return
	}
	if aux := controller.existingAuxCaches(); aux != nil {
		invalidateAgentCommandCache(&aux.agentStatsCache)
	}
}

func (controller *Controller) invalidateAgentSystemDFCache() {
	if controller == nil {
		return
	}
	if aux := controller.existingAuxCaches(); aux != nil {
		invalidateAgentCommandCache(&aux.agentSystemDFCache)
	}
}

func digestHTTPBackendOffers(offers []HTTPBackendCatalogOffer) ([32]byte, bool) {
	encoded, err := json.Marshal(offers)
	if err != nil {
		return [32]byte{}, false
	}
	return sha256.Sum256(encoded), true
}

// swrResult describes a cached or freshly fetched value returned by swrCache.
type swrResult[T any] struct {
	Value      T
	ObservedAt time.Time
	Stale      bool
	Refreshing bool
	FromCache  bool
}

type swrEntry[T any] struct {
	scope      uint64
	value      T
	observedAt time.Time
	hasSuccess bool
	failedAt   time.Time
	lastErr    error
}

type swrFlight[T any] struct {
	sharedRead
	scope      uint64
	value      T
	observedAt time.Time
	err        error
}

// swrCache implements stale-while-revalidate caching with singleflight
// deduplication, short failure caching, invalidation by flight identity, and
// bounded transient retry for ultra-high-latency / lossy-WAN control-plane reads.
type swrCache[T any] struct {
	mu           sync.Mutex
	ttl          time.Duration
	failureTTL   time.Duration
	probeTimeout time.Duration
	retryDelay   time.Duration
	retryBudget  time.Duration
	clock        func() time.Time
	clone        func(T) T
	entries      map[string]swrEntry[T]
	maxEntries   int
	inFlight     map[string]*swrFlight[T]
}

func newSWRCache[T any](ttl, failureTTL, probeTimeout time.Duration, clock func() time.Time, clone func(T) T) *swrCache[T] {
	if probeTimeout <= 0 {
		probeTimeout = defaultStatsProbeTimeout
	}
	return &swrCache[T]{
		ttl:          ttl,
		failureTTL:   failureTTL,
		probeTimeout: probeTimeout,
		retryDelay:   defaultReadRetryDelay,
		retryBudget:  defaultReadRetryMinBudget,
		clock:        clock,
		clone:        clone,
		entries:      make(map[string]swrEntry[T]),
		maxEntries:   MaxApps,
		inFlight:     make(map[string]*swrFlight[T]),
	}
}

func (c *swrCache[T]) now() time.Time {
	if c != nil && c.clock != nil {
		return c.clock()
	}
	return time.Now()
}

func (c *swrCache[T]) cloneValue(value T) T {
	if c != nil && c.clone != nil {
		return c.clone(value)
	}
	return value
}

// Cache at most one completed snapshot per node. New nodes only trigger
// eviction at the bound, so a hot read never has to move a list or scan a map.
func pruneSnapshotCache[T any](entries map[string]T, key string, limit int, stamp func(T) time.Time) {
	if limit <= 0 || len(entries) < limit {
		return
	}
	if _, ok := entries[key]; ok {
		return
	}
	var oldest string
	var at time.Time
	for id, entry := range entries {
		t := stamp(entry)
		if oldest == "" || t.Before(at) {
			oldest, at = id, t
		}
	}
	delete(entries, oldest)
}

// Scope an in-memory node snapshot to the inventory used for that read.
// Do not retain raw Compose documents in auxiliary caches.
var inventorySeed = maphash.MakeSeed()

type inventoryScope struct{ maphash.Hash }

func newInventoryScope() inventoryScope {
	var scope inventoryScope
	scope.SetSeed(inventorySeed)
	return scope
}
func (s *inventoryScope) add(value string) {
	s.WriteString(value)
	s.WriteByte(0)
}
func (s *inventoryScope) addApp(app App) {
	s.add(app.ID)
	s.add(app.Generation)
	s.add(app.Compose)
	for _, service := range app.ServiceImages {
		s.add(service.Name)
	}
	s.WriteByte(0)
}

func (c *swrCache[T]) Get(ctx context.Context, key string, forceRefresh bool, fetch func(context.Context) (T, error)) (swrResult[T], error) {
	return c.getScoped(ctx, key, 0, forceRefresh, fetch)
}

func (c *swrCache[T]) getScoped(ctx context.Context, key string, scope uint64, forceRefresh bool, fetch func(context.Context) (T, error)) (swrResult[T], error) {
	if err := ctx.Err(); err != nil {
		return swrResult[T]{}, err
	}
	if c == nil || c.ttl <= 0 {
		value, err := callReadWithBoundedRetry(ctx, defaultReadRetryDelay, defaultReadRetryMinBudget, fetch)
		if err != nil {
			return swrResult[T]{}, err
		}
		return swrResult[T]{Value: c.cloneValue(value), ObservedAt: c.now()}, nil
	}
	now := c.now()
	c.mu.Lock()
	cached, ok := c.entries[key]
	if ok && cached.scope != scope {
		delete(c.entries, key)
		ok = false
	}
	if !forceRefresh && ok {
		failed := !cached.failedAt.IsZero() && now.Sub(cached.failedAt) < c.failureTTL
		if cached.hasSuccess {
			stale := now.Sub(cached.observedAt) >= c.ttl
			refreshing := stale && !failed
			if refreshing {
				c.probeLocked(key, scope, false, fetch).background = true
			}
			c.mu.Unlock()
			return swrResult[T]{Value: c.cloneValue(cached.value), ObservedAt: cached.observedAt, Stale: stale, Refreshing: refreshing, FromCache: true}, nil
		}
		if failed {
			c.mu.Unlock()
			return swrResult[T]{}, cached.lastErr
		}
	}
	flight := c.probeLocked(key, scope, forceRefresh, fetch)
	flight.waiters++
	c.mu.Unlock()
	if err := flight.wait(ctx, &c.mu, func() {
		if c.inFlight[key] == flight {
			delete(c.inFlight, key)
		}
	}); err != nil {
		return swrResult[T]{}, err
	}
	if flight.err != nil {
		return swrResult[T]{}, flight.err
	}
	return swrResult[T]{Value: c.cloneValue(flight.value), ObservedAt: flight.observedAt}, nil
}

// Validate the cached value and register its replacement under the same lock.
// Invalidation or a newer flight detaches the old one. Even a transport which
// ignores cancellation cannot repopulate the cache after it has been detached.
func (c *swrCache[T]) probeLocked(key string, scope uint64, forceRefresh bool, fetch func(context.Context) (T, error)) *swrFlight[T] {
	if prev := c.inFlight[key]; prev != nil {
		if prev.scope == scope && (!forceRefresh || prev.forced) {
			return prev
		}
		if prev.waiters == 0 {
			prev.cancel()
		}
	}
	read, ctx := newSharedRead(c.probeTimeout, forceRefresh)
	flight := &swrFlight[T]{sharedRead: read, scope: scope}
	c.inFlight[key] = flight
	retryDelay, retryBudget := c.retryDelay, c.retryBudget
	go func() {
		defer flight.cancel()
		value, err := callReadWithBoundedRetry(ctx, retryDelay, retryBudget, fetch)
		flight.err = err
		flight.observedAt = c.now()
		if err == nil {
			flight.value = c.cloneValue(value)
		}
		c.mu.Lock()
		if c.inFlight[key] == flight {
			entry := c.entries[key]
			if err == nil {
				entry = swrEntry[T]{scope: scope, value: flight.value, observedAt: flight.observedAt, hasSuccess: true}
			} else {
				entry.scope, entry.failedAt, entry.lastErr = scope, flight.observedAt, err
			}
			pruneSnapshotCache(c.entries, key, c.maxEntries, func(e swrEntry[T]) time.Time {
				if !e.failedAt.IsZero() {
					return e.failedAt
				}
				return e.observedAt
			})
			c.entries[key] = entry
			delete(c.inFlight, key)
		}
		close(flight.done)
		c.mu.Unlock()
	}()
	return flight
}

func (c *swrCache[T]) Invalidate(key string) {
	if c == nil {
		return
	}
	key = strings.TrimSpace(key)
	c.mu.Lock()
	if key == "" {
		for _, f := range c.inFlight {
			f.cancel()
		}
		clear(c.entries)
		clear(c.inFlight)
	} else {
		delete(c.entries, key)
		if f := c.inFlight[key]; f != nil {
			delete(c.inFlight, key)
			f.cancel()
		}
	}
	c.mu.Unlock()
}

func (c *swrCache[T]) Reset() { c.Invalidate("") }

type readRetryManagedContextKey struct{}

// callReadWithBoundedRetry executes an idempotent read RPC and retries once
// after retryDelay when a transient failure occurs and sufficient deadline
// budget remains. Offline, unsupported, and canceled errors are never retried.
// Nested calls share a context marker so outer SWR retries and inner handle
// retries never multiply attempts.
func callReadWithBoundedRetry[T any](ctx context.Context, retryDelay, minBudget time.Duration, fn func(context.Context) (T, error)) (T, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			var zero T
			return zero, err
		}
		if managed, _ := ctx.Value(readRetryManagedContextKey{}).(bool); managed {
			return fn(ctx)
		}
		ctx = context.WithValue(ctx, readRetryManagedContextKey{}, true)
	}
	val, err := fn(ctx)
	if err == nil || !shouldRetryReadError(ctx, err, minBudget) {
		return val, err
	}
	if retryDelay <= 0 {
		retryDelay = defaultReadRetryDelay
	}
	timer := time.NewTimer(retryDelay)
	select {
	case <-ctx.Done():
		timer.Stop()
		var zero T
		return zero, err
	case <-timer.C:
	}
	return fn(ctx)
}

func shouldRetryReadError(ctx context.Context, err error, minBudget time.Duration) bool {
	if err == nil || !hasRemainingRetryBudget(ctx, minBudget) {
		return false
	}
	return !permanentReadError(err)
}

func permanentReadError(err error) bool {
	// Host transports sanitize errors to SafeError. A missing handle and a
	// transient network failure may have the same public class. Preserve only
	// the retry decision, never the raw message or its cause.
	var safe *SafeError
	if errors.As(err, &safe) && safe.noRetry {
		return true
	}
	if err == ErrTypedHandlesUnavailable || errors.Is(err, ErrAgentOffline) ||
		errors.Is(err, context.Canceled) || isLegacyAgentError(err) ||
		errors.Is(err, fs.ErrPermission) || errors.Is(err, fs.ErrInvalid) ||
		errors.Is(err, ErrInvalidCompose) || errors.Is(err, ErrBoundExceeded) ||
		errors.Is(err, ErrInvalidLogOptions) || errors.Is(err, ErrInvalidServiceAction) {
		return true
	}
	message := strings.ToLower(err.Error())
	for _, denial := range []string{"permission denied", "access denied", "forbidden", "unauthorized", "invalid argument", "bad request"} {
		if strings.Contains(message, denial) {
			return true
		}
	}
	return false
}

type fleetNodeResult[T any] struct {
	Value T
	Err   error
}

// fanOutByAgent runs fn independently for each unique agentID with bounded
// concurrency and an isolated per-node timeout so one slow or packet-losing
// node never stalls healthy nodes.
func fanOutByAgent[T any](ctx context.Context, agentIDs []string, maxConcurrency int, perNodeTimeout time.Duration, fn func(context.Context, string) (T, error)) map[string]fleetNodeResult[T] {
	unique := make([]string, 0, len(agentIDs))
	seen := make(map[string]struct{}, len(agentIDs))
	for _, raw := range agentIDs {
		id := strings.TrimSpace(raw)
		if id == "" {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	results := make(map[string]fleetNodeResult[T], len(unique))
	if len(unique) == 0 {
		return results
	}
	if maxConcurrency <= 0 {
		maxConcurrency = defaultFleetMaxConcurrency
	}
	if maxConcurrency > maxFleetProbeAgents {
		maxConcurrency = maxFleetProbeAgents
	}
	if perNodeTimeout <= 0 {
		perNodeTimeout = defaultFleetPerNodeTimeout
	}

	var (
		mu  sync.Mutex
		wg  sync.WaitGroup
		sem = make(chan struct{}, min(len(unique), maxConcurrency))
	)
	for i, agentID := range unique {
		if err := ctx.Err(); err != nil {
			mu.Lock()
			for _, id := range unique[i:] {
				results[id] = fleetNodeResult[T]{Err: err}
			}
			mu.Unlock()
			break
		}
		select {
		case sem <- struct{}{}:
		case <-ctx.Done():
			mu.Lock()
			results[agentID] = fleetNodeResult[T]{Err: ctx.Err()}
			mu.Unlock()
			continue
		}
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			defer func() { <-sem }()
			nodeCtx, cancel := context.WithTimeout(ctx, perNodeTimeout)
			defer cancel()
			var val T
			err := nodeCtx.Err()
			if err == nil {
				val, err = fn(nodeCtx, id)
			}
			mu.Lock()
			results[id] = fleetNodeResult[T]{Value: val, Err: err}
			mu.Unlock()
		}(agentID)
	}
	wg.Wait()
	return results
}

type controllerAuxCaches struct {
	statsCache         *swrCache[NodeStatsSnapshot]
	resourcesCache     *swrCache[NodeResourcesSnapshot]
	unmanagedCache     *swrCache[UnmanagedDiscoveryResult]
	agentStatsCache    agentCommandCacheEntry
	agentSystemDFCache agentCommandCacheEntry
	agentInfoCache     agentCommandCacheEntry

	mu                  sync.Mutex
	agentStatsCacheTTL  time.Duration
	agentSystemDFTTL    time.Duration
	agentInfoCacheTTL   time.Duration
	fleetPerNodeTimeout time.Duration
}

func (controller *Controller) existingAuxCaches() *controllerAuxCaches {
	if controller == nil {
		return nil
	}
	return controller.aux.Load()
}
func (controller *Controller) auxCaches() *controllerAuxCaches {
	if controller == nil {
		return nil
	}
	if aux := controller.aux.Load(); aux != nil {
		return aux
	}
	clock := controller.runtimeClock
	created := &controllerAuxCaches{
		statsCache:          newSWRCache[NodeStatsSnapshot](defaultStatsCacheTTL, defaultStatsFailureCacheTTL, defaultStatsProbeTimeout, clock, cloneNodeStatsSnapshot),
		resourcesCache:      newSWRCache[NodeResourcesSnapshot](defaultResourcesCacheTTL, defaultResourcesFailureCacheTTL, defaultResourcesProbeTimeout, clock, cloneNodeResourcesSnapshot),
		unmanagedCache:      newSWRCache[UnmanagedDiscoveryResult](defaultUnmanagedCacheTTL, defaultUnmanagedFailureCacheTTL, defaultUnmanagedProbeTimeout, clock, cloneUnmanagedDiscoveryResult),
		fleetPerNodeTimeout: defaultFleetPerNodeTimeout,
	}
	// Detailed resource and discovery payloads can be much larger than stats.
	created.resourcesCache.maxEntries = 32
	created.unmanagedCache.maxEntries = 32
	if agentExecutionFace() || controller.agentDockerPSCacheTTL > 0 {
		created.agentStatsCacheTTL = defaultAgentStatsCacheTTL
		created.agentSystemDFTTL = defaultAgentSystemDFCacheTTL
		created.agentInfoCacheTTL = defaultAgentInfoCacheTTL
	}
	if controller.aux.CompareAndSwap(nil, created) {
		return created
	}
	return controller.aux.Load()
}

func (controller *Controller) setAgentAuxCacheTTLs(statsTTL, dfTTL, infoTTL time.Duration) {
	aux := controller.auxCaches()
	if aux == nil {
		return
	}
	aux.mu.Lock()
	aux.agentStatsCacheTTL = statsTTL
	aux.agentSystemDFTTL = dfTTL
	aux.agentInfoCacheTTL = infoTTL
	aux.mu.Unlock()
}

func (controller *Controller) agentStatsCacheTTL() time.Duration {
	if aux := controller.auxCaches(); aux != nil {
		aux.mu.Lock()
		ttl := aux.agentStatsCacheTTL
		aux.mu.Unlock()
		return ttl
	}
	return 0
}

func (controller *Controller) agentSystemDFCacheTTL() time.Duration {
	if aux := controller.auxCaches(); aux != nil {
		aux.mu.Lock()
		ttl := aux.agentSystemDFTTL
		aux.mu.Unlock()
		return ttl
	}
	return 0
}

// InvalidateNodeStatsCache drops cached container stats for one Agent (or all when empty).
func (controller *Controller) InvalidateNodeStatsCache(agentID string) {
	if aux := controller.existingAuxCaches(); aux != nil {
		aux.statsCache.Invalidate(agentID)
	}
}

// InvalidateNodeResourcesCache drops cached node resource snapshots for one Agent (or all when empty).
func (controller *Controller) InvalidateNodeResourcesCache(agentID string) {
	if aux := controller.existingAuxCaches(); aux != nil {
		aux.resourcesCache.Invalidate(agentID)
	}
}

// InvalidateUnmanagedCache drops cached unmanaged container discoveries for one Agent (or all when empty).
func (controller *Controller) InvalidateUnmanagedCache(agentID string) {
	if aux := controller.existingAuxCaches(); aux != nil {
		aux.unmanagedCache.Invalidate(agentID)
	}
}

// ResetAuxCaches clears all control-plane and Agent-side auxiliary SWR/command caches.
func (controller *Controller) ResetAuxCaches() {
	if aux := controller.existingAuxCaches(); aux != nil {
		aux.statsCache.Reset()
		aux.resourcesCache.Reset()
		aux.unmanagedCache.Reset()
		invalidateAgentCommandCache(&aux.agentStatsCache)
		invalidateAgentCommandCache(&aux.agentSystemDFCache)
		invalidateAgentCommandCache(&aux.agentInfoCache)
	}
}
