package dockerapp

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"runtime"
	"strings"
	"sync"
	"time"
	"weak"
)

const (
	defaultProductionEngineCacheTTL    = 5 * time.Minute
	defaultEngineFailureCacheTTL       = 15 * time.Second
	defaultEngineProbeTimeout          = 20 * time.Second
	defaultEngineRetryDelay            = 500 * time.Millisecond
	defaultEngineRetryMinBudget        = 4 * time.Second
	defaultRuntimeWarmupInterval       = 45 * time.Second
	defaultRuntimeWarmupInitialDelay   = 2 * time.Second
	defaultRuntimeWarmupMaxBackoff     = 5 * time.Minute
	defaultAgentDockerPSCacheTTL       = 3 * time.Second
	defaultAgentEngineVersionCacheTTL  = 30 * time.Second
	defaultAgentStatsCacheTTL          = 5 * time.Second
	defaultAgentSystemDFCacheTTL       = 10 * time.Second
	defaultAgentInfoCacheTTL           = 10 * time.Minute

	defaultStatsCacheTTL               = 30 * time.Second
	defaultStatsFailureCacheTTL        = 15 * time.Second
	defaultStatsProbeTimeout           = 20 * time.Second

	defaultResourcesCacheTTL           = 60 * time.Second
	defaultResourcesFailureCacheTTL    = 15 * time.Second
	defaultResourcesProbeTimeout       = 25 * time.Second

	defaultUnmanagedCacheTTL           = 45 * time.Second
	defaultUnmanagedFailureCacheTTL    = 15 * time.Second
	defaultUnmanagedProbeTimeout       = 25 * time.Second

	defaultReadRetryDelay              = 500 * time.Millisecond
	defaultReadRetryMinBudget          = 4 * time.Second
	defaultFleetPerNodeTimeout         = 15 * time.Second
	defaultFleetMaxConcurrency         = 4
)

type cachedEngineReport struct {
	Report     AgentEngineReport
	ObservedAt time.Time
	HasSuccess bool
	FailedAt   time.Time
	LastErr    error
}

type engineProbeFlight struct {
	done   chan struct{}
	report AgentEngineReport
	err    error
}

type agentCommandCacheEntry struct {
	mu       sync.Mutex
	inFlight *agentCommandFlight
	output   []byte
	cachedAt time.Time
	hasValue bool
}

type agentCommandFlight struct {
	done   chan struct{}
	output []byte
	err    error
}

func (controller *Controller) observeAgentWithOptions(ctx context.Context, agentID string, forceRefresh bool) (AgentEngineReport, error) {
	if !validAgentID(agentID) {
		return AgentEngineReport{}, errors.New("agent id is invalid")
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
	if controller.engineCache == nil {
		controller.engineCache = map[string]cachedEngineReport{}
	}
	cached, hasCached := controller.engineCache[agentID]
	controller.mu.Unlock()

	if !forceRefresh && hasCached {
		if cached.HasSuccess && now.Sub(cached.ObservedAt) < controller.engineCacheTTL {
			return cached.Report, nil
		}
		// Stale-while-revalidate for previously ready engines: return immediately
		// so high-latency WAN RTT never blocks UI navigation or app actions, and
		// schedule one deduplicated background refresh.
		if cached.HasSuccess && cached.Report.Online && cached.Report.Installed {
			if cached.FailedAt.IsZero() || now.Sub(cached.FailedAt) >= defaultEngineFailureCacheTTL {
				controller.startEngineProbeFlight(agentID, false)
			}
			return cached.Report, nil
		}
		if !cached.FailedAt.IsZero() && now.Sub(cached.FailedAt) < defaultEngineFailureCacheTTL {
			return AgentEngineReport{}, cached.LastErr
		}
	}

	flight := controller.startEngineProbeFlight(agentID, forceRefresh)
	select {
	case <-flight.done:
		if flight.err != nil && !forceRefresh && hasCached && cached.HasSuccess && cached.Report.Online && cached.Report.Installed {
			return cached.Report, nil
		}
		return flight.report, flight.err
	case <-ctx.Done():
		if !forceRefresh && hasCached && cached.HasSuccess && cached.Report.Online && cached.Report.Installed {
			return cached.Report, nil
		}
		return AgentEngineReport{}, ctx.Err()
	}
}

func (controller *Controller) startEngineProbeFlight(agentID string, forceRefresh bool) *engineProbeFlight {
	controller.mu.Lock()
	if controller.engineInFlight == nil {
		controller.engineInFlight = map[string]*engineProbeFlight{}
	}
	if !forceRefresh {
		if existing := controller.engineInFlight[agentID]; existing != nil {
			controller.mu.Unlock()
			return existing
		}
	}
	flight := &engineProbeFlight{done: make(chan struct{})}
	controller.engineInFlight[agentID] = flight
	source := controller.uiEngineSource
	controller.mu.Unlock()

	go func() {
		probeCtx, cancel := context.WithTimeout(context.Background(), defaultEngineProbeTimeout)
		defer cancel()
		report, err := probeEngineWithRetry(probeCtx, source, agentID)
		observedAt := controller.runtimeClock()
		if err == nil {
			report.AgentID = agentID
			report = normalizeAgentEngineReport(report)
		}
		flight.report = report
		flight.err = err

		controller.mu.Lock()
		if controller.engineCache == nil {
			controller.engineCache = map[string]cachedEngineReport{}
		}
		entry := controller.engineCache[agentID]
		if err == nil {
			entry.Report = report
			entry.ObservedAt = observedAt
			entry.HasSuccess = true
			entry.FailedAt = time.Time{}
			entry.LastErr = nil
		} else {
			entry.FailedAt = observedAt
			entry.LastErr = err
		}
		controller.engineCache[agentID] = entry
		if controller.engineInFlight[agentID] == flight {
			delete(controller.engineInFlight, agentID)
		}
		controller.mu.Unlock()
		close(flight.done)
	}()

	return flight
}

func probeEngineWithRetry(ctx context.Context, source AgentEngineSource, agentID string) (AgentEngineReport, error) {
	report, err := source.Report(ctx, agentID)
	if err == nil || errors.Is(err, ErrAgentOffline) || !hasRemainingRetryBudget(ctx, defaultEngineRetryMinBudget) {
		return report, err
	}
	timer := time.NewTimer(defaultEngineRetryDelay)
	select {
	case <-ctx.Done():
		timer.Stop()
		return AgentEngineReport{}, err
	case <-timer.C:
	}
	return source.Report(ctx, agentID)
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
		controller.engineCache = map[string]cachedEngineReport{}
	} else {
		delete(controller.engineCache, agentID)
	}
	controller.mu.Unlock()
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
		for _, agentID := range agentOrder {
			if !validAgentID(agentID) || ctx.Err() != nil || !epoch.live.Load() {
				return
			}
			if until, blocked := backoffUntil[agentID]; blocked && now.Before(until) {
				continue
			}
			group := byAgent[agentID]
			if controller.allAppsRuntimeFresh(group, now) {
				continue
			}
			flight, _ := controller.acquireOrStartAgentRuntimeFlight(agentID, group, false)
			select {
			case <-flight.done:
			case <-ctx.Done():
				return
			}
			anyOK := false
			for _, app := range group {
				if res, ok := flight.results[app.ID]; ok && res.OK {
					anyOK = true
					break
				}
			}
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
		cached, ok := controller.runtimeCache[app.ID]
		if !ok || !cached.HasSuccess || now.Sub(cached.ObservedAt) >= runtimeObservationTTL/2 {
			return false
		}
	}
	return true
}

func (controller *Controller) runCachedAgentCommand(ctx context.Context, cache *agentCommandCacheEntry, ttl time.Duration, execFn func(context.Context) ([]byte, error)) ([]byte, error) {
	if cache == nil || ttl <= 0 {
		return execFn(ctx)
	}
	now := controller.runtimeClock()
	cache.mu.Lock()
	if cache.hasValue && now.Sub(cache.cachedAt) < ttl {
		copied := append([]byte(nil), cache.output...)
		cache.mu.Unlock()
		return copied, nil
	}
	if flight := cache.inFlight; flight != nil {
		cache.mu.Unlock()
		select {
		case <-flight.done:
			if flight.err != nil {
				return append([]byte(nil), flight.output...), flight.err
			}
			return append([]byte(nil), flight.output...), nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	flight := &agentCommandFlight{done: make(chan struct{})}
	cache.inFlight = flight
	cache.mu.Unlock()

	go func() {
		// Use a detached context bounded by the high-latency probe budget so one
		// cancelled caller does not abort a shared docker ps for peers.
		runCtx, cancel := context.WithTimeout(context.Background(), runtimeListProbeTimeout)
		defer cancel()
		output, err := execFn(runCtx)
		completedAt := controller.runtimeClock()
		flight.output = append([]byte(nil), output...)
		flight.err = err

		cache.mu.Lock()
		if err == nil {
			cache.output = append([]byte(nil), output...)
			cache.cachedAt = completedAt
			cache.hasValue = true
		}
		if cache.inFlight == flight {
			cache.inFlight = nil
		}
		cache.mu.Unlock()
		close(flight.done)
	}()

	select {
	case <-flight.done:
		if flight.err != nil {
			return append([]byte(nil), flight.output...), flight.err
		}
		return append([]byte(nil), flight.output...), nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func invalidateAgentCommandCache(entry *agentCommandCacheEntry) {
	if entry == nil {
		return
	}
	entry.mu.Lock()
	entry.hasValue = false
	entry.output = nil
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
	value      T
	observedAt time.Time
	hasSuccess bool
	failedAt   time.Time
	lastErr    error
}

type swrFlight[T any] struct {
	done       chan struct{}
	value      T
	observedAt time.Time
	err        error
}

// swrCache implements stale-while-revalidate caching with singleflight
// deduplication, short failure caching, epoch-guarded invalidation, and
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
	epochs       map[string]uint64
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
		epochs:       make(map[string]uint64),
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

func (c *swrCache[T]) Get(ctx context.Context, key string, forceRefresh bool, fetch func(context.Context) (T, error)) (swrResult[T], error) {
	if c == nil || c.ttl <= 0 {
		val, err := callReadWithBoundedRetry(ctx, defaultReadRetryDelay, defaultReadRetryMinBudget, fetch)
		if err != nil {
			return swrResult[T]{}, err
		}
		return swrResult[T]{
			Value:      c.cloneValue(val),
			ObservedAt: c.now(),
		}, nil
	}

	now := c.now()
	c.mu.Lock()
	cached, hasCached := c.entries[key]
	c.mu.Unlock()

	if !forceRefresh && hasCached {
		if cached.hasSuccess && now.Sub(cached.observedAt) < c.ttl {
			return swrResult[T]{
				Value:      c.cloneValue(cached.value),
				ObservedAt: cached.observedAt,
				Stale:      false,
				Refreshing: false,
				FromCache:  true,
			}, nil
		}
		if cached.hasSuccess {
			refreshing := false
			if cached.failedAt.IsZero() || now.Sub(cached.failedAt) >= c.failureTTL {
				c.startFlight(key, false, fetch)
				refreshing = true
			}
			return swrResult[T]{
				Value:      c.cloneValue(cached.value),
				ObservedAt: cached.observedAt,
				Stale:      true,
				Refreshing: refreshing,
				FromCache:  true,
			}, nil
		}
		if !cached.failedAt.IsZero() && now.Sub(cached.failedAt) < c.failureTTL {
			return swrResult[T]{}, cached.lastErr
		}
	}

	flight := c.startFlight(key, forceRefresh, fetch)
	select {
	case <-flight.done:
		if flight.err != nil {
			if !forceRefresh && hasCached && cached.hasSuccess {
				return swrResult[T]{
					Value:      c.cloneValue(cached.value),
					ObservedAt: cached.observedAt,
					Stale:      true,
					FromCache:  true,
				}, nil
			}
			return swrResult[T]{}, flight.err
		}
		return swrResult[T]{
			Value:      c.cloneValue(flight.value),
			ObservedAt: flight.observedAt,
		}, nil
	case <-ctx.Done():
		if !forceRefresh && hasCached && cached.hasSuccess {
			return swrResult[T]{
				Value:      c.cloneValue(cached.value),
				ObservedAt: cached.observedAt,
				Stale:      true,
				Refreshing: true,
				FromCache:  true,
			}, nil
		}
		return swrResult[T]{}, ctx.Err()
	}
}

func (c *swrCache[T]) startFlight(key string, forceRefresh bool, fetch func(context.Context) (T, error)) *swrFlight[T] {
	c.mu.Lock()
	if !forceRefresh {
		if existing := c.inFlight[key]; existing != nil {
			c.mu.Unlock()
			return existing
		}
	}
	epoch := c.epochs[key]
	flight := &swrFlight[T]{done: make(chan struct{})}
	c.inFlight[key] = flight
	timeout := c.probeTimeout
	retryDelay := c.retryDelay
	retryBudget := c.retryBudget
	c.mu.Unlock()

	go func() {
		probeCtx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		val, err := callReadWithBoundedRetry(probeCtx, retryDelay, retryBudget, fetch)
		observedAt := c.now()
		flight.value = val
		flight.observedAt = observedAt
		flight.err = err

		c.mu.Lock()
		if c.epochs[key] == epoch {
			entry := c.entries[key]
			if err == nil {
				entry.value = c.cloneValue(val)
				entry.observedAt = observedAt
				entry.hasSuccess = true
				entry.failedAt = time.Time{}
				entry.lastErr = nil
			} else {
				entry.failedAt = observedAt
				entry.lastErr = err
			}
			c.entries[key] = entry
		}
		if c.inFlight[key] == flight {
			delete(c.inFlight, key)
		}
		c.mu.Unlock()
		close(flight.done)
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
		for k := range c.entries {
			c.epochs[k]++
		}
		for k := range c.inFlight {
			c.epochs[k]++
		}
		c.entries = make(map[string]swrEntry[T])
	} else {
		c.epochs[key]++
		delete(c.entries, key)
	}
	c.mu.Unlock()
}

func (c *swrCache[T]) Reset() {
	if c == nil {
		return
	}
	c.mu.Lock()
	for k := range c.entries {
		c.epochs[k]++
	}
	for k := range c.inFlight {
		c.epochs[k]++
	}
	c.entries = make(map[string]swrEntry[T])
	c.inFlight = make(map[string]*swrFlight[T])
	c.mu.Unlock()
}

type readRetryManagedContextKey struct{}

// callReadWithBoundedRetry executes an idempotent read RPC and retries once
// after retryDelay when a transient failure occurs and sufficient deadline
// budget remains. Offline, unsupported, and canceled errors are never retried.
// Nested calls share a context marker so outer SWR retries and inner handle
// retries never multiply attempts.
func callReadWithBoundedRetry[T any](ctx context.Context, retryDelay, minBudget time.Duration, fn func(context.Context) (T, error)) (T, error) {
	if ctx != nil {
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
	if err == nil {
		return false
	}
	if errors.Is(err, ErrAgentOffline) || errors.Is(err, ErrAgentUnsupported) || errors.Is(err, context.Canceled) {
		return false
	}
	if isLegacyAgentError(err) {
		return false
	}
	return hasRemainingRetryBudget(ctx, minBudget)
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
	for _, agentID := range unique {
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
			val, err := fn(nodeCtx, id)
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

	mu                   sync.Mutex
	agentStatsCacheTTL   time.Duration
	agentSystemDFTTL     time.Duration
	agentInfoCacheTTL    time.Duration
	fleetPerNodeTimeout  time.Duration
}

var controllerAuxRegistry sync.Map // weak.Pointer[Controller] -> *controllerAuxCaches

func (controller *Controller) existingAuxCaches() *controllerAuxCaches {
	if controller == nil {
		return nil
	}
	if raw, ok := controllerAuxRegistry.Load(weak.Make(controller)); ok {
		return raw.(*controllerAuxCaches)
	}
	return nil
}

func (controller *Controller) auxCaches() *controllerAuxCaches {
	if controller == nil {
		return nil
	}
	wp := weak.Make(controller)
	if raw, ok := controllerAuxRegistry.Load(wp); ok {
		return raw.(*controllerAuxCaches)
	}
	clock := func() time.Time {
		if target := wp.Value(); target != nil {
			return target.runtimeClock()
		}
		return time.Now()
	}
	created := &controllerAuxCaches{
		statsCache:          newSWRCache[NodeStatsSnapshot](defaultStatsCacheTTL, defaultStatsFailureCacheTTL, defaultStatsProbeTimeout, clock, cloneNodeStatsSnapshot),
		resourcesCache:      newSWRCache[NodeResourcesSnapshot](defaultResourcesCacheTTL, defaultResourcesFailureCacheTTL, defaultResourcesProbeTimeout, clock, cloneNodeResourcesSnapshot),
		unmanagedCache:      newSWRCache[UnmanagedDiscoveryResult](defaultUnmanagedCacheTTL, defaultUnmanagedFailureCacheTTL, defaultUnmanagedProbeTimeout, clock, cloneUnmanagedDiscoveryResult),
		fleetPerNodeTimeout: defaultFleetPerNodeTimeout,
	}
	if agentExecutionFace() || controller.agentDockerPSCacheTTL > 0 {
		created.agentStatsCacheTTL = defaultAgentStatsCacheTTL
		created.agentSystemDFTTL = defaultAgentSystemDFCacheTTL
		created.agentInfoCacheTTL = defaultAgentInfoCacheTTL
	}
	actual, loaded := controllerAuxRegistry.LoadOrStore(wp, created)
	if !loaded {
		// Automatically remove the registry entry when this Controller is GC'd.
		runtime.AddCleanup(controller, func(w weak.Pointer[Controller]) {
			controllerAuxRegistry.Delete(w)
		}, wp)
	}
	return actual.(*controllerAuxCaches)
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
