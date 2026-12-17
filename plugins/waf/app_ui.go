package waf

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

//go:embed assets/ui/*
var appUIAssets embed.FS

const (
	unavailableMessage   = "暂时无法管理 Web 防火墙。"
	deniedMessage        = "无权管理 Web 防火墙。"
	emptyEntriesNotice   = "还没有 HTTP 入口。"
	invalidOverlayNotice = "覆盖无效，已按失败关闭处理。"
	notAttachedNotice    = "该入口尚未挂上 Web 防火墙。"
)

type wafAPIResponse struct {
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
	includeEntries bool
	includeEvents  bool
	includeManaged bool
}

type wafWriteRequest struct {
	AgentID     string          `json:"agent_id"`
	RuleRef     string          `json:"rule_ref"`
	Mode        string          `json:"mode"`
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Target      string          `json:"target"`
	Needle      string          `json:"needle"`
	Logic       string          `json:"logic"`
	Action      string          `json:"action"`
	Score       int             `json:"score"`
	Enabled     *bool           `json:"enabled"`
	Priority    int             `json:"priority"`
	SkipGroups  []string        `json:"skip_groups"`
	SkipRuleID  string          `json:"skip_rule_id"`
	Conditions  []RuleCondition `json:"conditions"`
	RuleID      string          `json:"rule_id"`
	RuleGroup   string          `json:"rule_group"`
	Path        string          `json:"path"`
	PathPrefix  string          `json:"path_prefix"`
	Method      string          `json:"method"`
	EntryID     string          `json:"entry_id"`
	Host        string          `json:"host"`
}

func (controller *Controller) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	pluginsdk.SetPluginUIResponseHeaders(writer.Header())
	if pluginsdk.ServePluginUIAsset(writer, request, appUIAssets, "assets/ui") {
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
	case "/api/mode":
		controller.serveGlobalMode(writer, request)
	case "/api/entries":
		controller.serveEntriesList(writer, request)
	case "/api/entries/mode-all":
		controller.serveEntryModes(writer, request)
	case "/api/entries/mode":
		controller.serveEntryMode(writer, request)
	case "/api/entries/overlay":
		controller.serveEntryOverlay(writer, request, "")
	case "/api/managed-rules":
		controller.serveManagedRules(writer, request)
	case "/api/custom-rules":
		controller.serveCustomRules(writer, request)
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
	for _, mode := range []string{entryMode, eventMode} {
		if mode != "" && mode != ModeObserve && mode != ModeDeny && mode != "skip" {
			return ErrInvalidMode
		}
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
			mode := entry.Mode
			if entry.OverlayInvalid || !entry.Attached {
				mode = "skip"
			}
			if entryMode != "" && mode != entryMode {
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

func (controller *Controller) serveGlobalMode(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", http.MethodPost)
		writeWAFJSON(writer, http.StatusMethodNotAllowed, wafAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := controller.uiIdentity(request); err != nil {
		writeWAFJSON(writer, http.StatusForbidden, wafAPIResponse{Error: deniedMessage})
		return
	}
	body, err := decodeWAFWrite(request)
	if err != nil {
		writeWAFJSON(writer, http.StatusBadRequest, wafAPIResponse{Error: ErrInvalidConfig.Error()})
		return
	}
	if err := controller.setGlobalMode(request.Context(), body.AgentID, body.Mode); err != nil {
		writeWAFJSON(writer, wafStatus(err), controller.stateResponse(request.Context(), body.AgentID, publicWAFError(err)))
		return
	}
	writeWAFJSON(writer, http.StatusOK, controller.stateResponse(request.Context(), body.AgentID, ""))
}

func (controller *Controller) serveEntryMode(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", http.MethodPost)
		writeWAFJSON(writer, http.StatusMethodNotAllowed, wafAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := controller.uiIdentity(request); err != nil {
		writeWAFJSON(writer, http.StatusForbidden, wafAPIResponse{Error: deniedMessage})
		return
	}
	body, err := decodeWAFWrite(request)
	if err != nil {
		writeWAFJSON(writer, http.StatusBadRequest, wafAPIResponse{Error: ErrInvalidConfig.Error()})
		return
	}
	if err := controller.setEntryMode(request.Context(), body.AgentID, body.RuleRef, body.Mode); err != nil {
		writeWAFJSON(writer, wafStatus(err), controller.stateResponse(request.Context(), body.AgentID, publicWAFError(err)))
		return
	}
	writeWAFJSON(writer, http.StatusOK, controller.stateResponse(request.Context(), body.AgentID, ""))
}

func (controller *Controller) serveCustomRules(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost && request.Method != http.MethodDelete {
		writer.Header().Set("Allow", "POST, DELETE")
		writeWAFJSON(writer, http.StatusMethodNotAllowed, wafAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := controller.uiIdentity(request); err != nil {
		writeWAFJSON(writer, http.StatusForbidden, wafAPIResponse{Error: deniedMessage})
		return
	}
	body, err := decodeWAFWrite(request)
	if err != nil {
		writeWAFJSON(writer, http.StatusBadRequest, wafAPIResponse{Error: ErrInvalidRule.Error()})
		return
	}
	if request.Method == http.MethodDelete {
		if err := controller.removeCustomRule(request.Context(), body.ID); err != nil {
			writeWAFJSON(writer, wafStatus(err), wafAPIResponse{Error: publicWAFError(err)})
			return
		}
		writeWAFJSON(writer, http.StatusOK, wafAPIResponse{Ready: true})
		return
	}
	agentID := strings.TrimSpace(body.AgentID)
	rule := CustomRule{
		ID:          body.ID,
		Name:        body.Name,
		Description: body.Description,
		Target:      body.Target,
		Needle:      body.Needle,
		Logic:       body.Logic,
		Action:      body.Action,
		Score:       body.Score,
		Enabled:     body.Enabled,
		Priority:    body.Priority,
		SkipGroups:  body.SkipGroups,
		SkipRuleID:  body.SkipRuleID,
		Conditions:  body.Conditions,
	}
	if err := controller.addCustomRule(request.Context(), rule); err != nil {
		writeWAFJSON(writer, wafStatus(err), controller.stateResponse(request.Context(), agentID, publicWAFError(err)))
		return
	}
	writeWAFJSON(writer, http.StatusOK, controller.stateResponse(request.Context(), agentID, ""))
}

func (controller *Controller) serveExclusions(writer http.ResponseWriter, request *http.Request) {
	if _, err := controller.uiIdentity(request); err != nil {
		writeWAFJSON(writer, http.StatusForbidden, wafAPIResponse{Error: deniedMessage})
		return
	}
	if request.Method == http.MethodGet {
		controller.serveExclusionsList(writer, request)
		return
	}
	if request.Method != http.MethodPost && request.Method != http.MethodDelete {
		writer.Header().Set("Allow", "GET, POST, DELETE")
		writeWAFJSON(writer, http.StatusMethodNotAllowed, wafAPIResponse{Error: "method not allowed"})
		return
	}
	body, err := decodeWAFWrite(request)
	if err != nil {
		writeWAFJSON(writer, http.StatusBadRequest, wafAPIResponse{Error: ErrInvalidExclusion.Error()})
		return
	}
	if request.Method == http.MethodDelete {
		if body.ID != "" && body.RuleID == "" && body.PathPrefix == "" {
			if err := controller.removeExclusionByID(request.Context(), body.ID); err != nil {
				writeWAFJSON(writer, wafStatus(err), wafAPIResponse{Error: publicWAFError(err)})
				return
			}
			writeWAFJSON(writer, http.StatusOK, wafAPIResponse{Ready: true})
			return
		}
		if err := controller.removeExclusion(request.Context(), body.RuleID, body.PathPrefix); err != nil {
			writeWAFJSON(writer, wafStatus(err), wafAPIResponse{Error: publicWAFError(err)})
			return
		}
		writeWAFJSON(writer, http.StatusOK, wafAPIResponse{Ready: true})
		return
	}
	agentID := strings.TrimSpace(body.AgentID)
	excl := Exclusion{
		ID:         body.ID,
		RuleID:     body.RuleID,
		RuleGroup:  body.RuleGroup,
		Path:       body.Path,
		PathPrefix: body.PathPrefix,
		Method:     body.Method,
		EntryID:    body.EntryID,
		Host:       body.Host,
		Enabled:    body.Enabled,
	}
	if err := controller.addExclusion(request.Context(), excl); err != nil {
		writeWAFJSON(writer, wafStatus(err), controller.stateResponse(request.Context(), agentID, publicWAFError(err)))
		return
	}
	writeWAFJSON(writer, http.StatusOK, controller.stateResponse(request.Context(), agentID, ""))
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
	config := controller.currentConfig()
	response := wafAPIResponse{
		Ready:                     true,
		DefaultMode:               config.EffectiveDefaultMode(),
		Profile:                   config.EffectiveProfile(),
		AnomalyThreshold:          config.AnomalyThreshold,
		EffectiveAnomalyThreshold: config.EffectiveAnomalyThreshold(),
		BodyInspectMaxBytes:       config.EffectiveBodyInspectMaxBytes(),
		BodyTruncatedAction:       config.EffectiveTruncatedBodyAction(),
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
		response.Coverage = map[string]int{"total": 0, "deny": 0, "observe": 0, "unprotected": 0, "disabled": 0}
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
			return response
		}
		response.Entries = entries
		for _, entry := range entries {
			response.Coverage["total"]++
			if !entry.Enabled {
				response.Coverage["disabled"]++
				continue
			}
			if !entry.Attached || entry.OverlayInvalid {
				response.Coverage["unprotected"]++
				continue
			}
			response.Coverage[entry.Mode]++
		}
		if len(entries) == 0 {
			response.Notice = emptyEntriesNotice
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
		if projected.Attached && !validMode(projected.Mode) {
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

func (controller *Controller) setEntryMode(ctx context.Context, agentID, ruleRef, mode string) error {
	if !validAgentID(agentID) {
		return ErrAgentRequired
	}
	if strings.TrimSpace(ruleRef) == "" {
		return ErrUnknownEntry
	}
	if !validMode(mode) {
		return ErrInvalidMode
	}
	entries, err := controller.listEntries(ctx, agentID)
	if err != nil {
		return err
	}
	var matched HTTPEntry
	found := false
	for _, entry := range entries {
		if entry.RuleRef == ruleRef {
			found = true
			if entry.OverlayInvalid {
				return ErrInvalidConfig
			}
			matched = entry
			break
		}
	}
	if !found {
		return ErrUnknownEntry
	}
	return controller.writeEntryMode(ctx, agentID, matched, mode)
}

func (controller *Controller) setGlobalMode(ctx context.Context, agentID, mode string) error {
	if !validMode(mode) {
		return ErrInvalidMode
	}
	if controller.overlaysW == nil {
		return ErrUnavailable
	}
	if strings.TrimSpace(agentID) != "" {
		entries, err := controller.listEntries(ctx, agentID)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if entry.OverlayInvalid || !entry.Attached || strings.TrimSpace(entry.RuleRef) == "" {
				continue
			}
			if err := controller.writeEntryMode(ctx, agentID, entry, mode); err != nil {
				return err
			}
		}
	}
	_, err := controller.mutateConfig(ctx, func(config *Configuration) error {
		config.Mode = mode
		config.DefaultMode = ""
		return nil
	})
	return err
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

func (controller *Controller) addExclusion(ctx context.Context, exclusion Exclusion) error {
	if err := exclusion.Validate(); err != nil {
		return err
	}
	_, err := controller.mutateConfig(ctx, func(config *Configuration) error {
		if len(config.Exclusions) >= MaxExclusions {
			return ErrBoundExceeded
		}
		canonical := exclusion.canonicalize()
		if canonical.ID == "" {
			canonical.ID = nextExclusionID(config.Exclusions)
		}
		config.Exclusions = append(config.Exclusions, canonical)
		return nil
	})
	return err
}

func (controller *Controller) uiIdentity(request *http.Request) (string, error) {
	actor, ok := pluginsdk.PluginUIActor(request)
	if !ok {
		return "", ErrUnauthorized
	}
	return actor, nil
}

func decodeWAFWrite(request *http.Request) (wafWriteRequest, error) {
	body, err := io.ReadAll(io.LimitReader(request.Body, 1<<20))
	if err != nil {
		return wafWriteRequest{}, err
	}
	var decoded wafWriteRequest
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		return decoded, nil
	}
	if err := json.Unmarshal(trimmed, &decoded); err != nil {
		return wafWriteRequest{}, err
	}
	return decoded, nil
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
