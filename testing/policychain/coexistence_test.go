package policychain

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
	"github.com/sakullla/nginx-reverse-emby/plugin-sdk/go/protoschema"
	ciwasm "github.com/sakullla/sakullla-plugins/internal/ci/wasm"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

type chainWasmArtifact struct {
	once     sync.Once
	artifact []byte
	err      error
}

var (
	chainIPArtifact   chainWasmArtifact
	chainRateArtifact chainWasmArtifact
	chainWAFArtifact  chainWasmArtifact
)

func resolveChainCargoTargetDir(repoRoot string) string {
	if configured := strings.TrimSpace(os.Getenv("CARGO_TARGET_DIR")); configured != "" {
		if filepath.IsAbs(configured) {
			return filepath.Clean(configured)
		}
		return filepath.Clean(filepath.Join(repoRoot, configured))
	}
	return filepath.Join(repoRoot, "target")
}

func withChainCargoTargetEnv(env []string, targetDir string) []string {
	out := make([]string, 0, len(env)+1)
	for _, entry := range env {
		if key, _, ok := strings.Cut(entry, "="); ok && strings.EqualFold(key, "CARGO_TARGET_DIR") {
			continue
		}
		out = append(out, entry)
	}
	return append(out, "CARGO_TARGET_DIR="+targetDir)
}

func loadChainArtifact(t *testing.T, cache *chainWasmArtifact, pkg, file string) []byte {
	t.Helper()
	cache.once.Do(func() {
		_, src, _, ok := runtime.Caller(0)
		if !ok {
			cache.err = fmt.Errorf("cannot locate policychain source")
			return
		}
		repoRoot := filepath.Clean(filepath.Join(filepath.Dir(src), "..", ".."))
		cargo, err := exec.LookPath("cargo")
		if err != nil {
			home, homeErr := os.UserHomeDir()
			if homeErr != nil {
				cache.err = err
				return
			}
			cargo = filepath.Join(home, ".cargo", "bin", "cargo")
		}
		targetDir := resolveChainCargoTargetDir(repoRoot)
		if err := os.MkdirAll(targetDir, 0o755); err != nil {
			cache.err = fmt.Errorf("create cargo target dir: %w", err)
			return
		}
		lockFile, err := os.OpenFile(filepath.Join(targetDir, ".nre-wasm-build.lock"), os.O_CREATE|os.O_RDWR, 0o600)
		if err != nil {
			cache.err = fmt.Errorf("open cargo build lock: %w", err)
			return
		}
		defer lockFile.Close()
		if err := lockChainCargoBuildFile(lockFile); err != nil {
			cache.err = fmt.Errorf("acquire cargo build lock: %w", err)
			return
		}
		defer unlockChainCargoBuildFile(lockFile)

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, cargo, "build", "-p", pkg, "--target", "wasm32-unknown-unknown", "--release", "--locked")
		cmd.Dir = repoRoot
		cmd.Env = withChainCargoTargetEnv(os.Environ(), targetDir)
		if out, err := cmd.CombinedOutput(); err != nil {
			cache.err = fmt.Errorf("cargo build %s: %w\n%s", pkg, err, out)
			return
		}
		raw, err := os.ReadFile(filepath.Join(targetDir, "wasm32-unknown-unknown", "release", file))
		if err != nil {
			cache.err = err
			return
		}
		norm, err := ciwasm.NormalizeEmptyFunctionTable(raw)
		if err != nil {
			cache.err = err
			return
		}
		if err := pluginsdk.ValidatePolicyV1WASM(norm, pluginsdk.PolicyV1MaxMemoryBytes); err != nil {
			cache.err = err
			return
		}
		cache.artifact = norm
	})
	if cache.err != nil {
		t.Fatalf("build %s: %v", pkg, cache.err)
	}
	return bytes.Clone(cache.artifact)
}

type sharedHostAtomicStore struct {
	mu           sync.Mutex
	nowNs        uint64
	state        map[string][]byte
	ttlNs        map[string]uint64
	keyOwner     map[string]Stage
	collisions   []string
	readsByStage map[Stage]map[string]bool
}

func newSharedHostAtomicStore(startNs uint64) *sharedHostAtomicStore {
	return &sharedHostAtomicStore{
		nowNs:        startNs,
		state:        make(map[string][]byte),
		ttlNs:        make(map[string]uint64),
		keyOwner:     make(map[string]Stage),
		readsByStage: make(map[Stage]map[string]bool),
	}
}

func (s *sharedHostAtomicStore) expireLocked(key string) {
	if exp, ok := s.ttlNs[key]; ok && exp > 0 && s.nowNs >= exp {
		delete(s.state, key)
		delete(s.ttlNs, key)
	}
}

func (s *sharedHostAtomicStore) get(stage Stage, key string) ([]byte, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.expireLocked(key)
	if s.readsByStage[stage] == nil {
		s.readsByStage[stage] = make(map[string]bool)
	}
	s.readsByStage[stage][key] = true
	val, ok := s.state[key]
	return append([]byte(nil), val...), ok
}

func (s *sharedHostAtomicStore) cas(stage Stage, key string, expectedPresent bool, expectedValue, newValue []byte, ttlMs uint64) (bool, bool, []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.expireLocked(key)
	if owner, exists := s.keyOwner[key]; exists && owner != stage {
		s.collisions = append(s.collisions, fmt.Sprintf("key %q owned by %s mutated by %s", key, owner, stage))
	} else {
		s.keyOwner[key] = stage
	}
	cur, exists := s.state[key]
	if expectedPresent == exists && (!expectedPresent || bytes.Equal(cur, expectedValue)) {
		s.state[key] = append([]byte(nil), newValue...)
		if ttlMs > 0 {
			s.ttlNs[key] = s.nowNs + ttlMs*1_000_000
		} else {
			delete(s.ttlNs, key)
		}
		return true, true, append([]byte(nil), s.state[key]...)
	}
	return false, exists, append([]byte(nil), cur...)
}

type chainHTTPRequest struct {
	Method  string `json:"method"`
	Path    string `json:"path"`
	Query   string `json:"query"`
	Headers string `json:"headers"`
	Body    string `json:"body"`
}

type chainWasmStage struct {
	t      *testing.T
	stage  Stage
	mu     sync.Mutex
	ctx    context.Context
	rt     wazero.Runtime
	guest  api.Module
	store  *sharedHostAtomicStore
	curReq chainHTTPRequest
	curSrc string
}

func startChainWasmStage(t *testing.T, stage Stage, artifact, config []byte, grants []string, store *sharedHostAtomicStore) *chainWasmStage {
	t.Helper()
	ctx := context.Background()
	rt := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfig().WithCoreFeatures(api.CoreFeaturesV2))
	s := &chainWasmStage{
		t:     t,
		stage: stage,
		ctx:   ctx,
		rt:    rt,
		store: store,
	}

	host := rt.NewHostModuleBuilder(pluginsdk.PolicyHostModule)
	for name, sig := range pluginsdk.PolicyV1HostFunctions() {
		name := name
		host.NewFunctionBuilder().WithGoModuleFunction(api.GoModuleFunc(func(_ context.Context, mod api.Module, stack []uint64) {
			reqPtr, reqLen := api.DecodeU32(stack[0]), api.DecodeU32(stack[1])
			respPtr, respCap := api.DecodeU32(stack[2]), api.DecodeU32(stack[3])
			reqBytes, ok := mod.Memory().Read(reqPtr, reqLen)
			if !ok {
				stack[0] = pluginsdk.PackPolicyHostResult(pluginsdk.PolicyStatusInvalidArgument, 0)
				return
			}
			var resp []byte
			var err error
			switch name {
			case pluginsdk.PolicyHostReadField:
				msg := unmarshalChainProto(t, "ReadFieldRequest", reqBytes)
				fieldName := msg.Get(msg.Descriptor().Fields().ByName("name")).String()
				val, found := s.readField(fieldName)
				resp, err = marshalChainBytesResp(val, found)
			case pluginsdk.PolicyHostReadNormalizedHTTP:
				resp, err = s.marshalNormalizedHTTP()
			case pluginsdk.PolicyHostReadBodyWindow:
				msg := unmarshalChainProto(t, "ReadBodyWindowRequest", reqBytes)
				offset := int(msg.Get(msg.Descriptor().Fields().ByName("offset")).Uint())
				length := int(msg.Get(msg.Descriptor().Fields().ByName("length")).Uint())
				body := []byte(s.curReq.Body)
				if offset >= len(body) {
					resp, err = marshalChainBytesResp(nil, true)
				} else {
					end := offset + length
					if end > len(body) {
						end = len(body)
					}
					resp, err = marshalChainBytesResp(body[offset:end], true)
				}
			case pluginsdk.PolicyHostStateGet:
				msg := unmarshalChainProto(t, "StateGetRequest", reqBytes)
				key := msg.Get(msg.Descriptor().Fields().ByName("key")).String()
				val, found := s.store.get(s.stage, key)
				resp, err = marshalChainBytesResp(val, found)
			case pluginsdk.PolicyHostStateCAS:
				msg := unmarshalChainProto(t, "StateCompareAndSwapRequest", reqBytes)
				f := msg.Descriptor().Fields()
				key := msg.Get(f.ByName("key")).String()
				expPresent := msg.Get(f.ByName("expected_present")).Bool()
				expVal := msg.Get(f.ByName("expected_value")).Bytes()
				newVal := msg.Get(f.ByName("new_value")).Bytes()
				ttlMs := msg.Get(f.ByName("ttl_ms")).Uint()
				swapped, curPresent, curVal := s.store.cas(s.stage, key, expPresent, expVal, newVal, ttlMs)
				resp, err = marshalChainCASResp(swapped, curPresent, curVal)
			case pluginsdk.PolicyHostMonotonicNow:
				s.store.mu.Lock()
				now := s.store.nowNs
				s.store.mu.Unlock()
				resp, err = marshalChainMonotonicResp(now)
			case pluginsdk.PolicyHostReadTrustedSource:
				addr := netip.MustParseAddr(s.curSrc)
				src := &pluginsdk.PolicyTrustedSource{
					InstanceID:    "instance-" + string(s.stage),
					Generation:    "coexist-gen-1",
					EntryID:       "entry-http-1",
					PeerAddress:   addr,
					SourceAddress: addr,
					Authority:     pluginsdk.PolicySourceSocket,
				}
				resp, err = pluginsdk.MarshalPolicyTrustedSourceResponse(
					pluginsdk.PolicyTrustedSourceResponse{Source: src},
					int(pluginsdk.PolicyV1MaxOutputFrameBytes),
				)
			case pluginsdk.PolicyHostEmitEvent, pluginsdk.PolicyHostAddMetric, pluginsdk.PolicyHostStatePut:
				resp = nil
			default:
				stack[0] = pluginsdk.PackPolicyHostResult(pluginsdk.PolicyStatusInvalidArgument, 0)
				return
			}
			if err != nil {
				stack[0] = pluginsdk.PackPolicyHostResult(pluginsdk.PolicyStatusInternal, 0)
				return
			}
			if len(resp) > int(respCap) {
				stack[0] = pluginsdk.PackPolicyHostResult(pluginsdk.PolicyStatusResourceExhausted, uint32(len(resp)))
				return
			}
			if len(resp) > 0 && !mod.Memory().Write(respPtr, resp) {
				stack[0] = pluginsdk.PackPolicyHostResult(pluginsdk.PolicyStatusInvalidArgument, 0)
				return
			}
			stack[0] = pluginsdk.PackPolicyHostResult(pluginsdk.PolicyStatusOK, uint32(len(resp)))
		}), chainWasmTypes(t, sig.Parameters), chainWasmTypes(t, sig.Results)).Export(name)
	}
	if _, err := host.Instantiate(ctx); err != nil {
		t.Fatal(err)
	}
	guest, err := rt.Instantiate(ctx, artifact)
	if err != nil {
		t.Fatal(err)
	}
	s.guest = guest

	initDesc, err := protoschema.Message("nre.plugin.policy.v1.InitRequest")
	if err != nil {
		t.Fatal(err)
	}
	initMsg := dynamicpb.NewMessage(initDesc)
	initMsg.Set(initDesc.Fields().ByName("config"), protoreflect.ValueOfBytes(config))
	initMsg.Set(initDesc.Fields().ByName("generation"), protoreflect.ValueOfString("coexist-gen-1"))
	list := initMsg.Mutable(initDesc.Fields().ByName("granted_scopes")).List()
	for _, g := range grants {
		list.Append(protoreflect.ValueOfString(g))
	}
	initWire, err := (proto.MarshalOptions{Deterministic: true}).Marshal(initMsg)
	if err != nil {
		t.Fatal(err)
	}
	ptr := chainAllocWrite(t, ctx, guest, initWire)
	res, err := guest.ExportedFunction(pluginsdk.PolicyExportInit).Call(ctx, uint64(ptr), uint64(len(initWire)))
	chainFree(t, ctx, guest, ptr, uint32(len(initWire)))
	if err != nil || len(res) != 1 || pluginsdk.PolicyStatus(uint32(res[0])) != pluginsdk.PolicyStatusOK {
		_ = rt.Close(ctx)
		t.Fatalf("stage %s init failed: res=%v err=%v", stage, res, err)
	}
	return s
}

func (s *chainWasmStage) Close() {
	if s.guest != nil {
		_ = s.guest.Close(s.ctx)
	}
	_ = s.rt.Close(s.ctx)
}

func (s *chainWasmStage) readField(name string) ([]byte, bool) {
	switch name {
	case "site":
		return []byte("app.example.com"), true
	case "method":
		return []byte(s.curReq.Method), true
	case "path":
		return []byte(s.curReq.Path), true
	case "query":
		return []byte(s.curReq.Query), true
	case "headers":
		return []byte(s.curReq.Headers), true
	case "trusted_source":
		return []byte(s.curSrc), true
	case "trusted_source_authenticated":
		return []byte("true"), true
	case "body_window_complete":
		return []byte("true"), true
	default:
		return nil, false
	}
}

func (s *chainWasmStage) marshalNormalizedHTTP() ([]byte, error) {
	desc, err := protoschema.Message("nre.plugin.policy.v1.NormalizedHTTPResponse")
	if err != nil {
		return nil, err
	}
	msg := dynamicpb.NewMessage(desc)
	f := desc.Fields()
	if s.curReq.Method != "" {
		msg.Set(f.ByName("method"), protoreflect.ValueOfBytes([]byte(s.curReq.Method)))
	}
	msg.Set(f.ByName("path"), protoreflect.ValueOfBytes([]byte(s.curReq.Path)))
	if s.curReq.Query != "" {
		msg.Set(f.ByName("query"), protoreflect.ValueOfBytes([]byte(s.curReq.Query)))
	}
	hdrs := s.curReq.Headers
	if hdrs == "" {
		hdrs = "host: app.example.com"
	}
	msg.Set(f.ByName("headers"), protoreflect.ValueOfBytes([]byte(hdrs)))
	msg.Set(f.ByName("trusted_source"), protoreflect.ValueOfBytes([]byte(s.curSrc)))
	msg.Set(f.ByName("trusted_source_authenticated"), protoreflect.ValueOfBool(true))
	msg.Set(f.ByName("body_window_complete"), protoreflect.ValueOfBool(true))
	msg.Set(f.ByName("body_window_length"), protoreflect.ValueOfUint32(uint32(len(s.curReq.Body))))
	return (proto.MarshalOptions{Deterministic: true}).Marshal(msg)
}

func (s *chainWasmStage) evaluator() Evaluator {
	return func(_ context.Context, req Request, _ map[string]string, tx *Transaction) (Decision, error) {
		s.mu.Lock()
		defer s.mu.Unlock()

		var httpReq chainHTTPRequest
		if len(req.Payload) > 0 {
			if err := json.Unmarshal(req.Payload, &httpReq); err != nil {
				return Decision{}, err
			}
		}
		if httpReq.Method == "" {
			httpReq.Method = "GET"
		}
		if httpReq.Path == "" {
			httpReq.Path = "/"
		}
		s.curReq = httpReq
		s.curSrc = req.Source

		normHTTP, err := s.marshalNormalizedHTTP()
		if err != nil {
			return Decision{}, err
		}
		evalDesc, err := protoschema.Message("nre.plugin.policy.v1.EvaluateRequest")
		if err != nil {
			return Decision{}, err
		}
		evalMsg := dynamicpb.NewMessage(evalDesc)
		ef := evalDesc.Fields()
		evalMsg.Set(ef.ByName("extension_point"), protoreflect.ValueOfString("http.request"))
		evalMsg.Set(ef.ByName("request_id"), protoreflect.ValueOfString(req.RequestID))
		evalMsg.Set(ef.ByName("normalized_http"), protoreflect.ValueOfBytes(normHTTP))
		evalWire, err := (proto.MarshalOptions{Deterministic: true}).Marshal(evalMsg)
		if err != nil {
			return Decision{}, err
		}

		inPtr := chainAllocWrite(s.t, s.ctx, s.guest, evalWire)
		res, err := s.guest.ExportedFunction(pluginsdk.PolicyExportEvaluate).Call(s.ctx, uint64(inPtr), uint64(len(evalWire)))
		if err != nil || len(res) != 1 {
			return Decision{}, fmt.Errorf("stage %s evaluate: %v", s.stage, err)
		}
		outPtr, outLen := pluginsdk.UnpackPolicyBuffer(res[0])
		outRaw, ok := s.guest.Memory().Read(outPtr, outLen)
		if !ok {
			return Decision{}, fmt.Errorf("stage %s invalid output range", s.stage)
		}
		outBytes := append([]byte(nil), outRaw...)
		chainFree(s.t, s.ctx, s.guest, inPtr, uint32(len(evalWire)))
		chainFree(s.t, s.ctx, s.guest, outPtr, outLen)
		if _, err := s.guest.ExportedFunction(pluginsdk.PolicyExportReset).Call(s.ctx); err != nil {
			return Decision{}, err
		}

		respMsg := unmarshalChainProto(s.t, "EvaluateResponse", outBytes)
		successField := respMsg.Descriptor().Fields().ByName("success")
		if !respMsg.Has(successField) {
			return Decision{}, fmt.Errorf("stage %s returned error: %v", s.stage, respMsg)
		}
		success := respMsg.Get(successField).Message()
		action := pluginsdk.PolicyAction(success.Get(success.Descriptor().Fields().ByName("action")).Enum())
		payload := string(success.Get(success.Descriptor().Fields().ByName("payload")).Bytes())
		if action != pluginsdk.PolicyActionAllow {
			tx.EmitEvent(fmt.Sprintf("%s:%s", s.stage, payload))
		}
		return Decision{Action: action, Reason: payload}, nil
	}
}

func TestThreePluginCoexistenceZeroKeyCollisionsAndDeterministicOrdering(t *testing.T) {
	ipArtifact := loadChainArtifact(t, &chainIPArtifact, "sakullla-ip-policy", "sakullla_ip_policy.wasm")
	rateArtifact := loadChainArtifact(t, &chainRateArtifact, "sakullla-rate-limit", "sakullla_rate_limit.wasm")
	wafArtifact := loadChainArtifact(t, &chainWAFArtifact, "sakullla-waf", "sakullla_waf.wasm")

	sharedStore := newSharedHostAtomicStore(100_000_000_000)

	ipCfg := []byte(`{"schema":"sakullla.ip-policy/v1","default_action":"allow","datasets":[],"province_whitelist":[],"rules":[{"id":"block-bad-net","action":"deny","selector":{"type":"cidr","value":"198.51.100.0/24"}}]}`)
	rateCfg := []byte(`{"enabled":true,"max_keys":1024,"http":{"source":{"emission_interval_ns":100000000,"burst":4},"global":{"enabled":true,"emission_interval_ns":50000000,"burst":20}},"l4":{"source":{"emission_interval_ns":100000000,"burst":4}}}`)
	wafCfg := []byte(`{
		"default_mode": "deny",
		"profile": "balanced",
		"rate_rules": [
			{"id": "waf-login-rl", "path_prefix": "/api/login", "method": "POST", "qps": 2, "burst": 2, "ban_durations_sec": [30]}
		],
		"adaptive_ban": {
			"enabled": true,
			"window_sec": 60,
			"violation_threshold": 2,
			"ban_durations_sec": [60]
		}
	}`)

	ipStage := startChainWasmStage(t, StageIPPolicy, ipArtifact, ipCfg, []string{
		"policy.read", "event.emit",
		string(pluginsdk.CapabilityPolicyTrustedSource),
		string(pluginsdk.CapabilityDatasetResolve),
		string(pluginsdk.CapabilityDatasetQuery),
	}, sharedStore)
	defer ipStage.Close()

	rateStage := startChainWasmStage(t, StageRateLimit, rateArtifact, rateCfg, []string{
		"policy.read", "event.emit",
		string(pluginsdk.CapabilityPolicyTrustedSource),
		"policy.atomic-state", "policy.monotonic-clock",
	}, sharedStore)
	defer rateStage.Close()

	wafStage := startChainWasmStage(t, StageWAF, wafArtifact, wafCfg, []string{
		"http.inspect", "policy.read", "event.emit",
		string(pluginsdk.CapabilityPolicyTrustedSource),
		"policy.atomic-state", "policy.monotonic-clock",
	}, sharedStore)
	defer wafStage.Close()

	harness := NewHarness()
	if err := harness.PutDefinition(Definition{
		Ref: "chain-coexist",
		Evaluators: map[Stage]Evaluator{
			StageIPPolicy:  ipStage.evaluator(),
			StageRateLimit: rateStage.evaluator(),
			StageWAF:       wafStage.evaluator(),
		},
	}); err != nil {
		t.Fatal(err)
	}
	if err := harness.PutBinding(Binding{
		ID:            "http-site-1",
		ChainRef:      "chain-coexist",
		Generation:    "coexist-gen-1",
		Enabled:       true,
		Granted:       true,
		FailureAction: pluginsdk.PolicyActionDeny,
		StageTimeout:  200 * time.Millisecond,
	}); err != nil {
		t.Fatal(err)
	}

	makeReq := func(id, src string, httpReq chainHTTPRequest) Request {
		raw, err := json.Marshal(httpReq)
		if err != nil {
			t.Fatal(err)
		}
		return Request{
			BindingID:     "http-site-1",
			Generation:    "coexist-gen-1",
			RequestID:     id,
			Source:        src,
			SourceTrusted: true,
			Payload:       raw,
		}
	}

	// 1. Blocked IP short-circuits at ip-policy (rate-limit and waf never run).
	tr1 := harness.Evaluate(context.Background(), makeReq("req-1", "198.51.100.99", chainHTTPRequest{Method: "GET", Path: "/etc/passwd"}))
	if tr1.Decision.Action != pluginsdk.PolicyActionDeny || !reflect.DeepEqual(tr1.Stages, []Stage{StageIPPolicy}) {
		t.Fatalf("blocked IP trace = %#v, want Deny at [ip-policy]", tr1)
	}

	// 2. Clean POST /api/login from 203.0.113.10 passes all 3 plugins (burst 1/2 WAF, 1/4 rate-limit).
	tr2 := harness.Evaluate(context.Background(), makeReq("req-2", "203.0.113.10", chainHTTPRequest{Method: "POST", Path: "/api/login"}))
	if tr2.Decision.Action != pluginsdk.PolicyActionAllow || !reflect.DeepEqual(tr2.Stages, FixedStages()) {
		t.Fatalf("clean login #1 trace = %#v, want Allow across all 3 stages", tr2)
	}

	// 3. Second POST /api/login passes (burst 2/2 WAF, 2/4 rate-limit).
	tr3 := harness.Evaluate(context.Background(), makeReq("req-3", "203.0.113.10", chainHTTPRequest{Method: "POST", Path: "/api/login"}))
	if tr3.Decision.Action != pluginsdk.PolicyActionAllow || !reflect.DeepEqual(tr3.Stages, FixedStages()) {
		t.Fatalf("clean login #2 trace = %#v, want Allow across all 3 stages", tr3)
	}

	// 4. Third immediate POST /api/login passes ip-policy & rate-limit (3/4), denied by WAF QPS (429) & installs waf:ban!
	tr4 := harness.Evaluate(context.Background(), makeReq("req-4", "203.0.113.10", chainHTTPRequest{Method: "POST", Path: "/api/login"}))
	if tr4.Decision.Action != pluginsdk.PolicyActionDeny || !reflect.DeepEqual(tr4.Stages, FixedStages()) {
		t.Fatalf("WAF QPS breach trace = %#v, want Deny at waf", tr4)
	}
	if !strings.Contains(tr4.Decision.Reason, `"status_code":429`) || !strings.Contains(tr4.Decision.Reason, `"reason":"rate_limited"`) {
		t.Fatalf("unexpected WAF QPS deny payload: %s", tr4.Decision.Reason)
	}

	// 5. Fourth immediate request to benign /api/home passes ip-policy & rate-limit (4/4), denied by WAF active_ban!
	tr5 := harness.Evaluate(context.Background(), makeReq("req-5", "203.0.113.10", chainHTTPRequest{Method: "GET", Path: "/api/home"}))
	if tr5.Decision.Action != pluginsdk.PolicyActionDeny || !reflect.DeepEqual(tr5.Stages, FixedStages()) {
		t.Fatalf("WAF active_ban trace = %#v, want Deny at waf", tr5)
	}
	if !strings.Contains(tr5.Decision.Reason, `"reason":"active_ban"`) {
		t.Fatalf("unexpected WAF active_ban payload: %s", tr5.Decision.Reason)
	}

	// 6. Fifth immediate request from 203.0.113.10 exceeds rate-limit burst=4 -> short-circuits at rate-limit!
	tr6 := harness.Evaluate(context.Background(), makeReq("req-6", "203.0.113.10", chainHTTPRequest{Method: "GET", Path: "/api/home"}))
	if tr6.Decision.Action != pluginsdk.PolicyActionDeny || !reflect.DeepEqual(tr6.Stages, []Stage{StageIPPolicy, StageRateLimit}) {
		t.Fatalf("rate-limit short-circuit trace = %#v, want Deny at [ip-policy, rate-limit]", tr6)
	}

	// 7. Distinct IP 203.0.113.20 sending SQLi passes ip-policy & rate-limit, denied 403 by WAF!
	tr7 := harness.Evaluate(context.Background(), makeReq("req-7", "203.0.113.20", chainHTTPRequest{Method: "GET", Path: "/search", Query: "q=1 UNION SELECT 1"}))
	if tr7.Decision.Action != pluginsdk.PolicyActionDeny || !reflect.DeepEqual(tr7.Stages, FixedStages()) {
		t.Fatalf("WAF SQLi trace = %#v, want Deny at waf", tr7)
	}
	if !strings.Contains(tr7.Decision.Reason, `"status_code":403`) || !strings.Contains(tr7.Decision.Reason, `"rule_id":"managed-sqli-union"`) {
		t.Fatalf("unexpected WAF SQLi payload: %s", tr7.Decision.Reason)
	}

	// 8. Verify ZERO atomic-state key collisions and strict namespace separation (`waf:` vs `rate-limit`).
	sharedStore.mu.Lock()
	defer sharedStore.mu.Unlock()
	if len(sharedStore.collisions) != 0 {
		t.Fatalf("atomic-state key collisions detected: %v", sharedStore.collisions)
	}
	var rateKeys, wafKeys int
	for key, owner := range sharedStore.keyOwner {
		switch owner {
		case StageWAF:
			wafKeys++
			if !strings.HasPrefix(key, "waf:") {
				t.Errorf("WAF wrote key %q outside waf: prefix", key)
			}
		case StageRateLimit:
			rateKeys++
			if strings.HasPrefix(key, "waf:") {
				t.Errorf("rate-limit wrote key %q colliding with waf: prefix", key)
			}
		default:
			t.Errorf("unexpected atomic-state writer %s for key %q", owner, key)
		}
	}
	if rateKeys == 0 || wafKeys == 0 {
		t.Fatalf("expected both rate-limit and waf to write atomic state keys; rate=%d waf=%d", rateKeys, wafKeys)
	}
	if _, hasBan := sharedStore.state["waf:ban:global:203.0.113.10"]; !hasBan {
		t.Fatalf("expected waf:ban:global:203.0.113.10 in shared state")
	}
}

func unmarshalChainProto(t *testing.T, name string, wire []byte) *dynamicpb.Message {
	t.Helper()
	desc, err := protoschema.Message(protoreflect.FullName("nre.plugin.policy.v1." + name))
	if err != nil {
		t.Fatal(err)
	}
	msg := dynamicpb.NewMessage(desc)
	if err := proto.Unmarshal(wire, msg); err != nil {
		t.Fatal(err)
	}
	return msg
}

func marshalChainBytesResp(value []byte, found bool) ([]byte, error) {
	desc, err := protoschema.Message("nre.plugin.policy.v1.BytesResponse")
	if err != nil {
		return nil, err
	}
	msg := dynamicpb.NewMessage(desc)
	msg.Set(desc.Fields().ByName("value"), protoreflect.ValueOfBytes(value))
	msg.Set(desc.Fields().ByName("found"), protoreflect.ValueOfBool(found))
	return (proto.MarshalOptions{Deterministic: true}).Marshal(msg)
}

func marshalChainMonotonicResp(ns uint64) ([]byte, error) {
	desc, err := protoschema.Message("nre.plugin.policy.v1.MonotonicNowResponse")
	if err != nil {
		return nil, err
	}
	msg := dynamicpb.NewMessage(desc)
	msg.Set(desc.Fields().ByName("nanoseconds"), protoreflect.ValueOfUint64(ns))
	return (proto.MarshalOptions{Deterministic: true}).Marshal(msg)
}

func marshalChainCASResp(swapped, curPresent bool, curVal []byte) ([]byte, error) {
	desc, err := protoschema.Message("nre.plugin.policy.v1.StateCompareAndSwapResponse")
	if err != nil {
		return nil, err
	}
	msg := dynamicpb.NewMessage(desc)
	msg.Set(desc.Fields().ByName("swapped"), protoreflect.ValueOfBool(swapped))
	msg.Set(desc.Fields().ByName("current_present"), protoreflect.ValueOfBool(curPresent))
	msg.Set(desc.Fields().ByName("current_value"), protoreflect.ValueOfBytes(curVal))
	return (proto.MarshalOptions{Deterministic: true}).Marshal(msg)
}

func chainAllocWrite(t *testing.T, ctx context.Context, mod api.Module, wire []byte) uint32 {
	t.Helper()
	res, err := mod.ExportedFunction(pluginsdk.PolicyExportAllocate).Call(ctx, uint64(len(wire)))
	if err != nil || len(res) != 1 {
		t.Fatalf("allocate: res=%v err=%v", res, err)
	}
	ptr := uint32(res[0])
	if ptr == 0 || !mod.Memory().Write(ptr, wire) {
		t.Fatalf("invalid alloc ptr %d", ptr)
	}
	return ptr
}

func chainFree(t *testing.T, ctx context.Context, mod api.Module, ptr, length uint32) {
	t.Helper()
	if _, err := mod.ExportedFunction(pluginsdk.PolicyExportFree).Call(ctx, uint64(ptr), uint64(length)); err != nil {
		t.Fatalf("free: %v", err)
	}
}

func chainWasmTypes(t *testing.T, vals []pluginsdk.WASMValueType) []api.ValueType {
	t.Helper()
	out := make([]api.ValueType, len(vals))
	for i, v := range vals {
		switch v {
		case pluginsdk.WASMI32:
			out[i] = api.ValueTypeI32
		case pluginsdk.WASMI64:
			out[i] = api.ValueTypeI64
		default:
			t.Fatalf("unsupported wasm type %d", v)
		}
	}
	return out
}
