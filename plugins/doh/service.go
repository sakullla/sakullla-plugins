package doh

import (
	"context"
	"errors"
	"io"
	"sort"
	"strconv"
	"sync"
	"time"
)

const (
	initialBackoffNS uint64 = uint64(500 * time.Millisecond)
	maxBackoffNS     uint64 = uint64(30 * time.Second)
)

func NewService(configuration Configuration, runtime RuntimeAdapters) (*Service, error) {
	configuration = applyConfigurationDefaults(configuration)
	if err := configuration.Validate(); err != nil {
		return nil, err
	}
	rules, err := compileStaticRules(configuration.Hosts, configuration.Rewrites, configuration.BlockDomains, configuration.blockMode())
	if err != nil {
		return nil, err
	}
	runtime = runtime.withDefaults(configuration)
	requestCtx, requestCancel := context.WithCancel(context.Background())
	requestZero := make(chan struct{})
	close(requestZero)
	service := &Service{
		configuration: cloneConfiguration(configuration),
		runtime:       runtime,
		rules:         rules,
		semaphore:     make(chan struct{}, configuration.MaxConcurrency),
		requestCtx:    requestCtx,
		requestCancel: requestCancel,
		requestZero:   requestZero,
		closeDone:     make(chan struct{}),
		health:        make(map[string]*upstreamHealth, len(configuration.Upstreams)),
		flights:       make(map[string]*lookupFlight),
	}
	for _, upstream := range configuration.orderedUpstreams() {
		service.statuses = append(service.statuses, UpstreamStatus{ID: upstream.ID, Result: "unknown"})
		service.health[upstream.ID] = &upstreamHealth{}
	}
	service.live.Store(true)
	return service, nil
}

func (service *Service) Serve(parent context.Context, request HTTPRequest) (HTTPResponse, error) {
	service.leaseMu.RLock()
	lease := service.requestLease
	service.leaseMu.RUnlock()
	if lease != nil {
		return lease(parent, request)
	}
	return service.serve(parent, request)
}

func (service *Service) bindRequestLease(lease func(context.Context, HTTPRequest) (HTTPResponse, error)) {
	service.leaseMu.Lock()
	service.requestLease = lease
	service.leaseMu.Unlock()
}

func (service *Service) serve(parent context.Context, request HTTPRequest) (HTTPResponse, error) {
	if err := parent.Err(); err != nil {
		return HTTPResponse{}, err
	}
	query, err := parseHTTPRequest(request)
	if err != nil {
		return HTTPResponse{}, err
	}
	body, ttl, cacheHit, err := service.serveQuery(parent, query, request.Forwarded)
	if err != nil {
		return HTTPResponse{}, err
	}
	return HTTPResponse{
		Status:       "200",
		ContentType:  dnsMediaType,
		Body:         body,
		CacheHit:     cacheHit,
		TTL:          ttl,
		CacheControl: formatCacheControl(ttl),
	}, nil
}

func (service *Service) ServeJSON(parent context.Context, rawQuery, forwarded string) (HTTPResponse, error) {
	if err := parent.Err(); err != nil {
		return HTTPResponse{}, err
	}
	query, err := parseDNSJSONQuery(rawQuery)
	if err != nil {
		return HTTPResponse{}, err
	}
	wire, ttl, cacheHit, err := service.serveQuery(parent, query, forwarded)
	if err != nil {
		return HTTPResponse{}, err
	}
	encoded, err := encodeDNSWireToJSON(wire)
	if err != nil {
		return HTTPResponse{}, ErrUpstreamFailed
	}
	return HTTPResponse{
		Status:       "200",
		ContentType:  dnsJSONMediaType + "; charset=utf-8",
		Body:         encoded,
		CacheHit:     cacheHit,
		TTL:          ttl,
		CacheControl: formatCacheControl(ttl),
	}, nil
}

func formatCacheControl(ttl uint32) string {
	return "max-age=" + strconv.FormatUint(uint64(ttl), 10)
}

func (service *Service) serveQuery(parent context.Context, query parsedQuery, forwarded string) ([]byte, uint32, bool, error) {
	if err := parent.Err(); err != nil {
		return nil, 0, false, err
	}
	requestCtx, releaseRequest, err := service.beginRequest(parent)
	if err != nil {
		return nil, 0, false, err
	}
	defer releaseRequest()

	select {
	case service.semaphore <- struct{}{}:
	default:
		return nil, 0, false, ErrConcurrencyExhausted
	}
	slot := newRequestSlot(func() { <-service.semaphore })
	defer slot.returned()

	ctx, cancel := context.WithTimeout(requestCtx, requestTimeout(service.configuration))
	defer cancel()
	if err := ctx.Err(); err != nil {
		return nil, 0, false, err
	}
	if err := service.ensureLive(ctx); err != nil {
		return nil, 0, false, err
	}

	// Evaluate static rules (block_domains, hosts, rewrites) before cache and upstreams.
	if service.rules != nil {
		if wire, ttl, matched := service.rules.Evaluate(query, service.configuration.MinTTLSeconds, service.configuration.MaxTTLSeconds); matched {
			return wire, ttl, false, nil
		}
	}

	outbound, ecsSource := applyOutboundECSWithConfig(
		query,
		parseForwardedFor(forwarded),
		service.configuration.ecsEnabled(),
		service.configuration.ecsIPv4Prefix(),
		service.configuration.ecsIPv6Prefix(),
	)

	now, err := service.now(ctx, slot)
	if err != nil {
		return nil, 0, false, err
	}
	if err := service.ensureLive(ctx); err != nil {
		return nil, 0, false, err
	}

	cacheKey := query.key + ":" + ecsSource
	cacheResult, cacheErr := service.readCache(ctx, slot, cacheKey, now)
	if cacheErr != nil {
		if err := ctx.Err(); err != nil {
			return nil, 0, false, err
		}
		if err := service.ensureLive(ctx); err != nil {
			return nil, 0, false, err
		}
		// Cache read failure degrades gracefully to direct upstream resolution.
		cacheResult = cacheGetResult{}
	}
	entry, hit := cacheResult.entry, cacheResult.hit
	if err := service.ensureLive(ctx); err != nil {
		return nil, 0, false, err
	}
	if hit {
		// An overlapping miss may have inserted the response after the
		// process clock was sampled. Never accept a future timestamp.
		if _, local := service.runtime.Clock.(processClock); local && entry.StoredAt > now {
			now, err = service.now(ctx, slot)
			if err != nil {
				return nil, 0, false, err
			}
		}
		candidate := entry.Response
		if _, local := service.runtime.Cache.(*MemoryCache); local && len(candidate) >= 2 {
			// MemoryCache.Get already gives us a private copy.
			candidate[0], candidate[1] = byte(query.id>>8), byte(query.id)
		} else {
			candidate = responseWithID(candidate, query.id)
		}
		metadata, validateErr := inspectDNSResponse(query, candidate)
		if validateErr != nil || !metadata.cacheable || metadata.ttl < service.configuration.MinTTLSeconds {
			return nil, 0, false, ErrCacheUnavailable
		}
		effectiveTTL := metadata.ttl
		if effectiveTTL > service.configuration.MaxTTLSeconds {
			effectiveTTL = service.configuration.MaxTTLSeconds
		}
		maxLifetime := uint64(effectiveTTL) * uint64(time.Second)
		maxExpiry := entry.StoredAt + maxLifetime
		if maxLifetime == 0 || maxExpiry < entry.StoredAt || entry.StoredAt > now || entry.ExpiresAt <= now || entry.ExpiresAt <= entry.StoredAt || entry.ExpiresAt > maxExpiry {
			return nil, 0, false, ErrCacheUnavailable
		}
		remainingTTL := uint32((entry.ExpiresAt - now) / uint64(time.Second))
		err = clampDNSResponseTTLsInPlace(candidate, remainingTTL)
		if err != nil {
			return nil, 0, false, ErrCacheUnavailable
		}
		if err := service.ensureLive(ctx); err != nil {
			return nil, 0, false, err
		}
		return candidate, remainingTTL, true, nil
	}

	response, ttl, err := service.sharedLookup(ctx, slot, cacheKey, func(shared context.Context) ([]byte, uint32, error) {
		return service.lookupMiss(shared, slot, cacheKey, query, outbound, now)
	})
	if err != nil {
		return nil, 0, false, err
	}
	if err := service.ensureLive(ctx); err != nil {
		return nil, 0, false, err
	}
	return responseWithID(response, query.id), ttl, false, nil
}

func (service *Service) lookupMiss(ctx context.Context, slot *requestSlot, cacheKey string, query parsedQuery, outbound []byte, now uint64) ([]byte, uint32, error) {
	upstreams := service.configuration.upstreamsForName(questionName(query.question))
	if len(upstreams) == 0 {
		return nil, 0, ErrNoHealthyUpstream
	}

	metadata, normalized, err := service.resolveWithStrategy(ctx, slot, query, outbound, upstreams, now)
	if err != nil {
		return nil, 0, err
	}
	if err := ctx.Err(); err != nil || !service.live.Load() {
		if err != nil {
			return nil, 0, err
		}
		return nil, 0, ErrRevoked
	}

	var responseTTL uint32
	if metadata.cacheable && metadata.ttl > 0 && service.configuration.MaxTTLSeconds > 0 {
		responseTTL = metadata.ttl
		if responseTTL > service.configuration.MaxTTLSeconds {
			responseTTL = service.configuration.MaxTTLSeconds
		}
	}

	if metadata.cacheable && metadata.ttl >= service.configuration.MinTTLSeconds && service.configuration.MaxTTLSeconds > 0 {
		ttl := responseTTL
		cacheNow, clockErr := service.now(ctx, slot)
		if clockErr != nil {
			return nil, 0, ErrClockUnavailable
		}
		if err := service.ensureLive(ctx); err != nil {
			return nil, 0, err
		}
		expires := cacheNow + uint64(ttl)*uint64(time.Second)
		if expires < cacheNow {
			return nil, 0, ErrClockUnavailable
		}
		putErr := service.writeCache(ctx, slot, cacheKey, CacheEntry{
			Response: normalized, StoredAt: cacheNow, ExpiresAt: expires,
		})
		if putErr != nil {
			if err := ctx.Err(); err != nil {
				return nil, 0, err
			}
			if err := service.ensureLive(ctx); err != nil {
				return nil, 0, err
			}
			// Cache write failure degrades gracefully without failing the DNS response.
		}
	}
	return normalized, responseTTL, nil
}

type upstreamOutcome struct {
	metadata   responseMetadata
	normalized []byte
	valid      bool
	fallback   bool
	err        error
}

func (service *Service) resolveWithStrategy(ctx context.Context, slot *requestSlot, query parsedQuery, outbound []byte, upstreams []Upstream, now uint64) (responseMetadata, []byte, error) {
	mode := service.configuration.upstreamMode()
	switch mode {
	case UpstreamModeParallel:
		if len(upstreams) > 1 {
			return service.resolveParallel(ctx, slot, query, outbound, upstreams, now)
		}
		return service.resolveSequential(ctx, slot, query, outbound, upstreams, now)
	case UpstreamModeFastest:
		if len(upstreams) > 1 {
			if service.shouldProbeFastest(upstreams, now) {
				return service.resolveParallel(ctx, slot, query, outbound, upstreams, now)
			}
			ordered := service.orderUpstreams(upstreams, now, true)
			return service.resolveSequential(ctx, slot, query, outbound, ordered, now)
		}
		return service.resolveSequential(ctx, slot, query, outbound, upstreams, now)
	default: // failover
		ordered := service.orderUpstreams(upstreams, now, false)
		return service.resolveSequential(ctx, slot, query, outbound, ordered, now)
	}
}

func (service *Service) shouldProbeFastest(upstreams []Upstream, now uint64) bool {
	if service.fastestCounter.Add(1)%32 == 1 {
		return true
	}
	service.statusMu.Lock()
	defer service.statusMu.Unlock()
	// A losing probe is canceled before it can record a latency. Once
	// this route has a healthy winner, sample the alternatives every
	// 32 misses instead of racing all endpoints on every request.
	for _, u := range upstreams {
		h := service.health[u.ID]
		if u.Enabled && h != nil && h.measured && now >= h.backoffUntilNS {
			return false
		}
	}
	return true
}

func (service *Service) orderUpstreams(upstreams []Upstream, now uint64, byLatency bool) []Upstream {
	if len(upstreams) <= 1 {
		return upstreams
	}
	type ranked struct {
		upstream Upstream
		origIdx  int
		inBack   bool
		backoff  uint64
		ewma     uint64
		measured bool
	}
	service.statusMu.Lock()
	items := make([]ranked, len(upstreams))
	for i, u := range upstreams {
		h := service.health[u.ID]
		item := ranked{upstream: u, origIdx: i}
		if h != nil {
			item.inBack = now < h.backoffUntilNS
			item.backoff = h.backoffUntilNS
			item.ewma = h.ewmaNS
			item.measured = h.measured
		}
		items[i] = item
	}
	service.statusMu.Unlock()

	sort.SliceStable(items, func(i, j int) bool {
		if items[i].inBack != items[j].inBack {
			return !items[i].inBack
		}
		if items[i].inBack && items[j].inBack {
			if items[i].backoff != items[j].backoff {
				return items[i].backoff < items[j].backoff
			}
			return items[i].origIdx < items[j].origIdx
		}
		if byLatency {
			if items[i].measured != items[j].measured {
				return items[i].measured
			}
			if items[i].measured && items[i].ewma != items[j].ewma {
				return items[i].ewma < items[j].ewma
			}
		}
		return items[i].origIdx < items[j].origIdx
	})

	ordered := make([]Upstream, len(items))
	for i, item := range items {
		ordered[i] = item.upstream
	}
	return ordered
}

func (service *Service) attemptUpstream(ctx context.Context, slot *requestSlot, query parsedQuery, outbound []byte, upstream Upstream, now uint64) upstreamOutcome {
	attemptCtx, attemptCancel := context.WithTimeout(ctx, upstreamTimeout(service.configuration))
	start := time.Now()
	wire, resolveErr, timedOut := service.resolve(attemptCtx, slot, upstream, outbound)
	elapsedNS := uint64(time.Since(start))
	attemptCancel()
	// Losing a parallel race or the last caller disconnecting says nothing
	// about the upstream's health. Only penalize an actual failure.
	if errors.Is(ctx.Err(), context.Canceled) {
		return upstreamOutcome{err: ctx.Err()}
	}
	if timedOut {
		service.recordFailure(upstream.ID, "timeout", now)
		if err := ctx.Err(); err != nil {
			return upstreamOutcome{err: err}
		}
		return upstreamOutcome{err: context.DeadlineExceeded}
	}
	if resolveErr != nil {
		service.recordFailure(upstream.ID, "failed", now)
		return upstreamOutcome{err: resolveErr}
	}
	metadata, normalized, validateErr := validateDNSResponse(query, wire)
	if validateErr != nil {
		service.recordFailure(upstream.ID, "invalid-response", now)
		return upstreamOutcome{err: validateErr}
	}
	// Transient upstream DNS errors (SERVFAIL=2, REFUSED=5) are valid DNS responses
	// that we can fall back to if no other upstream gives a better response.
	if metadata.rcode == 2 || metadata.rcode == 5 {
		service.recordSuccess(upstream.ID, elapsedNS)
		return upstreamOutcome{metadata: metadata, normalized: normalized, valid: true, fallback: true}
	}
	service.recordSuccess(upstream.ID, elapsedNS)
	return upstreamOutcome{metadata: metadata, normalized: normalized, valid: true}
}

func (service *Service) resolveSequential(ctx context.Context, slot *requestSlot, query parsedQuery, outbound []byte, upstreams []Upstream, now uint64) (responseMetadata, []byte, error) {
	var fallback *upstreamOutcome
	for _, upstream := range upstreams {
		if !upstream.Enabled {
			continue
		}
		outcome := service.attemptUpstream(ctx, slot, query, outbound, upstream, now)
		if outcome.valid && !outcome.fallback {
			return outcome.metadata, outcome.normalized, nil
		}
		if outcome.valid && outcome.fallback && fallback == nil {
			copyOutcome := outcome
			fallback = &copyOutcome
			continue
		}
		if err := ctx.Err(); err != nil {
			if fallback != nil {
				return fallback.metadata, fallback.normalized, nil
			}
			return responseMetadata{}, nil, err
		}
	}
	if fallback != nil {
		return fallback.metadata, fallback.normalized, nil
	}
	return responseMetadata{}, nil, ErrNoHealthyUpstream
}

func (service *Service) resolveParallel(ctx context.Context, slot *requestSlot, query parsedQuery, outbound []byte, upstreams []Upstream, now uint64) (responseMetadata, []byte, error) {
	var active []Upstream
	for _, u := range upstreams {
		if u.Enabled {
			active = append(active, u)
		}
	}
	if len(active) == 0 {
		return responseMetadata{}, nil, ErrNoHealthyUpstream
	}
	raceCtx, raceCancel := context.WithCancel(ctx)
	defer raceCancel()

	results := make(chan upstreamOutcome, len(active))
	for _, upstream := range active {
		// Reserve the call before starting the goroutine. The fastest
		// endpoint can finish before a slower goroutine is even scheduled.
		release := slot.beginCall()
		go func() {
			defer release()
			results <- service.attemptUpstream(raceCtx, slot, query, outbound, upstream, now)
		}()
	}

	var fallback *upstreamOutcome
	for remaining := len(active); remaining > 0; remaining-- {
		select {
		case outcome := <-results:
			if outcome.valid && !outcome.fallback {
				raceCancel()
				return outcome.metadata, outcome.normalized, nil
			}
			if outcome.valid && outcome.fallback && fallback == nil {
				copyOutcome := outcome
				fallback = &copyOutcome
			}
		case <-ctx.Done():
			if fallback != nil {
				return fallback.metadata, fallback.normalized, nil
			}
			return responseMetadata{}, nil, ctx.Err()
		}
	}
	if fallback != nil {
		return fallback.metadata, fallback.normalized, nil
	}
	return responseMetadata{}, nil, ErrNoHealthyUpstream
}

func (service *Service) now(ctx context.Context, slot *requestSlot) (uint64, error) {
	if local, ok := service.runtime.Clock.(processClock); ok {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		return local.Now(ctx)
	}
	// Compare against the most recent sample at invocation. Concurrent
	// host calls can finish in a different order without a clock rollback.
	service.clockMu.Lock()
	previous := service.lastNow
	service.clockMu.Unlock()
	now, err, _ := boundedHostCall(ctx, slot, func() (uint64, error) {
		return service.runtime.Clock.Now(ctx)
	})
	if err != nil {
		return 0, safeRuntimeError(err, ErrClockUnavailable)
	}
	service.clockMu.Lock()
	defer service.clockMu.Unlock()
	if now < previous {
		return 0, ErrClockUnavailable
	}
	service.lastNow = max(service.lastNow, now)
	return service.lastNow, nil
}

func (service *Service) ensureLive(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !service.live.Load() {
		return ErrRevoked
	}
	return nil
}

func (service *Service) beginRequest(parent context.Context) (context.Context, func(), error) {
	service.requestMu.Lock()
	if !service.live.Load() {
		service.requestMu.Unlock()
		return nil, nil, ErrRevoked
	}
	if service.requestCount == 0 {
		service.requestZero = make(chan struct{})
	}
	service.requestCount++
	root := service.requestCtx
	service.requestMu.Unlock()

	ctx, cancel := context.WithCancel(parent)
	stopRootCancel := context.AfterFunc(root, cancel)
	var once sync.Once
	release := func() {
		once.Do(func() {
			stopRootCancel()
			cancel()
			service.requestMu.Lock()
			service.requestCount--
			if service.requestCount == 0 {
				close(service.requestZero)
			}
			service.requestMu.Unlock()
		})
	}
	if err := ctx.Err(); err != nil {
		release()
		return nil, nil, err
	}
	return ctx, release, nil
}

type requestSlot struct {
	mu               sync.Mutex
	pending          uint64
	returnedToCaller bool
	released         bool
	release          func()
}

func newRequestSlot(release func()) *requestSlot {
	return &requestSlot{release: release}
}

func (slot *requestSlot) beginCall() func() {
	slot.mu.Lock()
	slot.pending++
	slot.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			slot.mu.Lock()
			slot.pending--
			shouldRelease := slot.returnedToCaller && slot.pending == 0 && !slot.released
			if shouldRelease {
				slot.released = true
			}
			slot.mu.Unlock()
			if shouldRelease {
				slot.release()
			}
		})
	}
}

func (slot *requestSlot) returned() {
	slot.mu.Lock()
	slot.returnedToCaller = true
	shouldRelease := slot.pending == 0 && !slot.released
	if shouldRelease {
		slot.released = true
	}
	slot.mu.Unlock()
	if shouldRelease {
		slot.release()
	}
}

type hostCallResult[T any] struct {
	value T
	err   error
}

type cacheGetResult struct {
	entry CacheEntry
	hit   bool
}

// Built-in cache methods only access bounded process memory. Preserve the
// cancellable host-call boundary for every injected implementation.
func (service *Service) readCache(ctx context.Context, slot *requestSlot, key string, now uint64) (cacheGetResult, error) {
	if local, ok := service.runtime.Cache.(*MemoryCache); ok {
		entry, hit, err := local.Get(ctx, key, now)
		return cacheGetResult{entry: entry, hit: hit}, err
	}
	result, err, _ := boundedHostCall(ctx, slot, func() (cacheGetResult, error) {
		entry, hit, err := service.runtime.Cache.Get(ctx, key, now)
		return cacheGetResult{entry: entry, hit: hit}, err
	})
	return result, err
}

func (service *Service) writeCache(ctx context.Context, slot *requestSlot, key string, entry CacheEntry) error {
	if local, ok := service.runtime.Cache.(*MemoryCache); ok {
		return local.Put(ctx, key, entry)
	}
	_, err, _ := boundedHostCall(ctx, slot, func() (struct{}, error) {
		entry.Response = append([]byte(nil), entry.Response...)
		return struct{}{}, service.runtime.Cache.Put(ctx, key, entry)
	})
	return err
}

func boundedHostCall[T any](ctx context.Context, slot *requestSlot, invoke func() (T, error)) (T, error, bool) {
	var zero T
	if err := ctx.Err(); err != nil {
		return zero, err, false
	}
	endCall := slot.beginCall()
	result := make(chan hostCallResult[T], 1)
	go func() {
		value, err := invoke()
		endCall()
		result <- hostCallResult[T]{value: value, err: err}
	}()
	select {
	case completed := <-result:
		return completed.value, completed.err, false
	case <-ctx.Done():
		return zero, ctx.Err(), true
	}
}

func (service *Service) resolve(ctx context.Context, slot *requestSlot, upstream Upstream, query []byte) ([]byte, error, bool) {
	return boundedHostCall(ctx, slot, func() ([]byte, error) {
		return service.runtime.Resolver.Resolve(ctx, ResolveRequest{Endpoint: upstream.Endpoint, DNSMessage: append([]byte(nil), query...), MaxBytes: MaxDNSResponseBytes})
	})
}

func (service *Service) recordSuccess(id string, elapsedNS uint64) {
	if !service.live.Load() {
		return
	}
	service.statusMu.Lock()
	defer service.statusMu.Unlock()
	if !service.live.Load() {
		return
	}
	for index := range service.statuses {
		if service.statuses[index].ID == id {
			service.statuses[index].Result = "healthy"
			break
		}
	}
	h := service.health[id]
	if h == nil {
		h = &upstreamHealth{}
		service.health[id] = h
	}
	h.consecutiveFailures = 0
	h.backoffUntilNS = 0
	if !h.measured {
		h.ewmaNS = elapsedNS
		h.measured = true
	} else {
		h.ewmaNS = (h.ewmaNS*3 + elapsedNS) / 4
	}
}

func (service *Service) recordFailure(id, result string, now uint64) {
	// Back off from failure time. A long upstream timeout can consume the
	// entire initial backoff if we reuse the timestamp from request start.
	if clock, ok := service.runtime.Clock.(processClock); ok {
		if ended, err := clock.Now(context.Background()); err == nil {
			now = ended
		}
	}
	if !service.live.Load() {
		return
	}
	service.statusMu.Lock()
	defer service.statusMu.Unlock()
	if !service.live.Load() {
		return
	}
	for index := range service.statuses {
		if service.statuses[index].ID == id {
			service.statuses[index].Result = result
			service.statuses[index].Failures++
			break
		}
	}
	h := service.health[id]
	if h == nil {
		h = &upstreamHealth{}
		service.health[id] = h
	}
	h.consecutiveFailures++
	shift := h.consecutiveFailures - 1
	if shift > 6 {
		shift = 6
	}
	backoff := initialBackoffNS << shift
	if backoff > maxBackoffNS {
		backoff = maxBackoffNS
	}
	h.backoffUntilNS = now + backoff
}

func (service *Service) updateStatus(id, result string, failed bool) {
	if failed {
		service.recordFailure(id, result, 0)
		return
	}
	service.recordSuccess(id, 0)
}

func (service *Service) Statuses() []UpstreamStatus {
	service.statusMu.Lock()
	defer service.statusMu.Unlock()
	return append([]UpstreamStatus(nil), service.statuses...)
}

func (service *Service) Close(ctx context.Context) error {
	service.closeOnce.Do(func() {
		service.live.Store(false)
		service.requestCancel()
		service.statusMu.Lock()
		for index := range service.statuses {
			service.statuses[index].Result = "revoked"
		}
		service.statusMu.Unlock()

		go func() {
			service.requestMu.Lock()
			requestZero := service.requestZero
			service.requestMu.Unlock()
			<-requestZero
			if closer, ok := service.runtime.Resolver.(io.Closer); ok {
				_ = closer.Close()
			}
			cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), time.Second)
			cleanupErr := service.runtime.Cache.Reset(cleanupCtx, "")
			cleanupCancel()
			if cleanupErr != nil {
				cleanupErr = safeRuntimeError(cleanupErr, ErrCacheUnavailable)
			}
			service.closeMu.Lock()
			service.closeErr = cleanupErr
			service.closeMu.Unlock()
			close(service.closeDone)
		}()
	})
	waitTimer := time.NewTimer(time.Second)
	defer waitTimer.Stop()
	select {
	case <-service.closeDone:
		service.closeMu.Lock()
		err := service.closeErr
		service.closeMu.Unlock()
		return err
	case <-ctx.Done():
		return ctx.Err()
	case <-waitTimer.C:
		return context.DeadlineExceeded
	}
}

func safeRuntimeError(err, fallback error) error {
	switch {
	case errors.Is(err, context.Canceled):
		return context.Canceled
	case errors.Is(err, context.DeadlineExceeded):
		return context.DeadlineExceeded
	case errors.Is(err, ErrRevoked):
		return ErrRevoked
	default:
		return fallback
	}
}

func cloneConfiguration(configuration Configuration) Configuration {
	upstreams := make([]Upstream, len(configuration.Upstreams))
	for i, u := range configuration.Upstreams {
		if len(u.Domains) > 0 {
			u.Domains = append([]string(nil), u.Domains...)
		}
		upstreams[i] = u
	}
	configuration.Upstreams = upstreams
	if configuration.ECSEnabled != nil {
		v := *configuration.ECSEnabled
		configuration.ECSEnabled = &v
	}
	if configuration.ECSIPv4Prefix != nil {
		v := *configuration.ECSIPv4Prefix
		configuration.ECSIPv4Prefix = &v
	}
	if configuration.ECSIPv6Prefix != nil {
		v := *configuration.ECSIPv6Prefix
		configuration.ECSIPv6Prefix = &v
	}
	if len(configuration.Hosts) > 0 {
		copied := make(map[string][]string, len(configuration.Hosts))
		for k, v := range configuration.Hosts {
			copied[k] = append([]string(nil), v...)
		}
		configuration.Hosts = copied
	}
	if len(configuration.Rewrites) > 0 {
		copied := make(map[string]string, len(configuration.Rewrites))
		for k, v := range configuration.Rewrites {
			copied[k] = v
		}
		configuration.Rewrites = copied
	}
	if len(configuration.BlockDomains) > 0 {
		configuration.BlockDomains = append([]string(nil), configuration.BlockDomains...)
	}
	return configuration
}
