package hostfixture

import (
	"bytes"
	"context"
	"testing"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
	"github.com/sakullla/nginx-reverse-emby/plugin-sdk/go/protoschema"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

func TestWAFStreamingBodyWindowObserveDenyBudgetGeneration(t *testing.T) {
	artifact := buildWAFArtifact(t)
	if err := pluginsdk.ValidatePolicyV1WASM(artifact, pluginsdk.PolicyV1MaxMemoryBytes); err != nil {
		t.Fatalf("WAF artifact violates canonical nre:policy/v1 ABI: %v", err)
	}
	if bytes.Contains(artifact, []byte("wasi_snapshot_preview1")) {
		t.Fatal("WAF artifact unexpectedly imports WASI")
	}
}

func TestWAFArtifactInitEvaluateConfigAndBodyWindowBoundaries(t *testing.T) {
	artifact := buildWAFArtifact(t)
	denyWithObserveNeedle := []byte(`{"default_mode":"deny","custom_rules":[{"id":"observe-probe","conditions":[{"field":"path","operator":"contains","value":"observe"}]}],"exclusions":[{"rule_id":"observe-probe","path_prefix":"/allowed"}]}`)
	if status, action := runWAFArtifact(t, artifact, denyWithObserveNeedle, "/observe", nil, true); status != pluginsdk.PolicyStatusOK || action != pluginsdk.PolicyActionDeny {
		t.Fatalf("deny custom rule = status %d action %d", status, action)
	}
	if status, action := runWAFArtifact(t, artifact, denyWithObserveNeedle, "/allowed/observe", nil, true); status != pluginsdk.PolicyStatusOK || action != pluginsdk.PolicyActionAllow {
		t.Fatalf("excluded custom rule = status %d action %d", status, action)
	}
	if status, _ := runWAFArtifact(t, artifact, []byte(`{"default_mode":"deny","unknown":true}`), "/", nil, true); status != pluginsdk.PolicyStatusInvalidArgument {
		t.Fatalf("invalid config init status = %d", status)
	}

	complete := bytes.Repeat([]byte{'a'}, 4088)
	copy(complete[len(complete)-len("<script"):], []byte("<script"))
	if status, action := runWAFArtifact(t, artifact, []byte(`{"default_mode":"deny"}`), "/upload", complete, true); status != pluginsdk.PolicyStatusOK || action != pluginsdk.PolicyActionDeny {
		t.Fatalf("complete 4088-byte window = status %d action %d", status, action)
	}
	truncated := bytes.Repeat([]byte{'a'}, 4089)
	if status, action := runWAFArtifact(t, artifact, []byte(`{"default_mode":"deny"}`), "/upload", truncated, false); status != pluginsdk.PolicyStatusOK || action != pluginsdk.PolicyActionObserve {
		t.Fatalf("truncated 4089-byte body = status %d action %d", status, action)
	}
}

func TestWAFDefaultObserveOverlayAndExpandedManagedRules(t *testing.T) {
	artifact := buildWAFArtifact(t)
	// A v0.3.2 instance reaches the policy guest before the first management save.
	if status, action := runWAFArtifact(t, artifact, []byte(`{"mode":"deny"}`), "/etc/passwd", nil, true); status != pluginsdk.PolicyStatusOK || action != pluginsdk.PolicyActionDeny {
		t.Fatalf("stored v0.3.2 deny mode = status %d action %d", status, action)
	}
	if status, action := runWAFArtifact(t, artifact, []byte(`{}`), "/etc/passwd", nil, true); status != pluginsdk.PolicyStatusOK || action != pluginsdk.PolicyActionObserve {
		t.Fatalf("default observe /etc/passwd = status %d action %d", status, action)
	}
	if status, action := runWAFArtifact(t, artifact, []byte(`{}`), "/safe", nil, true); status != pluginsdk.PolicyStatusOK || action != pluginsdk.PolicyActionAllow {
		t.Fatalf("default observe benign = status %d action %d", status, action)
	}
	if status, action := runWAFArtifactWith(t, artifact, wafArtifactOptions{
		config: []byte(`{}`), path: "/etc/passwd", complete: true, overlay: []byte(`{"mode":"deny"}`),
	}); status != pluginsdk.PolicyStatusOK || action != pluginsdk.PolicyActionDeny {
		t.Fatalf("deny overlay = status %d action %d", status, action)
	}
	if status, action := runWAFArtifactWith(t, artifact, wafArtifactOptions{
		config: []byte(`{"default_mode":"deny"}`), path: "/etc/passwd", complete: true, overlay: []byte(`{"mode":"observe"}`),
	}); status != pluginsdk.PolicyStatusOK || action != pluginsdk.PolicyActionObserve {
		t.Fatalf("observe overlay = status %d action %d", status, action)
	}
	if status, action := runWAFArtifactWith(t, artifact, wafArtifactOptions{
		config: []byte(`{"default_mode":"deny"}`), path: "/etc/passwd", complete: true, overlay: []byte(`{"mode":"off"}`),
	}); status != pluginsdk.PolicyStatusOK || action != pluginsdk.PolicyActionAllow {
		t.Fatalf("off overlay = status %d action %d", status, action)
	}
	if status, action := runWAFArtifactWith(t, artifact, wafArtifactOptions{
		config: []byte(`{}`), path: "/", query: "q=1 OR 1=1", complete: true,
	}); status != pluginsdk.PolicyStatusOK || action != pluginsdk.PolicyActionObserve {
		t.Fatalf("expanded sqli observe = status %d action %d", status, action)
	}
	if status, action := runWAFArtifactWith(t, artifact, wafArtifactOptions{
		config:   []byte(`{}`),
		path:     "/",
		headers:  []byte("${jndi:ldap://evil}"),
		complete: true,
	}); status != pluginsdk.PolicyStatusOK || action != pluginsdk.PolicyActionObserve {
		t.Fatalf("expanded log4j observe = status %d action %d", status, action)
	}

	session, status := startWAFArtifact(t, artifact, wafArtifactOptions{
		config: []byte(`{}`), path: "/etc/passwd", complete: true, overlay: []byte(`{"mode":"block"}`),
	})
	defer session.Close()
	if status != pluginsdk.PolicyStatusOK {
		t.Fatalf("invalid overlay init status = %d", status)
	}
	if !session.EvaluateHasError() {
		t.Fatal("invalid overlay evaluate succeeded")
	}
}

func TestWAFArtifactResetPreservesInitializedGenerationConfig(t *testing.T) {
	artifact := buildWAFArtifact(t)
	observeWithCustomRule := []byte(`{"default_mode":"observe","custom_rules":[{"id":"reset-probe","conditions":[{"field":"path","operator":"contains","value":"reset-probe"}]}]}`)
	session, status := initPolicyArtifact(t, artifact, observeWithCustomRule, "/reset-probe", nil, true)
	defer session.Close()
	if status != pluginsdk.PolicyStatusOK {
		t.Fatalf("init status = %d", status)
	}
	for evaluation := 1; evaluation <= 3; evaluation++ {
		if action := session.Evaluate(); action != pluginsdk.PolicyActionObserve {
			t.Fatalf("evaluation %d after one init = action %d, want observe", evaluation, action)
		}
		if evaluation < 3 {
			session.Reset()
		}
	}
}

func TestWAFArtifactHostCallsAreDemandDriven(t *testing.T) {
	artifact := buildWAFArtifact(t)

	t.Run("allow", func(t *testing.T) {
		session, status := initPolicyArtifact(t, artifact, []byte(`{"default_mode":"deny"}`), "/safe", nil, true)
		defer session.Close()
		if status != pluginsdk.PolicyStatusOK || session.Evaluate() != pluginsdk.PolicyActionAllow {
			t.Fatalf("allow evaluation status = %d", status)
		}
		for _, name := range []string{pluginsdk.PolicyHostStateGet, pluginsdk.PolicyHostStatePut} {
			if calls := session.HostCalls(name); calls != 0 {
				t.Fatalf("%s calls = %d, want 0", name, calls)
			}
		}
		for _, field := range []string{"method", "site"} {
			if calls := session.FieldCalls(field); calls != 0 {
				t.Fatalf("read_field(%q) calls = %d, want 0", field, calls)
			}
		}
		if len(session.lastPayload) != 0 {
			t.Fatalf("ALLOW payload = %q, want empty", session.lastPayload)
		}
		if calls := session.HostCalls(pluginsdk.PolicyHostReadNormalizedHTTP); calls != 0 {
			t.Fatalf("normalized HTTP calls = %d, want 0", calls)
		}
		if calls := session.TotalHostCalls(); calls != 0 {
			t.Fatalf("ALLOW host calls = %d, want 0", calls)
		}
	})

	t.Run("snapshot import fallback", func(t *testing.T) {
		session, status := initPolicyArtifact(t, artifact, []byte(`{"default_mode":"deny"}`), "/safe", nil, true)
		defer session.Close()
		if status != pluginsdk.PolicyStatusOK || session.EvaluateWithImportFallback() != pluginsdk.PolicyActionAllow {
			t.Fatalf("fallback evaluation status = %d", status)
		}
		if calls := session.HostCalls(pluginsdk.PolicyHostReadNormalizedHTTP); calls != 1 {
			t.Fatalf("normalized HTTP fallback calls = %d, want 1", calls)
		}
		if calls := session.TotalHostCalls(); calls != 1 {
			t.Fatalf("fallback host calls = %d, want 1", calls)
		}
	})

	t.Run("path match", func(t *testing.T) {
		config := []byte(`{"default_mode":"deny","custom_rules":[{"id":"path-probe","conditions":[{"field":"path","operator":"contains","value":"probe"}]}]}`)
		session, status := initPolicyArtifact(t, artifact, config, "/probe", nil, true)
		defer session.Close()
		if status != pluginsdk.PolicyStatusOK || session.Evaluate() != pluginsdk.PolicyActionDeny {
			t.Fatalf("path evaluation status = %d", status)
		}
		if calls := session.HostCalls(pluginsdk.PolicyHostReadBodyWindow); calls != 0 {
			t.Fatalf("read_body_window calls = %d, want 0", calls)
		}
		if calls := session.FieldCalls("body_window_complete"); calls != 0 {
			t.Fatalf("body_window_complete calls = %d, want 0", calls)
		}
		if calls := session.TotalHostCalls(); calls != 2 {
			t.Fatalf("path match host calls = %d, want 2", calls)
		}
	})

	t.Run("body rule excluded", func(t *testing.T) {
		config := []byte(`{"default_mode":"deny","exclusions":[{"rule_id":"managed-xss-script","path_prefix":"/"},{"rule_id":"managed-xss-iframe","path_prefix":"/"},{"rule_id":"managed-xss-svg","path_prefix":"/"},{"rule_id":"managed-sqli-union-body","path_prefix":"/"}]}`)
		session, status := initPolicyArtifact(t, artifact, config, "/safe", nil, true)
		defer session.Close()
		if status != pluginsdk.PolicyStatusOK || session.Evaluate() != pluginsdk.PolicyActionAllow {
			t.Fatalf("excluded body evaluation status = %d", status)
		}
		if calls := session.HostCalls(pluginsdk.PolicyHostReadBodyWindow); calls != 0 {
			t.Fatalf("read_body_window calls = %d, want 0", calls)
		}
		if calls := session.TotalHostCalls(); calls != 0 {
			t.Fatalf("excluded body host calls = %d, want 0", calls)
		}
	})
}

type wafArtifactOptions struct {
	config              []byte
	method              string
	path                string
	query               string
	headers             []byte
	body                []byte
	complete            bool
	bodyUnavailable     bool
	source              string
	unauthenticated     bool
	requestID           string
	overlay             []byte
	grants              []string
	generation          string
	trustedSource       *pluginsdk.PolicyTrustedSource
	trustedSourceStatus pluginsdk.PolicyStatus
	datasetReferences   map[string]pluginsdk.DatasetReference
	datasetStatus       pluginsdk.DatasetQueryStatus
	datasetMatches      map[string]pluginsdk.DatasetMatch
	extensionPoint      string
	monotonicNow        func() uint64
	atomicState         map[string][]byte
	atomicStateTTL      map[string]uint64
	atomicStateMaxKeys  int
}

type wafEventPayload struct {
	Site          string `json:"site"`
	RuleID        string `json:"rule_id"`
	RuleIDs       string `json:"rule_ids"`
	Digest        string `json:"digest"`
	Disposition   string `json:"disposition"`
	Reason        string `json:"reason"`
	Method        string `json:"method"`
	Target        string `json:"target"`
	Category      string `json:"category"`
	Score         int    `json:"score"`
	MatchedSample string `json:"matched_sample"`
	RequestID     string `json:"request_id"`
	StatusCode    int    `json:"status_code"`
	RetryAfter    int    `json:"retry_after"`
	BlockMessage  string `json:"block_message"`
}

type policyArtifactSession struct {
	t               *testing.T
	ctx             context.Context
	runtime         wazero.Runtime
	guest           api.Module
	evaluateCount   int
	eventCount      int
	statePutCount   int
	hostCalls       map[string]int
	fieldCalls      map[string]int
	lastPayload     []byte
	securityEvents  []pluginsdk.PolicySecurityEvent
	normalizedHTTP  []byte
	overlay         []byte
	extensionPoint  string
	method          string
	path            string
	query           string
	headers         []byte
	body            []byte
	complete        bool
	bodyUnavailable bool
	source          []byte
	authenticated   bool
	requestID       string
	trustedSource   *pluginsdk.PolicyTrustedSource
	atomicState     map[string][]byte
	atomicStateTTL  map[string]uint64
}

func runWAFArtifact(t *testing.T, artifact, config []byte, path string, body []byte, complete bool) (pluginsdk.PolicyStatus, pluginsdk.PolicyAction) {
	t.Helper()
	return runWAFArtifactWith(t, artifact, wafArtifactOptions{config: config, path: path, body: body, complete: complete})
}

func runWAFArtifactWith(t *testing.T, artifact []byte, options wafArtifactOptions) (pluginsdk.PolicyStatus, pluginsdk.PolicyAction) {
	t.Helper()
	session, status := startWAFArtifact(t, artifact, options)
	defer session.Close()
	if status != pluginsdk.PolicyStatusOK {
		return status, pluginsdk.PolicyActionUnspecified
	}
	return status, session.Evaluate()
}

func initPolicyArtifact(t *testing.T, artifact, config []byte, path string, body []byte, complete bool) (*policyArtifactSession, pluginsdk.PolicyStatus) {
	t.Helper()
	return startWAFArtifact(t, artifact, wafArtifactOptions{config: config, path: path, body: body, complete: complete})
}

func startWAFArtifact(t *testing.T, artifact []byte, options wafArtifactOptions) (*policyArtifactSession, pluginsdk.PolicyStatus) {
	t.Helper()
	ctx := context.Background()
	runtime := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfig().WithCoreFeatures(api.CoreFeaturesV2))
	atomicState := options.atomicState
	if atomicState == nil {
		atomicState = make(map[string][]byte)
	}
	atomicStateTTL := options.atomicStateTTL
	session := &policyArtifactSession{
		t:              t,
		ctx:            ctx,
		runtime:        runtime,
		hostCalls:      make(map[string]int),
		fieldCalls:     make(map[string]int),
		overlay:        options.overlay,
		extensionPoint: options.extensionPoint,
		atomicState:    atomicState,
		atomicStateTTL: atomicStateTTL,
	}
	session.applyRequestOptions(options)
	var defaultNow uint64 = 1_000_000_000
	monotonicNow := options.monotonicNow
	if monotonicNow == nil {
		monotonicNow = func() uint64 { return defaultNow }
	}
	expireStateKey := func(key string) {
		if session.atomicStateTTL == nil {
			return
		}
		if exp, hasTTL := session.atomicStateTTL[key]; hasTTL && exp > 0 && monotonicNow() >= exp {
			delete(session.atomicState, key)
			delete(session.atomicStateTTL, key)
		}
	}
	host := runtime.NewHostModuleBuilder(pluginsdk.PolicyHostModule)
	for name, signature := range pluginsdk.PolicyV1HostFunctions() {
		name := name
		host.NewFunctionBuilder().WithGoModuleFunction(api.GoModuleFunc(func(_ context.Context, module api.Module, stack []uint64) {
			session.hostCalls[name]++
			requestPointer, requestLength := api.DecodeU32(stack[0]), api.DecodeU32(stack[1])
			responsePointer, responseCapacity := api.DecodeU32(stack[2]), api.DecodeU32(stack[3])
			request, ok := module.Memory().Read(requestPointer, requestLength)
			if !ok {
				stack[0] = pluginsdk.PackPolicyHostResult(pluginsdk.PolicyStatusInvalidArgument, 0)
				return
			}
			var response []byte
			var err error
			switch name {
			case pluginsdk.PolicyHostReadField:
				message := decodeWAFPolicyMessage(t, "ReadFieldRequest", request)
				field := wafMessageString(t, message, "name")
				session.fieldCalls[field]++
				value, found := session.readField(field)
				response, err = marshalWAFBytesResponse(value, found)
			case pluginsdk.PolicyHostReadNormalizedHTTP:
				response, err = marshalWAFNormalizedHTTPResponse(
					session.method, session.path, session.query, session.headers, session.source, session.authenticated, len(session.body), session.complete,
				)
			case pluginsdk.PolicyHostReadBodyWindow:
				message := decodeWAFPolicyMessage(t, "ReadBodyWindowRequest", request)
				if session.bodyUnavailable {
					response, err = marshalWAFBytesResponse(nil, false)
					break
				}
				offset := int(wafMessageUint(t, message, "offset"))
				length := int(wafMessageUint(t, message, "length"))
				body := session.body
				if offset >= len(body) {
					response, err = marshalWAFBytesResponse(nil, true)
				} else {
					end := offset + length
					if end > len(body) {
						end = len(body)
					}
					response, err = marshalWAFBytesResponse(body[offset:end], true)
				}
			case pluginsdk.PolicyHostStateGet:
				message := decodeWAFPolicyMessage(t, "StateGetRequest", request)
				key := wafMessageString(t, message, "key")
				expireStateKey(key)
				value, found := session.atomicState[key]
				response, err = marshalWAFBytesResponse(value, found)
			case pluginsdk.PolicyHostStatePut:
				session.statePutCount++
				response = nil
			case pluginsdk.PolicyHostMonotonicNow:
				response, err = marshalMonotonicNowResponse(monotonicNow())
			case pluginsdk.PolicyHostStateCAS:
				message := decodeWAFPolicyMessage(t, "StateCompareAndSwapRequest", request)
				key := wafMessageString(t, message, "key")
				expireStateKey(key)
				expectedPresent := message.ProtoReflect().Get(wafField(t, message, "expected_present")).Bool()
				expectedValue := message.ProtoReflect().Get(wafField(t, message, "expected_value")).Bytes()
				newValue := message.ProtoReflect().Get(wafField(t, message, "new_value")).Bytes()
				ttlMs := wafMessageUint(t, message, "ttl_ms")
				current, exists := session.atomicState[key]
				swapped := false
				if expectedPresent == exists && (!expectedPresent || bytes.Equal(current, expectedValue)) {
					if !exists && options.atomicStateMaxKeys > 0 && len(session.atomicState) >= options.atomicStateMaxKeys {
						stack[0] = pluginsdk.PackPolicyHostResult(pluginsdk.PolicyStatusResourceExhausted, 0)
						return
					}
					session.atomicState[key] = append([]byte(nil), newValue...)
					if session.atomicStateTTL != nil {
						if ttlMs > 0 {
							session.atomicStateTTL[key] = monotonicNow() + ttlMs*1_000_000
						} else {
							delete(session.atomicStateTTL, key)
						}
					}
					current = session.atomicState[key]
					exists = true
					swapped = true
				}
				response, err = marshalStateCASResponse(swapped, exists, current)
			case pluginsdk.PolicyHostEmitEvent:
				session.eventCount++
				event, decodeErr := pluginsdk.UnmarshalPolicySecurityEvent(request, int(pluginsdk.PolicyV1MaxInputFrameBytes))
				if decodeErr != nil {
					stack[0] = pluginsdk.PackPolicyHostResult(pluginsdk.PolicyStatusInvalidArgument, 0)
					return
				}
				session.securityEvents = append(session.securityEvents, event)
				response = nil
			case pluginsdk.PolicyHostAddMetric:
				response = nil
			case pluginsdk.PolicyHostReadTrustedSource:
				if options.trustedSourceStatus != 0 && options.trustedSourceStatus != pluginsdk.PolicyStatusOK {
					stack[0] = pluginsdk.PackPolicyHostResult(options.trustedSourceStatus, 0)
					return
				}
				if session.trustedSource == nil {
					stack[0] = pluginsdk.PackPolicyHostResult(pluginsdk.PolicyStatusUnavailable, 0)
					return
				}
				response, err = pluginsdk.MarshalPolicyTrustedSourceResponse(pluginsdk.PolicyTrustedSourceResponse{Source: session.trustedSource}, int(pluginsdk.PolicyV1MaxOutputFrameBytes))
			case pluginsdk.PolicyHostDatasetResolve:
				resolve, decodeErr := pluginsdk.UnmarshalPolicyDatasetResolveRequest(request, int(pluginsdk.PolicyV1MaxInputFrameBytes))
				if decodeErr != nil {
					stack[0] = pluginsdk.PackPolicyHostResult(pluginsdk.PolicyStatusInvalidArgument, 0)
					return
				}
				reference, found := options.datasetReferences[resolve.SourceID]
				if !found {
					response, err = pluginsdk.MarshalPolicyDatasetResolveResponse(pluginsdk.PolicyDatasetResolveResponse{Error: &pluginsdk.RuntimeError{Code: pluginsdk.ErrorUnavailable, Message: "binding unavailable"}}, resolve)
				} else {
					response, err = pluginsdk.MarshalPolicyDatasetResolveResponse(pluginsdk.PolicyDatasetResolveResponse{Reference: &reference}, resolve)
				}
			case pluginsdk.PolicyHostDatasetQuery:
				query, decodeErr := pluginsdk.UnmarshalPolicyDatasetQueryRequest(request, int(pluginsdk.PolicyV1MaxInputFrameBytes))
				if decodeErr != nil {
					stack[0] = pluginsdk.PackPolicyHostResult(pluginsdk.PolicyStatusInvalidArgument, 0)
					return
				}
				queryStatus := options.datasetStatus
				if queryStatus == "" {
					queryStatus = pluginsdk.DatasetQueryOK
				}
				queryResponse := pluginsdk.DatasetQueryResponse{Reference: query.Reference, Status: queryStatus}
				if queryStatus == pluginsdk.DatasetQueryOK {
					for index, classification := range query.Classifications {
						match := options.datasetMatches[string(classification.Kind)+":"+classification.Name]
						match.Index = index
						queryResponse.Matches = append(queryResponse.Matches, match)
					}
				}
				response, err = pluginsdk.MarshalPolicyDatasetQueryResponse(queryResponse, query)
				if err != nil {
					session.t.Errorf("marshal policy dataset response status=%s matches=%+v: %v", queryStatus, queryResponse.Matches, err)
				}
			default:
				stack[0] = pluginsdk.PackPolicyHostResult(pluginsdk.PolicyStatusInvalidArgument, 0)
				return
			}
			if err != nil {
				stack[0] = pluginsdk.PackPolicyHostResult(pluginsdk.PolicyStatusInternal, 0)
				return
			}
			if len(response) > int(responseCapacity) {
				stack[0] = pluginsdk.PackPolicyHostResult(pluginsdk.PolicyStatusResourceExhausted, uint32(len(response)))
				return
			}
			if len(response) != 0 && !module.Memory().Write(responsePointer, response) {
				stack[0] = pluginsdk.PackPolicyHostResult(pluginsdk.PolicyStatusInvalidArgument, 0)
				return
			}
			stack[0] = pluginsdk.PackPolicyHostResult(pluginsdk.PolicyStatusOK, uint32(len(response)))
		}), wafValueTypes(t, signature.Parameters), wafValueTypes(t, signature.Results)).Export(name)
	}
	if _, err := host.Instantiate(ctx); err != nil {
		t.Fatal(err)
	}
	guest, err := runtime.Instantiate(ctx, artifact)
	if err != nil {
		t.Fatal(err)
	}
	session.guest = guest
	initWire := marshalPolicyInit(t, options.config, options.grants, options.generation)
	if len(initWire) > int(pluginsdk.PolicyV1MaxInitFrameBytes) {
		t.Fatalf("init wire %d exceeds PolicyV1MaxInitFrameBytes (%d)", len(initWire), pluginsdk.PolicyV1MaxInitFrameBytes)
	}
	initPointer := wafAllocateAndWrite(t, ctx, guest, initWire)
	result, err := guest.ExportedFunction(pluginsdk.PolicyExportInit).Call(ctx, uint64(initPointer), uint64(len(initWire)))
	if err != nil || len(result) != 1 {
		t.Fatalf("init call = %v, %v", result, err)
	}
	wafFree(t, ctx, guest, initPointer, uint32(len(initWire)))
	status := pluginsdk.PolicyStatus(uint32(result[0]))
	return session, status
}

func (session *policyArtifactSession) applyRequestOptions(options wafArtifactOptions) {
	session.t.Helper()
	headers := options.headers
	if headers == nil {
		headers = []byte("content-type: application/octet-stream")
	}
	source := []byte(options.source)
	if len(source) == 0 {
		source = []byte("192.0.2.10")
	}
	reqID := options.requestID
	if reqID == "" {
		reqID = "waf-request-1"
	}
	session.method = options.method
	session.path = options.path
	session.query = options.query
	session.headers = headers
	session.body = options.body
	session.complete = options.complete
	session.bodyUnavailable = options.bodyUnavailable
	session.source = source
	session.authenticated = !options.unauthenticated
	session.requestID = reqID
	session.overlay = options.overlay
	session.trustedSource = options.trustedSource
	if options.extensionPoint != "" {
		session.extensionPoint = options.extensionPoint
	}
	var err error
	session.normalizedHTTP, err = marshalWAFNormalizedHTTPResponse(
		session.method, session.path, session.query, session.headers, session.source, session.authenticated, len(session.body), session.complete,
	)
	if err != nil {
		session.t.Fatal(err)
	}
}

func (session *policyArtifactSession) SetRequest(options wafArtifactOptions) {
	session.applyRequestOptions(options)
}

func (session *policyArtifactSession) ResetHostCalls() {
	for k := range session.hostCalls {
		delete(session.hostCalls, k)
	}
	for k := range session.fieldCalls {
		delete(session.fieldCalls, k)
	}
}

func (session *policyArtifactSession) readField(name string) ([]byte, bool) {
	methodVal := session.method
	if methodVal == "" {
		methodVal = "POST"
	}
	switch name {
	case "site":
		return []byte("site-a"), true
	case "method":
		return []byte(methodVal), true
	case "path":
		return []byte(session.path), true
	case "query":
		return []byte(session.query), true
	case "headers":
		return session.headers, true
	case "trusted_source":
		return session.source, true
	case "trusted_source_authenticated":
		if session.authenticated {
			return []byte("true"), true
		}
		return []byte("false"), true
	case "body_window_complete":
		if session.complete {
			return []byte("true"), true
		}
		return []byte("false"), true
	default:
		return nil, false
	}
}

func (session *policyArtifactSession) Close() {
	if session.guest != nil {
		_ = session.guest.Close(session.ctx)
	}
	_ = session.runtime.Close(session.ctx)
}

func (session *policyArtifactSession) Evaluate() pluginsdk.PolicyAction {
	return session.evaluate(session.normalizedHTTP)
}

func (session *policyArtifactSession) EvaluateWithImportFallback() pluginsdk.PolicyAction {
	return session.evaluate(nil)
}

func (session *policyArtifactSession) EvaluateHasError() bool {
	session.t.Helper()
	message := session.evaluateResponse(session.normalizedHTTP)
	return message.ProtoReflect().Has(wafField(session.t, message, "error"))
}

func (session *policyArtifactSession) evaluate(normalizedHTTP []byte) pluginsdk.PolicyAction {
	session.t.Helper()
	message := session.evaluateResponse(normalizedHTTP)
	successField := wafField(session.t, message, "success")
	if !message.ProtoReflect().Has(successField) {
		session.t.Fatalf("evaluate response has no success: %v", message)
	}
	success := message.ProtoReflect().Get(successField).Message()
	actionField := success.Descriptor().Fields().ByName("action")
	if actionField == nil {
		session.t.Fatal("canonical EvaluateSuccess.action is missing")
	}
	payloadField := success.Descriptor().Fields().ByName("payload")
	if payloadField == nil {
		session.t.Fatal("canonical EvaluateSuccess.payload is missing")
	}
	session.lastPayload = append(session.lastPayload[:0], success.Get(payloadField).Bytes()...)
	return pluginsdk.PolicyAction(success.Get(actionField).Enum())
}

func (session *policyArtifactSession) evaluateResponse(normalizedHTTP []byte) *dynamicpb.Message {
	session.t.Helper()
	session.evaluateCount++
	evaluateWire := marshalPolicyEvaluateWithRequestID(session.t, normalizedHTTP, session.overlay, session.extensionPoint, session.requestID)
	evaluatePointer := wafAllocateAndWrite(session.t, session.ctx, session.guest, evaluateWire)
	result, err := session.guest.ExportedFunction(pluginsdk.PolicyExportEvaluate).Call(session.ctx, uint64(evaluatePointer), uint64(len(evaluateWire)))
	if err != nil || len(result) != 1 {
		session.t.Fatalf("evaluate call = %v, %v", result, err)
	}
	outputPointer, outputLength := pluginsdk.UnpackPolicyBuffer(result[0])
	output, ok := session.guest.Memory().Read(outputPointer, outputLength)
	if !ok {
		session.t.Fatal("evaluate returned invalid output range")
	}
	owned := append([]byte(nil), output...)
	wafFree(session.t, session.ctx, session.guest, evaluatePointer, uint32(len(evaluateWire)))
	wafFree(session.t, session.ctx, session.guest, outputPointer, outputLength)
	return decodeWAFPolicyMessage(session.t, "EvaluateResponse", owned)
}

func (session *policyArtifactSession) HostCalls(name string) int {
	return session.hostCalls[name]
}

func (session *policyArtifactSession) SecurityEvents() []pluginsdk.PolicySecurityEvent {
	return append([]pluginsdk.PolicySecurityEvent(nil), session.securityEvents...)
}

func (session *policyArtifactSession) FieldCalls(name string) int {
	return session.fieldCalls[name]
}

func (session *policyArtifactSession) TotalHostCalls() int {
	total := 0
	for _, calls := range session.hostCalls {
		total += calls
	}
	return total
}

func (session *policyArtifactSession) Reset() {
	session.t.Helper()
	result, err := session.guest.ExportedFunction(pluginsdk.PolicyExportReset).Call(session.ctx)
	if err != nil || len(result) != 1 {
		session.t.Fatalf("reset call = %v, %v", result, err)
	}
	if status := pluginsdk.PolicyStatus(uint32(result[0])); status != pluginsdk.PolicyStatusOK {
		session.t.Fatalf("reset status = %d", status)
	}
}

func marshalWAFInit(t *testing.T, config []byte) []byte {
	return marshalPolicyInit(t, config, nil, "")
}

func marshalPolicyInit(t *testing.T, config []byte, grants []string, generation string) []byte {
	message := newWAFPolicyMessage(t, "InitRequest")
	message.ProtoReflect().Set(wafField(t, message, "config"), protoreflect.ValueOfBytes(config))
	if len(grants) == 0 {
		grants = []string{"http.inspect", "event.emit", string(pluginsdk.CapabilityPolicyTrustedSource)}
	}
	granted := message.ProtoReflect().Mutable(wafField(t, message, "granted_scopes")).List()
	for _, grant := range grants {
		granted.Append(protoreflect.ValueOfString(grant))
	}
	if generation == "" {
		generation = "waf-test-1"
	}
	message.ProtoReflect().Set(wafField(t, message, "generation"), protoreflect.ValueOfString(generation))
	return marshalWAFMessage(t, message)
}

func marshalWAFEvaluate(t *testing.T, normalizedHTTP, overlay []byte) []byte {
	return marshalPolicyEvaluate(t, normalizedHTTP, overlay, "")
}

func marshalPolicyEvaluate(t *testing.T, normalizedHTTP, overlay []byte, extensionPoint string) []byte {
	return marshalPolicyEvaluateWithRequestID(t, normalizedHTTP, overlay, extensionPoint, "waf-request-1")
}

func marshalPolicyEvaluateWithRequestID(t *testing.T, normalizedHTTP, overlay []byte, extensionPoint, requestID string) []byte {
	message := newWAFPolicyMessage(t, "EvaluateRequest")
	if extensionPoint == "" {
		extensionPoint = "http.request"
	}
	if requestID == "" {
		requestID = "waf-request-1"
	}
	message.ProtoReflect().Set(wafField(t, message, "extension_point"), protoreflect.ValueOfString(extensionPoint))
	message.ProtoReflect().Set(wafField(t, message, "request_id"), protoreflect.ValueOfString(requestID))
	if len(normalizedHTTP) != 0 {
		message.ProtoReflect().Set(
			wafField(t, message, "normalized_http"),
			protoreflect.ValueOfBytes(normalizedHTTP),
		)
	}
	if len(overlay) != 0 {
		message.ProtoReflect().Set(wafField(t, message, "payload"), protoreflect.ValueOfBytes(overlay))
	}
	return marshalWAFMessage(t, message)
}

func marshalWAFBytesResponse(value []byte, found bool) ([]byte, error) {
	descriptor, err := protoschema.Message("nre.plugin.policy.v1.BytesResponse")
	if err != nil {
		return nil, err
	}
	message := dynamicpb.NewMessage(descriptor)
	message.Set(descriptor.Fields().ByName("value"), protoreflect.ValueOfBytes(value))
	message.Set(descriptor.Fields().ByName("found"), protoreflect.ValueOfBool(found))
	return (proto.MarshalOptions{Deterministic: true}).Marshal(message)
}

func marshalMonotonicNowResponse(nanoseconds uint64) ([]byte, error) {
	descriptor, err := protoschema.Message("nre.plugin.policy.v1.MonotonicNowResponse")
	if err != nil {
		return nil, err
	}
	message := dynamicpb.NewMessage(descriptor)
	message.Set(descriptor.Fields().ByName("nanoseconds"), protoreflect.ValueOfUint64(nanoseconds))
	return (proto.MarshalOptions{Deterministic: true}).Marshal(message)
}

func marshalStateCASResponse(swapped, currentPresent bool, currentValue []byte) ([]byte, error) {
	descriptor, err := protoschema.Message("nre.plugin.policy.v1.StateCompareAndSwapResponse")
	if err != nil {
		return nil, err
	}
	message := dynamicpb.NewMessage(descriptor)
	message.Set(descriptor.Fields().ByName("swapped"), protoreflect.ValueOfBool(swapped))
	message.Set(descriptor.Fields().ByName("current_present"), protoreflect.ValueOfBool(currentPresent))
	message.Set(descriptor.Fields().ByName("current_value"), protoreflect.ValueOfBytes(currentValue))
	return (proto.MarshalOptions{Deterministic: true}).Marshal(message)
}

func marshalWAFNormalizedHTTPResponse(method, path, query string, headers, source []byte, authenticated bool, bodyLength int, complete bool) ([]byte, error) {
	descriptor, err := protoschema.Message("nre.plugin.policy.v1.NormalizedHTTPResponse")
	if err != nil {
		return nil, err
	}
	message := dynamicpb.NewMessage(descriptor)
	if method != "" {
		message.Set(descriptor.Fields().ByName("method"), protoreflect.ValueOfBytes([]byte(method)))
	}
	message.Set(descriptor.Fields().ByName("path"), protoreflect.ValueOfBytes([]byte(path)))
	if query != "" {
		message.Set(descriptor.Fields().ByName("query"), protoreflect.ValueOfBytes([]byte(query)))
	}
	message.Set(descriptor.Fields().ByName("headers"), protoreflect.ValueOfBytes(headers))
	message.Set(descriptor.Fields().ByName("trusted_source"), protoreflect.ValueOfBytes(source))
	message.Set(descriptor.Fields().ByName("trusted_source_authenticated"), protoreflect.ValueOfBool(authenticated))
	message.Set(descriptor.Fields().ByName("body_window_complete"), protoreflect.ValueOfBool(complete))
	message.Set(descriptor.Fields().ByName("body_window_length"), protoreflect.ValueOfUint32(uint32(bodyLength)))
	return (proto.MarshalOptions{Deterministic: true}).Marshal(message)
}

func newWAFPolicyMessage(t *testing.T, name protoreflect.Name) *dynamicpb.Message {
	t.Helper()
	descriptor, err := protoschema.Message(protoreflect.FullName("nre.plugin.policy.v1." + string(name)))
	if err != nil {
		t.Fatal(err)
	}
	return dynamicpb.NewMessage(descriptor)
}

func decodeWAFPolicyMessage(t *testing.T, name protoreflect.Name, wire []byte) *dynamicpb.Message {
	t.Helper()
	message := newWAFPolicyMessage(t, name)
	if err := proto.Unmarshal(wire, message); err != nil {
		t.Fatal(err)
	}
	return message
}

func marshalWAFMessage(t *testing.T, message proto.Message) []byte {
	t.Helper()
	wire, err := (proto.MarshalOptions{Deterministic: true}).Marshal(message)
	if err != nil {
		t.Fatal(err)
	}
	return wire
}

func wafField(t *testing.T, message protoreflect.ProtoMessage, name protoreflect.Name) protoreflect.FieldDescriptor {
	t.Helper()
	field := message.ProtoReflect().Descriptor().Fields().ByName(name)
	if field == nil {
		t.Fatalf("canonical field %s.%s is missing", message.ProtoReflect().Descriptor().FullName(), name)
	}
	return field
}

func wafMessageString(t *testing.T, message protoreflect.ProtoMessage, name protoreflect.Name) string {
	return message.ProtoReflect().Get(wafField(t, message, name)).String()
}

func wafMessageUint(t *testing.T, message protoreflect.ProtoMessage, name protoreflect.Name) uint64 {
	return message.ProtoReflect().Get(wafField(t, message, name)).Uint()
}

func wafAllocateAndWrite(t *testing.T, ctx context.Context, guest api.Module, wire []byte) uint32 {
	t.Helper()
	result, err := guest.ExportedFunction(pluginsdk.PolicyExportAllocate).Call(ctx, uint64(len(wire)))
	if err != nil || len(result) != 1 {
		t.Fatalf("allocate = %v, %v", result, err)
	}
	pointer := uint32(result[0])
	if pointer == 0 || !guest.Memory().Write(pointer, wire) {
		t.Fatalf("allocator returned unusable pointer %d", pointer)
	}
	return pointer
}

func wafFree(t *testing.T, ctx context.Context, guest api.Module, pointer, length uint32) {
	t.Helper()
	if _, err := guest.ExportedFunction(pluginsdk.PolicyExportFree).Call(ctx, uint64(pointer), uint64(length)); err != nil {
		t.Fatalf("free pointer=%d length=%d: %v", pointer, length, err)
	}
}

func wafValueTypes(t *testing.T, values []pluginsdk.WASMValueType) []api.ValueType {
	t.Helper()
	result := make([]api.ValueType, len(values))
	for index, value := range values {
		switch value {
		case pluginsdk.WASMI32:
			result[index] = api.ValueTypeI32
		case pluginsdk.WASMI64:
			result[index] = api.ValueTypeI64
		default:
			t.Fatalf("unsupported canonical wasm value type %d", value)
		}
	}
	return result
}
