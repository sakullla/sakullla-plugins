package waf

import (
	"context"
	"embed"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
	"github.com/sakullla/sakullla-plugins/internal/ui/assetcache"
	"github.com/sakullla/sakullla-plugins/plugins/waf/internal/uiaccess"
)

//go:embed assets/ui/*
var appUIAssets embed.FS

var appUIBundle = assetcache.New(appUIAssets, "assets/ui")

const (
	unavailableMessage   = "暂时无法管理 Web 防火墙。"
	deniedMessage        = "无权管理 Web 防火墙。"
	emptyEntriesNotice   = "还没有 HTTP 入口。"
	invalidOverlayNotice = "覆盖无效，已按失败关闭处理。"
	notAttachedNotice    = "该入口尚未挂上 Web 防火墙。"
)

type wafAPIResponse struct {
	WebEnabled                bool                     `json:"web_enabled"`
	IPEnabled                 bool                     `json:"ip_enabled"`
	ManagedRules              []ManagedRule            `json:"managed_rules,omitempty"`
	Coverage                  map[string]int           `json:"coverage,omitempty"`
	Ready                     bool                     `json:"ready"`
	DefaultMode               string                   `json:"default_mode,omitempty"`
	Profile                   string                   `json:"profile,omitempty"`
	AnomalyThreshold          int                      `json:"anomaly_threshold,omitempty"`
	EffectiveAnomalyThreshold int                      `json:"effective_anomaly_threshold,omitempty"`
	BodyInspectMaxBytes       int                      `json:"body_inspect_max_bytes,omitempty"`
	BodyTruncatedAction       string                   `json:"body_truncated_action,omitempty"`
	RuleGroupOverrides        map[string]GroupOverride `json:"rule_group_overrides,omitempty"`
	RuleOverrides             map[string]RuleOverride  `json:"rule_overrides,omitempty"`
	Entries                   []HTTPEntry              `json:"entries,omitempty"`
	CustomRules               []CustomRule             `json:"custom_rules,omitempty"`
	Exclusions                []Exclusion              `json:"exclusions,omitempty"`
	RateRules                 []RateRule               `json:"rate_rules,omitempty"`
	AdaptiveBan               *AdaptiveBanConfig       `json:"adaptive_ban,omitempty"`
	BlockResponse             *BlockResponseConfig     `json:"block_response,omitempty"`
	Presets                   []PresetDefinition       `json:"presets,omitempty"`
	Events                    []SecurityEvent          `json:"events,omitempty"`
	EventsAvailable           bool                     `json:"events_available"`
	EventSummary              map[string]int           `json:"event_summary,omitempty"`
	EventAggregations         *EventAggregations       `json:"event_aggregations,omitempty"`
	RecentEvents              []SecurityEvent          `json:"recent_events,omitempty"`
	EntriesPage               *wafPage                 `json:"entries_page,omitempty"`
	EventsPage                *wafPage                 `json:"events_page,omitempty"`
	Error                     string                   `json:"error,omitempty"`
	Notice                    string                   `json:"notice,omitempty"`
	Access                    struct {
		CanRead  bool `json:"can_read"`
		CanWrite bool `json:"can_write"`
	} `json:"access,omitempty"`
}

type wafStateOptions struct {
	partialCoverage bool
	includeEntries  bool
	includeEvents   bool
	includeManaged  bool
}

func (controller *Controller) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	pluginsdk.SetPluginUIResponseHeaders(writer.Header())
	if appUIBundle.Serve(writer, request) {
		return
	}
	if !controller.uiReady() {
		writeWAFJSON(writer, http.StatusServiceUnavailable, wafAPIResponse{Error: unavailableMessage})
		return
	}
	if opKey := strings.TrimSpace(request.Header.Get("X-NRE-Operation-Key")); opKey != "" {
		request = request.WithContext(withOperationKey(request.Context(), opKey))
	}

	path := request.URL.Path
	if request.Method != http.MethodGet && request.Method != http.MethodHead &&
		!(path == "/api/simulate" && request.Method == http.MethodPost) && !uiaccess.CanWrite(request) {
		writeWAFJSON(writer, http.StatusForbidden, wafAPIResponse{Error: deniedMessage})
		return
	}
	if strings.HasPrefix(path, "/api/ip/") {
		controller.mu.RLock()
		handle := controller.commit
		controller.mu.RUnlock()
		if err := handle.Use(request.Context(), func(ctx context.Context, epoch *commitEpoch) error {
			if !epoch.live.Load() {
				return ErrUnavailable
			}
			epoch.ip.ServeHTTP(writer, request.WithContext(ctx))
			return nil
		}); err != nil {
			writeWAFJSON(writer, http.StatusServiceUnavailable, wafAPIResponse{Error: unavailableMessage})
		}
		return
	}
	switch path {
	case "/api/state":
		controller.serveState(writer, request)
	case "/api/overview":
		controller.serveOverview(writer, request)
	case "/api/settings", "/api/config":
		controller.serveSettings(writer, request)
	case "/api/presets":
		controller.servePresets(writer, request)
	case "/api/presets/apply":
		controller.servePresetApply(writer, request)
	case "/api/entries":
		controller.serveEntriesList(writer, request)
	case "/api/entries/mode-all":
		controller.serveEntryModes(writer, request)
	case "/api/entries/overlay":
		controller.serveEntryOverlay(writer, request, "")
	case "/api/managed-rules":
		controller.serveManagedRules(writer, request)
	case "/api/rules":
		controller.serveRulesCollection(writer, request)
	case "/api/rules/bulk":
		controller.serveRulesBulk(writer, request)
	case "/api/rules/import":
		controller.serveRulesImport(writer, request)
	case "/api/rules/export":
		controller.serveRulesExport(writer, request)
	case "/api/exclusions":
		controller.serveExclusions(writer, request)
	case "/api/exclusions/bulk":
		controller.serveExclusionsBulk(writer, request)
	case "/api/exclusions/import":
		controller.serveExclusionsImport(writer, request)
	case "/api/exclusions/export":
		controller.serveExclusionsExport(writer, request)
	case "/api/rate-rules":
		controller.serveRateRulesCollection(writer, request)
	case "/api/adaptive-ban":
		controller.serveAdaptiveBan(writer, request)
	case "/api/bans":
		controller.serveBans(writer, request)
	case "/api/bans/unban":
		controller.serveBansUnban(writer, request)
	case "/api/events":
		controller.serveEvents(writer, request)
	case "/api/simulate":
		controller.serveSimulate(writer, request)
	default:
		if controller.serveDynamicRoute(writer, request, path) {
			return
		}
		http.Error(writer, "Web 防火墙页未找到", http.StatusNotFound)
	}
}

func (controller *Controller) serveDynamicRoute(writer http.ResponseWriter, request *http.Request, path string) bool {
	if rawGroup, ok := strings.CutPrefix(path, "/api/managed-rules/groups/"); ok {
		group, ok := decodeSingleSegment(rawGroup)
		if !ok {
			return false
		}
		controller.serveManagedRuleGroupOverride(writer, request, group)
		return true
	}
	if rawID, ok := strings.CutPrefix(path, "/api/managed-rules/"); ok {
		id, ok := decodeSingleSegment(rawID)
		if !ok {
			return false
		}
		controller.serveManagedRuleOverride(writer, request, id)
		return true
	}
	if rawID, ok := strings.CutPrefix(path, "/api/rules/"); ok {
		id, ok := decodeSingleSegment(rawID)
		if !ok {
			return false
		}
		controller.serveRuleItem(writer, request, id)
		return true
	}
	if rawID, ok := strings.CutPrefix(path, "/api/exclusions/"); ok {
		id, ok := decodeSingleSegment(rawID)
		if !ok {
			return false
		}
		controller.serveExclusionItem(writer, request, id)
		return true
	}
	if rest, ok := strings.CutPrefix(path, "/api/entries/"); ok {
		if rawID, ok := strings.CutSuffix(rest, "/overlay"); ok {
			id, ok := decodeSingleSegment(rawID)
			if !ok {
				return false
			}
			controller.serveEntryOverlay(writer, request, id)
			return true
		}
	}
	if rawID, ok := strings.CutPrefix(path, "/api/rate-rules/"); ok {
		id, ok := decodeSingleSegment(rawID)
		if !ok {
			return false
		}
		controller.serveRateRuleItem(writer, request, id)
		return true
	}
	return false
}

func decodeSingleSegment(raw string) (string, bool) {
	if raw == "" || strings.Contains(raw, "/") {
		return "", false
	}
	decoded, err := url.PathUnescape(raw)
	if err != nil || strings.TrimSpace(decoded) == "" {
		return "", false
	}
	return decoded, true
}

func (controller *Controller) serveState(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		writer.Header().Set("Allow", "GET, HEAD")
		writeWAFJSON(writer, http.StatusMethodNotAllowed, wafAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := controller.uiIdentity(request); err != nil {
		writeWAFJSON(writer, http.StatusForbidden, wafAPIResponse{Error: deniedMessage})
		return
	}
	query := request.URL.Query()
	agentID := strings.TrimSpace(query.Get("agent_id"))
	opts := wafStateOptions{
		includeEntries: query.Get("include_entries") != "false",
		includeEvents:  query.Get("include_events") != "false",
		includeManaged: query.Get("include_managed") != "false",
	}
	response := controller.stateResponseWithOptions(request.Context(), agentID, "", opts)
	response.Access.CanWrite = response.Access.CanWrite && uiaccess.CanWrite(request)
	if err := paginateWAFState(&response, query, opts); err != nil {
		writeWAFJSON(writer, http.StatusBadRequest, wafAPIResponse{Error: "分页或筛选参数无效。"})
		return
	}
	status := http.StatusOK
	if !response.Ready && response.Error != "" {
		status = http.StatusServiceUnavailable
		if response.Error == deniedMessage {
			status = http.StatusForbidden
		}
	}
	writeWAFJSON(writer, status, response)
}

type wafPage struct {
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
	Total    int `json:"total"`
}

// Pagination covers the current catalog and the events retained by the host.
// Callers without page_size keep the original state response contract.
func paginateWAFState(response *wafAPIResponse, query url.Values, opts wafStateOptions) error {
	if !query.Has("page_size") {
		return nil
	}
	positiveInt := func(key string, fallback int) (int, error) {
		if !query.Has(key) {
			return fallback, nil
		}
		value, err := strconv.Atoi(query.Get(key))
		if err != nil || value < 1 {
			return 0, ErrInvalidConfig
		}
		return value, nil
	}
	size, err := positiveInt("page_size", 10)
	if err != nil || size > 100 {
		return ErrInvalidConfig
	}
	entryPage, err := positiveInt("entry_page", 1)
	if err != nil {
		return err
	}
	eventPage, err := positiveInt("event_page", 1)
	if err != nil {
		return err
	}
	entryMode, eventMode := query.Get("entry_mode"), query.Get("event_mode")
	if entryMode != "" && entryMode != ModeObserve && entryMode != ModeDeny && entryMode != ModeOff && entryMode != "skip" && entryMode != "disabled" {
		return ErrInvalidMode
	}
	if eventMode != "" && eventMode != ModeObserve && eventMode != ModeDeny && eventMode != "skip" {
		return ErrInvalidMode
	}
	entryQuery := strings.ToLower(strings.TrimSpace(query.Get("entry_query")))
	eventQuery := strings.ToLower(strings.TrimSpace(query.Get("event_query")))
	eventPath := strings.ToLower(strings.TrimSpace(query.Get("event_path")))
	var eventSince, eventUntil *time.Time
	if raw := strings.TrimSpace(query.Get("event_since")); raw != "" {
		parsed, err := time.Parse(time.RFC3339Nano, raw)
		if err != nil {
			return ErrInvalidConfig
		}
		utc := parsed.UTC()
		eventSince = &utc
	}
	if raw := strings.TrimSpace(query.Get("event_until")); raw != "" {
		parsed, err := time.Parse(time.RFC3339Nano, raw)
		if err != nil {
			return ErrInvalidConfig
		}
		utc := parsed.UTC()
		eventUntil = &utc
	}
	pageBounds := func(total, page int) (*wafPage, int, int) {
		pages := max(1, (total+size-1)/size)
		page = min(page, pages)
		start := (page - 1) * size
		return &wafPage{Page: page, PageSize: size, Total: total}, start, min(start+size, total)
	}
	if opts.includeEntries {
		entries := make([]HTTPEntry, 0, len(response.Entries))
		for _, entry := range response.Entries {
			if entryMode != "" && entryFilterMode(entry) != entryMode {
				continue
			}
			if entryQuery != "" {
				text := strings.ToLower(strings.Join([]string{entry.FrontendURL, entry.Backend, entry.RuleRef}, " "))
				if !strings.Contains(text, entryQuery) {
					continue
				}
			}
			entries = append(entries, entry)
		}
		var start, end int
		response.EntriesPage, start, end = pageBounds(len(entries), entryPage)
		response.Entries = entries[start:end]
	}
	if opts.includeEvents {
		events := make([]SecurityEvent, 0, len(response.Events))
		for _, event := range response.Events {
			mode := event.Disposition
			if mode != ModeDeny {
				mode = ModeObserve
				if event.Reason != "" && event.Reason != "rule_matched" {
					mode = "skip"
				}
			}
			if eventMode != "" && mode != eventMode {
				continue
			}
			if eventPath != "" && !strings.Contains(strings.ToLower(event.Path), eventPath) {
				continue
			}
			if eventSince != nil || eventUntil != nil {
				parsedTime, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(event.CreatedAt))
				if err != nil {
					continue
				}
				utc := parsedTime.UTC()
				if eventSince != nil && utc.Before(*eventSince) {
					continue
				}
				if eventUntil != nil && utc.After(*eventUntil) {
					continue
				}
			}
			if eventQuery != "" {
				text := strings.ToLower(strings.Join([]string{
					event.Site, event.Path, event.RuleID, event.RuleIDs, event.Category,
					event.SourceAddress, event.Method, event.Target, event.Reason, event.Digest, event.CreatedAt,
				}, " "))
				if !strings.Contains(text, eventQuery) {
					continue
				}
			}
			events = append(events, event)
		}
		var start, end int
		response.EventsPage, start, end = pageBounds(len(events), eventPage)
		response.Events = events[start:end]
	}
	return nil
}

func (controller *Controller) serveExclusions(writer http.ResponseWriter, request *http.Request) {
	if _, err := controller.uiIdentity(request); err != nil {
		writeJSONAny(writer, http.StatusForbidden, map[string]any{"error": deniedMessage})
		return
	}
	if request.Method == http.MethodGet {
		controller.serveExclusionsList(writer, request)
		return
	}
	if request.Method != http.MethodPost && request.Method != http.MethodDelete {
		writer.Header().Set("Allow", "GET, POST, DELETE")
		writeJSONAny(writer, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
		return
	}
	if request.Method == http.MethodDelete {
		var body struct {
			ID         string `json:"id"`
			RuleID     string `json:"rule_id"`
			PathPrefix string `json:"path_prefix"`
		}
		if err := decodeStrictJSON(request, 64<<10, &body); err != nil {
			writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidExclusion.Error()})
			return
		}
		if body.ID != "" && body.RuleID == "" && body.PathPrefix == "" {
			if err := controller.removeExclusionByID(request.Context(), body.ID); err != nil {
				writeJSONAny(writer, wafStatus(err), map[string]any{"error": publicWAFError(err)})
				return
			}
			writeJSONAny(writer, http.StatusOK, map[string]any{"ready": true, "deleted": body.ID})
			return
		}
		if err := controller.removeExclusion(request.Context(), body.RuleID, body.PathPrefix); err != nil {
			writeJSONAny(writer, wafStatus(err), map[string]any{"error": publicWAFError(err)})
			return
		}
		writeJSONAny(writer, http.StatusOK, map[string]any{"ready": true})
		return
	}
	var excl Exclusion
	if err := decodeStrictJSON(request, 64<<10, &excl); err != nil {
		writeJSONAny(writer, http.StatusBadRequest, map[string]any{"error": ErrInvalidExclusion.Error()})
		return
	}
	created, err := controller.addExclusion(request.Context(), excl)
	if err != nil {
		writeJSONAny(writer, wafStatus(err), map[string]any{"error": publicWAFError(err)})
		return
	}
	writeJSONAny(writer, http.StatusCreated, map[string]any{
		"ready": true,
		"item":  created,
		"total": len(controller.currentConfig().Exclusions),
	})
}

func entryFilterMode(entry HTTPEntry) string {
	if !entry.Enabled {
		return "disabled"
	}
	if !entry.Attached || entry.OverlayInvalid {
		return "skip"
	}
	return entry.Mode
}

func computeEntriesCoverage(entries []HTTPEntry) map[string]int {
	coverage := map[string]int{"total": len(entries), "deny": 0, "observe": 0, "off": 0, "unprotected": 0, "disabled": 0}
	for _, entry := range entries {
		mode := entryFilterMode(entry)
		if mode == "skip" {
			mode = "unprotected"
		}
		coverage[mode]++
	}
	return coverage
}

func (controller *Controller) stateResponse(ctx context.Context, agentID, failed string) wafAPIResponse {
	return controller.stateResponseWithEvents(ctx, agentID, failed, true)
}

func (controller *Controller) stateResponseWithEvents(ctx context.Context, agentID, failed string, includeEvents bool) wafAPIResponse {
	return controller.stateResponseWithOptions(ctx, agentID, failed, wafStateOptions{
		includeEntries: true,
		includeEvents:  includeEvents,
		includeManaged: true,
	})
}

func (controller *Controller) stateResponseWithOptions(ctx context.Context, agentID, failed string, opts wafStateOptions) wafAPIResponse {
	config := controller.configSnapshot()
	response := wafAPIResponse{
		WebEnabled:                !config.WebDisabled,
		IPEnabled:                 !config.IPDisabled,
		Ready:                     true,
		DefaultMode:               config.EffectiveDefaultMode(),
		Profile:                   config.EffectiveProfile(),
		AnomalyThreshold:          config.AnomalyThreshold,
		EffectiveAnomalyThreshold: config.EffectiveAnomalyThreshold(),
		BodyInspectMaxBytes:       config.EffectiveBodyInspectMaxBytes(),
		BodyTruncatedAction:       config.EffectiveBodyTruncatedAction(),
		RuleGroupOverrides:        config.RuleGroupOverrides,
		RuleOverrides:             config.RuleOverrides,
		CustomRules:               config.CustomRules,
		Exclusions:                config.Exclusions,
		RateRules:                 config.RateRules,
		AdaptiveBan:               config.AdaptiveBan,
		BlockResponse:             config.BlockResponse,
		Presets:                   builtInPresets(),
	}
	if opts.includeManaged {
		response.ManagedRules = managedRuleCatalog()
	}
	if opts.includeEntries {
		response.Coverage = computeEntriesCoverage(nil)
	}
	response.Access.CanRead = true
	response.Access.CanWrite = true
	if failed != "" {
		response.Error = failed
		response.Ready = false
	}
	trimmedAgentID := strings.TrimSpace(agentID)
	if trimmedAgentID == "" {
		response.Notice = ErrAgentRequired.Error()
		return response
	}
	if !opts.includeEntries && !opts.includeEvents {
		return response
	}
	if !validAgentID(trimmedAgentID) {
		response.Ready = false
		response.Error = publicWAFError(ErrAgentRequired)
		return response
	}

	var (
		entries    []HTTPEntry
		entriesErr error
		events     []SecurityEvent
		eventsErr  error
	)
	fetchEntries := opts.includeEntries
	fetchEvents := opts.includeEvents && controller.events != nil
	if fetchEntries && fetchEvents {
		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			defer wg.Done()
			events, eventsErr = controller.events.ListEvents(ctx, trimmedAgentID)
		}()
		entries, entriesErr = controller.listEntries(ctx, trimmedAgentID)
		wg.Wait()
	} else if fetchEntries {
		entries, entriesErr = controller.listEntries(ctx, trimmedAgentID)
	} else if fetchEvents {
		events, eventsErr = controller.events.ListEvents(ctx, trimmedAgentID)
	}

	if fetchEntries {
		if entriesErr != nil {
			response.Ready = false
			response.Error = publicWAFError(entriesErr)
			if !opts.partialCoverage {
				return response
			}
			response.Coverage = nil
		} else {
			response.Entries = entries
			response.Coverage = computeEntriesCoverage(entries)
			if len(entries) == 0 {
				response.Notice = emptyEntriesNotice
			}
		}
	}
	if !opts.includeEvents {
		return response
	}
	if controller.events == nil {
		response.Error = publicWAFError(ErrUnavailable)
		return response
	}
	if eventsErr != nil {
		response.Error = publicWAFError(eventsErr)
		return response
	}
	events = enrichSecurityEvents(events, config)
	response.Events = events
	response.EventsAvailable = true
	response.EventSummary = map[string]int{"deny": 0, "observe": 0, "skip": 0}
	for _, event := range events {
		mode := ModeObserve
		if event.Disposition == ModeDeny {
			mode = ModeDeny
		} else if event.Reason != "" && event.Reason != "rule_matched" {
			mode = "skip"
		}
		response.EventSummary[mode]++
	}
	aggs := computeEventAggregations(events, config)
	response.EventAggregations = &aggs
	response.RecentEvents = events[:min(5, len(events))]
	return response
}

func (controller *Controller) listEntries(ctx context.Context, agentID string) ([]HTTPEntry, error) {
	if !validAgentID(agentID) {
		return nil, ErrAgentRequired
	}
	if controller.catalog == nil {
		return nil, ErrPolicyUnavailable
	}
	listed, err := controller.catalog.List(ctx, agentID)
	if err != nil {
		return nil, err
	}
	defaultMode := controller.currentMode()
	entries := make([]HTTPEntry, 0, len(listed))
	for _, entry := range listed {
		projected := entry
		if projected.OverlayInvalid {
			projected.Mode = ""
			if projected.Notice == "" {
				projected.Notice = invalidOverlayNotice
			}
			entries = append(entries, projected)
			continue
		}
		if projected.Attached && !validConfigMode(projected.Mode) {
			projected.Mode = defaultMode
		}
		if !projected.Attached {
			projected.Notice = notAttachedNotice
		}
		entries = append(entries, projected)
	}
	return entries, nil
}

func (controller *Controller) writeEntryMode(ctx context.Context, agentID string, entry HTTPEntry, mode string) error {
	if controller.overlaysW == nil {
		return ErrUnavailable
	}
	if entry.Overlay != nil && entry.Overlay.hasStructuredFields() {
		if writer, ok := controller.overlaysW.(StructuredOverlayWriter); ok {
			next := cloneEntryOverlay(entry.Overlay)
			next.Mode = mode
			return writer.SetOverlay(ctx, agentID, entry.RuleRef, *next)
		}
	}
	return controller.overlaysW.SetMode(ctx, agentID, entry.RuleRef, mode)
}

func (controller *Controller) addCustomRule(ctx context.Context, rule CustomRule) error {
	if err := rule.Validate(); err != nil {
		return err
	}
	_, err := controller.mutateConfig(ctx, func(config *Configuration) error {
		if len(config.CustomRules) >= MaxRules {
			return ErrBoundExceeded
		}
		for _, existing := range config.CustomRules {
			if existing.ID == rule.ID {
				return ErrDuplicateRule
			}
		}
		config.CustomRules = append(config.CustomRules, rule.canonicalize())
		return nil
	})
	return err
}

func (controller *Controller) addExclusion(ctx context.Context, exclusion Exclusion) (Exclusion, error) {
	if err := exclusion.Validate(); err != nil {
		return Exclusion{}, err
	}
	var created Exclusion
	_, err := controller.mutateConfig(ctx, func(config *Configuration) error {
		if len(config.Exclusions) >= MaxExclusions {
			return ErrBoundExceeded
		}
		canonical := exclusion.canonicalize()
		if canonical.ID == "" {
			canonical.ID = nextExclusionID(config.Exclusions)
		}
		created = canonical
		config.Exclusions = append(config.Exclusions, canonical)
		return nil
	})
	if err != nil {
		return Exclusion{}, err
	}
	return created, nil
}

func (controller *Controller) uiIdentity(request *http.Request) (string, error) {
	actor, ok := pluginsdk.PluginUIActor(request)
	if !ok {
		return "", ErrUnauthorized
	}
	return actor, nil
}

func writeWAFJSON(writer http.ResponseWriter, status int, payload wafAPIResponse) {
	_ = pluginsdk.WritePluginUIJSON(writer, status, payload)
}

func wafStatus(err error) int {
	switch {
	case errors.Is(err, ErrUnauthorized):
		return http.StatusForbidden
	case errors.Is(err, ErrInvalidMode), errors.Is(err, ErrInvalidRule), errors.Is(err, ErrInvalidExclusion),
		errors.Is(err, ErrInvalidRateRule), errors.Is(err, ErrInvalidBanKey), errors.Is(err, ErrPresetNotFound),
		errors.Is(err, ErrInvalidConfig), errors.Is(err, ErrBoundExceeded), errors.Is(err, ErrDuplicateRule),
		errors.Is(err, ErrUnknownEntry), errors.Is(err, ErrAgentRequired):
		return http.StatusBadRequest
	default:
		return http.StatusServiceUnavailable
	}
}

func publicWAFError(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, ErrUnauthorized):
		return deniedMessage
	case errors.Is(err, ErrPolicyUnavailable), errors.Is(err, ErrUnavailable), errors.Is(err, ErrNodeOffline):
		return err.Error()
	case errors.Is(err, ErrInvalidMode), errors.Is(err, ErrInvalidRule), errors.Is(err, ErrInvalidExclusion),
		errors.Is(err, ErrInvalidRateRule), errors.Is(err, ErrInvalidBanKey), errors.Is(err, ErrPresetNotFound),
		errors.Is(err, ErrInvalidConfig), errors.Is(err, ErrBoundExceeded), errors.Is(err, ErrDuplicateRule),
		errors.Is(err, ErrUnknownEntry), errors.Is(err, ErrAgentRequired):
		return err.Error()
	default:
		return unavailableMessage
	}
}
