package dockerapp

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"time"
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
				return nil, flight.err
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
			return nil, flight.err
		}
		return append([]byte(nil), flight.output...), nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (controller *Controller) invalidateAgentDockerPSCache() {
	if controller == nil {
		return
	}
	controller.agentDockerPSCache.mu.Lock()
	controller.agentDockerPSCache.hasValue = false
	controller.agentDockerPSCache.output = nil
	controller.agentDockerPSCache.cachedAt = time.Time{}
	controller.agentDockerPSCache.mu.Unlock()
}

func digestHTTPBackendOffers(offers []HTTPBackendCatalogOffer) ([32]byte, bool) {
	encoded, err := json.Marshal(offers)
	if err != nil {
		return [32]byte{}, false
	}
	return sha256.Sum256(encoded), true
}
