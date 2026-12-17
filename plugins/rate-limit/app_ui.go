package ratelimit

import (
	"embed"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

//go:embed assets/ui/*
var appUIAssets embed.FS

const (
	unavailableMessage = "暂时无法管理速率限制。"
	deniedMessage      = "无权管理速率限制。"
)

type APIAccess struct {
	CanRead  bool `json:"can_read"`
	CanWrite bool `json:"can_write"`
}

type APIResponse struct {
	Ready            bool                             `json:"ready"`
	Config           Configuration                    `json:"config"`
	Presets          []Preset                         `json:"presets"`
	Policy           *pluginsdk.PolicyControlResponse `json:"policy,omitempty"`
	Entries          []pluginsdk.PolicyEntrySnapshot  `json:"entries"`
	EntriesAvailable bool                             `json:"entries_available"`
	Events           []pluginsdk.PolicyEvent          `json:"events"`
	EventsAvailable  bool                             `json:"events_available"`
	Issues           []string                         `json:"issues"`
	Error            string                           `json:"error,omitempty"`
	Access           APIAccess                        `json:"access"`
}

func (controller *Controller) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	pluginsdk.SetPluginUIResponseHeaders(writer.Header())
	if pluginsdk.ServePluginUIAsset(writer, request, appUIAssets, "assets/ui") {
		return
	}
	if !controller.uiReady() {
		writeRateLimitJSON(writer, http.StatusServiceUnavailable, APIResponse{
			Ready:   false,
			Config:  DefaultConfiguration(),
			Presets: Presets(),
			Entries: []pluginsdk.PolicyEntrySnapshot{},
			Events:  []pluginsdk.PolicyEvent{},
			Issues:  []string{"管理进程尚未激活"},
			Error:   unavailableMessage,
		})
		return
	}
	switch request.URL.Path {
	case "/api/state":
		controller.serveState(writer, request)
	case "/api/config":
		controller.serveConfig(writer, request)
	case "/api/reset":
		controller.serveReset(writer, request)
	default:
		http.Error(writer, "速率限制页面未找到", http.StatusNotFound)
	}
}

func (controller *Controller) serveState(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		writer.Header().Set("Allow", "GET, HEAD")
		writeRateLimitJSON(writer, http.StatusMethodNotAllowed, APIResponse{
			Config:  controller.currentConfig(),
			Presets: Presets(),
			Entries: []pluginsdk.PolicyEntrySnapshot{},
			Events:  []pluginsdk.PolicyEvent{},
			Issues:  []string{},
			Error:   "method not allowed",
		})
		return
	}
	if _, err := uiIdentity(request); err != nil {
		writeRateLimitJSON(writer, http.StatusForbidden, APIResponse{
			Config:  DefaultConfiguration(),
			Presets: Presets(),
			Entries: []pluginsdk.PolicyEntrySnapshot{},
			Events:  []pluginsdk.PolicyEvent{},
			Issues:  []string{},
			Error:   deniedMessage,
		})
		return
	}
	response := controller.stateResponse(request)
	writeRateLimitJSON(writer, http.StatusOK, response)
}

func (controller *Controller) stateResponse(request *http.Request) APIResponse {
	query := request.URL.Query()
	includePolicy := query.Get("include_policy") != "false"
	includeEntries := query.Get("include_entries") != "false"
	includeEvents := query.Get("include_events") != "false"

	agentID := strings.TrimSpace(query.Get("agent_id"))
	if agentID == "" {
		agentID = strings.TrimSpace(query.Get("node_id"))
	}

	response := APIResponse{
		Ready:   true,
		Config:  controller.currentConfig(),
		Presets: Presets(),
		Entries: []pluginsdk.PolicyEntrySnapshot{},
		Events:  []pluginsdk.PolicyEvent{},
		Issues:  []string{},
		Access: APIAccess{
			CanRead:  true,
			CanWrite: controller.configs != nil,
		},
	}

	var (
		wg               sync.WaitGroup
		policyState      *pluginsdk.PolicyControlResponse
		policyIssue      string
		entries          []pluginsdk.PolicyEntrySnapshot
		entriesAvailable bool
		entriesIssue     string
		events           []pluginsdk.PolicyEvent
		eventsAvailable  bool
		eventsIssue      string
	)

	ctx := request.Context()
	if includePolicy && controller.policy != nil {
		wg.Add(1)
		go func() {
			defer wg.Done()
			inspected, err := controller.policy.InspectPolicy(ctx)
			if err != nil {
				policyIssue = "策略状态暂不可用"
				return
			}
			policyState = &inspected
		}()
	}

	if includeEntries && controller.policy != nil {
		wg.Add(1)
		go func() {
			defer wg.Done()
			listed, err := controller.policy.ListEntries(ctx)
			if err != nil {
				entriesIssue = "入口列表暂不可用"
				return
			}
			entries = listed
			entriesAvailable = true
		}()
	}

	if includeEvents && controller.events != nil && agentID != "" {
		filter, ok := parseEventFilter(agentID, query)
		if !ok {
			eventsIssue = "事件筛选参数无效"
		} else {
			wg.Add(1)
			go func() {
				defer wg.Done()
				listed, err := controller.events.ListEvents(ctx, filter)
				if err != nil {
					eventsIssue = "诊断事件暂不可用"
					return
				}
				events = listed
				eventsAvailable = true
			}()
		}
	}

	wg.Wait()

	if policyState != nil {
		response.Policy = policyState
	}
	if policyIssue != "" {
		response.Issues = append(response.Issues, policyIssue)
	}
	if entriesAvailable {
		response.Entries = entries
		response.EntriesAvailable = true
	} else if entriesIssue != "" {
		response.Issues = append(response.Issues, entriesIssue)
	}
	if eventsAvailable {
		response.Events = events
		response.EventsAvailable = true
	} else if eventsIssue != "" {
		response.Issues = append(response.Issues, eventsIssue)
	}

	return response
}

func (controller *Controller) serveConfig(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", http.MethodPost)
		writeRateLimitJSON(writer, http.StatusMethodNotAllowed, APIResponse{
			Config:  controller.currentConfig(),
			Presets: Presets(),
			Entries: []pluginsdk.PolicyEntrySnapshot{},
			Events:  []pluginsdk.PolicyEvent{},
			Issues:  []string{},
			Error:   "method not allowed",
		})
		return
	}
	if _, err := uiIdentity(request); err != nil {
		writeRateLimitJSON(writer, http.StatusForbidden, APIResponse{
			Config:  DefaultConfiguration(),
			Presets: Presets(),
			Entries: []pluginsdk.PolicyEntrySnapshot{},
			Events:  []pluginsdk.PolicyEvent{},
			Issues:  []string{},
			Error:   deniedMessage,
		})
		return
	}
	raw, err := io.ReadAll(io.LimitReader(request.Body, pluginsdk.PluginHostPayloadMaxBytes+1))
	if err != nil || len(raw) > pluginsdk.PluginHostPayloadMaxBytes {
		writeRateLimitJSON(writer, http.StatusBadRequest, APIResponse{
			Ready:   true,
			Config:  controller.currentConfig(),
			Presets: Presets(),
			Entries: []pluginsdk.PolicyEntrySnapshot{},
			Events:  []pluginsdk.PolicyEvent{},
			Issues:  []string{},
			Error:   "请求超过大小限制。",
		})
		return
	}
	parsed, err := ParseStrictConfiguration(raw)
	if err != nil {
		writeRateLimitJSON(writer, http.StatusBadRequest, APIResponse{
			Ready:   true,
			Config:  controller.currentConfig(),
			Presets: Presets(),
			Entries: []pluginsdk.PolicyEntrySnapshot{},
			Events:  []pluginsdk.PolicyEvent{},
			Issues:  []string{},
			Error:   err.Error(),
		})
		return
	}
	ctx := withOperationKey(request.Context(), request.Header.Get(pluginsdk.HeaderPluginOperationKey))
	if err := controller.replaceConfig(ctx, parsed); err != nil {
		writeRateLimitJSON(writer, statusForError(err), APIResponse{
			Ready:   true,
			Config:  controller.currentConfig(),
			Presets: Presets(),
			Entries: []pluginsdk.PolicyEntrySnapshot{},
			Events:  []pluginsdk.PolicyEvent{},
			Issues:  []string{},
			Error:   publicError(err),
		})
		return
	}
	writeRateLimitJSON(writer, http.StatusOK, APIResponse{
		Ready:   true,
		Config:  parsed,
		Presets: Presets(),
		Entries: []pluginsdk.PolicyEntrySnapshot{},
		Events:  []pluginsdk.PolicyEvent{},
		Issues:  []string{},
		Access:  APIAccess{CanRead: true, CanWrite: true},
	})
}

func (controller *Controller) serveReset(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", http.MethodPost)
		writeRateLimitJSON(writer, http.StatusMethodNotAllowed, APIResponse{
			Config:  controller.currentConfig(),
			Presets: Presets(),
			Entries: []pluginsdk.PolicyEntrySnapshot{},
			Events:  []pluginsdk.PolicyEvent{},
			Issues:  []string{},
			Error:   "method not allowed",
		})
		return
	}
	if _, err := uiIdentity(request); err != nil {
		writeRateLimitJSON(writer, http.StatusForbidden, APIResponse{
			Config:  DefaultConfiguration(),
			Presets: Presets(),
			Entries: []pluginsdk.PolicyEntrySnapshot{},
			Events:  []pluginsdk.PolicyEvent{},
			Issues:  []string{},
			Error:   deniedMessage,
		})
		return
	}
	ctx := withOperationKey(request.Context(), request.Header.Get(pluginsdk.HeaderPluginOperationKey))
	defaults, err := controller.resetConfig(ctx)
	if err != nil {
		writeRateLimitJSON(writer, statusForError(err), APIResponse{
			Ready:   true,
			Config:  controller.currentConfig(),
			Presets: Presets(),
			Entries: []pluginsdk.PolicyEntrySnapshot{},
			Events:  []pluginsdk.PolicyEvent{},
			Issues:  []string{},
			Error:   publicError(err),
		})
		return
	}
	writeRateLimitJSON(writer, http.StatusOK, APIResponse{
		Ready:   true,
		Config:  defaults,
		Presets: Presets(),
		Entries: []pluginsdk.PolicyEntrySnapshot{},
		Events:  []pluginsdk.PolicyEvent{},
		Issues:  []string{},
		Access:  APIAccess{CanRead: true, CanWrite: true},
	})
}

func parseEventFilter(agentID string, query map[string][]string) (EventFilter, bool) {
	if !validAgentID(agentID) {
		return EventFilter{}, false
	}
	first := func(key string) string {
		values := query[key]
		if len(values) == 0 {
			return ""
		}
		return strings.TrimSpace(values[0])
	}
	filter := EventFilter{
		AgentID:     agentID,
		Path:        first("path"),
		Disposition: first("disposition"),
		Since:       first("since"),
		Until:       first("until"),
	}
	if rawLimit := first("limit"); rawLimit != "" {
		parsed, err := strconv.Atoi(rawLimit)
		if err != nil || parsed <= 0 || parsed > 200 {
			return EventFilter{}, false
		}
		filter.Limit = parsed
	}
	return filter, true
}

func uiIdentity(request *http.Request) (string, error) {
	actor, ok := pluginsdk.PluginUIActor(request)
	if !ok {
		return "", ErrUnauthorized
	}
	return actor, nil
}

func statusForError(err error) int {
	switch {
	case errors.Is(err, ErrUnauthorized):
		return http.StatusForbidden
	case errors.Is(err, ErrInvalidConfig), errors.Is(err, ErrAgentRequired):
		return http.StatusBadRequest
	default:
		return http.StatusServiceUnavailable
	}
}

func publicError(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, ErrUnauthorized):
		return deniedMessage
	case errors.Is(err, ErrInvalidConfig), errors.Is(err, ErrAgentRequired):
		return err.Error()
	default:
		return unavailableMessage
	}
}

func writeRateLimitJSON(writer http.ResponseWriter, status int, payload APIResponse) {
	_ = pluginsdk.WritePluginUIJSON(writer, status, payload)
}
