package reversel4

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

// statusCollectionTimeout is the single GET /api/mappings budget shared by
// every enabled mapping lookup. Deadline or cancel degrades unfinished
// entries to unknown instead of blocking the catalog.
const statusCollectionTimeout = 5 * time.Second

// probeOperationTimeout bounds one on-demand backend health probe.
const probeOperationTimeout = 5 * time.Second

// maxConcurrentHostLookups bounds parallel host RPC fan-out in Statuses and
// recoverAll so large catalogs (up to MaxMappings) never spawn unbounded
// concurrent host calls.
const maxConcurrentHostLookups = 8

// recoveryScanInterval is the background retry period after the immediate
// activate scan. It is kept short relative to ordinary admin wait time and
// is package-internal; the external status SLA remains five seconds.
const recoveryScanInterval = time.Second

// recoveryAttemptTimeout bounds one recovery attempt's host I/O so a hung
// agent cannot stall the reconciler loop. Catalog load and commit hold
// service.mu only briefly, so Statuses and admin mutations do not wait on
// recovery RPCs.
const recoveryAttemptTimeout = 3 * time.Second

// Service orchestrates mapping records against two generic host effects: the
// entry-side host L4 rule and the host-managed reverse channel. Every mutation
// persists the durable catalog only after its host effects succeeded, and
// retries replay the same host operation ids, so partial failures converge
// without orphan rules or channels.
type Service struct {
	mu      sync.Mutex
	state   mappingState
	runtime *hostRuntime

	recoveryMu     sync.Mutex
	recoveryCancel context.CancelFunc
	recoveryDone   <-chan struct{}
}

func NewService(state mappingState, runtime *hostRuntime) (*Service, error) {
	if state == nil {
		return nil, errors.New("mapping state store is required")
	}
	return &Service{state: state, runtime: runtime}, nil
}

// runtimeAvailable reports whether host orchestration is currently usable.
// Read-only listing still works without it.
func (service *Service) runtimeAvailable() bool {
	return service != nil && service.runtime.available()
}

func nowRFC3339() string {
	return time.Now().UTC().Format(time.RFC3339Nano)
}

// List returns the durable catalog sorted stably by creation time / name / id.
func (service *Service) List(ctx context.Context) ([]Mapping, error) {
	if service == nil {
		return nil, ErrStateUnavailable
	}
	service.mu.Lock()
	defer service.mu.Unlock()
	snapshot, err := service.state.Load(ctx)
	if err != nil {
		return nil, err
	}
	mappings := snapshot.clone().Mappings
	sortMappings(mappings)
	return mappings, nil
}

// Status projects one mapping with its current reverse-channel connectivity
// and optional live telemetry. A disabled mapping is offline by construction;
// an enabled mapping without a session reference reports unknown until its
// first ensure succeeds.
func (service *Service) Status(ctx context.Context, id string) (MappingStatus, error) {
	if service == nil {
		return MappingStatus{}, ErrStateUnavailable
	}
	service.mu.Lock()
	snapshot, err := service.state.Load(ctx)
	service.mu.Unlock()
	if err != nil {
		return MappingStatus{}, err
	}
	mapping, ok := snapshot.mapping(id)
	if !ok {
		return MappingStatus{}, ErrMappingNotFound
	}
	return service.channelStatusFor(ctx, mapping)
}

// Probe triggers an active read-only exit-side backend reachability check for
// one mapping. When the host or exit agent does not support active probing, it
// returns a degraded ProbeResult with Supported=false rather than failing the
// catalog.
func (service *Service) Probe(ctx context.Context, id string) (ProbeResult, error) {
	if service == nil {
		return ProbeResult{}, ErrStateUnavailable
	}
	if ctx == nil {
		ctx = context.Background()
	}
	service.mu.Lock()
	snapshot, err := service.state.Load(ctx)
	service.mu.Unlock()
	if err != nil {
		return ProbeResult{}, err
	}
	mapping, ok := snapshot.mapping(id)
	if !ok {
		return ProbeResult{}, ErrMappingNotFound
	}
	if !mapping.Enabled {
		return ProbeResult{
			MappingID:    mapping.ID,
			ChannelState: ChannelOffline,
			Reachable:    false,
			Supported:    true,
			Error:        "mapping is disabled",
		}, nil
	}
	if mapping.SessionRef == "" {
		return ProbeResult{
			MappingID:    mapping.ID,
			ChannelState: ChannelUnknown,
			Reachable:    false,
			Supported:    true,
			Error:        "reverse channel is not established",
		}, nil
	}
	if !service.runtimeAvailable() {
		return ProbeResult{}, ErrHostRuntimeUnavailable
	}

	probeCtx, cancel := context.WithTimeout(ctx, probeOperationTimeout)
	defer cancel()

	backends := mapping.effectiveBackends()
	req := pluginsdk.ChannelReverseRequest{
		Action:      pluginsdk.ChannelReverseActionProbe,
		SessionRef:  mapping.SessionRef,
		Protocol:    mapping.Protocol,
		BackendHost: mapping.BackendHost,
		BackendPort: mapping.BackendPort,
	}
	if len(backends) > 1 {
		req.Backends = toSDKChannelBackends(backends)
	}

	session, err := service.runtime.probeChannel(probeCtx, req)
	if err != nil {
		if errors.Is(err, ErrHostRejectedRequest) {
			// A legacy v0.16 host rejects action="probe" or include_telemetry
			// with a generic "plugin host resource request is invalid" error.
			// Verify session existence/state via channelStatus (which retries
			// without include_telemetry) and degrade cleanly to Supported=false.
			statusSession, statusErr := service.runtime.channelStatus(probeCtx, mapping.SessionRef)
			if statusErr == nil {
				return ProbeResult{
					MappingID:    mapping.ID,
					ChannelState: channelStateNormalize(statusSession.State),
					Reachable:    false,
					Supported:    false,
					Error:        "node does not support active backend probe",
					Telemetry:    statusSession.Telemetry,
					Capabilities: statusSession.Capabilities,
				}, nil
			}
			if isUnsupportedProbeError(err) {
				return ProbeResult{
					MappingID:    mapping.ID,
					ChannelState: ChannelUnknown,
					Reachable:    false,
					Supported:    false,
					Error:        "node does not support active backend probe",
				}, nil
			}
			return ProbeResult{
				MappingID:    mapping.ID,
				ChannelState: ChannelOffline,
				Reachable:    false,
				Supported:    true,
				Error:        safeHostText(err.Error()),
			}, nil
		}
		return ProbeResult{}, err
	}

	result := ProbeResult{
		MappingID:    mapping.ID,
		ChannelState: channelStateNormalize(session.State),
		Telemetry:    session.Telemetry,
		Capabilities: session.Capabilities,
		Supported:    true,
	}
	if session.BackendHealth != nil {
		result.Reachable = session.BackendHealth.Reachable
		result.LatencyMS = session.BackendHealth.LatencyMS
		result.Error = safeHostText(session.BackendHealth.Error)
		result.CheckedAt = session.BackendHealth.CheckedAt
		result.ActiveBackend = session.BackendHealth.ActiveBackend
		if session.BackendHealth.Supported != nil {
			result.Supported = *session.BackendHealth.Supported
		}
	} else {
		result.Supported = false
		if session.LastError != "" {
			result.Error = safeHostText(session.LastError)
		} else {
			result.Error = "node does not support active backend probe"
		}
	}
	if result.Error == "" && session.LastError != "" && !result.Reachable {
		result.Error = safeHostText(session.LastError)
	}
	return result, nil
}

// Statuses projects the whole catalog with per-mapping reverse-channel
// connectivity for the management page. Enabled mappings are looked up with
// bounded concurrency under one five-second budget; a failing, canceled, or
// timed-out lookup degrades only that mapping to unknown.
func (service *Service) Statuses(ctx context.Context) ([]MappingStatus, error) {
	if service == nil {
		return nil, ErrStateUnavailable
	}
	if ctx == nil {
		ctx = context.Background()
	}
	service.mu.Lock()
	snapshot, err := service.state.Load(ctx)
	service.mu.Unlock()
	if err != nil {
		return nil, err
	}
	mappings := snapshot.clone().Mappings
	sortMappings(mappings)

	statuses := make([]MappingStatus, len(mappings))
	filled := make([]bool, len(mappings))
	type lookupJob struct {
		index   int
		mapping Mapping
	}
	jobs := make([]lookupJob, 0, len(mappings))
	for index, mapping := range mappings {
		if mapping.Enabled && mapping.SessionRef != "" && service.runtimeAvailable() {
			jobs = append(jobs, lookupJob{index: index, mapping: mapping})
			continue
		}
		status, _ := service.lookupChannelStatus(ctx, mapping)
		statuses[index] = status
		filled[index] = true
	}
	if len(jobs) == 0 {
		return statuses, nil
	}

	lookupCtx, cancel := context.WithTimeout(ctx, statusCollectionTimeout)
	defer cancel()
	type lookupResult struct {
		index  int
		status MappingStatus
	}
	jobCh := make(chan lookupJob, len(jobs))
	for _, job := range jobs {
		jobCh <- job
	}
	close(jobCh)

	results := make(chan lookupResult, len(jobs))
	workerCount := len(jobs)
	if workerCount > maxConcurrentHostLookups {
		workerCount = maxConcurrentHostLookups
	}
	for i := 0; i < workerCount; i++ {
		go func() {
			for job := range jobCh {
				if lookupCtx.Err() != nil {
					return
				}
				status, _ := service.lookupChannelStatus(lookupCtx, job.mapping)
				results <- lookupResult{index: job.index, status: status}
			}
		}()
	}

	remaining := len(jobs)
	for remaining > 0 {
		select {
		case got := <-results:
			statuses[got.index] = got.status
			filled[got.index] = true
			remaining--
		case <-lookupCtx.Done():
			remaining = 0
		}
	}
	if lookupCtx.Err() != nil {
	drainStatusResults:
		for {
			select {
			case got := <-results:
				statuses[got.index] = got.status
				filled[got.index] = true
			default:
				break drainStatusResults
			}
		}
		for _, job := range jobs {
			if filled[job.index] {
				continue
			}
			statuses[job.index] = MappingStatus{
				Mapping:      job.mapping,
				ChannelState: ChannelUnknown,
				LastError:    statusLookupLastError(lookupCtx.Err()),
			}
		}
	}
	return statuses, nil
}

// channelStatusFor derives the management-page connectivity projection of one
// durable mapping record.
func (service *Service) channelStatusFor(ctx context.Context, mapping Mapping) (MappingStatus, error) {
	return service.lookupChannelStatus(ctx, mapping)
}

// lookupChannelStatus projects one mapping's live reverse-channel state.
// Host lookup errors are returned for single-item Status callers; Statuses
// keeps the unknown projection and bounded LastError instead.
func (service *Service) lookupChannelStatus(ctx context.Context, mapping Mapping) (MappingStatus, error) {
	status := MappingStatus{Mapping: mapping, ChannelState: ChannelUnknown}
	switch {
	case !mapping.Enabled:
		status.ChannelState = ChannelOffline
		return status, nil
	case mapping.SessionRef == "":
		return status, nil
	case !service.runtimeAvailable():
		status.LastError = statusLookupLastError(ErrHostRuntimeUnavailable)
		return status, nil
	default:
		session, err := service.runtime.channelStatus(ctx, mapping.SessionRef)
		if err != nil {
			if errors.Is(err, ErrHostRejectedRequest) {
				status.ChannelState = ChannelOffline
				status.LastError = "reverse channel session is gone"
				return status, nil
			}
			status.LastError = statusLookupLastError(err)
			return status, err
		}
		status.ChannelState = channelStateNormalize(session.State)
		status.LastError = safeHostText(session.LastError)
		status.Telemetry = session.Telemetry
		status.BackendHealth = session.BackendHealth
		status.Capabilities = session.Capabilities
		return status, nil
	}
}

func statusLookupLastError(err error) string {
	kind := "host-error"
	message := "channel status is unavailable"
	if err != nil {
		switch {
		case errors.Is(err, context.DeadlineExceeded):
			kind = "timeout"
		case errors.Is(err, context.Canceled):
			kind = "cancel"
		}
		message = err.Error()
	}
	return safeHostText(kind + ": " + message)
}

// Create provisions a new mapping: establish the reverse channel first, then
// point a host L4 rule at the returned entry-side bridge endpoint. On transient
// rule failure, the durable channel outcome stays replayable for retries; on
// permanent host rejection (such as a port conflict), an unreferenced orphan
// channel session is deterministically torn down.
func (service *Service) Create(ctx context.Context, mapping Mapping) (Mapping, error) {
	if service == nil {
		return Mapping{}, ErrStateUnavailable
	}
	mapping.normalize()
	mapping.RuleRef, mapping.SessionRef, mapping.BridgeHost, mapping.BridgePort = "", "", "", 0
	mapping.Enabled = true
	mapping.Revision = 0
	mapping.RecoveryGeneration = 0
	mapping.PendingRuleClears = nil
	mapping.ListenHost = mapping.effectiveListenHost()
	now := nowRFC3339()
	mapping.CreatedAt = now
	mapping.UpdatedAt = now
	assignID := mapping.ID == ""
	if !assignID {
		if err := mapping.Validate(); err != nil {
			return Mapping{}, err
		}
	}
	service.mu.Lock()
	defer service.mu.Unlock()
	snapshot, err := service.state.Load(ctx)
	if err != nil {
		return Mapping{}, err
	}
	if assignID {
		id, err := allocateMappingID(snapshot)
		if err != nil {
			return Mapping{}, err
		}
		mapping.ID = id
		if err := mapping.Validate(); err != nil {
			return Mapping{}, err
		}
	} else if _, exists := snapshot.mapping(mapping.ID); exists {
		return Mapping{}, ErrMappingExists
	}
	if len(snapshot.Mappings) >= MaxMappings {
		return Mapping{}, fmt.Errorf("%w: mappings maximum is %d", ErrBoundExceeded, MaxMappings)
	}
	if err := checkListenConflict(mapping, snapshot.Mappings); err != nil {
		return Mapping{}, err
	}
	revision := snapshot.Revision + 1
	session, err := service.ensureChannelFor(ctx, mapping, "", revision)
	if err != nil {
		return Mapping{}, err
	}
	rule, err := service.runtime.createRule(ctx, mutationOperationKey(ctx, "rule.create", mapping, revision), ruleRequestForCreate(mapping, session))
	if err != nil {
		if errors.Is(err, ErrHostRejectedRequest) && !sessionReferencedBySnapshot(snapshot, session.SessionRef, "") {
			service.cleanupOrphanChannel(ctx, mapping, session.SessionRef, revision)
		}
		return Mapping{}, err
	}
	created := mapping
	created.SessionRef = session.SessionRef
	created.BridgeHost, created.BridgePort = session.BridgeHost, session.BridgePort
	created.RuleRef = rule.RuleRef
	created.Revision = revision
	return created, service.commit(ctx, snapshot, created, nil)
}

func sessionReferencedBySnapshot(snapshot mappingStateSnapshot, sessionRef, excludeID string) bool {
	if sessionRef == "" {
		return false
	}
	for _, existing := range snapshot.Mappings {
		if existing.ID == excludeID {
			continue
		}
		if existing.SessionRef == sessionRef {
			return true
		}
	}
	return false
}

func (service *Service) cleanupOrphanChannel(ctx context.Context, mapping Mapping, sessionRef string, revision uint64) {
	if sessionRef == "" || !service.runtimeAvailable() {
		return
	}
	cleanupCtx, cancel := recoveryWorkContext(ctx)
	defer cancel()
	opKey := mutationOperationKey(ctx, "channel.rollback", mapping, revision)
	_ = service.runtime.teardownChannel(cleanupCtx, opKey, sessionRef)
}

// Update applies a new specification to an existing mapping. The client
// supplies only the user-facing spec; ownership references come from the
// durable record.
func (service *Service) Update(ctx context.Context, spec Mapping) (Mapping, error) {
	if service == nil {
		return Mapping{}, ErrStateUnavailable
	}
	service.mu.Lock()
	defer service.mu.Unlock()
	snapshot, err := service.state.Load(ctx)
	if err != nil {
		return Mapping{}, err
	}
	existing, ok := snapshot.mapping(spec.ID)
	if !ok {
		return Mapping{}, ErrMappingNotFound
	}
	updated := spec
	updated.normalize()
	updated.ListenHost = updated.effectiveListenHost()
	updated.Enabled = existing.Enabled
	updated.RuleRef, updated.SessionRef = existing.RuleRef, existing.SessionRef
	updated.BridgeHost, updated.BridgePort = existing.BridgeHost, existing.BridgePort
	updated.Revision = existing.Revision
	updated.RecoveryGeneration = existing.RecoveryGeneration
	updated.PendingRuleClears = existing.PendingRuleClears.clone()
	updated.CreatedAt = existing.CreatedAt
	updated.UpdatedAt = existing.UpdatedAt
	if err := updated.Validate(); err != nil {
		return Mapping{}, err
	}
	if updated.sameUserSpec(existing) {
		return existing.Clone(), nil
	}
	if err := checkListenConflict(updated, snapshot.Mappings); err != nil {
		return Mapping{}, err
	}
	revision := existing.Revision + 1
	updated.Revision = revision
	updated.UpdatedAt = nowRFC3339()

	// Metadata-only changes (note / tags) do not require re-syncing host effects.
	if updated.sameHostSpec(existing) {
		return updated, service.commit(ctx, snapshot, updated, nil)
	}

	entryMoved := updated.EntryAgentID != existing.EntryAgentID
	ownersMoved := entryMoved || updated.ExitAgentID != existing.ExitAgentID

	if !existing.Enabled {
		// The channel is torn down and the rule disabled; the new spec is
		// applied by the next enable, which re-ensures and re-points the rule.
		if entryMoved && existing.RuleRef != "" {
			if err := service.runtime.deleteRule(ctx, mutationOperationKey(ctx, "rule.delete", updated, revision), ruleRefRequest(existing.RuleRef, existing.EntryAgentID)); err != nil && !errors.Is(err, ErrHostRejectedRequest) {
				return Mapping{}, err
			}
		}
		if entryMoved {
			updated.RuleRef, updated.BridgeHost, updated.BridgePort = "", "", 0
			updated.PendingRuleClears = nil
		} else if existing.RuleRef != "" {
			updated.PendingRuleClears = mergePendingRuleClears(existing.PendingRuleClears, existing, updated)
		}
		return updated, service.commit(ctx, snapshot, updated, nil)
	}

	reattach := ""
	if !ownersMoved {
		reattach = existing.SessionRef
	} else if existing.SessionRef != "" {
		if err := service.runtime.teardownChannel(ctx, mutationOperationKey(ctx, "channel.teardown", updated, revision), existing.SessionRef); err != nil && !errors.Is(err, ErrHostRejectedRequest) {
			return Mapping{}, err
		}
	}
	session, err := service.ensureChannelFor(ctx, updated, reattach, revision)
	if err != nil {
		return Mapping{}, err
	}
	updated.SessionRef = session.SessionRef
	updated.BridgeHost, updated.BridgePort = session.BridgeHost, session.BridgePort

	switch {
	case entryMoved:
		if existing.RuleRef != "" {
			if err := service.runtime.deleteRule(ctx, mutationOperationKey(ctx, "rule.delete", updated, revision), ruleRefRequest(existing.RuleRef, existing.EntryAgentID)); err != nil && !errors.Is(err, ErrHostRejectedRequest) {
				return Mapping{}, err
			}
		}
		rule, err := service.runtime.createRule(ctx, mutationOperationKey(ctx, "rule.create", updated, revision), ruleRequestForCreate(updated, session))
		if err != nil {
			if errors.Is(err, ErrHostRejectedRequest) && ownersMoved && !sessionReferencedBySnapshot(snapshot, session.SessionRef, existing.ID) {
				service.cleanupOrphanChannel(ctx, updated, session.SessionRef, revision)
			}
			return Mapping{}, err
		}
		updated.RuleRef = rule.RuleRef
	case existing.RuleRef == "":
		rule, err := service.runtime.createRule(ctx, mutationOperationKey(ctx, "rule.create", updated, revision), ruleRequestForCreate(updated, session))
		if err != nil {
			return Mapping{}, err
		}
		updated.RuleRef = rule.RuleRef
	default:
		request := ruleRequestFor(updated, &existing, session)
		request.RuleRef = existing.RuleRef
		enabled := true
		request.Enabled = &enabled
		if _, err := service.runtime.updateRule(ctx, mutationOperationKey(ctx, "rule.update", updated, revision), request); err != nil {
			if errors.Is(err, ErrHostRejectedRequest) {
				rule, createErr := service.runtime.createRule(ctx, mutationOperationKey(ctx, "rule.create", updated, revision), ruleRequestForCreate(updated, session))
				if createErr != nil {
					return Mapping{}, createErr
				}
				updated.RuleRef = rule.RuleRef
				break
			}
			return Mapping{}, err
		}
	}
	updated.PendingRuleClears = nil
	return updated, service.commit(ctx, snapshot, updated, nil)
}

// SetEnabled disables or re-enables one mapping. Disabling keeps the record
// and the (disabled) rule but tears the reverse channel down; enabling
// re-ensures the channel and re-points or recreates the rule.
func (service *Service) SetEnabled(ctx context.Context, id string, enabled bool) (Mapping, error) {
	if service == nil {
		return Mapping{}, ErrStateUnavailable
	}
	service.mu.Lock()
	defer service.mu.Unlock()
	snapshot, err := service.state.Load(ctx)
	if err != nil {
		return Mapping{}, err
	}
	existing, ok := snapshot.mapping(id)
	if !ok {
		return Mapping{}, ErrMappingNotFound
	}
	if existing.Enabled == enabled {
		return existing, nil
	}
	revision := existing.Revision + 1
	updated := existing
	updated.Revision = revision
	updated.UpdatedAt = nowRFC3339()

	if !enabled {
		if existing.SessionRef != "" {
			if err := service.runtime.teardownChannel(ctx, mutationOperationKey(ctx, "channel.teardown", updated, revision), existing.SessionRef); err != nil && !errors.Is(err, ErrHostRejectedRequest) {
				return Mapping{}, err
			}
		}
		if existing.RuleRef != "" {
			if _, err := service.runtime.setRuleEnabled(ctx, mutationOperationKey(ctx, "rule.disable", updated, revision), ruleRefRequest(existing.RuleRef, existing.EntryAgentID), false); err != nil && !errors.Is(err, ErrHostRejectedRequest) {
				return Mapping{}, err
			}
		}
		updated.Enabled = false
		updated.BridgeHost, updated.BridgePort = "", 0
		return updated, service.commit(ctx, snapshot, updated, nil)
	}

	session, err := service.ensureChannelFor(ctx, existing, existing.SessionRef, revision)
	if err != nil {
		return Mapping{}, err
	}
	updated.SessionRef = session.SessionRef
	updated.BridgeHost, updated.BridgePort = session.BridgeHost, session.BridgePort
	if existing.RuleRef == "" {
		rule, err := service.runtime.createRule(ctx, mutationOperationKey(ctx, "rule.create", updated, revision), ruleRequestForCreate(updated, session))
		if err != nil {
			return Mapping{}, err
		}
		updated.RuleRef = rule.RuleRef
	} else {
		request := ruleRequestFor(updated, nil, session)
		request.RuleRef = existing.RuleRef
		enabledFlag := true
		request.Enabled = &enabledFlag
		if _, err := service.runtime.updateRule(ctx, mutationOperationKey(ctx, "rule.update", updated, revision), request); err != nil {
			if !errors.Is(err, ErrHostRejectedRequest) {
				return Mapping{}, err
			}
			rule, createErr := service.runtime.createRule(ctx, mutationOperationKey(ctx, "rule.create", updated, revision), ruleRequestForCreate(updated, session))
			if createErr != nil {
				return Mapping{}, createErr
			}
			updated.RuleRef = rule.RuleRef
		}
	}
	updated.Enabled = true
	updated.PendingRuleClears = nil
	return updated, service.commit(ctx, snapshot, updated, nil)
}

// Delete releases both host effects and removes the record. Rejected requests
// that mean the target is already gone clear the reference and continue, so
// the delete path is re-runnable after partial failures and leaves no orphan
// rule or channel behind.
func (service *Service) Delete(ctx context.Context, id string) error {
	if service == nil {
		return ErrStateUnavailable
	}
	service.mu.Lock()
	defer service.mu.Unlock()
	snapshot, err := service.state.Load(ctx)
	if err != nil {
		return err
	}
	existing, ok := snapshot.mapping(id)
	if !ok {
		return nil
	}
	revision := existing.Revision + 1
	if existing.SessionRef != "" {
		if err := service.runtime.teardownChannel(ctx, mutationOperationKey(ctx, "channel.teardown", existing, revision), existing.SessionRef); err != nil && !errors.Is(err, ErrHostRejectedRequest) {
			return err
		}
	}
	if existing.RuleRef != "" {
		if err := service.runtime.deleteRule(ctx, mutationOperationKey(ctx, "rule.delete", existing, revision), ruleRefRequest(existing.RuleRef, existing.EntryAgentID)); err != nil && !errors.Is(err, ErrHostRejectedRequest) {
			return err
		}
	}
	return service.commit(ctx, snapshot, Mapping{}, &existing.ID)
}

// startRecovery launches one immediate catalog scan and a periodic retry
// loop. Activate must return without waiting for host I/O; Stop cancels the
// loop and waits for in-flight attempts to observe the cancel.
func (service *Service) startRecovery() {
	if service == nil {
		return
	}
	service.stopRecovery()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	service.recoveryMu.Lock()
	service.recoveryCancel = cancel
	service.recoveryDone = done
	service.recoveryMu.Unlock()
	go func() {
		defer close(done)
		service.recoveryLoop(ctx)
	}()
}

func (service *Service) stopRecovery() {
	if service == nil {
		return
	}
	service.recoveryMu.Lock()
	cancel := service.recoveryCancel
	done := service.recoveryDone
	service.recoveryCancel = nil
	service.recoveryDone = nil
	service.recoveryMu.Unlock()
	if cancel != nil {
		cancel()
	}
	if done != nil {
		<-done
	}
}

func (service *Service) recoveryLoop(ctx context.Context) {
	service.recoverAll(ctx)
	ticker := time.NewTicker(recoveryScanInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			service.recoverAll(ctx)
		}
	}
}

func (service *Service) recoverAll(ctx context.Context) {
	if service == nil || !service.runtimeAvailable() {
		return
	}
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return
		}
	}
	service.mu.Lock()
	snapshot, err := service.state.Load(ctx)
	service.mu.Unlock()
	if err != nil {
		return
	}
	enabledIDs := make([]string, 0, len(snapshot.Mappings))
	for _, mapping := range snapshot.Mappings {
		if mapping.Enabled {
			enabledIDs = append(enabledIDs, mapping.ID)
		}
	}
	if len(enabledIDs) == 0 {
		return
	}
	workerCount := len(enabledIDs)
	if workerCount > maxConcurrentHostLookups {
		workerCount = maxConcurrentHostLookups
	}
	idCh := make(chan string, len(enabledIDs))
	for _, id := range enabledIDs {
		idCh <- id
	}
	close(idCh)

	var wg sync.WaitGroup
	wg.Add(workerCount)
	for i := 0; i < workerCount; i++ {
		go func() {
			defer wg.Done()
			for id := range idCh {
				if ctx != nil && ctx.Err() != nil {
					return
				}
				_ = service.recoverMapping(ctx, id)
			}
		}()
	}
	wg.Wait()
}

func (service *Service) recoverMapping(ctx context.Context, id string) error {
	if service == nil {
		return ErrStateUnavailable
	}
	if !service.runtimeAvailable() {
		return nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	attemptCtx, cancel := context.WithTimeout(ctx, recoveryAttemptTimeout)
	defer cancel()

	mapping, ok, err := service.loadMapping(attemptCtx, id)
	if err != nil {
		return err
	}
	if !ok || !mapping.Enabled {
		return nil
	}

	needed, err := service.mappingNeedsRecovery(attemptCtx, mapping)
	if err != nil {
		return err
	}
	if !needed {
		return nil
	}

	claimed, ok, err := service.claimRecoveryAttempt(attemptCtx, mapping)
	if err != nil || !ok {
		return err
	}

	attempted := claimed
	session, err := service.ensureChannelRecovery(attemptCtx, claimed)
	if err != nil {
		return service.compensateClaimedRecovery(ctx, claimed, attempted, err)
	}
	attempted.SessionRef = session.SessionRef
	attempted.BridgeHost, attempted.BridgePort = session.BridgeHost, session.BridgePort
	if err := service.alignRecoveredRule(attemptCtx, &attempted, session); err != nil {
		return service.compensateClaimedRecovery(ctx, claimed, attempted, err)
	}
	return service.commitRecoveredMapping(attemptCtx, claimed, attempted)
}

// recoveryWorkContext keeps catalog reload and stale-effect teardown usable
// after a claimed attempt's deadline or cancel. Live contexts are reused.
func recoveryWorkContext(ctx context.Context) (context.Context, context.CancelFunc) {
	if ctx == nil {
		ctx = context.Background()
	}
	if ctx.Err() == nil {
		return ctx, func() {}
	}
	return context.WithTimeout(context.WithoutCancel(ctx), recoveryAttemptTimeout)
}

func (service *Service) compensateClaimedRecovery(parent context.Context, claimed, attempted Mapping, cause error) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(parent), recoveryAttemptTimeout)
	defer cancel()
	current, ok, err := service.loadMapping(ctx, claimed.ID)
	if err != nil {
		return cause
	}
	if ok && current.Enabled && current.Revision == claimed.Revision && current.RecoveryGeneration == claimed.RecoveryGeneration {
		return cause
	}
	if err := service.abandonStaleRecovery(ctx, attempted, current, ok); err != nil {
		if cause == nil {
			return err
		}
		return errors.Join(cause, err)
	}
	return nil
}

func (service *Service) loadMapping(ctx context.Context, id string) (Mapping, bool, error) {
	service.mu.Lock()
	defer service.mu.Unlock()
	snapshot, err := service.state.Load(ctx)
	if err != nil {
		return Mapping{}, false, err
	}
	mapping, ok := snapshot.mapping(id)
	return mapping, ok, nil
}

func (service *Service) claimRecoveryAttempt(ctx context.Context, observed Mapping) (Mapping, bool, error) {
	service.mu.Lock()
	defer service.mu.Unlock()
	snapshot, err := service.state.Load(ctx)
	if err != nil {
		return Mapping{}, false, err
	}
	current, ok := snapshot.mapping(observed.ID)
	if !ok || !current.Enabled || current.Revision != observed.Revision || current.RecoveryGeneration != observed.RecoveryGeneration {
		return Mapping{}, false, nil
	}
	current.RecoveryGeneration++
	if err := service.commit(ctx, snapshot, current, nil); err != nil {
		return Mapping{}, false, err
	}
	return current, true, nil
}

func (service *Service) commitRecoveredMapping(ctx context.Context, claimed, restored Mapping) error {
	commitCtx, cancel := recoveryWorkContext(ctx)
	defer cancel()
	service.mu.Lock()
	snapshot, err := service.state.Load(commitCtx)
	if err != nil {
		service.mu.Unlock()
		return err
	}
	current, ok := snapshot.mapping(claimed.ID)
	if !ok || !current.Enabled || current.Revision != claimed.Revision || current.RecoveryGeneration != claimed.RecoveryGeneration {
		service.mu.Unlock()
		return service.abandonStaleRecovery(commitCtx, restored, current, ok)
	}
	err = service.commit(commitCtx, snapshot, restored, nil)
	service.mu.Unlock()
	return err
}

func (service *Service) abandonStaleRecovery(ctx context.Context, attempted, current Mapping, exists bool) error {
	workCtx, cancel := recoveryWorkContext(ctx)
	defer cancel()
	if !exists {
		return service.discardRecoveredHostEffects(workCtx, attempted, true)
	}
	if !current.Enabled {
		if err := service.discardRecoveredHostEffects(workCtx, attempted, false); err != nil {
			return err
		}
		if current.SessionRef != "" && current.SessionRef != attempted.SessionRef {
			if err := service.discardRecoveredHostEffects(workCtx, current, false); err != nil {
				return err
			}
		}
		return nil
	}
	if err := service.discardDivergentRecoveredHostEffects(workCtx, attempted, current); err != nil {
		return err
	}
	return service.realignHostToMapping(workCtx, current)
}

// discardDivergentRecoveredHostEffects tears down a claimed recovery's
// session and rule only when they no longer match the latest durable
// mapping, so an owner-move Update is not left with the old channel or an
// extra L4 rule.
func (service *Service) discardDivergentRecoveredHostEffects(ctx context.Context, attempted, current Mapping) error {
	divergent := attempted
	if attempted.SessionRef == current.SessionRef {
		divergent.SessionRef = ""
	}
	if attempted.RuleRef == current.RuleRef {
		divergent.RuleRef = ""
	}
	if divergent.SessionRef == "" && divergent.RuleRef == "" {
		return nil
	}
	return service.discardRecoveredHostEffects(ctx, divergent, true)
}

func (service *Service) discardRecoveredHostEffects(ctx context.Context, mapping Mapping, removeRule bool) error {
	if mapping.SessionRef != "" {
		operation := recoveryOperationKey("channel.teardown", mapping.ID, mapping.Revision, mapping.RecoveryGeneration)
		if err := service.runtime.teardownChannel(ctx, operation, mapping.SessionRef); err != nil && !errors.Is(err, ErrHostRejectedRequest) {
			return err
		}
	}
	if mapping.RuleRef == "" {
		return nil
	}
	if removeRule {
		operation := recoveryOperationKey("rule.delete", mapping.ID, mapping.Revision, mapping.RecoveryGeneration)
		if err := service.runtime.deleteRule(ctx, operation, ruleRefRequest(mapping.RuleRef, mapping.EntryAgentID)); err != nil && !errors.Is(err, ErrHostRejectedRequest) {
			return err
		}
		return nil
	}
	operation := recoveryOperationKey("rule.disable", mapping.ID, mapping.Revision, mapping.RecoveryGeneration)
	if _, err := service.runtime.setRuleEnabled(ctx, operation, ruleRefRequest(mapping.RuleRef, mapping.EntryAgentID), false); err != nil && !errors.Is(err, ErrHostRejectedRequest) {
		return err
	}
	return nil
}

func (service *Service) realignHostToMapping(ctx context.Context, mapping Mapping) error {
	attempted := mapping
	session, err := service.ensureChannelRecovery(ctx, mapping)
	if err != nil {
		return service.compensateClaimedRecovery(ctx, mapping, attempted, err)
	}
	attempted.SessionRef = session.SessionRef
	attempted.BridgeHost, attempted.BridgePort = session.BridgeHost, session.BridgePort
	if err := service.alignRecoveredRule(ctx, &attempted, session); err != nil {
		return service.compensateClaimedRecovery(ctx, mapping, attempted, err)
	}
	commitCtx, cancel := recoveryWorkContext(ctx)
	defer cancel()
	service.mu.Lock()
	snapshot, err := service.state.Load(commitCtx)
	if err != nil {
		service.mu.Unlock()
		return service.compensateClaimedRecovery(ctx, mapping, attempted, err)
	}
	current, ok := snapshot.mapping(mapping.ID)
	if !ok || !current.Enabled || current.Revision != mapping.Revision || current.RecoveryGeneration != mapping.RecoveryGeneration {
		service.mu.Unlock()
		return service.abandonStaleRecovery(commitCtx, attempted, current, ok)
	}
	err = service.commit(commitCtx, snapshot, attempted, nil)
	service.mu.Unlock()
	if err != nil {
		return service.compensateClaimedRecovery(ctx, mapping, attempted, err)
	}
	return nil
}

func (service *Service) mappingNeedsRecovery(ctx context.Context, mapping Mapping) (bool, error) {
	if mapping.SessionRef == "" || mapping.RuleRef == "" {
		return true, nil
	}
	session, err := service.runtime.channelStatus(ctx, mapping.SessionRef)
	if err != nil {
		if errors.Is(err, ErrHostRejectedRequest) {
			return true, nil
		}
		return false, err
	}
	if channelStateNormalize(session.State) != ChannelOnline {
		return true, nil
	}
	if session.BridgeHost != "" && session.BridgePort > 0 &&
		(session.BridgeHost != mapping.BridgeHost || session.BridgePort != mapping.BridgePort) {
		return true, nil
	}
	return false, nil
}

func toSDKChannelBackends(targets []BackendTarget) []pluginsdk.ChannelReverseBackend {
	out := make([]pluginsdk.ChannelReverseBackend, 0, len(targets))
	for _, target := range targets {
		out = append(out, pluginsdk.ChannelReverseBackend{Host: target.Host, Port: target.Port})
	}
	return out
}

func channelEnsureRequest(mapping Mapping, sessionRef string) pluginsdk.ChannelReverseRequest {
	request := pluginsdk.ChannelReverseRequest{
		Action:       pluginsdk.ChannelReverseActionEnsure,
		EntryAgentID: mapping.EntryAgentID,
		ExitAgentID:  mapping.ExitAgentID,
		Protocol:     mapping.Protocol,
		BackendHost:  mapping.BackendHost,
		BackendPort:  mapping.BackendPort,
		RelayChain:   append([]int(nil), mapping.RelayChain...),
		SessionRef:   sessionRef,
	}
	backends := mapping.effectiveBackends()
	if len(backends) > 1 {
		request.Backends = toSDKChannelBackends(backends)
		request.LoadBalancingStrategy = mapping.effectiveLoadBalancing()
	} else if mapping.LoadBalancing != "" && mapping.LoadBalancing != LoadBalancingFailover {
		request.LoadBalancingStrategy = mapping.LoadBalancing
	}
	return request
}

func (service *Service) ensureChannelRecovery(ctx context.Context, mapping Mapping) (channelSession, error) {
	request := channelEnsureRequest(mapping, mapping.SessionRef)
	if err := request.Validate(); err != nil {
		return channelSession{}, fmt.Errorf("%w: %v", ErrInvalidMapping, err)
	}
	operation := recoveryOperationKey("channel.ensure", mapping.ID, mapping.Revision, mapping.RecoveryGeneration)
	return service.runtime.ensureChannel(ctx, operation, request)
}

// recoveryOperationKey derives the host operation id for one recovery
// attempt. Mapping ID, user revision, generation, and action keep retries of
// the same attempt stable while later session-loss events mint a new id.
func recoveryOperationKey(action, mappingID string, revision, generation uint64) string {
	return stableOperationKey("reverse-l4", "recovery", action, mappingID, revisionString(revision), generationString(generation))
}

func generationString(generation uint64) string {
	return fmt.Sprintf("gen-%d", generation)
}

func (service *Service) alignRecoveredRule(ctx context.Context, mapping *Mapping, session channelSession) error {
	operation := func(action string) string {
		return recoveryOperationKey(action, mapping.ID, mapping.Revision, mapping.RecoveryGeneration)
	}
	if mapping.RuleRef == "" {
		rule, err := service.runtime.createRule(ctx, operation("rule.create"), ruleRequestForCreate(*mapping, session))
		if err != nil {
			return err
		}
		mapping.RuleRef = rule.RuleRef
		mapping.PendingRuleClears = nil
		return nil
	}
	request := ruleRequestFor(*mapping, nil, session)
	request.RuleRef = mapping.RuleRef
	enabled := true
	request.Enabled = &enabled
	if _, err := service.runtime.updateRule(ctx, operation("rule.update"), request); err != nil {
		if !errors.Is(err, ErrHostRejectedRequest) {
			return err
		}
		rule, createErr := service.runtime.createRule(ctx, operation("rule.create"), ruleRequestForCreate(*mapping, session))
		if createErr != nil {
			return createErr
		}
		mapping.RuleRef = rule.RuleRef
	}
	mapping.PendingRuleClears = nil
	return nil
}

func (service *Service) ensureChannelFor(ctx context.Context, mapping Mapping, sessionRef string, revision uint64) (channelSession, error) {
	request := channelEnsureRequest(mapping, sessionRef)
	if err := request.Validate(); err != nil {
		return channelSession{}, fmt.Errorf("%w: %v", ErrInvalidMapping, err)
	}
	operation := mutationOperationKey(ctx, "channel.ensure", mapping, revision)
	return service.runtime.ensureChannel(ctx, operation, request)
}

func mergePendingRuleClears(prior *ruleClearFlags, existing, updated Mapping) *ruleClearFlags {
	var next ruleClearFlags
	if prior != nil {
		next = *prior
	}
	if updated.ProxyProtocol != nil && !updated.ProxyProtocol.isEmpty() {
		next.ProxyProtocol = false
	} else if existing.ProxyProtocol != nil && !existing.ProxyProtocol.isEmpty() {
		next.ProxyProtocol = true
	}
	if updated.IPACL != nil && !updated.IPACL.isEmpty() {
		next.IPACL = false
	} else if existing.IPACL != nil && !existing.IPACL.isEmpty() {
		next.IPACL = true
	}
	if updated.hasSNI() {
		next.SNI = false
	} else if existing.hasSNI() {
		next.SNI = true
	}
	if updated.AccessLogEnabled {
		next.AccessLog = false
	} else if existing.AccessLogEnabled {
		next.AccessLog = true
	}
	if updated.Limits != nil && !updated.Limits.isEmpty() {
		next.Limits = false
	} else if existing.Limits != nil && !existing.Limits.isEmpty() {
		next.Limits = true
	}
	if next.isEmpty() {
		return nil
	}
	return &next
}

// ruleRequest projects a mapping onto the entry-side host L4 rule.
func ruleRequest(mapping Mapping, session channelSession) pluginsdk.L4RuleRequest {
	return ruleRequestForCreate(mapping, session)
}

// ruleRequestForCreate builds a fresh create payload without update-only clear
// pointers, keeping basic mappings wire-compatible with legacy hosts.
func ruleRequestForCreate(mapping Mapping, session channelSession) pluginsdk.L4RuleRequest {
	mapping.PendingRuleClears = nil
	return ruleRequestFor(mapping, nil, session)
}

// ruleRequestFor projects a mapping onto the entry-side host L4 rule. Optional
// v0.17+ pointer fields stay nil when unused on both previous and current specs
// so legacy hosts/agents never receive unnecessary extended fields, while
// explicit clears emit zero-value pointers (and ListenMode="tcp" for SNI) to
// clear prior host settings.
func ruleRequestFor(mapping Mapping, previous *Mapping, session channelSession) pluginsdk.L4RuleRequest {
	name := mapping.Name
	if name == "" {
		name = mapping.ID
	}
	req := pluginsdk.L4RuleRequest{
		AgentID:    mapping.EntryAgentID,
		Name:       "reverse-l4/" + name,
		Protocol:   mapping.Protocol,
		ListenHost: mapping.effectiveListenHost(),
		ListenPort: mapping.ListenPort,
		Backends: []pluginsdk.L4RuleBackend{{
			Host: session.BridgeHost,
			Port: session.BridgePort,
		}},
		Tags: []string{"reverse-l4", "mapping/" + mapping.ID},
	}

	clears := mapping.PendingRuleClears
	clearProxyProtocol := (previous != nil && previous.ProxyProtocol != nil && !previous.ProxyProtocol.isEmpty()) || (clears != nil && clears.ProxyProtocol)
	clearIPACL := (previous != nil && previous.IPACL != nil && !previous.IPACL.isEmpty()) || (clears != nil && clears.IPACL)
	clearSNI := (previous != nil && previous.hasSNI()) || (clears != nil && clears.SNI)
	clearAccessLog := (previous != nil && previous.AccessLogEnabled) || (clears != nil && clears.AccessLog)
	clearLimits := (previous != nil && previous.Limits != nil && !previous.Limits.isEmpty()) || (clears != nil && clears.Limits)

	if mapping.ProxyProtocol != nil && !mapping.ProxyProtocol.isEmpty() {
		req.Tuning = &pluginsdk.L4RuleTuning{
			ProxyProtocol: pluginsdk.L4RuleProxyProtocolTuning{
				Decode:       mapping.ProxyProtocol.Decode,
				Send:         mapping.ProxyProtocol.Send,
				TrustedPeers: append([]string(nil), mapping.ProxyProtocol.TrustedPeers...),
			},
		}
	} else if clearProxyProtocol {
		req.Tuning = &pluginsdk.L4RuleTuning{}
	}

	if mapping.IPACL != nil && !mapping.IPACL.isEmpty() {
		req.IPACL = &pluginsdk.L4RuleIPACL{
			AllowCIDRs: append([]string(nil), mapping.IPACL.AllowCIDRs...),
			DenyCIDRs:  append([]string(nil), mapping.IPACL.DenyCIDRs...),
		}
	} else if clearIPACL {
		req.IPACL = &pluginsdk.L4RuleIPACL{}
	}

	if mapping.hasSNI() {
		hosts := append([]string(nil), mapping.SNIHosts...)
		sniDefault := mapping.SNIDefault
		req.SNIHosts = &hosts
		req.SNIDefault = &sniDefault
		req.ListenMode = "tls_sni"
	} else if clearSNI {
		empty := []string{}
		f := false
		req.SNIHosts = &empty
		req.SNIDefault = &f
		req.ListenMode = "tcp"
	}

	if mapping.AccessLogEnabled {
		t := true
		req.AccessLogEnabled = &t
	} else if clearAccessLog {
		f := false
		req.AccessLogEnabled = &f
	}

	if mapping.Limits != nil && !mapping.Limits.isEmpty() {
		req.Limits = &pluginsdk.L4RuleLimits{
			MaxConnections:     mapping.Limits.MaxConnections,
			IdleTimeoutSeconds: mapping.Limits.IdleTimeoutSeconds,
		}
	} else if clearLimits {
		req.Limits = &pluginsdk.L4RuleLimits{}
	}

	return req
}

func ruleRefRequest(ruleRef, entryAgentID string) pluginsdk.L4RuleRequest {
	return pluginsdk.L4RuleRequest{RuleRef: ruleRef, AgentID: entryAgentID}
}

func generateMappingID() (string, error) {
	var raw [mappingIDRandomBytes]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", fmt.Errorf("%w: id", ErrInvalidMapping)
	}
	id := hex.EncodeToString(raw[:])
	if !validMappingID(id) {
		return "", fmt.Errorf("%w: id", ErrInvalidMapping)
	}
	return id, nil
}

func allocateMappingID(snapshot mappingStateSnapshot) (string, error) {
	for attempt := 0; attempt < mappingIDAllocTries; attempt++ {
		id, err := generateMappingID()
		if err != nil {
			return "", err
		}
		if _, exists := snapshot.mapping(id); !exists {
			return id, nil
		}
	}
	return "", fmt.Errorf("%w: generated mapping id", ErrMappingExists)
}

// commit persists one mutated mapping (or removes it when removedID is set)
// under a fresh catalog revision.
func (service *Service) commit(ctx context.Context, snapshot mappingStateSnapshot, mapping Mapping, removedID *string) error {
	next := mappingStateSnapshot{Revision: snapshot.Revision + 1, Mappings: make([]Mapping, 0, len(snapshot.Mappings)+1)}
	for _, existing := range snapshot.Mappings {
		if removedID != nil && existing.ID == *removedID {
			continue
		}
		if mapping.ID != "" && existing.ID == mapping.ID {
			next.Mappings = append(next.Mappings, mapping.Clone())
			continue
		}
		next.Mappings = append(next.Mappings, existing.Clone())
	}
	if mapping.ID != "" && removedID == nil {
		replaced := false
		for _, existing := range next.Mappings {
			if existing.ID == mapping.ID {
				replaced = true
				break
			}
		}
		if !replaced {
			next.Mappings = append(next.Mappings, mapping.Clone())
		}
	}
	sortMappings(next.Mappings)
	return service.state.Save(ctx, next)
}

// channelStateNormalize maps any host session state onto the two-value
// connectivity projection used by management surfaces.
func channelStateNormalize(state string) string {
	state = strings.TrimSpace(state)
	if state == pluginsdk.ChannelReverseStateOnline {
		return ChannelOnline
	}
	return ChannelOffline
}
