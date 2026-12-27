package ippolicy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
	"github.com/sakullla/sakullla-plugins/plugins/waf/internal/uiaccess"
)

type APIResponse struct {
	Ready        bool                               `json:"ready"`
	Config       Configuration                      `json:"config"`
	Policy       *pluginsdk.PolicyControlResponse   `json:"policy,omitempty"`
	Entry        *pluginsdk.PolicyControlResponse   `json:"entry,omitempty"`
	Entries      []pluginsdk.PolicyEntrySnapshot    `json:"entries"`
	EntryOverlay *EntryOverlay                      `json:"entry_overlay,omitempty"`
	Bindings     []pluginsdk.DatasetBindingResponse `json:"bindings"`
	Datasets     []DatasetView                      `json:"datasets"`
	Events       []pluginsdk.PolicyEvent            `json:"events"`
	Provinces    []ProvinceOption                   `json:"provinces"`
	Issues       []string                           `json:"issues"`
	Error        string                             `json:"error,omitempty"`
	Access       APIAccess                          `json:"access"`
}

type APIAccess struct {
	CanRead  bool `json:"can_read"`
	CanWrite bool `json:"can_write"`
}

type DatasetView struct {
	Definition      DatasetDefinition                `json:"definition"`
	Versions        []pluginsdk.DatasetVersion       `json:"versions"`
	Classifications []pluginsdk.DatasetCatalogEntry  `json:"classifications"`
	Status          *pluginsdk.DatasetStatusResponse `json:"status,omitempty"`
	Error           string                           `json:"error,omitempty"`
}

var errVersionChanged = errors.New("策略已更新，请刷新后核对修改。")

type writeRequest struct {
	ExpectedVersion *pluginsdk.PolicySettingsVersion `json:"expected_version,omitempty"`
	Mode            string                           `json:"mode"`
	Config          Configuration                    `json:"config"`
	Entry           *pluginsdk.PolicyEntryTarget     `json:"entry,omitempty"`
	Reset           bool                             `json:"reset,omitempty"`
	Binding         *BindingMutation                 `json:"binding,omitempty"`
	Dataset         *DatasetMutation                 `json:"dataset,omitempty"`
	Rules           []Rule                           `json:"rules,omitempty"`
}

func (controller *Controller) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	if controller.runtime == nil {
		writeJSON(writer, http.StatusServiceUnavailable, map[string]string{"error": ErrUnavailable.Error()})
		return
	}
	if request.Method == http.MethodPost {
		if !uiaccess.CanWrite(request) {
			writeJSON(writer, http.StatusForbidden, map[string]string{"error": ErrUnauthorized.Error()})
			return
		}
		controller.writes.Lock()
		defer controller.writes.Unlock()
	}
	switch request.URL.Path {
	case "/api/ip/state":
		controller.serveState(writer, request)
	case "/api/ip/config":
		controller.serveConfig(writer, request)
	case "/api/ip/entry-mode":
		controller.serveEntryMode(writer, request)
	case "/api/ip/binding":
		controller.serveBinding(writer, request)
	case "/api/ip/dataset":
		controller.serveDataset(writer, request)
	case "/api/ip/entry-rules":
		controller.serveEntryRules(writer, request)
	default:
		http.Error(writer, "IP 策略页面未找到", http.StatusNotFound)
	}
}

func (controller *Controller) serveState(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		writer.Header().Set("Allow", "GET, HEAD")
		writeJSON(writer, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if !uiAuthorized(request) {
		writeJSON(writer, http.StatusForbidden, map[string]string{"error": ErrUnauthorized.Error()})
		return
	}
	query := request.URL.Query()
	switch query.Get("section") {
	case "entry", "entries":
		response, err := controller.entrySection(request.Context(), query)
		writeResult(writer, response, err)
		return
	case "", "events", "datasets":
	default:
		writeResult(writer, nil, ErrInvalidConfig)
		return
	}
	response := controller.state(request)
	status := http.StatusOK
	if response.Error == ErrUnauthorized.Error() {
		status = http.StatusForbidden
	} else if !response.Ready {
		status = http.StatusServiceUnavailable
	}
	switch query.Get("section") {
	case "events":
		writeJSON(writer, status, map[string]any{
			"ready": response.Ready, "events": response.Events, "issues": response.Issues,
			"entries": nodeEntries(response.Entries, query.Get("node_id")), "error": response.Error,
			"entries_at_limit": len(response.Entries) == pluginsdk.PolicyControlListMaxEntries,
		})
	case "datasets":
		writeJSON(writer, status, map[string]any{
			"ready": response.Ready, "datasets": response.Datasets, "bindings": response.Bindings,
			"issues": response.Issues, "error": response.Error,
		})
	default:
		writeJSON(writer, status, response)
	}
}

func queryFlagEnabled(values url.Values, key string) bool {
	raw := strings.TrimSpace(values.Get(key))
	if raw == "" {
		return true
	}
	return !strings.EqualFold(raw, "false") && raw != "0"
}

func (controller *Controller) state(request *http.Request) APIResponse {
	ctx := request.Context()
	query := request.URL.Query()
	entryToken := strings.TrimSpace(query.Get("entry_token"))
	nodeID := cleanIdentity(query.Get("node_id"))
	includeEntries := queryFlagEnabled(query, "include_entries")
	includeDatasets := queryFlagEnabled(query, "include_datasets")
	includeEvents := queryFlagEnabled(query, "include_events")
	switch query.Get("section") {
	case "events":
		entryToken, includeDatasets, includeEvents = "", false, true
	case "datasets":
		entryToken, includeEntries, includeDatasets, includeEvents = "", false, true, false
	}

	var config Configuration
	if query.Get("section") != "events" {
		config = controller.currentConfig()
	}
	response := APIResponse{
		Ready:     true,
		Config:    config,
		Entries:   []pluginsdk.PolicyEntrySnapshot{},
		Bindings:  []pluginsdk.DatasetBindingResponse{},
		Datasets:  []DatasetView{},
		Events:    []pluginsdk.PolicyEvent{},
		Provinces: cachedProvinces[:],
		Issues:    []string{},
		Access:    APIAccess{CanRead: true, CanWrite: uiaccess.CanWrite(request)},
	}
	policyState, err := controller.inspectPolicy(ctx, nil)
	if err != nil {
		response.Ready, response.Error = false, publicError(err)
		return response
	}
	response.Policy = &policyState

	needEntries := includeEntries || entryToken != ""
	needDatasets := includeDatasets && len(config.Datasets) > 0
	needEvents := includeEvents && nodeID != ""

	var (
		entriesResult    []pluginsdk.PolicyEntrySnapshot
		entryResult      *pluginsdk.PolicyControlResponse
		overlayResult    *EntryOverlay
		entriesIssue     string
		entryDetailIssue string

		datasetViews   []DatasetView
		bindingResults []pluginsdk.DatasetBindingResponse
		bindingOK      []bool

		eventsResult []pluginsdk.PolicyEvent
		eventsIssue  string
	)

	if needDatasets {
		datasetViews = make([]DatasetView, len(config.Datasets))
		bindingResults = make([]pluginsdk.DatasetBindingResponse, len(config.Datasets))
		bindingOK = make([]bool, len(config.Datasets))
	}

	var wg sync.WaitGroup

	if needEntries {
		wg.Add(1)
		go func() {
			defer wg.Done()
			listed, listErr := controller.listPolicyEntries(ctx)
			if listErr != nil {
				entriesIssue = "入口列表不可用"
				return
			}
			if includeEntries {
				entriesResult = make([]pluginsdk.PolicyEntrySnapshot, len(listed.Entries))
				copy(entriesResult, listed.Entries)
			}
			if entryToken == "" {
				return
			}
			found := false
			for _, snapshot := range listed.Entries {
				if snapshot.Entry.Token != entryToken {
					continue
				}
				found = true
				entryState, entryErr := controller.inspectPolicyTarget(ctx, listed.InstanceID, listed.Stage, &snapshot.Entry)
				if entryErr != nil {
					entryDetailIssue = "入口状态不可用"
					break
				}
				entryResult = &entryState
				overlay := EntryOverlay{Schema: OverlaySchema, Rules: []Rule{}}
				if len(entryState.Overlay) != 0 {
					parsed, overlayErr := ParseEntryOverlay(entryState.Overlay, config)
					if overlayErr != nil {
						entryDetailIssue = "入口规则不可用"
						break
					}
					overlay = parsed
				}
				overlayResult = &overlay
				break
			}
			if !found {
				entryDetailIssue = "入口已不存在"
			}
		}()
	}

	if needDatasets {
		for index, definition := range config.Datasets {
			index, definition := index, definition
			wg.Add(1)
			go func() {
				defer wg.Done()
				view := DatasetView{
					Definition:      definition,
					Versions:        []pluginsdk.DatasetVersion{},
					Classifications: []pluginsdk.DatasetCatalogEntry{},
				}

				var (
					binding    pluginsdk.DatasetBindingResponse
					bindingErr error
					history    pluginsdk.DatasetCatalogResponse
					historyErr error
					status     pluginsdk.DatasetStatusResponse
					statusErr  error
					dsWG       sync.WaitGroup
				)

				dsWG.Add(1)
				go func() {
					defer dsWG.Done()
					bindingRequest := pluginsdk.DatasetBindingRequest{
						Action:     pluginsdk.DatasetBindingInspect,
						InstanceID: policyState.InstanceID,
						SourceID:   definition.SourceID,
						Targets:    pluginsdk.ExecutionTargetSelection{Mode: pluginsdk.ExecutionTargetsEffective},
					}
					binding, bindingErr = controller.runtime.ManageDatasetBinding(ctx, bindingRequest)
				}()
				if nodeID != "" {
					dsWG.Add(1)
					go func() {
						defer dsWG.Done()
						status, statusErr = controller.runtime.DatasetStatus(ctx, pluginsdk.DatasetStatusRequest{
							SourceID: definition.SourceID,
							NodeID:   nodeID,
						})
					}()
				}
				history, historyErr = controller.runtime.DatasetCatalog(ctx, pluginsdk.DatasetCatalogRequest{
					SourceID: definition.SourceID,
					Limit:    pluginsdk.DatasetMaxCatalogPage,
				})
				dsWG.Wait()

				if bindingErr != nil {
					view.Error = "数据绑定状态不可用"
				} else {
					bindingResults[index] = binding
					bindingOK[index] = true
				}
				if historyErr != nil {
					view.Error = joinIssue(view.Error, "版本目录不可用")
				} else {
					view.Versions = history.Versions
					version := ""
					if bindingErr == nil && binding.Desired != nil {
						version = binding.Desired.Spec.VersionDigest
					} else if len(history.Versions) > 0 {
						version = history.Versions[0].Digest
					}
					if version != "" {
						catalog, catalogErr := controller.runtime.DatasetCatalog(ctx, pluginsdk.DatasetCatalogRequest{
							SourceID:      definition.SourceID,
							VersionDigest: version,
							Limit:         pluginsdk.DatasetMaxCatalogPage,
						})
						if catalogErr != nil {
							view.Error = joinIssue(view.Error, "分类目录不可用")
						} else {
							view.Classifications = catalog.Classifications
						}
					}
				}
				if nodeID != "" {
					if statusErr != nil {
						view.Error = joinIssue(view.Error, "节点数据状态不可用")
					} else {
						view.Status = &status
					}
				}
				datasetViews[index] = view
			}()
		}
	}

	if needEvents {
		eventReq := pluginsdk.EventListRequest{
			AgentID:     nodeID,
			Path:        strings.TrimSpace(query.Get("path")),
			Disposition: strings.TrimSpace(query.Get("disposition")),
			Since:       strings.TrimSpace(query.Get("since")),
			Until:       strings.TrimSpace(query.Get("until")),
		}
		if eventReq.Validate() != nil {
			eventsIssue = "事件筛选参数无效"
		} else {
			wg.Add(1)
			go func() {
				defer wg.Done()
				eventsResult, eventsIssue = controller.recentIPEvents(ctx, eventReq)
			}()
		}
	}

	wg.Wait()

	if entriesResult != nil {
		response.Entries = entriesResult
	}
	response.Entry = entryResult
	response.EntryOverlay = overlayResult
	if entriesIssue != "" {
		response.Issues = append(response.Issues, entriesIssue)
	}
	if entryDetailIssue != "" {
		response.Issues = append(response.Issues, entryDetailIssue)
	}
	if needDatasets {
		response.Datasets = datasetViews
		for index, ok := range bindingOK {
			if ok {
				response.Bindings = append(response.Bindings, bindingResults[index])
			}
		}
	}
	if eventsResult != nil {
		response.Events = eventsResult
	}
	if eventsIssue != "" {
		response.Issues = append(response.Issues, eventsIssue)
	}
	return response
}

func (controller *Controller) serveEntryRules(writer http.ResponseWriter, request *http.Request) {
	body, ok := controller.decodeWrite(writer, request)
	if !ok {
		return
	}
	if body.Entry == nil || body.Rules == nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "入口身份或规则列表缺失"})
		return
	}
	result, err := controller.setEntryRules(request.Context(), *body.Entry, body.Rules, body.ExpectedVersion)
	writeResult(writer, result, err)
}

func (controller *Controller) serveConfig(writer http.ResponseWriter, request *http.Request) {
	body, ok := controller.decodeWrite(writer, request)
	if !ok {
		return
	}
	result, err := controller.replacePolicy(request.Context(), body.Config, pluginsdk.PolicyMode(body.Mode), body.ExpectedVersion)
	writeResult(writer, result, err)
}

func (controller *Controller) serveEntryMode(writer http.ResponseWriter, request *http.Request) {
	body, ok := controller.decodeWrite(writer, request)
	if !ok {
		return
	}
	if body.Entry == nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "入口身份缺失"})
		return
	}
	result, err := controller.setEntryMode(request.Context(), *body.Entry, pluginsdk.PolicyMode(body.Mode), body.Reset, body.ExpectedVersion)
	writeResult(writer, result, err)
}

func (controller *Controller) serveBinding(writer http.ResponseWriter, request *http.Request) {
	body, ok := controller.decodeWrite(writer, request)
	if !ok {
		return
	}
	if body.Binding == nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "数据绑定参数缺失"})
		return
	}
	result, err := controller.bindDatasetAtomic(request.Context(), *body.Binding, body.ExpectedVersion)
	writeResult(writer, result, err)
}

func (controller *Controller) serveDataset(writer http.ResponseWriter, request *http.Request) {
	body, ok := controller.decodeWrite(writer, request)
	if !ok {
		return
	}
	if body.Dataset == nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "数据源操作缺失"})
		return
	}
	result, err := controller.controlDataset(request.Context(), *body.Dataset)
	writeResult(writer, result, err)
}

func (controller *Controller) setEntryRules(ctx context.Context, claimed pluginsdk.PolicyEntryTarget, rules []Rule, expected *pluginsdk.PolicySettingsVersion) (any, error) {
	if claimed.Validate() != nil || claimed.Token == "" || len(rules) > MaxOverlayRules {
		return nil, fmt.Errorf("%w: 入口身份或规则数量无效", ErrInvalidConfig)
	}
	config := controller.currentConfig()
	ownedRules := make([]Rule, len(rules))
	copy(ownedRules, rules)
	overlay := EntryOverlay{Schema: OverlaySchema, Rules: ownedRules}
	if err := validateEntryOverlay(overlay, config); err != nil {
		return nil, err
	}
	encoded, err := json.Marshal(overlay)
	if err != nil || len(encoded) > pluginsdk.PolicyStageOverlayMaxBytes {
		return nil, fmt.Errorf("%w: 入口规则超过字节上限", ErrInvalidConfig)
	}
	current, err := controller.inspectForWrite(ctx, &claimed, expected)
	if err != nil {
		return nil, err
	}
	mode, err := pluginsdk.ResolvePolicyMode(current.Desired.Settings)
	if err != nil || mode.Validate() != nil {
		return nil, ErrUnavailable
	}
	return controller.replaceEntry(ctx, current, mode, encoded)
}

func (controller *Controller) decodeWrite(writer http.ResponseWriter, request *http.Request) (writeRequest, bool) {
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", http.MethodPost)
		writeJSON(writer, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return writeRequest{}, false
	}
	if !uiAuthorized(request) {
		writeJSON(writer, http.StatusForbidden, map[string]string{"error": ErrUnauthorized.Error()})
		return writeRequest{}, false
	}
	raw, err := io.ReadAll(io.LimitReader(request.Body, pluginsdk.PluginHostPayloadMaxBytes+1))
	if err != nil || len(raw) > pluginsdk.PluginHostPayloadMaxBytes {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "请求超过边界"})
		return writeRequest{}, false
	}
	var body writeRequest
	if err := decodeStrictJSON(raw, &body); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "请求 JSON 无效"})
		return writeRequest{}, false
	}
	return body, true
}

func uiAuthorized(request *http.Request) bool {
	_, ok := pluginsdk.PluginUIActor(request)
	return ok
}

func writeResult(writer http.ResponseWriter, result any, err error) {
	if err == nil {
		writeJSON(writer, http.StatusOK, result)
		return
	}
	status := http.StatusServiceUnavailable
	if errors.Is(err, ErrUnauthorized) {
		status = http.StatusForbidden
	} else if errors.Is(err, errVersionChanged) {
		status = http.StatusConflict
	} else if errors.Is(err, ErrInvalidConfig) {
		status = http.StatusBadRequest
	}
	writeJSON(writer, status, map[string]string{"error": publicError(err)})
}

func publicError(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, ErrInvalidConfig), errors.Is(err, ErrUnauthorized), errors.Is(err, ErrUnavailable), errors.Is(err, errVersionChanged):
		return err.Error()
	default:
		return ErrUnavailable.Error()
	}
}

func writeJSON(writer http.ResponseWriter, status int, payload any) {
	_ = pluginsdk.WritePluginUIJSON(writer, status, payload)
}
func mustJSON(value any) json.RawMessage { encoded, _ := json.Marshal(value); return encoded }
func joinIssue(left, right string) string {
	if left == "" {
		return right
	}
	return left + "；" + right
}
