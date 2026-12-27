package waf

import (
	"net/http"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
	"github.com/sakullla/sakullla-plugins/plugins/waf/internal/uiaccess"
)

type overviewControls struct {
	WebEnabled                bool                 `json:"web_enabled"`
	IPEnabled                 bool                 `json:"ip_enabled"`
	Ready                     bool                 `json:"ready"`
	DefaultMode               string               `json:"default_mode"`
	Profile                   string               `json:"profile"`
	AnomalyThreshold          int                  `json:"anomaly_threshold"`
	EffectiveAnomalyThreshold int                  `json:"effective_anomaly_threshold"`
	BodyInspectMaxBytes       int                  `json:"body_inspect_max_bytes"`
	BodyTruncatedAction       string               `json:"body_truncated_action"`
	AdaptiveBan               *AdaptiveBanConfig   `json:"adaptive_ban,omitempty"`
	BlockResponse             *BlockResponseConfig `json:"block_response,omitempty"`
	Access                    overviewAccess       `json:"access"`
}

func controlsFor(cfg Configuration, request *http.Request) overviewControls {
	return overviewControls{
		WebEnabled: !cfg.WebDisabled, IPEnabled: !cfg.IPDisabled,
		Ready:                     true,
		DefaultMode:               cfg.EffectiveDefaultMode(),
		Profile:                   cfg.EffectiveProfile(),
		AnomalyThreshold:          cfg.AnomalyThreshold,
		EffectiveAnomalyThreshold: cfg.EffectiveAnomalyThreshold(),
		BodyInspectMaxBytes:       cfg.EffectiveBodyInspectMaxBytes(),
		BodyTruncatedAction:       cfg.EffectiveBodyTruncatedAction(),
		AdaptiveBan:               cfg.AdaptiveBan,
		BlockResponse:             cfg.BlockResponse,
		Access:                    overviewAccess{CanRead: true, CanWrite: uiaccess.CanWrite(request)},
	}
}

// Keep the original overview for API callers. The UI loads controls locally,
// recent activity separately, and the live Agent count only when needed.
// Never send a full ban list, duplicate aggregations or rule overrides here.
func (controller *Controller) serveOverviewSection(writer http.ResponseWriter, request *http.Request, agentID, section string) {
	if section != "controls" && agentID == "" {
		writeJSONAny(writer, http.StatusBadRequest, map[string]string{"error": ErrAgentRequired.Error()})
		return
	}
	switch section {
	case "controls":
		writeJSONAny(writer, http.StatusOK, controlsFor(controller.configSnapshot(), request))
	case "activity":
		state := controller.stateResponseWithOptions(request.Context(), agentID, "", wafStateOptions{
			includeEntries: true, includeEvents: true, partialCoverage: true,
		})
		if state.RecentEvents == nil {
			state.RecentEvents = []SecurityEvent{}
		}
		writeJSONAny(writer, http.StatusOK, map[string]any{
			"ready": true, "agent_id": agentID,
			"coverage": state.Coverage, "events_available": state.EventsAvailable,
			"recent_events": state.RecentEvents, "event_summary": state.EventSummary,
			"event_aggregations": state.EventAggregations, "notice": state.Notice,
		})
	case "bans":
		summary := map[string]any{"ready": true, "agent_id": agentID, "bans_available": false}
		if controller.policyState != nil && !controller.configSnapshot().WebDisabled {
			result, err := controller.policyState.ListBans(request.Context(), agentID, pluginsdk.PolicyStateManageMaxListLimit)
			if err == nil {
				summary["bans_available"] = true
				summary["active_bans_count"] = len(result.Bans)
				summary["truncated"] = result.Truncated
			}
		}
		writeJSONAny(writer, http.StatusOK, summary)
	default:
		writeJSONAny(writer, http.StatusBadRequest, map[string]string{"error": ErrInvalidConfig.Error()})
	}
}
