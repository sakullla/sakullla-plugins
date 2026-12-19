package hostfixture

import (
	"encoding/json"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
	"github.com/sakullla/sakullla-plugins/plugins/waf"
)

type wafParityCorpus struct {
	Schema string          `json:"schema"`
	Cases  []wafParityCase `json:"cases"`
}

type wafParityCase struct {
	ID               string          `json:"id"`
	Config           json.RawMessage `json:"config"`
	Overlay          json.RawMessage `json:"overlay,omitempty"`
	Method           string          `json:"method,omitempty"`
	Path             string          `json:"path"`
	Query            string          `json:"query,omitempty"`
	Headers          string          `json:"headers,omitempty"`
	Body             string          `json:"body,omitempty"`
	BodyTruncated    bool            `json:"body_truncated,omitempty"`
	Source           string          `json:"source,omitempty"`
	EntryID          string          `json:"entry_id,omitempty"`
	ExpectedAction   string          `json:"expected_action"`
	ExpectedCategory string          `json:"expected_category,omitempty"`
	ForbidLeaks      []string        `json:"forbid_leaks,omitempty"`
}

func policyActionToString(action pluginsdk.PolicyAction) string {
	switch action {
	case pluginsdk.PolicyActionAllow:
		return "allow"
	case pluginsdk.PolicyActionObserve:
		return "observe"
	case pluginsdk.PolicyActionDeny:
		return "deny"
	default:
		return "unspecified"
	}
}

func TestWAFCrossLanguageParityCorpus(t *testing.T) {
	root, err := hostfixtureRepositoryRoot()
	if err != nil {
		t.Fatal(err)
	}
	rawCorpus, err := os.ReadFile(filepath.Join(root, "testing", "corpus", "waf", "parity-cases.json"))
	if err != nil {
		t.Fatalf("read parity corpus: %v", err)
	}
	var corpus wafParityCorpus
	if err := json.Unmarshal(rawCorpus, &corpus); err != nil {
		t.Fatalf("unmarshal parity corpus: %v", err)
	}
	if len(corpus.Cases) < 100 {
		t.Fatalf("parity corpus case count = %d, want >= 100", len(corpus.Cases))
	}

	artifact := buildWAFArtifact(t)
	fullGrants := []string{
		"http.inspect",
		"event.emit",
		"policy.read",
		"policy.atomic-state",
		"policy.monotonic-clock",
		string(pluginsdk.CapabilityPolicyTrustedSource),
	}

	// Group cases by identical raw config bytes to reuse initialized WASM instances.
	type configGroup struct {
		configKey string
		configRaw []byte
		cases     []wafParityCase
	}
	groupIdx := make(map[string]int)
	var groups []configGroup
	for _, c := range corpus.Cases {
		key := string(c.Config)
		idx, ok := groupIdx[key]
		if !ok {
			idx = len(groups)
			groupIdx[key] = idx
			groups = append(groups, configGroup{
				configKey: key,
				configRaw: append([]byte(nil), c.Config...),
			})
		}
		groups[idx].cases = append(groups[idx].cases, c)
	}

	coveredCategories := make(map[string]int)

	for _, group := range groups {
		cfg, err := waf.ParseConfiguration(group.configRaw)
		if err != nil {
			t.Fatalf("Go ParseConfiguration failed for group %s: %v", group.configKey, err)
		}

		session, status := startWAFArtifact(t, artifact, wafArtifactOptions{
			config:   group.configRaw,
			grants:   fullGrants,
			path:     "/",
			complete: true,
		})
		if status != pluginsdk.PolicyStatusOK {
			session.Close()
			t.Fatalf("WASM nre_policy_init failed (status=%d) for config %s", status, group.configKey)
		}

		for _, tc := range group.cases {
			tc := tc
			t.Run(tc.ID, func(t *testing.T) {
				var overlayObj *waf.EntryOverlay
				var overlayBytes []byte
				if len(tc.Overlay) > 0 {
					overlayBytes = append([]byte(nil), tc.Overlay...)
					parsedOverlay, err := waf.ParseEntryOverlay(overlayBytes)
					if err != nil {
						t.Fatalf("Go ParseEntryOverlay(%s): %v", string(overlayBytes), err)
					}
					overlayObj = parsedOverlay
				}

				sourceIP := tc.Source
				if sourceIP == "" {
					sourceIP = "192.0.2.10"
				}
				headersStr := tc.Headers
				if headersStr == "" {
					headersStr = "content-type: application/octet-stream"
				}
				method := tc.Method
				if method == "" {
					method = "GET"
				}

				simReq := waf.SimulateRequest{
					Method:          method,
					Path:            tc.Path,
					Query:           tc.Query,
					Headers:         waf.SimulateHeaders(headersStr),
					Body:            tc.Body,
					BodyTruncated:   tc.BodyTruncated,
					SourceIP:        sourceIP,
					EntryID:         tc.EntryID,
					OverlayOverride: overlayObj,
				}
				goResp := waf.SimulateEvaluation(cfg, simReq)

				var trustedSrc *pluginsdk.PolicyTrustedSource
				if tc.EntryID != "" {
					addr := netip.MustParseAddr(sourceIP)
					trustedSrc = &pluginsdk.PolicyTrustedSource{
						InstanceID:    "instance-waf-parity",
						Generation:    "waf-parity-1",
						EntryID:       tc.EntryID,
						PeerAddress:   addr,
						SourceAddress: addr,
						Authority:     pluginsdk.PolicySourceSocket,
					}
				}

				session.Reset()
				session.SetRequest(wafArtifactOptions{
					method:        method,
					path:          tc.Path,
					query:         tc.Query,
					headers:       []byte(headersStr),
					body:          []byte(tc.Body),
					complete:      !tc.BodyTruncated,
					source:        sourceIP,
					overlay:       overlayBytes,
					trustedSource: trustedSrc,
				})
				wasmPolicyAction := session.Evaluate()
				wasmAction := policyActionToString(wasmPolicyAction)

				if tc.ExpectedAction != "" && goResp.Action != tc.ExpectedAction {
					t.Errorf("Go action = %q, want expected_action %q (rule_id=%q category=%q score=%d reason=%q)",
						goResp.Action, tc.ExpectedAction, goResp.RuleID, goResp.Category, goResp.Score, goResp.Reason)
				}
				if tc.ExpectedCategory != "" && goResp.Category != tc.ExpectedCategory {
					t.Errorf("Go category = %q, want expected_category %q (rule_id=%q)",
						goResp.Category, tc.ExpectedCategory, goResp.RuleID)
				}

				if wasmAction != goResp.Action {
					t.Fatalf("MISMATCH action: Go=%q (rule=%q cat=%q score=%d status=%d reason=%q) vs WASM=%q (payload=%s)",
						goResp.Action, goResp.RuleID, goResp.Category, goResp.Score, goResp.StatusCode, goResp.Reason,
						wasmAction, string(session.lastPayload))
				}

				if wasmAction == "allow" {
					if len(session.lastPayload) != 0 {
						t.Errorf("WASM allow emitted unexpected payload: %s", string(session.lastPayload))
					}
					if goResp.StatusCode != 0 {
						t.Errorf("Go allow status_code = %d, want 0", goResp.StatusCode)
					}
					if goResp.RuleID != "" {
						t.Errorf("Go allow rule_id = %q, want empty", goResp.RuleID)
					}
				} else {
					var wasmPayload wafEventPayload
					if err := json.Unmarshal(session.lastPayload, &wasmPayload); err != nil {
						t.Fatalf("unmarshal WASM payload: %v (raw=%q)", err, string(session.lastPayload))
					}
					if wasmPayload.Disposition != goResp.Action {
						t.Errorf("MISMATCH disposition: Go=%q vs WASM=%q", goResp.Action, wasmPayload.Disposition)
					}
					if wasmPayload.RuleID != goResp.RuleID {
						t.Errorf("MISMATCH rule_id: Go=%q vs WASM=%q (go_rules=%v wasm_rules=%q)",
							goResp.RuleID, wasmPayload.RuleID, goResp.RuleIDs, wasmPayload.RuleIDs)
					}
					if wasmPayload.Category != goResp.Category {
						t.Errorf("MISMATCH category: Go=%q vs WASM=%q", goResp.Category, wasmPayload.Category)
					}
					if wasmPayload.Target != goResp.Target {
						t.Errorf("MISMATCH target: Go=%q vs WASM=%q", goResp.Target, wasmPayload.Target)
					}
					if wasmPayload.Score != goResp.Score {
						t.Errorf("MISMATCH score: Go=%d vs WASM=%d (go_rule=%q wasm_rule=%q)",
							goResp.Score, wasmPayload.Score, goResp.RuleID, wasmPayload.RuleID)
					}
					if wasmPayload.StatusCode != goResp.StatusCode {
						t.Errorf("MISMATCH status_code: Go=%d vs WASM=%d", goResp.StatusCode, wasmPayload.StatusCode)
					}
					if wasmPayload.Reason != goResp.Reason {
						t.Errorf("MISMATCH reason: Go=%q vs WASM=%q", goResp.Reason, wasmPayload.Reason)
					}
					if wasmPayload.BlockMessage != goResp.BlockMessage {
						t.Errorf("MISMATCH block_message: Go=%q vs WASM=%q", goResp.BlockMessage, wasmPayload.BlockMessage)
					}
					if wasmPayload.Category != "" {
						coveredCategories[wasmPayload.Category]++
					}
				}

				// Credential redaction check: zero plaintext secret leaks in either WASM event or Go simulator.
				for _, secret := range tc.ForbidLeaks {
					lowerSecret := strings.ToLower(secret)
					if strings.Contains(strings.ToLower(string(session.lastPayload)), lowerSecret) {
						t.Errorf("WASM event payload leaked secret %q: %s", secret, string(session.lastPayload))
					}
					if strings.Contains(strings.ToLower(goResp.MatchedSample), lowerSecret) {
						t.Errorf("Go matched_sample leaked secret %q: %q", secret, goResp.MatchedSample)
					}
					if strings.Contains(strings.ToLower(goResp.Normalized.Headers), lowerSecret) ||
						strings.Contains(strings.ToLower(goResp.Normalized.Query), lowerSecret) ||
						strings.Contains(strings.ToLower(goResp.Normalized.Body), lowerSecret) {
						t.Errorf("Go normalized preview leaked secret %q", secret)
					}
				}
			})
		}
		session.Close()
	}

	// Confirm all 10 managed categories were actually hit and verified in parity!
	wantCategories := []string{
		"lfi", "sqli", "xss", "rce", "ssrf",
		"xxe", "ssti", "sensitive_file", "scanner_ua", "protocol_anomaly",
	}
	for _, cat := range wantCategories {
		if coveredCategories[cat] == 0 {
			t.Errorf("parity corpus did not verify any hits for managed category %q", cat)
		}
	}
}

func TestWAFReDoSAndInvalidRegexRejectedParity(t *testing.T) {
	artifact := buildWAFArtifact(t)
	badPatterns := []struct {
		name    string
		pattern string
	}{
		{name: "backreference", pattern: `(a+)\1`},
		{name: "positive_lookahead", pattern: `(?=admin)admin`},
		{name: "negative_lookahead", pattern: `(?!safe)evil`},
		{name: "lookbehind", pattern: `(?<=foo)bar`},
		{name: "excessive_repetition", pattern: `a{1,200}`},
		{name: "unbalanced_group", pattern: `(abc`},
		{name: "unbalanced_class", pattern: `[a-z`},
		{name: "pattern_too_long", pattern: strings.Repeat("a", 513)},
	}
	for _, tc := range badPatterns {
		t.Run(tc.name, func(t *testing.T) {
			cfgObj := map[string]any{
				"default_mode": "deny",
				"custom_rules": []map[string]any{
					{
						"id":     "bad-rx",
						"action": "deny",
						"conditions": []map[string]any{
							{"field": "path", "operator": "regex", "value": tc.pattern},
						},
					},
				},
			}
			raw, err := json.Marshal(cfgObj)
			if err != nil {
				t.Fatal(err)
			}
			if _, goErr := waf.ParseConfiguration(raw); goErr == nil {
				t.Errorf("Go ParseConfiguration unexpectedly accepted unsafe regex %q", tc.pattern)
			}
			session, status := startWAFArtifact(t, artifact, wafArtifactOptions{
				config:   raw,
				path:     "/",
				complete: true,
			})
			session.Close()
			if status != pluginsdk.PolicyStatusInvalidArgument {
				t.Errorf("WASM nre_policy_init accepted unsafe regex %q: status=%d, want InvalidArgument", tc.pattern, status)
			}
		})
	}
}
