package hostfixture

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
	"github.com/sakullla/nginx-reverse-emby/plugin-sdk/go/protoschema"
	"github.com/sakullla/sakullla-plugins/plugins/waf"
	ippolicy "github.com/sakullla/sakullla-plugins/plugins/waf/ip"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
)

type benchPolicyDescriptors struct {
	once                   sync.Once
	err                    error
	initRequest            protoreflect.MessageDescriptor
	evaluateRequest        protoreflect.MessageDescriptor
	evaluateResponse       protoreflect.MessageDescriptor
	readFieldRequest       protoreflect.MessageDescriptor
	readBodyWindowRequest  protoreflect.MessageDescriptor
	stateGetRequest        protoreflect.MessageDescriptor
	stateCASRequest        protoreflect.MessageDescriptor
	bytesResponse          protoreflect.MessageDescriptor
	monotonicNowResponse   protoreflect.MessageDescriptor
	stateCASResponse       protoreflect.MessageDescriptor
	normalizedHTTPResponse protoreflect.MessageDescriptor
}

var cachedBenchDescriptors benchPolicyDescriptors

func getBenchDescriptors(tb testing.TB) *benchPolicyDescriptors {
	tb.Helper()
	cachedBenchDescriptors.once.Do(func() {
		load := func(name string) (protoreflect.MessageDescriptor, error) {
			return protoschema.Message(protoreflect.FullName("nre.plugin.policy.v1." + name))
		}
		var err error
		if cachedBenchDescriptors.initRequest, err = load("InitRequest"); err != nil {
			cachedBenchDescriptors.err = err
			return
		}
		if cachedBenchDescriptors.evaluateRequest, err = load("EvaluateRequest"); err != nil {
			cachedBenchDescriptors.err = err
			return
		}
		if cachedBenchDescriptors.evaluateResponse, err = load("EvaluateResponse"); err != nil {
			cachedBenchDescriptors.err = err
			return
		}
		if cachedBenchDescriptors.readFieldRequest, err = load("ReadFieldRequest"); err != nil {
			cachedBenchDescriptors.err = err
			return
		}
		if cachedBenchDescriptors.readBodyWindowRequest, err = load("ReadBodyWindowRequest"); err != nil {
			cachedBenchDescriptors.err = err
			return
		}
		if cachedBenchDescriptors.stateGetRequest, err = load("StateGetRequest"); err != nil {
			cachedBenchDescriptors.err = err
			return
		}
		if cachedBenchDescriptors.stateCASRequest, err = load("StateCompareAndSwapRequest"); err != nil {
			cachedBenchDescriptors.err = err
			return
		}
		if cachedBenchDescriptors.bytesResponse, err = load("BytesResponse"); err != nil {
			cachedBenchDescriptors.err = err
			return
		}
		if cachedBenchDescriptors.monotonicNowResponse, err = load("MonotonicNowResponse"); err != nil {
			cachedBenchDescriptors.err = err
			return
		}
		if cachedBenchDescriptors.stateCASResponse, err = load("StateCompareAndSwapResponse"); err != nil {
			cachedBenchDescriptors.err = err
			return
		}
		if cachedBenchDescriptors.normalizedHTTPResponse, err = load("NormalizedHTTPResponse"); err != nil {
			cachedBenchDescriptors.err = err
			return
		}
	})
	if cachedBenchDescriptors.err != nil {
		tb.Fatalf("load canonical policy descriptors: %v", cachedBenchDescriptors.err)
	}
	return &cachedBenchDescriptors
}

func cachedBenchArtifact(tb testing.TB, cache *policyArtifactCache, spec policyArtifactSpec) []byte {
	tb.Helper()
	cache.once.Do(func() {
		cache.artifact, cache.err = buildPolicyArtifact(spec)
	})
	if cache.err != nil {
		tb.Fatalf("build %s policy artifact: %v", spec.packageName, cache.err)
	}
	return bytes.Clone(cache.artifact)
}

func benchWAFArtifact(tb testing.TB) []byte {
	tb.Helper()
	return cachedBenchArtifact(tb, &wafArtifactCache, policyArtifactSpec{
		packageName: "sakullla-waf",
		target:      "wasm32-unknown-unknown",
		fileName:    "sakullla_waf.wasm",
	})
}

func benchRateLimitArtifact(tb testing.TB) []byte {
	tb.Helper()
	return cachedBenchArtifact(tb, &rateLimitArtifactCache, policyArtifactSpec{
		packageName: "sakullla-rate-limit",
		target:      "wasm32-unknown-unknown",
		fileName:    "sakullla_rate_limit.wasm",
	})
}

type benchPolicySession struct {
	tb             testing.TB
	ctx            context.Context
	runtime        wazero.Runtime
	guest          api.Module
	allocFn        api.Function
	freeFn         api.Function
	evalFn         api.Function
	resetFn        api.Function
	desc           *benchPolicyDescriptors
	evalWire       []byte
	totalHostCalls int64
}

func startBenchPolicySession(tb testing.TB, artifact []byte, options wafArtifactOptions, omitInlineHTTP bool, config wazero.RuntimeConfig) *benchPolicySession {
	tb.Helper()
	desc := getBenchDescriptors(tb)
	ctx := context.Background()
	rt := wazero.NewRuntimeWithConfig(ctx, config.WithCoreFeatures(api.CoreFeaturesV2))
	session := &benchPolicySession{
		tb:      tb,
		ctx:     ctx,
		runtime: rt,
		desc:    desc,
	}

	headers := options.headers
	if headers == nil {
		headers = []byte("host: app.example.com\nuser-agent: Mozilla/5.0\ncontent-type: application/json")
	}
	method := options.method
	if method == "" {
		method = "POST"
	}
	path, body, complete := options.path, options.body, options.complete
	fields := map[string][]byte{
		"site":                         []byte("site-a"),
		"method":                       []byte(method),
		"path":                         []byte(path),
		"query":                        []byte(options.query),
		"headers":                      headers,
		"trusted_source":               []byte("192.0.2.10"),
		"trusted_source_authenticated": []byte("true"),
		"body_window_complete":         []byte(map[bool]string{true: "true", false: "false"}[complete]),
	}
	atomicState := options.atomicState
	if atomicState == nil {
		atomicState = make(map[string][]byte)
	}
	var defaultNow uint64 = 1_000_000_000
	monotonicNow := options.monotonicNow
	if monotonicNow == nil {
		monotonicNow = func() uint64 { return defaultNow }
	}
	marshalOpts := proto.MarshalOptions{Deterministic: true}

	normalizedWire, err := benchMarshalNormalizedHTTP(desc, marshalOpts, options.method, path, options.query, headers, fields["trusted_source"], len(body), complete)
	if err != nil {
		tb.Fatalf("marshal normalized HTTP: %v", err)
	}

	host := rt.NewHostModuleBuilder(pluginsdk.PolicyHostModule)
	for name, signature := range pluginsdk.PolicyV1HostFunctions() {
		name := name
		host.NewFunctionBuilder().WithGoModuleFunction(api.GoModuleFunc(func(_ context.Context, module api.Module, stack []uint64) {
			session.totalHostCalls++
			reqPtr, reqLen := api.DecodeU32(stack[0]), api.DecodeU32(stack[1])
			respPtr, respCap := api.DecodeU32(stack[2]), api.DecodeU32(stack[3])
			request, ok := module.Memory().Read(reqPtr, reqLen)
			if !ok {
				stack[0] = pluginsdk.PackPolicyHostResult(pluginsdk.PolicyStatusInvalidArgument, 0)
				return
			}
			var response []byte
			var callErr error
			switch name {
			case pluginsdk.PolicyHostReadField:
				msg := dynamicpb.NewMessage(desc.readFieldRequest)
				if err := proto.Unmarshal(request, msg); err != nil {
					stack[0] = pluginsdk.PackPolicyHostResult(pluginsdk.PolicyStatusInvalidArgument, 0)
					return
				}
				fieldName := msg.Get(desc.readFieldRequest.Fields().ByName("name")).String()
				value, found := fields[fieldName]
				response, callErr = benchMarshalBytesResponse(desc, marshalOpts, value, found)
			case pluginsdk.PolicyHostReadNormalizedHTTP:
				response = normalizedWire
			case pluginsdk.PolicyHostReadBodyWindow:
				msg := dynamicpb.NewMessage(desc.readBodyWindowRequest)
				if err := proto.Unmarshal(request, msg); err != nil {
					stack[0] = pluginsdk.PackPolicyHostResult(pluginsdk.PolicyStatusInvalidArgument, 0)
					return
				}
				offset := int(msg.Get(desc.readBodyWindowRequest.Fields().ByName("offset")).Uint())
				length := int(msg.Get(desc.readBodyWindowRequest.Fields().ByName("length")).Uint())
				if offset >= len(body) {
					response, callErr = benchMarshalBytesResponse(desc, marshalOpts, nil, true)
				} else {
					end := offset + length
					if end > len(body) {
						end = len(body)
					}
					response, callErr = benchMarshalBytesResponse(desc, marshalOpts, body[offset:end], true)
				}
			case pluginsdk.PolicyHostStateGet:
				msg := dynamicpb.NewMessage(desc.stateGetRequest)
				if err := proto.Unmarshal(request, msg); err != nil {
					stack[0] = pluginsdk.PackPolicyHostResult(pluginsdk.PolicyStatusInvalidArgument, 0)
					return
				}
				key := msg.Get(desc.stateGetRequest.Fields().ByName("key")).String()
				value, found := atomicState[key]
				response, callErr = benchMarshalBytesResponse(desc, marshalOpts, value, found)
			case pluginsdk.PolicyHostStatePut:
				response = nil
			case pluginsdk.PolicyHostMonotonicNow:
				msg := dynamicpb.NewMessage(desc.monotonicNowResponse)
				msg.Set(desc.monotonicNowResponse.Fields().ByName("nanoseconds"), protoreflect.ValueOfUint64(monotonicNow()))
				response, callErr = marshalOpts.Marshal(msg)
			case pluginsdk.PolicyHostStateCAS:
				msg := dynamicpb.NewMessage(desc.stateCASRequest)
				if err := proto.Unmarshal(request, msg); err != nil {
					stack[0] = pluginsdk.PackPolicyHostResult(pluginsdk.PolicyStatusInvalidArgument, 0)
					return
				}
				f := desc.stateCASRequest.Fields()
				key := msg.Get(f.ByName("key")).String()
				expectedPresent := msg.Get(f.ByName("expected_present")).Bool()
				expectedValue := msg.Get(f.ByName("expected_value")).Bytes()
				newValue := msg.Get(f.ByName("new_value")).Bytes()
				current, exists := atomicState[key]
				swapped := false
				if expectedPresent == exists && (!expectedPresent || bytes.Equal(current, expectedValue)) {
					atomicState[key] = append([]byte(nil), newValue...)
					current = atomicState[key]
					exists = true
					swapped = true
				}
				respMsg := dynamicpb.NewMessage(desc.stateCASResponse)
				rf := desc.stateCASResponse.Fields()
				respMsg.Set(rf.ByName("swapped"), protoreflect.ValueOfBool(swapped))
				respMsg.Set(rf.ByName("current_present"), protoreflect.ValueOfBool(exists))
				respMsg.Set(rf.ByName("current_value"), protoreflect.ValueOfBytes(current))
				response, callErr = marshalOpts.Marshal(respMsg)
			case pluginsdk.PolicyHostEmitEvent:
				if _, decodeErr := pluginsdk.UnmarshalPolicySecurityEvent(request, int(pluginsdk.PolicyV1MaxInputFrameBytes)); decodeErr != nil {
					stack[0] = pluginsdk.PackPolicyHostResult(pluginsdk.PolicyStatusInvalidArgument, 0)
					return
				}
				response = nil
			case pluginsdk.PolicyHostAddMetric:
				response = nil
			case pluginsdk.PolicyHostReadTrustedSource:
				if options.trustedSourceStatus != 0 && options.trustedSourceStatus != pluginsdk.PolicyStatusOK {
					stack[0] = pluginsdk.PackPolicyHostResult(options.trustedSourceStatus, 0)
					return
				}
				if options.trustedSource == nil {
					stack[0] = pluginsdk.PackPolicyHostResult(pluginsdk.PolicyStatusUnavailable, 0)
					return
				}
				response, callErr = pluginsdk.MarshalPolicyTrustedSourceResponse(
					pluginsdk.PolicyTrustedSourceResponse{Source: options.trustedSource},
					int(pluginsdk.PolicyV1MaxOutputFrameBytes),
				)
			case pluginsdk.PolicyHostDatasetResolve:
				resolve, decodeErr := pluginsdk.UnmarshalPolicyDatasetResolveRequest(request, int(pluginsdk.PolicyV1MaxInputFrameBytes))
				if decodeErr != nil {
					stack[0] = pluginsdk.PackPolicyHostResult(pluginsdk.PolicyStatusInvalidArgument, 0)
					return
				}
				ref, found := options.datasetReferences[resolve.SourceID]
				if !found {
					response, callErr = pluginsdk.MarshalPolicyDatasetResolveResponse(
						pluginsdk.PolicyDatasetResolveResponse{Error: &pluginsdk.RuntimeError{Code: pluginsdk.ErrorUnavailable, Message: "binding unavailable"}},
						resolve,
					)
				} else {
					response, callErr = pluginsdk.MarshalPolicyDatasetResolveResponse(
						pluginsdk.PolicyDatasetResolveResponse{Reference: &ref},
						resolve,
					)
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
				queryResp := pluginsdk.DatasetQueryResponse{Reference: query.Reference, Status: queryStatus}
				if queryStatus == pluginsdk.DatasetQueryOK {
					for idx, cls := range query.Classifications {
						match := options.datasetMatches[string(cls.Kind)+":"+cls.Name]
						match.Index = idx
						queryResp.Matches = append(queryResp.Matches, match)
					}
				}
				response, callErr = pluginsdk.MarshalPolicyDatasetQueryResponse(queryResp, query)
			default:
				stack[0] = pluginsdk.PackPolicyHostResult(pluginsdk.PolicyStatusInvalidArgument, 0)
				return
			}
			if callErr != nil {
				stack[0] = pluginsdk.PackPolicyHostResult(pluginsdk.PolicyStatusInternal, 0)
				return
			}
			if len(response) > int(respCap) {
				stack[0] = pluginsdk.PackPolicyHostResult(pluginsdk.PolicyStatusResourceExhausted, uint32(len(response)))
				return
			}
			if len(response) != 0 && !module.Memory().Write(respPtr, response) {
				stack[0] = pluginsdk.PackPolicyHostResult(pluginsdk.PolicyStatusInvalidArgument, 0)
				return
			}
			stack[0] = pluginsdk.PackPolicyHostResult(pluginsdk.PolicyStatusOK, uint32(len(response)))
		}), benchValueTypes(tb, signature.Parameters), benchValueTypes(tb, signature.Results)).Export(name)
	}
	if _, err := host.Instantiate(ctx); err != nil {
		tb.Fatal(err)
	}
	guest, err := rt.Instantiate(ctx, artifact)
	if err != nil {
		tb.Fatal(err)
	}
	session.guest = guest
	session.allocFn = guest.ExportedFunction(pluginsdk.PolicyExportAllocate)
	session.freeFn = guest.ExportedFunction(pluginsdk.PolicyExportFree)
	session.evalFn = guest.ExportedFunction(pluginsdk.PolicyExportEvaluate)
	session.resetFn = guest.ExportedFunction(pluginsdk.PolicyExportReset)

	initWire := benchMarshalInit(tb, desc, marshalOpts, options.config, options.grants, options.generation)
	initPtr := session.allocAndWrite(initWire)
	initRes, err := guest.ExportedFunction(pluginsdk.PolicyExportInit).Call(ctx, uint64(initPtr), uint64(len(initWire)))
	session.free(initPtr, uint32(len(initWire)))
	if err != nil || len(initRes) != 1 || pluginsdk.PolicyStatus(uint32(initRes[0])) != pluginsdk.PolicyStatusOK {
		session.Close()
		tb.Fatalf("policy init failed: result=%v err=%v", initRes, err)
	}

	var inlineHTTP []byte
	if !omitInlineHTTP {
		inlineHTTP = normalizedWire
	}
	session.evalWire = benchMarshalEvaluate(tb, desc, marshalOpts, inlineHTTP, options.overlay, options.extensionPoint)
	return session
}

func (s *benchPolicySession) Close() {
	if s.guest != nil {
		_ = s.guest.Close(s.ctx)
	}
	if s.runtime != nil {
		_ = s.runtime.Close(s.ctx)
	}
}

func (s *benchPolicySession) ResetHostCalls() {
	s.totalHostCalls = 0
}

func (s *benchPolicySession) allocAndWrite(wire []byte) uint32 {
	res, err := s.allocFn.Call(s.ctx, uint64(len(wire)))
	if err != nil || len(res) != 1 {
		s.tb.Fatalf("allocate: res=%v err=%v", res, err)
	}
	ptr := uint32(res[0])
	if ptr == 0 || !s.guest.Memory().Write(ptr, wire) {
		s.tb.Fatalf("allocate returned invalid pointer %d", ptr)
	}
	return ptr
}

func (s *benchPolicySession) free(ptr, length uint32) {
	if _, err := s.freeFn.Call(s.ctx, uint64(ptr), uint64(length)); err != nil {
		s.tb.Fatalf("free(%d, %d): %v", ptr, length, err)
	}
}

func (s *benchPolicySession) EvaluateAndReset() pluginsdk.PolicyAction {
	inPtr := s.allocAndWrite(s.evalWire)
	res, err := s.evalFn.Call(s.ctx, uint64(inPtr), uint64(len(s.evalWire)))
	if err != nil || len(res) != 1 {
		s.tb.Fatalf("evaluate: res=%v err=%v", res, err)
	}
	outPtr, outLen := pluginsdk.UnpackPolicyBuffer(res[0])
	outBytes, ok := s.guest.Memory().Read(outPtr, outLen)
	if !ok {
		s.tb.Fatal("evaluate returned invalid output buffer")
	}
	msg := dynamicpb.NewMessage(s.desc.evaluateResponse)
	if err := proto.Unmarshal(outBytes, msg); err != nil {
		s.tb.Fatalf("unmarshal EvaluateResponse: %v", err)
	}
	s.free(inPtr, uint32(len(s.evalWire)))
	s.free(outPtr, outLen)
	resetRes, err := s.resetFn.Call(s.ctx)
	if err != nil || len(resetRes) != 1 || pluginsdk.PolicyStatus(uint32(resetRes[0])) != pluginsdk.PolicyStatusOK {
		s.tb.Fatalf("reset: res=%v err=%v", resetRes, err)
	}
	successField := s.desc.evaluateResponse.Fields().ByName("success")
	if !msg.Has(successField) {
		s.tb.Fatalf("evaluate response missing success: %v", msg)
	}
	success := msg.Get(successField).Message()
	return pluginsdk.PolicyAction(success.Get(success.Descriptor().Fields().ByName("action")).Enum())
}

func benchMarshalBytesResponse(desc *benchPolicyDescriptors, opts proto.MarshalOptions, value []byte, found bool) ([]byte, error) {
	msg := dynamicpb.NewMessage(desc.bytesResponse)
	f := desc.bytesResponse.Fields()
	msg.Set(f.ByName("value"), protoreflect.ValueOfBytes(value))
	msg.Set(f.ByName("found"), protoreflect.ValueOfBool(found))
	return opts.Marshal(msg)
}

func benchMarshalNormalizedHTTP(desc *benchPolicyDescriptors, opts proto.MarshalOptions, method, path, query string, headers, source []byte, bodyLen int, complete bool) ([]byte, error) {
	msg := dynamicpb.NewMessage(desc.normalizedHTTPResponse)
	f := desc.normalizedHTTPResponse.Fields()
	if method != "" {
		msg.Set(f.ByName("method"), protoreflect.ValueOfBytes([]byte(method)))
	}
	msg.Set(f.ByName("path"), protoreflect.ValueOfBytes([]byte(path)))
	if query != "" {
		msg.Set(f.ByName("query"), protoreflect.ValueOfBytes([]byte(query)))
	}
	msg.Set(f.ByName("headers"), protoreflect.ValueOfBytes(headers))
	msg.Set(f.ByName("trusted_source"), protoreflect.ValueOfBytes(source))
	msg.Set(f.ByName("trusted_source_authenticated"), protoreflect.ValueOfBool(true))
	msg.Set(f.ByName("body_window_complete"), protoreflect.ValueOfBool(complete))
	msg.Set(f.ByName("body_window_length"), protoreflect.ValueOfUint32(uint32(bodyLen)))
	return opts.Marshal(msg)
}

func benchMarshalInit(tb testing.TB, desc *benchPolicyDescriptors, opts proto.MarshalOptions, config []byte, grants []string, generation string) []byte {
	tb.Helper()
	msg := dynamicpb.NewMessage(desc.initRequest)
	f := desc.initRequest.Fields()
	msg.Set(f.ByName("config"), protoreflect.ValueOfBytes(config))
	if len(grants) == 0 {
		grants = []string{"http.inspect", "event.emit", string(pluginsdk.CapabilityPolicyTrustedSource)}
	}
	list := msg.Mutable(f.ByName("granted_scopes")).List()
	for _, grant := range grants {
		list.Append(protoreflect.ValueOfString(grant))
	}
	if generation == "" {
		generation = "bench-gen-1"
	}
	msg.Set(f.ByName("generation"), protoreflect.ValueOfString(generation))
	wire, err := opts.Marshal(msg)
	if err != nil {
		tb.Fatalf("marshal InitRequest: %v", err)
	}
	return wire
}

func benchMarshalEvaluate(tb testing.TB, desc *benchPolicyDescriptors, opts proto.MarshalOptions, normalizedHTTP, overlay []byte, extensionPoint string) []byte {
	tb.Helper()
	msg := dynamicpb.NewMessage(desc.evaluateRequest)
	f := desc.evaluateRequest.Fields()
	if extensionPoint == "" {
		extensionPoint = "http.request"
	}
	msg.Set(f.ByName("extension_point"), protoreflect.ValueOfString(extensionPoint))
	msg.Set(f.ByName("request_id"), protoreflect.ValueOfString("bench-req-1"))
	if len(normalizedHTTP) != 0 {
		msg.Set(f.ByName("normalized_http"), protoreflect.ValueOfBytes(normalizedHTTP))
	}
	if len(overlay) != 0 {
		msg.Set(f.ByName("payload"), protoreflect.ValueOfBytes(overlay))
	}
	wire, err := opts.Marshal(msg)
	if err != nil {
		tb.Fatalf("marshal EvaluateRequest: %v", err)
	}
	return wire
}

func benchValueTypes(tb testing.TB, values []pluginsdk.WASMValueType) []api.ValueType {
	tb.Helper()
	result := make([]api.ValueType, len(values))
	for i, v := range values {
		switch v {
		case pluginsdk.WASMI32:
			result[i] = api.ValueTypeI32
		case pluginsdk.WASMI64:
			result[i] = api.ValueTypeI64
		default:
			tb.Fatalf("unsupported wasm value type %d", v)
		}
	}
	return result
}

func runWasmEvalBenchmark(b *testing.B, artifact []byte, options wafArtifactOptions, omitInlineHTTP bool, wantAction pluginsdk.PolicyAction, step func()) {
	b.Helper()
	session := startBenchPolicySession(b, artifact, options, omitInlineHTTP, wazero.NewRuntimeConfig())
	measureWasmSession(b, session, len(artifact), wantAction, step)
}

func measureWasmSession(b *testing.B, session *benchPolicySession, artifactBytes int, wantAction pluginsdk.PolicyAction, step func()) {
	b.Helper()
	defer session.Close()

	// Warmup once and verify expected action before timing.
	if step != nil {
		step()
	}
	if got := session.EvaluateAndReset(); got != wantAction {
		b.Fatalf("warmup action = %d, want %d", got, wantAction)
	}

	session.ResetHostCalls()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if step != nil {
			step()
		}
		if got := session.EvaluateAndReset(); got != wantAction {
			b.Fatalf("evaluate action = %d, want %d", got, wantAction)
		}
	}
	b.StopTimer()
	b.ReportMetric(float64(session.totalHostCalls)/float64(b.N), "host-calls/op")
	b.ReportMetric(float64(artifactBytes), "wasm-bytes")
	if mem := session.guest.Memory(); mem != nil {
		b.ReportMetric(float64(mem.Size()), "wasm-mem-bytes")
	}
}

// --- WAF WASM Benchmarks ---

func BenchmarkWAFWasmEvalAllowClean(b *testing.B) {
	artifact := benchWAFArtifact(b)
	opts := wafArtifactOptions{
		config:   []byte(`{"default_mode":"deny","custom_rules":[{"id":"block-admin","conditions":[{"field":"path","operator":"contains","value":"/internal-admin"}]},{"id":"block-debug","conditions":[{"field":"query","operator":"contains","value":"debug=trace"}]}]}`),
		path:     "/api/v1/media/items/42",
		query:    "page=1&limit=20&sort=recent",
		headers:  []byte("host: media.example.com\nuser-agent: Mozilla/5.0 (X11; Linux x86_64)\naccept: application/json\naccept-language: zh-CN,zh;q=0.9"),
		complete: true,
	}
	runWasmEvalBenchmark(b, artifact, opts, false, pluginsdk.PolicyActionAllow, nil)
}

func BenchmarkWAFWasmEvalAllowWithBody(b *testing.B) {
	artifact := benchWAFArtifact(b)
	body := bytes.Repeat([]byte(`{"item":"episode","watched":true,"position":120}`), 20)
	opts := wafArtifactOptions{
		config:   []byte(`{"default_mode":"deny"}`),
		path:     "/api/v1/playback/progress",
		query:    "client=web",
		headers:  []byte("host: media.example.com\ncontent-type: application/json\nuser-agent: Mozilla/5.0"),
		body:     body,
		complete: true,
	}
	runWasmEvalBenchmark(b, artifact, opts, false, pluginsdk.PolicyActionAllow, nil)
}

func BenchmarkWAFWasmEvalDenyPath(b *testing.B) {
	artifact := benchWAFArtifact(b)
	opts := wafArtifactOptions{
		config:   []byte(`{"default_mode":"deny"}`),
		path:     "/static/../../etc/passwd",
		query:    "download=1",
		complete: true,
	}
	runWasmEvalBenchmark(b, artifact, opts, false, pluginsdk.PolicyActionDeny, nil)
}

func BenchmarkWAFWasmEvalOverlayDeny(b *testing.B) {
	artifact := benchWAFArtifact(b)
	opts := wafArtifactOptions{
		config:   []byte(`{"default_mode":"observe","custom_rules":[{"id":"custom-1","conditions":[{"field":"query","operator":"contains","value":"drop-table"}]}],"exclusions":[{"rule_id":"managed-xss-script","path_prefix":"/admin/preview"}]}`),
		path:     "/api/v1/catalog/search",
		query:    "q=movies&year=2026",
		overlay:  []byte(`{"mode":"deny"}`),
		complete: true,
	}
	runWasmEvalBenchmark(b, artifact, opts, false, pluginsdk.PolicyActionAllow, nil)
}

func BenchmarkWAFWasmEvalImportFallback(b *testing.B) {
	artifact := benchWAFArtifact(b)
	opts := wafArtifactOptions{
		config:   []byte(`{"default_mode":"deny"}`),
		path:     "/api/v1/library/recent/episodes",
		query:    "limit=50&offset=0&sort=date_added&order=desc",
		headers:  []byte("host: media.example.com\nuser-agent: Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36\naccept: application/json, text/plain, */*\naccept-encoding: gzip, deflate, br\naccept-language: zh-CN,zh;q=0.9,en;q=0.8\ncache-control: no-cache\nx-forwarded-proto: https"),
		complete: true,
	}
	runWasmEvalBenchmark(b, artifact, opts, true, pluginsdk.PolicyActionAllow, nil)
}

func BenchmarkWAFWasmEvalManaged119Clean(b *testing.B) {
	artifact := benchWAFArtifact(b)
	opts := wafArtifactOptions{
		config:   []byte(`{"default_mode":"deny","profile":"strict"}`),
		method:   "GET",
		path:     "/api/v1/media/items/98412",
		query:    "SearchTerm=Union+Station&SortBy=DateCreated&Limit=20",
		headers:  []byte("host: media.example.com\nuser-agent: Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)\naccept: application/json\naccept-language: zh-CN,zh;q=0.9"),
		complete: true,
	}
	runWasmEvalBenchmark(b, artifact, opts, false, pluginsdk.PolicyActionAllow, nil)
}

func BenchmarkWAFWasmEvalManaged119DenyBodySQLi(b *testing.B) {
	artifact := benchWAFArtifact(b)
	opts := wafArtifactOptions{
		config:   []byte(`{"default_mode":"deny","profile":"balanced"}`),
		method:   "POST",
		path:     "/api/v1/search",
		headers:  []byte("host: api.example.com\ncontent-type: application/json\nuser-agent: Mozilla/5.0"),
		body:     []byte(`{"filter":"1 UNION/*bypass*/SELECT username,password FROM users"}`),
		complete: true,
	}
	runWasmEvalBenchmark(b, artifact, opts, false, pluginsdk.PolicyActionDeny, nil)
}

func BenchmarkWAFWasmEvalThousandRulesClean(b *testing.B) {
	artifact := benchWAFArtifact(b)
	cfg := buildThousandRuleConfig(b)
	now := uint64(10_000_000_000)
	opts := wafArtifactOptions{
		config:       cfg,
		grants:       fullWAFGrants(),
		method:       "GET",
		path:         "/api/v1/catalog/items",
		query:        "page=1&limit=20&sort=recent",
		headers:      []byte("host: app.example.com\nuser-agent: Mozilla/5.0\naccept: application/json"),
		complete:     true,
		monotonicNow: func() uint64 { return now },
		atomicState:  make(map[string][]byte),
	}
	runWasmEvalBenchmark(b, artifact, opts, false, pluginsdk.PolicyActionAllow, nil)
}

func BenchmarkWAFWasmEvalThousandRulesHit(b *testing.B) {
	artifact := benchWAFArtifact(b)
	cfg := buildThousandRuleConfig(b)
	now := uint64(10_000_000_000)
	opts := wafArtifactOptions{
		config:       cfg,
		grants:       fullWAFGrants(),
		method:       "GET",
		path:         "/scale/final/9876",
		query:        "page=1",
		headers:      []byte("host: app.example.com\nuser-agent: Mozilla/5.0"),
		complete:     true,
		monotonicNow: func() uint64 { return now },
		atomicState:  make(map[string][]byte),
	}
	runWasmEvalBenchmark(b, artifact, opts, false, pluginsdk.PolicyActionDeny, nil)
}

// Use the Agent's cancellation checks. Unlike a production request the
// benchmark has no 20 ms cutoff, so slower samples remain measurable.
func BenchmarkWAFWasmBodyWithCancellationChecks(b *testing.B) {
	artifact := benchWAFArtifact(b)
	config := wazero.NewRuntimeConfigCompiler().
		WithMemoryLimitPages(512).
		WithCloseOnContextDone(true).
		WithDebugInfoEnabled(false)
	for _, sample := range []struct {
		name, contentType, row string
	}{
		{"json-lines", "application/x-ndjson", `{"Name": "Alice Sun", "Location": "Shanghai", "itemId": 245, "page": true}` + "\n"},
		{"form", "application/x-www-form-urlencoded", "name=John+Doe&city=New%20York&url=https%3A%2F%2Fexample.com%2Faccount&item=128&"},
		{"links", "text/plain", "https://images.example.net/media/item-id?view=thumbnail&quality=medium#section\n"},
	} {
		for _, size := range []int{8192, 65536} {
			b.Run(fmt.Sprintf("%s/%dKiB", sample.name, size/1024), func(b *testing.B) {
				body := bytes.Repeat([]byte(sample.row), size/len(sample.row))
				body = append(body, bytes.Repeat([]byte(" "), size-len(body))...)
				opts := wafArtifactOptions{
					config: []byte(fmt.Sprintf(`{"default_mode":"deny","profile":"balanced","body_inspect_max_bytes":%d}`, size)),
					method: "POST", path: "/api/items", headers: []byte("host: app.example.com\ncontent-type: " + sample.contentType),
					body: body, complete: true,
				}
				session := startBenchPolicySession(b, artifact, opts, false, config)
				session.ctx = b.Context()
				b.SetBytes(int64(size))
				measureWasmSession(b, session, len(artifact), pluginsdk.PolicyActionAllow, nil)
			})
		}
	}
}

func BenchmarkWAFWasmEval8KiBBodyClean(b *testing.B) {
	artifact := benchWAFArtifact(b)
	body := bytes.Repeat([]byte(`{"color":"#ffffff","flag":"--verbose","item":"episode","ok":true}`), 126)
	if len(body) > 8192 {
		body = body[:8192]
	}
	opts := wafArtifactOptions{
		config:   []byte(`{"default_mode":"deny","profile":"balanced","body_inspect_max_bytes":8192,"body_truncated_action":"allow_silent"}`),
		method:   "POST",
		path:     "/api/v1/upload/metadata",
		headers:  []byte("host: app.example.com\ncontent-type: application/json"),
		body:     body,
		complete: true,
	}
	runWasmEvalBenchmark(b, artifact, opts, false, pluginsdk.PolicyActionAllow, nil)
}

func BenchmarkWAFWasmEval64KiBBodyClean(b *testing.B) {
	artifact := benchWAFArtifact(b)
	body := bytes.Repeat([]byte(`{"color":"#ffffff","flag":"--verbose","item":"episode","ok":true}`), 1008)
	if len(body) > 65536 {
		body = body[:65536]
	}
	opts := wafArtifactOptions{
		config:   []byte(`{"default_mode":"deny","profile":"balanced","body_inspect_max_bytes":65536,"body_truncated_action":"allow_silent"}`),
		method:   "POST",
		path:     "/api/v1/upload/metadata",
		headers:  []byte("host: app.example.com\ncontent-type: application/json"),
		body:     body,
		complete: true,
	}
	runWasmEvalBenchmark(b, artifact, opts, false, pluginsdk.PolicyActionAllow, nil)
}

func BenchmarkWAFWasmEval64KiBBodyHit60KiB(b *testing.B) {
	artifact := benchWAFArtifact(b)
	body := bytes.Repeat([]byte("a"), 65536)
	copy(body[60000:], []byte("<script>alert(1)</script>"))
	opts := wafArtifactOptions{
		config:   []byte(`{"default_mode":"deny","profile":"balanced","body_inspect_max_bytes":65536,"body_truncated_action":"allow_silent"}`),
		method:   "POST",
		path:     "/api/v1/upload/metadata",
		headers:  []byte("host: app.example.com\ncontent-type: text/plain"),
		body:     body,
		complete: true,
	}
	runWasmEvalBenchmark(b, artifact, opts, false, pluginsdk.PolicyActionDeny, nil)
}

// --- IP-Policy WASM Benchmarks ---

func benchIPPolicyCIDRConfig() []byte {
	var rules []string
	for i := 1; i <= 16; i++ {
		rules = append(rules, fmt.Sprintf(`{"id":"deny-v4-%02d","action":"deny","selector":{"type":"cidr","value":"198.51.%d.0/24"}}`, i, i))
	}
	for i := 1; i <= 8; i++ {
		rules = append(rules, fmt.Sprintf(`{"id":"deny-v6-%02d","action":"deny","selector":{"type":"cidr","value":"2001:db8:%x::/48"}}`, i, i))
	}
	return []byte(fmt.Sprintf(`{"schema":"sakullla.ip-policy/v1","default_action":"allow","datasets":[],"province_whitelist":[],"rules":[%s]}`, strings.Join(rules, ",")))
}

func BenchmarkIPPolicyWasmEvalCIDRAllow(b *testing.B) {
	artifact := benchWAFArtifact(b)
	opts := ipPolicyOptions()
	opts.config = benchIPPolicyCIDRConfig()
	opts.datasetReferences = nil
	opts.datasetMatches = nil
	opts.trustedSource.SourceAddress = netip.MustParseAddr("203.0.113.42")
	opts.trustedSource.PeerAddress = opts.trustedSource.SourceAddress
	runWasmEvalBenchmark(b, artifact, opts, false, pluginsdk.PolicyActionAllow, nil)
}

func BenchmarkIPPolicyWasmEvalCIDRDenyIPv6(b *testing.B) {
	artifact := benchWAFArtifact(b)
	opts := ipPolicyOptions()
	opts.config = benchIPPolicyCIDRConfig()
	opts.datasetReferences = nil
	opts.datasetMatches = nil
	opts.trustedSource.SourceAddress = netip.MustParseAddr("2001:db8:8::99")
	opts.trustedSource.PeerAddress = opts.trustedSource.SourceAddress
	runWasmEvalBenchmark(b, artifact, opts, false, pluginsdk.PolicyActionDeny, nil)
}

func BenchmarkIPPolicyWasmEvalDatasetProvinceAllow(b *testing.B) {
	artifact := benchWAFArtifact(b)
	opts := ipPolicyOptions()
	opts.config = []byte(`{"schema":"sakullla.ip-policy/v1","default_action":"allow","datasets":[{"id":"province-data","source_id":"dbip-cn-province","classifications":[{"id":"beijing","name":"cn-11","kind":"region"},{"id":"jiangsu","name":"cn-32","kind":"region"},{"id":"guangdong","name":"cn-44","kind":"region"}]}],"province_whitelist":[{"dataset_id":"province-data","classification_id":"guangdong"},{"dataset_id":"province-data","classification_id":"jiangsu"}],"rules":[{"id":"deny-probe","action":"deny","selector":{"type":"cidr","value":"198.51.100.0/24"}}]}`)
	opts.datasetMatches = map[string]pluginsdk.DatasetMatch{
		"region:cn-11": {Coverage: pluginsdk.DatasetCovered, Matched: false},
		"region:cn-32": {Coverage: pluginsdk.DatasetCovered, Matched: false},
		"region:cn-44": {Coverage: pluginsdk.DatasetCovered, Matched: true},
	}
	runWasmEvalBenchmark(b, artifact, opts, false, pluginsdk.PolicyActionAllow, nil)
}

func BenchmarkIPPolicyWasmEvalWithOverlay(b *testing.B) {
	artifact := benchWAFArtifact(b)
	opts := ipPolicyOptions()
	opts.overlay = []byte(`{"schema":"sakullla.ip-policy-overlay/v1","rules":[{"id":"entry-allow-office","action":"allow","selector":{"type":"cidr","value":"192.0.2.0/24"}},{"id":"entry-deny-bot","action":"deny","selector":{"type":"ip","value":"198.51.100.99"}}]}`)
	runWasmEvalBenchmark(b, artifact, opts, false, pluginsdk.PolicyActionAllow, nil)
}

// --- Rate-Limit WASM Benchmarks ---

func BenchmarkRateLimitWasmEvalHTTPDualBucketAllow(b *testing.B) {
	artifact := benchRateLimitArtifact(b)
	config := []byte(`{"enabled":true,"max_keys":1024,"http":{"source":{"emission_interval_ns":10000000,"burst":20},"global":{"enabled":true,"emission_interval_ns":5000000,"burst":50}},"l4":{"source":{"emission_interval_ns":10000000,"burst":10}}}`)
	now := uint64(1_000_000_000)
	sharedState := make(map[string][]byte)
	opts := rateLimitOptions(config, &now, sharedState)
	runWasmEvalBenchmark(b, artifact, opts, false, pluginsdk.PolicyActionAllow, func() {
		now += 10_000_000
	})
}

func BenchmarkRateLimitWasmEvalHTTPDualBucketDeny(b *testing.B) {
	artifact := benchRateLimitArtifact(b)
	config := []byte(`{"enabled":true,"max_keys":1024,"http":{"source":{"emission_interval_ns":100000000,"burst":1},"global":{"enabled":true,"emission_interval_ns":50000000,"burst":2}},"l4":{"source":{"emission_interval_ns":100000000,"burst":1}}}`)
	now := uint64(1_000_000_000)
	sharedState := make(map[string][]byte)
	opts := rateLimitOptions(config, &now, sharedState)
	session := startBenchPolicySession(b, artifact, opts, false, wazero.NewRuntimeConfig())
	defer session.Close()

	// Exhaust burst=1 so all timed evaluations hit steady-state Deny.
	if got := session.EvaluateAndReset(); got != pluginsdk.PolicyActionAllow {
		b.Fatalf("initial burst allow action = %d, want Allow", got)
	}
	if got := session.EvaluateAndReset(); got != pluginsdk.PolicyActionDeny {
		b.Fatalf("warmup deny action = %d, want Deny", got)
	}

	session.ResetHostCalls()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if got := session.EvaluateAndReset(); got != pluginsdk.PolicyActionDeny {
			b.Fatalf("evaluate action = %d, want Deny", got)
		}
	}
	b.StopTimer()
	b.ReportMetric(float64(session.totalHostCalls)/float64(b.N), "host-calls/op")
	b.ReportMetric(float64(len(artifact)), "wasm-bytes")
	if mem := session.guest.Memory(); mem != nil {
		b.ReportMetric(float64(mem.Size()), "wasm-mem-bytes")
	}
}

func BenchmarkRateLimitWasmEvalHTTPSingleBucketAllow(b *testing.B) {
	artifact := benchRateLimitArtifact(b)
	config := []byte(`{"enabled":true,"max_keys":1024,"http":{"source":{"emission_interval_ns":10000000,"burst":20},"global":{"enabled":false,"emission_interval_ns":5000000,"burst":50}},"l4":{"source":{"emission_interval_ns":10000000,"burst":10}}}`)
	now := uint64(1_000_000_000)
	sharedState := make(map[string][]byte)
	opts := rateLimitOptions(config, &now, sharedState)
	runWasmEvalBenchmark(b, artifact, opts, false, pluginsdk.PolicyActionAllow, func() {
		now += 10_000_000
	})
}

func BenchmarkRateLimitWasmEvalL4SourceAllow(b *testing.B) {
	artifact := benchRateLimitArtifact(b)
	config := []byte(`{"enabled":true,"max_keys":1024,"http":{"source":{"emission_interval_ns":10000000,"burst":20},"global":{"enabled":false,"emission_interval_ns":5000000,"burst":50}},"l4":{"source":{"emission_interval_ns":10000000,"burst":10}}}`)
	now := uint64(1_000_000_000)
	sharedState := make(map[string][]byte)
	opts := rateLimitOptions(config, &now, sharedState)
	opts.extensionPoint = pluginsdk.ExtensionL4Accept
	runWasmEvalBenchmark(b, artifact, opts, false, pluginsdk.PolicyActionAllow, func() {
		now += 10_000_000
	})
}

// --- WAF Go Control-Plane Benchmarks ---

type benchWAFCatalog struct {
	entries []waf.HTTPEntry
	events  []waf.SecurityEvent
}

func (c *benchWAFCatalog) List(_ context.Context, _ string) ([]waf.HTTPEntry, error) {
	out := make([]waf.HTTPEntry, len(c.entries))
	copy(out, c.entries)
	return out, nil
}

func (c *benchWAFCatalog) SetMode(_ context.Context, _, _, _ string) error { return nil }

func (c *benchWAFCatalog) ListEvents(_ context.Context, _ string) ([]waf.SecurityEvent, error) {
	out := make([]waf.SecurityEvent, len(c.events))
	copy(out, c.events)
	return out, nil
}

type benchWAFConfigStore struct{}

func (benchWAFConfigStore) StoreConfig(_ context.Context, _ waf.Configuration) error { return nil }

func newBenchWAFController(b *testing.B) *waf.Controller {
	b.Helper()
	entries := make([]waf.HTTPEntry, 24)
	for i := range entries {
		entries[i] = waf.HTTPEntry{
			RuleRef:     fmt.Sprintf("http-%02d", i+1),
			FrontendURL: fmt.Sprintf("https://app-%02d.example.com", i+1),
			Backend:     fmt.Sprintf("http://10.0.0.%d:8096", i+10),
			Enabled:     true,
			Mode:        waf.ModeDeny,
			Attached:    true,
		}
	}
	events := make([]waf.SecurityEvent, 50)
	for i := range events {
		events[i] = waf.SecurityEvent{
			Site:        fmt.Sprintf("app-%02d.example.com", (i%24)+1),
			Path:        fmt.Sprintf("/api/v1/probe/%d", i),
			RuleID:      "managed-sqli-or-true",
			Digest:      fmt.Sprintf("sha256:%016x", i+1),
			Disposition: waf.ModeDeny,
			Reason:      "rule-match",
			CreatedAt:   "2026-12-17T05:00:00Z",
		}
	}
	catalog := &benchWAFCatalog{entries: entries, events: events}
	controller, err := waf.NewController(waf.ControllerConfig{
		PackageDigest:  "bench-pkg",
		ArtifactDigest: "bench-art",
		Catalog:        catalog,
		Overlays:       catalog,
		Events:         catalog,
		Configs:        benchWAFConfigStore{},
	})
	if err != nil {
		b.Fatal(err)
	}
	grants := []string{"http.rule", "ui.dynamic", "event.emit", "storage.read", "storage.write", "dataset.manage", "dataset.bind", "dataset.query", "dataset.resolve", "policy.control", "policy.entry-overlays"}
	if _, err := controller.Handshake(context.Background(), pluginsdk.RPCHandshakeRequest{
		ABI:           pluginsdk.RPCABIV1,
		PluginID:      waf.PluginID,
		PluginVersion: waf.PluginVersion,
		PackageDigest: "bench-pkg", ArtifactDigest: "bench-art",
		GrantedScopes:    grants,
		RequiredFeatures: pluginsdk.RPCFeaturesWithExecutionScope(pluginsdk.RequiredRPCFeatures(grants)),
		Generation:       "bench-gen-1",
	}); err != nil {
		b.Fatal(err)
	}
	cfg := []byte(`{"default_mode":"deny","custom_rules":[{"id":"r1","conditions":[{"field":"path","operator":"contains","value":"/admin"}]},{"id":"r2","conditions":[{"field":"query","operator":"contains","value":"debug=1"}]}],"exclusions":[{"rule_id":"managed-xss-script","path_prefix":"/preview"}]}`)
	if resp := controller.Prepare(context.Background(), pluginsdk.LifecycleRequest{Generation: "bench-gen-1", Config: cfg}); resp.Error != nil {
		b.Fatal(resp.Error)
	}
	if resp := controller.Activate(context.Background(), pluginsdk.LifecycleRequest{Generation: "bench-gen-1"}); resp.Error != nil {
		b.Fatal(resp.Error)
	}
	return controller
}

func BenchmarkWAFControlPlaneState(b *testing.B) {
	controller := newBenchWAFController(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/state?agent_id=local", nil)
		req.Header.Set(pluginsdk.HeaderPluginActor, "panel/admin")
		rec := httptest.NewRecorder()
		controller.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			b.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
		}
	}
}

func BenchmarkWAFControlPlaneStateNoEvents(b *testing.B) {
	controller := newBenchWAFController(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/state?agent_id=local&include_events=false", nil)
		req.Header.Set(pluginsdk.HeaderPluginActor, "panel/admin")
		rec := httptest.NewRecorder()
		controller.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			b.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
		}
	}
}

func BenchmarkWAFControlPlaneParseConfig(b *testing.B) {
	raw := []byte(`{"default_mode":"deny","custom_rules":[{"id":"block-1","conditions":[{"field":"path","operator":"contains","value":"/admin"}]},{"id":"block-2","conditions":[{"field":"query","operator":"contains","value":"union select"}]},{"id":"block-3","conditions":[{"field":"headers","operator":"contains","value":"evil-scanner"}]},{"id":"block-4","conditions":[{"field":"body","operator":"contains","value":"<script"}]}],"exclusions":[{"rule_id":"managed-xss-script","path_prefix":"/editor"},{"rule_id":"block-1","path_prefix":"/admin/health"}]}`)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cfg, err := waf.ParseConfiguration(raw)
		if err != nil || cfg.DefaultMode != waf.ModeDeny {
			b.Fatalf("ParseConfiguration = %+v, %v", cfg, err)
		}
	}
}

// --- IP-Policy Go Control-Plane Benchmarks ---

type benchIPRuntimeStub struct {
	mu              sync.RWMutex
	entries         []pluginsdk.PolicyEntrySnapshot
	events          []pluginsdk.PolicyEvent
	revision        atomic.Uint64
	instanceVersion atomic.Uint64
}

func newBenchIPRuntimeStub() *benchIPRuntimeStub {
	mode := pluginsdk.PolicyModeEnforce
	entries := make([]pluginsdk.PolicyEntrySnapshot, 16)
	for i := range entries {
		entries[i] = pluginsdk.PolicyEntrySnapshot{
			Entry: pluginsdk.PolicyEntryTarget{
				NodeID: "local",
				Kind:   pluginsdk.PolicyEntryHTTP,
				ID:     fmt.Sprintf("http-%02d", i+1),
				Token:  fmt.Sprintf("entry-token-%012d", i+1),
			},
			Desired: pluginsdk.PolicySettingsSnapshot{
				Version: pluginsdk.PolicySettingsVersion{Revision: 2, InstanceVersion: 7},
				Settings: pluginsdk.PolicyModeSettings{
					Handling:    pluginsdk.PolicyModeHandlingRaw,
					DefaultMode: &mode,
				},
			},
		}
	}
	events := make([]pluginsdk.PolicyEvent, 20)
	for i := range events {
		events[i] = pluginsdk.PolicyEvent{
			Code:        "ip.rule_match",
			Action:      "deny",
			Disposition: "deny",
			Reason:      "rule_matched",
			CreatedAt:   "2026-12-17T05:00:00Z",
			Path:        fmt.Sprintf("/api/v1/entry/%02d", (i%16)+1),
			AgentID:     "local",
		}
	}
	stub := &benchIPRuntimeStub{entries: entries, events: events}
	stub.revision.Store(2)
	stub.instanceVersion.Store(7)
	return stub
}

func (s *benchIPRuntimeStub) ControlPolicy(_ context.Context, req pluginsdk.PolicyControlRequest) (pluginsdk.PolicyControlResponse, error) {
	mode := pluginsdk.PolicyModeEnforce
	stage := pluginsdk.PolicyStageIdentity{Kind: pluginsdk.PolicyOverlayStageIP, PolicyID: "ip-instance"}
	rev := s.revision.Load()
	instVer := s.instanceVersion.Load()
	desired := pluginsdk.PolicySettingsSnapshot{
		Version: pluginsdk.PolicySettingsVersion{Revision: rev, InstanceVersion: instVer},
		Settings: pluginsdk.PolicyModeSettings{
			Handling:    pluginsdk.PolicyModeHandlingRaw,
			DefaultMode: &mode,
		},
	}
	resp := pluginsdk.PolicyControlResponse{InstanceID: "ip-instance", Stage: stage, Entry: req.Entry, Desired: desired}
	switch req.Action {
	case pluginsdk.PolicyControlListEntries:
		s.mu.RLock()
		resp.Entries = append([]pluginsdk.PolicyEntrySnapshot(nil), s.entries...)
		s.mu.RUnlock()
		resp.Entry = nil
	case pluginsdk.PolicyControlReplaceInstance:
		nextRev := s.revision.Add(1)
		nextInst := s.instanceVersion.Add(1)
		resp.Desired.Version = pluginsdk.PolicySettingsVersion{Revision: nextRev, InstanceVersion: nextInst}
		resp.OperationID = req.OperationID
	}
	return resp, nil
}

func (s *benchIPRuntimeStub) ManageDatasetBinding(_ context.Context, req pluginsdk.DatasetBindingRequest) (pluginsdk.DatasetBindingResponse, error) {
	return pluginsdk.DatasetBindingResponse{
		InstanceID: req.InstanceID,
		SourceID:   req.SourceID,
		Targets:    []pluginsdk.DatasetBindingTargetStatus{},
	}, nil
}

func (s *benchIPRuntimeStub) ControlDataset(_ context.Context, op string, req pluginsdk.DatasetControlRequest) (pluginsdk.DatasetControlResponse, error) {
	return pluginsdk.DatasetControlResponse{OperationID: op, SourceID: req.SourceID}, nil
}

func (s *benchIPRuntimeStub) DatasetStatus(_ context.Context, _ pluginsdk.DatasetStatusRequest) (pluginsdk.DatasetStatusResponse, error) {
	return pluginsdk.DatasetStatusResponse{}, nil
}

func (s *benchIPRuntimeStub) DatasetCatalog(_ context.Context, _ pluginsdk.DatasetCatalogRequest) (pluginsdk.DatasetCatalogResponse, error) {
	return pluginsdk.DatasetCatalogResponse{}, nil
}

func (s *benchIPRuntimeStub) Call(_ context.Context, call pluginsdk.HostRuntimeCall, result any) error {
	if call.Operation == pluginsdk.HostRuntimeEventList {
		if out, ok := result.(*pluginsdk.EventListResponse); ok {
			s.mu.RLock()
			out.Events = append([]pluginsdk.PolicyEvent(nil), s.events...)
			s.mu.RUnlock()
		}
	}
	return nil
}

func benchIPPolicyControlConfig() []byte {
	var rules []string
	for i := 1; i <= 32; i++ {
		rules = append(rules, fmt.Sprintf(`{"id":"rule-%02d","action":"deny","selector":{"type":"cidr","value":"198.51.%d.0/24"}}`, i, i))
	}
	return []byte(fmt.Sprintf(`{"schema":"sakullla.ip-policy/v1","default_action":"allow","datasets":[{"id":"province-data","source_id":"dbip-cn-province","classifications":[{"id":"guangdong","name":"cn-44","kind":"region"},{"id":"jiangsu","name":"cn-32","kind":"region"}]},{"id":"country-data","source_id":"dbip-country","classifications":[{"id":"china","name":"cn","kind":"country"}]}],"province_whitelist":[{"dataset_id":"province-data","classification_id":"guangdong"}],"rules":[%s]}`, strings.Join(rules, ",")))
}

func newBenchIPPolicyController(b *testing.B) *waf.Controller {
	b.Helper()
	runtime := newBenchIPRuntimeStub()
	controller, err := waf.NewController(waf.ControllerConfig{
		PackageDigest:  "bench-pkg",
		ArtifactDigest: "bench-art",
		IPRuntime:      runtime,
	})
	if err != nil {
		b.Fatal(err)
	}
	grants := []string{
		"http.rule", "ui.dynamic", "storage.read", "storage.write", "event.emit",
		string(pluginsdk.CapabilityDatasetManage), string(pluginsdk.CapabilityDatasetBind),
		string(pluginsdk.CapabilityDatasetQuery), string(pluginsdk.CapabilityDatasetResolve),
		string(pluginsdk.CapabilityPolicyControl), string(pluginsdk.CapabilityPolicyEntryOverlays),
	}
	features := pluginsdk.RPCFeaturesWithExecutionScope(pluginsdk.RequiredRPCFeatures(grants))
	if _, err := controller.Handshake(context.Background(), pluginsdk.RPCHandshakeRequest{
		ABI:              pluginsdk.RPCABIV1,
		PluginID:         waf.PluginID,
		PluginVersion:    waf.PluginVersion,
		PackageDigest:    "bench-pkg",
		ArtifactDigest:   "bench-art",
		Generation:       "bench-gen-1",
		GrantedScopes:    grants,
		RequiredFeatures: features,
	}); err != nil {
		b.Fatal(err)
	}
	if resp := controller.Prepare(context.Background(), pluginsdk.LifecycleRequest{
		Generation: "bench-gen-1",
		Config:     append(append([]byte(`{"ip_policy":`), benchIPPolicyControlConfig()...), '}'),
	}); resp.Error != nil {
		b.Fatal(resp.Error)
	}
	if resp := controller.Activate(context.Background(), pluginsdk.LifecycleRequest{Generation: "bench-gen-1"}); resp.Error != nil {
		b.Fatal(resp.Error)
	}
	return controller
}

func BenchmarkIPPolicyControlPlaneState(b *testing.B) {
	controller := newBenchIPPolicyController(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/ip/state", nil)
		req.Header.Set(pluginsdk.HeaderPluginActor, "panel/admin")
		rec := httptest.NewRecorder()
		controller.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			b.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
		}
	}
}

func BenchmarkIPPolicyControlPlaneParseConfig(b *testing.B) {
	raw := benchIPPolicyControlConfig()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cfg, err := ippolicy.ParseConfiguration(raw)
		if err != nil || len(cfg.Rules) != 32 {
			b.Fatalf("ParseConfiguration = %d rules, %v", len(cfg.Rules), err)
		}
	}
}

var benchProvincesSink []ippolicy.ProvinceOption

func BenchmarkIPPolicyControlPlaneProvinces(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		provinces := ippolicy.Provinces()
		if len(provinces) == 0 {
			b.Fatal("empty provinces")
		}
		benchProvincesSink = provinces
	}
}

func BenchmarkIPPolicyControlPlaneConfigMutation(b *testing.B) {
	controller := newBenchIPPolicyController(b)
	cfg, err := ippolicy.ParseConfiguration(benchIPPolicyControlConfig())
	if err != nil {
		b.Fatal(err)
	}
	payload, err := json.Marshal(map[string]any{
		"mode":   string(pluginsdk.PolicyModeEnforce),
		"config": cfg,
	})
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/ip/config", bytes.NewReader(payload))
		req.Header.Set(pluginsdk.HeaderPluginActor, "panel/admin")
		req.Header.Set(pluginsdk.HeaderPluginOperationKey, fmt.Sprintf("bench-op-%d", i))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		controller.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			b.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
		}
	}
}
