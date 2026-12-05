package shadowsocksserver

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

type uiListenHost struct {
	mu             sync.Mutex
	online         bool
	apply          []listenApplyRequest
	live           []ListenPortStatus
	applyErr       error
	node           NodeAddresses
	hideReportNode bool
	routingDigest  string
	routes         []RouteStatus
	tests          []upstreamTestRequest
	testResult     upstreamTestResult
	testErr        error
}

func (h *uiListenHost) Call(_ context.Context, call pluginsdk.HostRuntimeCall, target any) error {
	if call.Operation == pluginNodeAddressesOp {
		h.mu.Lock()
		defer h.mu.Unlock()
		return copyHostResult(h.node, target)
	}
	request := decodePluginCallRequestFromCall(call)
	h.mu.Lock()
	defer h.mu.Unlock()
	switch request.Name {
	case pluginCallListenReport:
		report := ListenReport{AgentID: request.AgentID, Online: h.online, Listens: append([]ListenPortStatus(nil), h.live...), RoutingDigest: h.routingDigest, Routes: append([]RouteStatus(nil), h.routes...)}
		if !h.hideReportNode {
			report.DDNS, report.IPv4, report.IPv6 = h.node.DDNS, h.node.IPv4, h.node.IPv6
		}
		return copyHostResult(report, target)
	case pluginCallListenApply:
		if h.applyErr != nil {
			return h.applyErr
		}
		var body listenApplyRequest
		_ = json.Unmarshal(request.Payload, &body)
		h.apply = append(h.apply, body)
		h.routingDigest = routingDigest(body.Routing)
		listens := make([]ListenPortStatus, 0, len(body.Listens))
		for _, item := range body.Listens {
			listens = append(listens, ListenPortStatus{ID: item.ID, Port: item.Port, TCP: true, UDP: true})
		}
		h.live = append([]ListenPortStatus(nil), listens...)
		return copyHostResult(listenApplyResult{Accepted: true, AgentID: request.AgentID, Listens: listens}, target)
	case pluginCallListenStop:
		var body listenStopRequest
		_ = json.Unmarshal(request.Payload, &body)
		if len(body.ListenIDs) == 0 {
			h.live = nil
		} else {
			stopped := make(map[string]struct{}, len(body.ListenIDs))
			for _, id := range body.ListenIDs {
				stopped[id] = struct{}{}
			}
			kept := h.live[:0]
			for _, item := range h.live {
				if _, ok := stopped[item.ID]; !ok {
					kept = append(kept, item)
				}
			}
			h.live = kept
		}
		return copyHostResult(listenApplyResult{Accepted: true, AgentID: request.AgentID, Listens: append([]ListenPortStatus(nil), h.live...)}, target)
	case pluginCallUpstreamTest:
		var body upstreamTestRequest
		_ = json.Unmarshal(request.Payload, &body)
		h.tests = append(h.tests, body)
		if h.testErr != nil {
			return h.testErr
		}
		result := h.testResult
		if result.AgentID == "" {
			result.AgentID = request.AgentID
		}
		if result.UpstreamID == "" {
			result.UpstreamID = body.Upstream.ID
		}
		return copyHostResult(result, target)
	default:
		return ErrTypedHandlesUnavailable
	}
}

func decodePluginCallRequestFromCall(call pluginsdk.HostRuntimeCall) pluginsdk.PluginCallRequest {
	var request pluginsdk.PluginCallRequest
	_ = json.Unmarshal(call.Payload, &request)
	return request
}

type uiTestSetup struct {
	host           *uiListenHost
	node           NodeAddresses
	state          ListenCatalogStore
	publishService bool
}

func newUITestController(t *testing.T, host *uiListenHost, node NodeAddresses) *Controller {
	t.Helper()
	return startUITestController(t, uiTestSetup{host: host, node: node, publishService: true})
}

func startUITestController(t *testing.T, setup uiTestSetup) *Controller {
	t.Helper()
	host := setup.host
	if host == nil {
		host = &uiListenHost{online: true, node: setup.node}
	}
	if host.node == (NodeAddresses{}) {
		host.node = setup.node
	}
	admission := TypedHandleAdmissionFunc(func(context.Context, pluginsdk.RPCHandshakeRequest, Configuration) (PreparedAdmission, error) {
		return PreparedAdmissionFuncs{CommitFunc: func(context.Context) (RuntimeAdapters, error) {
			return RuntimeAdapters{}, nil
		}}, nil
	})
	if setup.publishService {
		runtime := &testRuntime{now: 10, refs: map[string]string{}, replay: map[string]bool{}, accountVault: true}
		admission = TypedHandleAdmissionFunc(func(context.Context, pluginsdk.RPCHandshakeRequest, Configuration) (PreparedAdmission, error) {
			return PreparedAdmissionFuncs{CommitFunc: func(context.Context) (RuntimeAdapters, error) {
				return adapters(runtime), nil
			}}, nil
		})
	}
	controller, err := NewController(ControllerConfig{
		PackageDigest: "package", ArtifactDigest: "artifact",
		ListenRuntime: newHostCapabilityRuntime(host),
		ListenState:   setup.state,
		Admission:     admission,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = controller.Handshake(context.Background(), pluginsdk.RPCHandshakeRequest{
		ABI: pluginsdk.RPCABIV1, PluginID: PluginID, PluginVersion: PluginVersion,
		PackageDigest: "package", ArtifactDigest: "artifact", GrantedScopes: requiredGrants(), Generation: "generation-1", RequiredFeatures: supportedFeatures(),
	}); err != nil {
		t.Fatal(err)
	}
	wire, err := json.Marshal(Configuration{Generation: "generation-1"})
	if err != nil {
		t.Fatal(err)
	}
	if result := controller.Prepare(context.Background(), pluginsdk.LifecycleRequest{Generation: "generation-1", Config: wire}); result.Error != nil {
		t.Fatal(result.Error)
	}
	if result := controller.Activate(context.Background(), pluginsdk.LifecycleRequest{Generation: "generation-1"}); result.Error != nil {
		t.Fatal(result.Error)
	}
	return controller
}

type uiMemoryListenState struct {
	mu           sync.Mutex
	listens      []ListenRule
	secrets      map[string]string
	nodes        map[string]NodeAddresses
	found        bool
	routing      RoutingConfiguration
	routingFound bool
	sources      []remoteSourceRecord
	sourcesFound bool
}

func (state *uiMemoryListenState) LoadListens(context.Context) ([]ListenRule, bool, error) {
	state.mu.Lock()
	defer state.mu.Unlock()
	return cloneListeners(state.listens), state.found, nil
}

func (state *uiMemoryListenState) StoreListens(_ context.Context, listeners []ListenRule) error {
	state.mu.Lock()
	defer state.mu.Unlock()
	state.listens = cloneListeners(listeners)
	state.found = true
	return nil
}

func (state *uiMemoryListenState) LoadSecrets(context.Context) (map[string]string, bool, error) {
	state.mu.Lock()
	defer state.mu.Unlock()
	return cloneSecretMap(state.secrets), state.found, nil
}

func (state *uiMemoryListenState) StoreSecrets(_ context.Context, secrets map[string]string) error {
	state.mu.Lock()
	defer state.mu.Unlock()
	state.secrets = cloneSecretMap(secrets)
	state.found = true
	return nil
}

func (state *uiMemoryListenState) LoadNodes(context.Context) (map[string]NodeAddresses, bool, error) {
	state.mu.Lock()
	defer state.mu.Unlock()
	return cloneAgentNodes(state.nodes), state.found, nil
}

func (state *uiMemoryListenState) StoreNodes(_ context.Context, nodes map[string]NodeAddresses) error {
	state.mu.Lock()
	defer state.mu.Unlock()
	state.nodes = cloneAgentNodes(nodes)
	state.found = true
	return nil
}

func (state *uiMemoryListenState) LoadRouting(context.Context) (RoutingConfiguration, bool, error) {
	state.mu.Lock()
	defer state.mu.Unlock()
	return cloneRouting(state.routing), state.routingFound, nil
}

func (state *uiMemoryListenState) StoreRouting(_ context.Context, routing RoutingConfiguration) error {
	state.mu.Lock()
	defer state.mu.Unlock()
	state.routing = cloneRouting(routing)
	state.routingFound = true
	return nil
}

func (state *uiMemoryListenState) LoadRemoteSources(context.Context) ([]remoteSourceRecord, bool, error) {
	state.mu.Lock()
	defer state.mu.Unlock()
	return append([]remoteSourceRecord(nil), state.sources...), state.sourcesFound, nil
}

func (state *uiMemoryListenState) StoreRemoteSources(_ context.Context, records []remoteSourceRecord) error {
	state.mu.Lock()
	defer state.mu.Unlock()
	state.sources = append([]remoteSourceRecord(nil), records...)
	state.sourcesFound = true
	return nil
}

func uiJSON(t *testing.T, handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	request := httptest.NewRequest(method, path, reader)
	request.Header.Set(pluginsdk.HeaderPluginActor, "panel/admin")
	request.Header.Set(pluginsdk.HeaderPluginOperationKey, "operation/ui-test")
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func decodeListenAPI(t *testing.T, recorder *httptest.ResponseRecorder) listenAPIResponse {
	t.Helper()
	var payload listenAPIResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("json=%s err=%v", recorder.Body.String(), err)
	}
	return payload
}

func TestControlAPIShareURIPercentEncodesChineseName(t *testing.T) {
	host := &uiListenHost{online: true, node: NodeAddresses{DDNS: "ss.example.com"}}
	controller := newUITestController(t, host, NodeAddresses{DDNS: "ss.example.com"})
	created := uiJSON(t, controller, http.MethodPost, "/api/listens", `{"agent_id":"agent-1","name":"手机"}`)
	if created.Code != http.StatusOK {
		t.Fatalf("create=%d %s", created.Code, created.Body.String())
	}
	listen := decodeListenAPI(t, created).Listen
	if listen == nil || len(listen.Users) != 1 {
		t.Fatalf("listen=%#v", listen)
	}
	user := listen.Users[0]
	if user.Name != "手机" || !strings.HasSuffix(user.URI, "#%E6%89%8B%E6%9C%BA") || strings.Contains(user.URI, "手机") {
		t.Fatalf("chinese share=%#v", user)
	}
	if user.QRContent != user.URI {
		t.Fatalf("qr=%q uri=%q", user.QRContent, user.URI)
	}
}

func TestControlAPIDefaultCreateAppendDisableDelete(t *testing.T) {
	host := &uiListenHost{online: true, node: NodeAddresses{DDNS: "ss.example.com"}}
	controller := newUITestController(t, host, NodeAddresses{DDNS: "ss.example.com"})

	denied := uiJSON(t, controller, http.MethodPost, "/api/listens", `{"method":"2022-blake3-aes-128-gcm"}`)
	if denied.Code != http.StatusConflict {
		t.Fatalf("unselected create=%d %s", denied.Code, denied.Body.String())
	}

	created := uiJSON(t, controller, http.MethodPost, "/api/listens", `{"agent_id":"agent-1"}`)
	if created.Code != http.StatusOK {
		t.Fatalf("default create=%d %s", created.Code, created.Body.String())
	}
	first := decodeListenAPI(t, created).Listen
	if first == nil || first.Method != DefaultSS2022Method || first.Port < 1 || len(first.Users) != 1 {
		t.Fatalf("default listen=%#v", first)
	}
	userA := first.Users[0]
	if !userA.ShareAvailable || userA.URI == "" || userA.QRContent != userA.URI || !strings.HasPrefix(userA.URI, "ss://") || strings.Contains(userA.URI, "ss2022://") || strings.Contains(userA.URI, "plugin=") {
		t.Fatalf("share=%#v", userA)
	}
	if !strings.HasPrefix(userA.HostPort, "ss.example.com:") || first.HostPort != userA.HostPort {
		t.Fatalf("host_port listen=%q user=%q", first.HostPort, userA.HostPort)
	}

	dup := uiJSON(t, controller, http.MethodPost, "/api/listens", `{"agent_id":"agent-1","port":`+strconv.Itoa(first.Port)+`}`)
	if dup.Code != http.StatusConflict || !strings.Contains(dup.Body.String(), duplicatePortText) {
		t.Fatalf("duplicate port=%d %s", dup.Code, dup.Body.String())
	}

	appended := uiJSON(t, controller, http.MethodPost, "/api/listens/"+first.ID+"/users", `{"agent_id":"agent-1","name":"手机"}`)
	if appended.Code != http.StatusOK {
		t.Fatalf("append=%d %s", appended.Code, appended.Body.String())
	}
	two := decodeListenAPI(t, appended).Listen
	if two == nil || len(two.Users) != 2 || two.Users[0].ID != userA.ID {
		t.Fatalf("append listen=%#v", two)
	}
	userB := two.Users[1]
	if userB.Name != "手机" || !userB.ShareAvailable || userB.URI == "" || userB.QRContent != userB.URI || !strings.HasSuffix(userB.URI, "#%E6%89%8B%E6%9C%BA") || strings.Contains(userB.URI, "手机") {
		t.Fatalf("user B share=%#v", userB)
	}

	disabled := uiJSON(t, controller, http.MethodPost, "/api/users/"+userA.ID+"/disable", `{"agent_id":"agent-1"}`)
	if disabled.Code != http.StatusOK {
		t.Fatalf("disable=%d %s", disabled.Code, disabled.Body.String())
	}
	listed := decodeListenAPI(t, uiJSON(t, controller, http.MethodGet, "/api/listens?agent_id=agent-1", ""))
	if len(listed.Listens) != 1 || len(listed.Listens[0].Users) != 2 {
		t.Fatalf("after disable=%#v", listed.Listens)
	}
	var disabledView, enabledView listenUserView
	for _, user := range listed.Listens[0].Users {
		if user.ID == userA.ID {
			disabledView = user
			continue
		}
		enabledView = user
	}
	if disabledView.Enabled || disabledView.ShareAvailable || disabledView.URI != "" {
		t.Fatalf("disabled=%#v", disabledView)
	}
	if !enabledView.Enabled || !enabledView.ShareAvailable || enabledView.URI == "" || enabledView.QRContent != enabledView.URI {
		t.Fatalf("enabled peer=%#v", enabledView)
	}

	pngB64 := enabledView.QRPNGBase64
	pngBytes, err := base64.StdEncoding.DecodeString(pngB64)
	if err != nil || len(pngBytes) == 0 {
		t.Fatalf("qr png=%v", err)
	}
	if _, err = png.Decode(bytes.NewReader(pngBytes)); err != nil {
		t.Fatalf("qr decode=%v", err)
	}

	deletedUser := uiJSON(t, controller, http.MethodPost, "/api/users/"+userA.ID+"/delete", `{"agent_id":"agent-1"}`)
	if deletedUser.Code != http.StatusOK {
		t.Fatalf("delete user=%d %s", deletedUser.Code, deletedUser.Body.String())
	}
	afterDeleteUser := decodeListenAPI(t, uiJSON(t, controller, http.MethodGet, "/api/listens?agent_id=agent-1", ""))
	if len(afterDeleteUser.Listens) != 1 || len(afterDeleteUser.Listens[0].Users) != 1 || afterDeleteUser.Listens[0].Users[0].ID == userA.ID {
		t.Fatalf("after delete user=%#v", afterDeleteUser.Listens)
	}

	deletedListen := uiJSON(t, controller, http.MethodPost, "/api/listens/"+first.ID+"/delete", `{"agent_id":"agent-1"}`)
	if deletedListen.Code != http.StatusOK {
		t.Fatalf("delete listen=%d %s", deletedListen.Code, deletedListen.Body.String())
	}
	empty := decodeListenAPI(t, uiJSON(t, controller, http.MethodGet, "/api/listens?agent_id=agent-1", ""))
	if len(empty.Listens) != 0 {
		t.Fatalf("after delete listen=%#v", empty.Listens)
	}
	host.mu.Lock()
	if len(host.apply) == 0 {
		host.mu.Unlock()
		t.Fatal("create/update did not call listen.apply")
	}
	last := host.apply[len(host.apply)-1]
	host.mu.Unlock()
	if last.AgentID != "agent-1" {
		t.Fatalf("apply agent=%#v", last)
	}
}

func TestControlAPIListenProjectionKeepsCreatorFirst(t *testing.T) {
	host := &uiListenHost{online: true, node: NodeAddresses{DDNS: "ss.example.com"}}
	controller := newUITestController(t, host, NodeAddresses{DDNS: "ss.example.com"})
	created := uiJSON(t, controller, http.MethodPost, "/api/listens", `{"agent_id":"agent-1","name":"alice"}`)
	if created.Code != http.StatusOK {
		t.Fatalf("create=%d %s", created.Code, created.Body.String())
	}
	first := decodeListenAPI(t, created).Listen
	if first == nil || len(first.Users) != 1 || first.Users[0].Name != "alice" {
		t.Fatalf("create listen=%#v", first)
	}
	appended := uiJSON(t, controller, http.MethodPost, "/api/listens/"+first.ID+"/users", `{"agent_id":"agent-1","name":"bob"}`)
	if appended.Code != http.StatusOK {
		t.Fatalf("append=%d %s", appended.Code, appended.Body.String())
	}
	two := decodeListenAPI(t, appended).Listen
	if two == nil || len(two.Users) != 2 || two.Users[0].Name != "alice" || two.Users[1].Name != "bob" {
		t.Fatalf("append title source drifted: %#v", two)
	}
	listed := decodeListenAPI(t, uiJSON(t, controller, http.MethodGet, "/api/listens?agent_id=agent-1", ""))
	if len(listed.Listens) != 1 || len(listed.Listens[0].Users) != 2 || listed.Listens[0].Users[0].Name != "alice" || listed.Listens[0].Users[1].Name != "bob" {
		t.Fatalf("list title source drifted: %#v", listed.Listens)
	}
	deleted := uiJSON(t, controller, http.MethodPost, "/api/users/"+first.Users[0].ID+"/delete", `{"agent_id":"agent-1"}`)
	if deleted.Code != http.StatusOK {
		t.Fatalf("delete creator=%d %s", deleted.Code, deleted.Body.String())
	}
	afterDelete := decodeListenAPI(t, uiJSON(t, controller, http.MethodGet, "/api/listens?agent_id=agent-1", ""))
	if len(afterDelete.Listens) != 1 || len(afterDelete.Listens[0].Users) != 1 || afterDelete.Listens[0].Users[0].Name != "bob" {
		t.Fatalf("after deleting creator: %#v", afterDelete.Listens)
	}
}

func TestControlAPIRejectsOfflineAndTraditionalSecondUser(t *testing.T) {
	host := &uiListenHost{online: false, node: NodeAddresses{DDNS: "ss.example.com"}}
	controller := newUITestController(t, host, NodeAddresses{DDNS: "ss.example.com"})
	offline := uiJSON(t, controller, http.MethodPost, "/api/listens", `{"agent_id":"agent-1"}`)
	if offline.Code != http.StatusConflict || !strings.Contains(offline.Body.String(), offlineText) {
		t.Fatalf("offline create=%d %s", offline.Code, offline.Body.String())
	}

	host.mu.Lock()
	host.online = true
	host.mu.Unlock()
	legacy := uiJSON(t, controller, http.MethodPost, "/api/listens", `{"agent_id":"agent-1","method":"aes-256-gcm"}`)
	if legacy.Code != http.StatusOK {
		t.Fatalf("legacy create=%d %s", legacy.Code, legacy.Body.String())
	}
	listen := decodeListenAPI(t, legacy).Listen
	second := uiJSON(t, controller, http.MethodPost, "/api/listens/"+listen.ID+"/users", `{"agent_id":"agent-1"}`)
	if second.Code != http.StatusBadRequest || !strings.Contains(second.Body.String(), ErrTraditionalMultiUser.Error()) {
		t.Fatalf("traditional second user=%d %s", second.Code, second.Body.String())
	}
}

func TestControlAPICreateApplyBindsAndHandshakes(t *testing.T) {
	t.Parallel()
	target, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer target.Close()
	got := make(chan []byte, 1)
	go echoTCPHandshake(target, got)

	controller, err := NewController(ControllerConfig{
		PackageDigest: "package", ArtifactDigest: "artifact",
		Admission: TypedHandleAdmissionFunc(func(context.Context, pluginsdk.RPCHandshakeRequest, Configuration) (PreparedAdmission, error) {
			return PreparedAdmissionFuncs{CommitFunc: func(context.Context) (RuntimeAdapters, error) {
				return RuntimeAdapters{}, nil
			}}, nil
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	controller.BindLoopbackListenHost()
	t.Cleanup(func() {
		if controller.listenExec != nil {
			controller.listenExec.stopAll()
		}
	})
	if _, err = controller.Handshake(context.Background(), pluginsdk.RPCHandshakeRequest{
		ABI: pluginsdk.RPCABIV1, PluginID: PluginID, PluginVersion: PluginVersion,
		PackageDigest: "package", ArtifactDigest: "artifact", GrantedScopes: requiredGrants(), Generation: "generation-1", RequiredFeatures: supportedFeatures(),
	}); err != nil {
		t.Fatal(err)
	}
	wire, err := json.Marshal(Configuration{Generation: "generation-1"})
	if err != nil {
		t.Fatal(err)
	}
	if result := controller.Prepare(context.Background(), pluginsdk.LifecycleRequest{Generation: "generation-1", Config: wire}); result.Error != nil {
		t.Fatal(result.Error)
	}
	if result := controller.Activate(context.Background(), pluginsdk.LifecycleRequest{Generation: "generation-1"}); result.Error != nil {
		t.Fatal(result.Error)
	}

	port := freeTCPUDPPort(t)
	created := uiJSON(t, controller, http.MethodPost, "/api/listens", `{"agent_id":"agent-1","port":`+strconv.Itoa(port)+`}`)
	if created.Code != http.StatusOK {
		t.Fatalf("create=%d %s", created.Code, created.Body.String())
	}
	view := decodeListenAPI(t, created).Listen
	if view == nil || !view.Bound || len(view.Users) != 1 {
		t.Fatalf("created=%#v", view)
	}
	items, err := controller.listenApplyItems(context.Background(), "agent-1")
	if err != nil || len(items) != 1 || len(items[0].Users) != 1 {
		t.Fatalf("apply items=%#v err=%v", items, err)
	}
	userMaterial, ok := controller.secrets().lookup(items[0].Users[0].SecretRef, items[0].Users[0].SecretVersion)
	if !ok {
		t.Fatal("user scoped reference did not resolve")
	}
	serverMaterial := ""
	if items[0].ServerSecretRef != "" {
		serverMaterial, ok = controller.secrets().lookup(items[0].ServerSecretRef, items[0].ServerSecretVersion)
		if !ok {
			t.Fatal("server scoped reference did not resolve")
		}
	}
	client, err := engineFromMaterial(view.Method, []byte(userMaterial), serverMaterial)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Destroy()
	completeTCPHandshake(t, client, net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), target.Addr().String(), got)
}

func TestControlAPIShareAvailableWithoutPublishedService(t *testing.T) {
	host := &uiListenHost{online: true, node: NodeAddresses{DDNS: "ss.example.com", IPv4: "203.0.113.10"}}
	controller := startUITestController(t, uiTestSetup{host: host, node: host.node})
	if err := controller.Use(context.Background(), func(context.Context, *Service) error { return nil }); !errors.Is(err, ErrRevoked) {
		t.Fatalf("published Service still present: %v", err)
	}
	created := uiJSON(t, controller, http.MethodPost, "/api/listens", `{"agent_id":"agent-1"}`)
	if created.Code != http.StatusOK {
		t.Fatalf("create=%d %s", created.Code, created.Body.String())
	}
	view := decodeListenAPI(t, created).Listen
	if view == nil || len(view.Users) != 1 || !view.Users[0].ShareAvailable || view.Users[0].URI == "" || view.Users[0].QRContent != view.Users[0].URI || !strings.HasPrefix(view.Users[0].URI, "ss://") {
		t.Fatalf("share without published Service=%#v", view)
	}
	listed := decodeListenAPI(t, uiJSON(t, controller, http.MethodGet, "/api/listens?agent_id=agent-1", ""))
	if len(listed.Listens) != 1 || !listed.Listens[0].Users[0].ShareAvailable || listed.Listens[0].Users[0].QRContent != listed.Listens[0].Users[0].URI {
		t.Fatalf("get share without published Service=%#v", listed.Listens)
	}
}

func TestControlAPIShareHostOverrideUpdatesURIs(t *testing.T) {
	host := &uiListenHost{online: true, node: NodeAddresses{DDNS: "ss.example.com"}}
	controller := newUITestController(t, host, host.node)
	created := uiJSON(t, controller, http.MethodPost, "/api/listens", `{"agent_id":"agent-1"}`)
	if created.Code != http.StatusOK {
		t.Fatalf("create=%d %s", created.Code, created.Body.String())
	}
	original := decodeListenAPI(t, created).Listen
	if original == nil || len(original.Users) != 1 || !strings.Contains(original.Users[0].URI, "ss.example.com") {
		t.Fatalf("created=%#v", original)
	}
	updated := uiJSON(t, controller, http.MethodPost, "/api/share-host", `{"agent_id":"agent-1","host":"share.example.com"}`)
	if updated.Code != http.StatusOK {
		t.Fatalf("share-host=%d %s", updated.Code, updated.Body.String())
	}
	payload := decodeListenAPI(t, updated)
	if payload.Execution == nil || payload.Execution.ShareHost != "share.example.com" || len(payload.Listens) != 1 {
		t.Fatalf("payload=%#v", payload)
	}
	if payload.Execution.ShareHostSource != "override" || payload.Execution.ShareHostAuto != "ss.example.com" {
		t.Fatalf("override source=%#v", payload.Execution)
	}
	if !strings.Contains(payload.Listens[0].Users[0].URI, "share.example.com") || strings.Contains(payload.Listens[0].Users[0].URI, "ss.example.com") {
		t.Fatalf("uri=%q", payload.Listens[0].Users[0].URI)
	}
	listed := decodeListenAPI(t, uiJSON(t, controller, http.MethodGet, "/api/listens?agent_id=agent-1", ""))
	if len(listed.Listens) != 1 || !strings.Contains(listed.Listens[0].Users[0].URI, "share.example.com") {
		t.Fatalf("listed=%#v", listed.Listens)
	}
	bad := uiJSON(t, controller, http.MethodPost, "/api/share-host", `{"agent_id":"agent-1","host":"127.0.0.1"}`)
	if bad.Code != http.StatusBadRequest || !strings.Contains(bad.Body.String(), shareHostText) {
		t.Fatalf("loopback=%d %s", bad.Code, bad.Body.String())
	}
	appended := uiJSON(t, controller, http.MethodPost, "/api/listens/"+original.ID+"/users", `{"agent_id":"agent-1","name":"bob"}`)
	if appended.Code != http.StatusOK {
		t.Fatalf("append=%d %s", appended.Code, appended.Body.String())
	}
	after := decodeListenAPI(t, appended).Listen
	if after == nil || len(after.Users) != 2 {
		t.Fatalf("append listen=%#v", after)
	}
	for _, user := range after.Users {
		if !strings.Contains(user.URI, "share.example.com") || strings.Contains(user.URI, "ss.example.com") {
			t.Fatalf("append overwrote share host=%#v", user)
		}
	}
}

func TestControlAPIShareUsesRequestCatalogIdentity(t *testing.T) {
	host := &uiListenHost{online: true}
	controller := startUITestController(t, uiTestSetup{host: host})
	created := uiJSON(t, controller, http.MethodPost, "/api/listens", `{"agent_id":"agent-1","ddns_domain":"panel.example.com","ipv4":"203.0.113.20"}`)
	if created.Code != http.StatusOK {
		t.Fatalf("create=%d %s", created.Code, created.Body.String())
	}
	view := decodeListenAPI(t, created).Listen
	if view == nil || len(view.Users) != 1 || !view.Users[0].ShareAvailable || !strings.Contains(view.Users[0].URI, "panel.example.com") || view.Users[0].QRContent != view.Users[0].URI {
		t.Fatalf("request catalog share=%#v", view)
	}
}

func TestControlAPIShareUsesCatalogNodeWhenReportOmitsIdentity(t *testing.T) {
	host := &uiListenHost{online: true, node: NodeAddresses{DDNS: "edge.example.com"}, hideReportNode: true}
	controller := startUITestController(t, uiTestSetup{host: host})
	created := uiJSON(t, controller, http.MethodPost, "/api/listens", `{"agent_id":"agent-1"}`)
	if created.Code != http.StatusOK {
		t.Fatalf("create=%d %s", created.Code, created.Body.String())
	}
	view := decodeListenAPI(t, created).Listen
	if view == nil || len(view.Users) != 1 || !view.Users[0].ShareAvailable || !strings.Contains(view.Users[0].URI, "edge.example.com") || view.Users[0].QRContent != view.Users[0].URI {
		t.Fatalf("catalog share=%#v", view)
	}
}

func TestControlAPIShareFollowsCatalogUntilOverride(t *testing.T) {
	host := &uiListenHost{online: true, node: NodeAddresses{DDNS: "first.example.com"}}
	controller := newUITestController(t, host, host.node)
	created := uiJSON(t, controller, http.MethodPost, "/api/listens", `{"agent_id":"agent-1"}`)
	if created.Code != http.StatusOK {
		t.Fatalf("create=%d %s", created.Code, created.Body.String())
	}
	first := decodeListenAPI(t, created)
	if first.Listen == nil || !strings.Contains(first.Listen.Users[0].URI, "first.example.com") {
		t.Fatalf("created=%#v", first.Listen)
	}
	execution := decodeListenAPI(t, uiJSON(t, controller, http.MethodGet, "/api/execution?agent_id=agent-1", ""))
	if execution.Execution == nil || execution.Execution.ShareHost != "first.example.com" || execution.Execution.ShareHostSource != ShareHostSourceDDNS {
		t.Fatalf("auto execution=%#v", execution.Execution)
	}

	host.mu.Lock()
	host.node = NodeAddresses{DDNS: "second.example.com"}
	host.mu.Unlock()
	listed := decodeListenAPI(t, uiJSON(t, controller, http.MethodGet, "/api/listens?agent_id=agent-1", ""))
	if len(listed.Listens) != 1 || !strings.Contains(listed.Listens[0].Users[0].URI, "second.example.com") || strings.Contains(listed.Listens[0].Users[0].URI, "first.example.com") {
		t.Fatalf("catalog follow=%#v", listed.Listens)
	}

	overridden := uiJSON(t, controller, http.MethodPost, "/api/share-host", `{"agent_id":"agent-1","host":"fixed.example.com"}`)
	if overridden.Code != http.StatusOK {
		t.Fatalf("override=%d %s", overridden.Code, overridden.Body.String())
	}
	host.mu.Lock()
	host.node = NodeAddresses{DDNS: "third.example.com"}
	host.mu.Unlock()
	frozen := decodeListenAPI(t, uiJSON(t, controller, http.MethodGet, "/api/listens?agent_id=agent-1", ""))
	if len(frozen.Listens) != 1 || !strings.Contains(frozen.Listens[0].Users[0].URI, "fixed.example.com") || strings.Contains(frozen.Listens[0].Users[0].URI, "third.example.com") {
		t.Fatalf("override froze=%#v", frozen.Listens)
	}

	restored := uiJSON(t, controller, http.MethodPost, "/api/share-host", `{"agent_id":"agent-1","host":""}`)
	if restored.Code != http.StatusOK {
		t.Fatalf("restore=%d %s", restored.Code, restored.Body.String())
	}
	payload := decodeListenAPI(t, restored)
	if payload.Execution == nil || payload.Execution.ShareHost != "third.example.com" || payload.Execution.ShareHostSource != ShareHostSourceDDNS {
		t.Fatalf("restored execution=%#v", payload.Execution)
	}
	if len(payload.Listens) != 1 || !strings.Contains(payload.Listens[0].Users[0].URI, "third.example.com") {
		t.Fatalf("restored uri=%#v", payload.Listens)
	}
}

func TestControlAPIRestoresPersistedListensAfterRestart(t *testing.T) {
	host := &uiListenHost{online: true, node: NodeAddresses{DDNS: "ss.example.com"}}
	state := &uiMemoryListenState{}
	first := startUITestController(t, uiTestSetup{host: host, node: host.node, state: state})
	created := uiJSON(t, first, http.MethodPost, "/api/listens", `{"agent_id":"agent-1"}`)
	if created.Code != http.StatusOK {
		t.Fatalf("create=%d %s", created.Code, created.Body.String())
	}
	original := decodeListenAPI(t, created).Listen
	if original == nil || original.ID == "" || len(original.Users) != 1 || !original.Users[0].ShareAvailable {
		t.Fatalf("created=%#v", original)
	}
	if !state.found || len(state.listens) != 1 || len(state.secrets) == 0 {
		t.Fatalf("persist listens=%#v secrets=%d", state.listens, len(state.secrets))
	}
	host.mu.Lock()
	applyBefore := len(host.apply)
	host.mu.Unlock()

	restarted := startUITestController(t, uiTestSetup{host: host, node: host.node, state: state})
	listed := decodeListenAPI(t, uiJSON(t, restarted, http.MethodGet, "/api/listens?agent_id=agent-1", ""))
	if len(listed.Listens) != 1 || listed.Listens[0].ID != original.ID || listed.Listens[0].Port != original.Port || !listed.Listens[0].Bound || len(listed.Listens[0].Users) != 1 {
		t.Fatalf("restored list=%#v", listed.Listens)
	}
	user := listed.Listens[0].Users[0]
	if !user.ShareAvailable || user.URI == "" || user.QRContent != user.URI || user.URI != original.Users[0].URI {
		t.Fatalf("restored share=%#v want %q", user, original.Users[0].URI)
	}
	host.mu.Lock()
	defer host.mu.Unlock()
	if len(host.apply) != applyBefore {
		t.Fatalf("live restart reapplied %d times", len(host.apply)-applyBefore)
	}
}

func TestControlAPIReappliesPersistedListensAfterAgentUpgrade(t *testing.T) {
	host := &uiListenHost{online: true, node: NodeAddresses{DDNS: "ss.example.com"}}
	state := &uiMemoryListenState{}
	first := startUITestController(t, uiTestSetup{host: host, node: host.node, state: state})
	created := decodeListenAPI(t, uiJSON(t, first, http.MethodPost, "/api/listens", `{"agent_id":"agent-1"}`)).Listen
	if created == nil || !created.Bound {
		t.Fatalf("created=%#v", created)
	}

	host.mu.Lock()
	host.live = nil
	applyBefore := len(host.apply)
	host.mu.Unlock()

	restarted := startUITestController(t, uiTestSetup{host: host, node: host.node, state: state})
	listed := decodeListenAPI(t, uiJSON(t, restarted, http.MethodGet, "/api/listens?agent_id=agent-1", ""))
	if len(listed.Listens) != 1 || listed.Listens[0].ID != created.ID || !listed.Listens[0].Bound {
		t.Fatalf("reapplied list=%#v", listed.Listens)
	}
	host.mu.Lock()
	defer host.mu.Unlock()
	if len(host.apply) != applyBefore+1 {
		t.Fatalf("upgrade reconcile applies=%d want=%d", len(host.apply), applyBefore+1)
	}
}

func TestControlAPIRestoresShareFromPersistedCatalogNode(t *testing.T) {
	host := &uiListenHost{online: true, node: NodeAddresses{DDNS: "catalog.example.com"}}
	state := &uiMemoryListenState{}
	first := startUITestController(t, uiTestSetup{host: host, state: state})
	created := uiJSON(t, first, http.MethodPost, "/api/listens", `{"agent_id":"agent-1"}`)
	if created.Code != http.StatusOK {
		t.Fatalf("create=%d %s", created.Code, created.Body.String())
	}
	saved := uiJSON(t, first, http.MethodPost, "/api/share-host", `{"agent_id":"agent-1","host":"persist.example.com"}`)
	if saved.Code != http.StatusOK {
		t.Fatalf("share-host=%d %s", saved.Code, saved.Body.String())
	}
	original := decodeListenAPI(t, saved)
	if len(original.Listens) != 1 || !strings.Contains(original.Listens[0].Users[0].URI, "persist.example.com") {
		t.Fatalf("saved=%#v", original.Listens)
	}
	host.node = NodeAddresses{DDNS: "other.example.com"}
	restarted := startUITestController(t, uiTestSetup{host: host, state: state})
	listed := decodeListenAPI(t, uiJSON(t, restarted, http.MethodGet, "/api/listens?agent_id=agent-1", ""))
	if len(listed.Listens) != 1 || len(listed.Listens[0].Users) != 1 {
		t.Fatalf("restored list=%#v", listed.Listens)
	}
	user := listed.Listens[0].Users[0]
	if !user.ShareAvailable || !strings.Contains(user.URI, "persist.example.com") || strings.Contains(user.URI, "other.example.com") || user.QRContent != user.URI {
		t.Fatalf("restored override share=%#v", user)
	}
}

// TestUpstreamSIP002ImportCreatesEquivalentUpstream covers the dialog flow's
// server-visible half: ParseSIP002 yields the fields the paste box prefills,
// and posting them through the normal create endpoint yields that upstream.
// A URI that fails parsing never reaches the endpoint, so nothing is created.
func TestUpstreamSIP002ImportCreatesEquivalentUpstream(t *testing.T) {
	managed := newHostCapabilityRuntime(&managedRuntimeFake{})
	host := &uiListenHost{online: true, node: NodeAddresses{DDNS: "ss.example.com"}}
	state := &uiMemoryListenState{}
	controller, err := NewController(ControllerConfig{PackageDigest: "package", ArtifactDigest: "artifact", InstanceID: "instance-a", ManagedRuntime: managed, ListenRuntime: newHostCapabilityRuntime(host), ListenState: state})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Handshake(t.Context(), pluginsdk.RPCHandshakeRequest{ABI: pluginsdk.RPCABIV1, PluginID: PluginID, PluginVersion: PluginVersion, PackageDigest: "package", ArtifactDigest: "artifact", GrantedScopes: requiredGrants(), Generation: "generation-1", RequiredFeatures: supportedFeatures()}); err != nil {
		t.Fatal(err)
	}
	wire, _ := json.Marshal(Configuration{Generation: "generation-1"})
	if response := controller.Prepare(t.Context(), pluginsdk.LifecycleRequest{Generation: "generation-1", Config: wire}); response.Error != nil {
		t.Fatal(response.Error)
	}
	if response := controller.Activate(t.Context(), pluginsdk.LifecycleRequest{Generation: "generation-1"}); response.Error != nil {
		t.Fatal(response.Error)
	}

	uri := "ss://" + base64.StdEncoding.EncodeToString([]byte("aes-256-gcm:imported-secret@203.0.113.55:8488")) + "#relay"
	method, password, parsedHost, port, err := ParseSIP002(uri)
	if err != nil {
		t.Fatalf("ParseSIP002 err=%v", err)
	}
	body := fmt.Sprintf(`{"id":"imported","host":%q,"port":%d,"method":%q,"password":%q,"tcp":true,"udp":true}`, parsedHost, port, method, password)
	created := uiJSON(t, controller, http.MethodPost, "/api/upstreams", body)
	if created.Code != http.StatusOK {
		t.Fatalf("create=%d %s", created.Code, created.Body.String())
	}
	if bytes.Contains(created.Body.Bytes(), []byte("imported-secret")) {
		t.Fatalf("create response echoed the upstream password: %s", created.Body.String())
	}
	payload := decodeListenAPI(t, created)
	if payload.Routing == nil || len(payload.Routing.Upstreams) != 1 {
		t.Fatalf("routing=%#v", payload.Routing)
	}
	upstream := payload.Routing.Upstreams[0]
	if upstream.ID != "imported" || upstream.Host != "203.0.113.55" || upstream.Port != 8488 || upstream.Method != "aes-256-gcm" || !upstream.TCP || !upstream.UDP || !upstream.Enabled {
		t.Fatalf("upstream=%+v", upstream)
	}
	if _, _, _, _, err := ParseSIP002("ss://" + base64.StdEncoding.EncodeToString([]byte("aes-256-gcm:imported-secret@203.0.113.55"))); err == nil {
		t.Fatal("incomplete ss:// URI parsed; the dialog must refuse it before create")
	}
}

// TestUpstreamDialogSIP002ImportWiring asserts the create-upstream dialog
// keeps the paste field, the in-dialog hint, and the client-side parser that
// prefills without persisting anything.
func TestUpstreamDialogSIP002ImportWiring(t *testing.T) {
	page, err := os.ReadFile(filepath.Join("assets", "ui", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	script, err := os.ReadFile(filepath.Join("assets", "ui", "app.js"))
	if err != nil {
		t.Fatal(err)
	}
	markup := string(page)
	source := string(script)
	dialogStart := strings.Index(markup, `id="upstream-dialog"`)
	if dialogStart < 0 {
		t.Fatal("upstream dialog missing from index.html")
	}
	dialog := markup[dialogStart:]
	for _, want := range []string{`id="upstream-import"`, `id="upstream-import-hint"`, "ss://"} {
		if !strings.Contains(dialog, want) {
			t.Fatalf("upstream dialog missing %q", want)
		}
	}
	for _, want := range []string{
		"parseSIP002URI",
		"applySIP002Paste",
		"fillUpstreamFromSIP002",
		`params.has("plugin")`,
		"METHOD_LABELS",
		`upstreamImportInput.addEventListener("change"`,
		"markFieldError(upstreamImportInput",
	} {
		if !strings.Contains(source, want) {
			t.Fatalf("app.js missing %q", want)
		}
	}
	if !strings.Contains(source, "method: parsed.method") || !strings.Contains(source, "password: parsed.password") {
		t.Fatal("prefill must cover method/password alongside host/port")
	}
}

// upstreamTestFixture mirrors routingRefreshFixture: the control plane needs
// the managed runtime to mint opaque upstream references.
func upstreamTestFixture(t *testing.T, host *uiListenHost) *Controller {
	t.Helper()
	if host == nil {
		host = &uiListenHost{online: true, node: NodeAddresses{DDNS: "ss.example.com"}}
	}
	managed := newHostCapabilityRuntime(&managedRuntimeFake{})
	controller, err := NewController(ControllerConfig{PackageDigest: "package", ArtifactDigest: "artifact", InstanceID: "instance-a", ManagedRuntime: managed, ListenRuntime: newHostCapabilityRuntime(host), ListenState: &uiMemoryListenState{}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Handshake(t.Context(), pluginsdk.RPCHandshakeRequest{ABI: pluginsdk.RPCABIV1, PluginID: PluginID, PluginVersion: PluginVersion, PackageDigest: "package", ArtifactDigest: "artifact", GrantedScopes: requiredGrants(), Generation: "generation-a", RequiredFeatures: supportedFeatures()}); err != nil {
		t.Fatal(err)
	}
	wire, _ := json.Marshal(Configuration{Generation: "provider"})
	if response := controller.Prepare(t.Context(), pluginsdk.LifecycleRequest{Generation: "generation-a", Config: wire}); response.Error != nil {
		t.Fatal(response.Error)
	}
	if response := controller.Activate(t.Context(), pluginsdk.LifecycleRequest{Generation: "generation-a"}); response.Error != nil {
		t.Fatal(response.Error)
	}
	return controller
}

func TestControlAPIUpstreamTestRoutesProbeWithoutSecrets(t *testing.T) {
	host := &uiListenHost{online: true, node: NodeAddresses{DDNS: "ss.example.com"}}
	controller := upstreamTestFixture(t, host)
	created := uiJSON(t, controller, http.MethodPost, "/api/upstreams", `{"id":"edge","host":"203.0.113.10","port":8388,"method":"aes-256-gcm","password":"edge-secret-material","tcp":true,"udp":true}`)
	if created.Code != http.StatusOK {
		t.Fatalf("create=%d %s", created.Code, created.Body.String())
	}
	upstream := decodeListenAPI(t, created).Routing.Upstreams[0]
	if upstream.SecretRef == "" || strings.Contains(upstream.SecretRef, "edge-secret-material") {
		t.Fatalf("upstream=%+v", upstream)
	}
	host.mu.Lock()
	host.testResult = upstreamTestResult{Reachable: true, RTTMillis: 12}
	host.mu.Unlock()

	response := uiJSON(t, controller, http.MethodPost, "/api/upstreams/edge/test", `{"agent_id":"agent-1"}`)
	if response.Code != http.StatusOK {
		t.Fatalf("test=%d %s", response.Code, response.Body.String())
	}
	if bytes.Contains(response.Body.Bytes(), []byte("edge-secret-material")) {
		t.Fatalf("test response echoed secret material: %s", response.Body.String())
	}
	payload := decodeListenAPI(t, response)
	if payload.Test == nil || !payload.Test.Reachable || payload.Test.RTTMillis != 12 || payload.Test.AgentID != "agent-1" || payload.Test.UpstreamID != "edge" || payload.Test.Failure != "" {
		t.Fatalf("test=%+v", payload.Test)
	}
	host.mu.Lock()
	defer host.mu.Unlock()
	if len(host.tests) != 1 {
		t.Fatalf("probe calls=%d", len(host.tests))
	}
	sent, err := json.Marshal(host.tests[0])
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(sent, []byte("edge-secret-material")) || !bytes.Contains(sent, []byte(upstream.SecretRef)) {
		t.Fatalf("probe request=%s", sent)
	}
	if host.tests[0].Upstream.ID != "edge" || !host.tests[0].Upstream.Enabled {
		t.Fatalf("probe upstream=%+v", host.tests[0].Upstream)
	}
}

func TestControlAPIUpstreamTestClassifiesOfflineAndStaysReadOnly(t *testing.T) {
	host := &uiListenHost{online: true, node: NodeAddresses{DDNS: "ss.example.com"}}
	controller := upstreamTestFixture(t, host)
	created := uiJSON(t, controller, http.MethodPost, "/api/upstreams", `{"id":"edge","host":"203.0.113.10","port":8388,"method":"aes-256-gcm","password":"edge-secret-material","tcp":true,"udp":true}`)
	if created.Code != http.StatusOK {
		t.Fatalf("create=%d %s", created.Code, created.Body.String())
	}
	host.mu.Lock()
	host.testErr = ErrAgentOffline
	host.mu.Unlock()
	offline := uiJSON(t, controller, http.MethodPost, "/api/upstreams/edge/test", `{"agent_id":"agent-1"}`)
	if offline.Code != http.StatusOK {
		t.Fatalf("offline=%d %s", offline.Code, offline.Body.String())
	}
	payload := decodeListenAPI(t, offline)
	if payload.Test == nil || payload.Test.Reachable || payload.Test.Failure != "agent-offline" {
		t.Fatalf("offline test=%+v", payload.Test)
	}
	host.mu.Lock()
	host.testErr = errors.New("plugin.call transport lost")
	host.mu.Unlock()
	failed := uiJSON(t, controller, http.MethodPost, "/api/upstreams/edge/test", `{"agent_id":"agent-1"}`)
	payload = decodeListenAPI(t, failed)
	if payload.Test == nil || payload.Test.Failure != "probe-failed" {
		t.Fatalf("call failure test=%+v", payload.Test)
	}
	host.mu.Lock()
	host.testErr = nil
	host.testResult = upstreamTestResult{Reachable: true, RTTMillis: 4}
	host.mu.Unlock()
	// A disabled upstream stays testable and the probe does not re-enable it.
	if disabled := uiJSON(t, controller, http.MethodPost, "/api/upstreams/edge/disable", `{}`); disabled.Code != http.StatusOK {
		t.Fatalf("disable=%d %s", disabled.Code, disabled.Body.String())
	}
	retested := uiJSON(t, controller, http.MethodPost, "/api/upstreams/edge/test", `{"agent_id":"agent-1"}`)
	payload = decodeListenAPI(t, retested)
	if payload.Test == nil || !payload.Test.Reachable {
		t.Fatalf("disabled test=%+v", payload.Test)
	}
	get := decodeListenAPI(t, uiJSON(t, controller, http.MethodGet, "/api/routing", ""))
	if get.Routing == nil || len(get.Routing.Upstreams) != 1 || get.Routing.Upstreams[0].Enabled {
		t.Fatalf("test mutated routing=%+v", get.Routing)
	}
	host.mu.Lock()
	probes := len(host.tests)
	host.mu.Unlock()
	if probes != 3 {
		t.Fatalf("probe calls=%d", probes)
	}
	for _, rejected := range []*httptest.ResponseRecorder{
		uiJSON(t, controller, http.MethodGet, "/api/upstreams/edge/test", ""),
		uiJSON(t, controller, http.MethodPost, "/api/upstreams/ghost/test", `{"agent_id":"agent-1"}`),
		uiJSON(t, controller, http.MethodPost, "/api/upstreams/edge/test", `{}`),
		uiJSON(t, controller, http.MethodPost, "/api/upstreams/edge/test", `{"agent_id":`),
	} {
		if rejected.Code == http.StatusOK {
			t.Fatalf("rejected request returned 200: %s", rejected.Body.String())
		}
	}
	// The query-parameter fallback carries the same target node.
	query := uiJSON(t, controller, http.MethodPost, "/api/upstreams/edge/test?agent_id=agent-2", "")
	payload = decodeListenAPI(t, query)
	if payload.Test == nil || payload.Test.AgentID != "agent-2" {
		t.Fatalf("query fallback=%+v", payload.Test)
	}
}

// TestDetailPanelBatchUserOpsWiring asserts the account list keeps the
// multi-select controls and that batch operations loop the existing per-user
// endpoints with a per-account summary — there is no bulk aggregate backend
// route (R8/R10).
func TestDetailPanelBatchUserOpsWiring(t *testing.T) {
	page, err := os.ReadFile(filepath.Join("assets", "ui", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	script, err := os.ReadFile(filepath.Join("assets", "ui", "app.js"))
	if err != nil {
		t.Fatal(err)
	}
	markup := string(page)
	source := string(script)
	detailStart := strings.Index(markup, `id="listen-detail"`)
	if detailStart < 0 {
		t.Fatal("listen detail dialog missing from index.html")
	}
	detail := markup[detailStart:]
	for _, want := range []string{
		`id="detail-batch"`,
		`id="detail-select-all"`,
		`id="detail-batch-count"`,
		`id="detail-batch-enable"`,
		`id="detail-batch-disable"`,
		`id="detail-batch-delete"`,
		"全选",
	} {
		if !strings.Contains(detail, want) {
			t.Fatalf("detail dialog missing batch control %q", want)
		}
	}
	batch := jsConstFunction(source, "batchMutateUsers")
	if batch == "" {
		t.Fatal("batchMutateUsers is missing")
	}
	for _, want := range []string{
		"for (const user of targets)",
		"api/users/${encodeURIComponent(user.id)}/${action}",
		"sendPluginJSON",
		"selectedUserIDs",
		"askConfirm",
		"reportBatchResult",
	} {
		if !strings.Contains(batch, want) {
			t.Fatalf("batchMutateUsers missing %q", want)
		}
	}
	// Batch stays on the per-account primitives: no aggregate or bulk route.
	for _, banned := range []string{"api/users/batch", "api/batch", "api/users\",", `"api/users"`} {
		if strings.Contains(batch, banned) {
			t.Fatalf("batchMutateUsers calls an aggregate endpoint %q", banned)
		}
	}
	summary := jsConstFunction(source, "reportBatchResult")
	if summary == "" || !strings.Contains(summary, "个失败") {
		t.Fatal("reportBatchResult does not summarize per-account failures")
	}
	render := jsConstFunction(source, "renderUser")
	if !strings.Contains(render, "selectedUserIDs") || !strings.Contains(render, `type = "checkbox"`) {
		t.Fatal("renderUser does not render the per-account selection checkbox")
	}
	for _, want := range []string{"detailSelectAll", "syncBatchActions", "account-select", "已选"} {
		if !strings.Contains(source, want) {
			t.Fatalf("app.js missing %q", want)
		}
	}
}

// TestControlAPIBoundariesNoAggregateSubscriptionOrSecretEcho enforces the
// R9/R10 static guards: no public multi-account aggregate endpoint in the
// route table or backend offers, no subscription/share-aggregate UI surface,
// no SIP003 plugin= field in share URIs, and no secret material echoed in
// API responses.
func TestControlAPIBoundariesNoAggregateSubscriptionOrSecretEcho(t *testing.T) {
	host := &uiListenHost{online: true, node: NodeAddresses{DDNS: "ss.example.com"}}
	controller := upstreamTestFixture(t, host)

	created := uiJSON(t, controller, http.MethodPost, "/api/listens", `{"agent_id":"agent-1","method":"aes-256-gcm","password":"listen-secret-material"}`)
	if created.Code != http.StatusOK {
		t.Fatalf("create=%d %s", created.Code, created.Body.String())
	}
	if bytes.Contains(created.Body.Bytes(), []byte("listen-secret-material")) {
		t.Fatalf("create response echoed the account secret: %s", created.Body.String())
	}
	listen := decodeListenAPI(t, created).Listen
	if listen == nil || len(listen.Users) != 1 {
		t.Fatalf("listen=%#v", listen)
	}
	user := listen.Users[0]
	for _, banned := range []string{"plugin=", "plugin%3D", "ss2022://"} {
		if strings.Contains(user.URI, banned) || strings.Contains(user.QRContent, banned) {
			t.Fatalf("share URI carries a forbidden field %q: %q", banned, user.URI)
		}
	}
	upstream := uiJSON(t, controller, http.MethodPost, "/api/upstreams", `{"id":"edge","host":"203.0.113.10","port":8388,"method":"aes-256-gcm","password":"upstream-secret-material","tcp":true,"udp":true}`)
	if upstream.Code != http.StatusOK {
		t.Fatalf("upstream create=%d %s", upstream.Code, upstream.Body.String())
	}
	if bytes.Contains(upstream.Body.Bytes(), []byte("upstream-secret-material")) {
		t.Fatalf("upstream create response echoed the secret: %s", upstream.Body.String())
	}

	// Read surfaces never echo raw secret material.
	for _, path := range []string{
		"/api/listens?agent_id=agent-1",
		"/api/routing",
		"/api/routing/export",
		"/api/execution?agent_id=agent-1",
		"/api/defaults?agent_id=agent-1",
		"/api/users/" + user.ID,
	} {
		response := uiJSON(t, controller, http.MethodGet, path, "")
		for _, secret := range []string{"listen-secret-material", "upstream-secret-material"} {
			if bytes.Contains(response.Body.Bytes(), []byte(secret)) {
				t.Fatalf("%s echoed secret material: %s", path, response.Body.String())
			}
		}
	}

	// No public multi-account aggregate endpoint: collection-shaped and
	// subscription-shaped paths stay unserved by the control API.
	for _, path := range []string{
		"/api/users",
		"/api/users/",
		"/api/accounts",
		"/api/subscription",
		"/api/subscribe",
		"/api/share",
		"/api/export",
	} {
		response := uiJSON(t, controller, http.MethodGet, path, "")
		if response.Code != http.StatusNotFound {
			t.Fatalf("aggregate path %s served: %d %s", path, response.Code, response.Body.String())
		}
	}

	// Every control endpoint still requires the panel actor identity; nothing
	// account-shaped can be pulled without it.
	for _, path := range []string{
		"/api/listens?agent_id=agent-1",
		"/api/routing",
		"/api/routing/export",
		"/api/users/" + user.ID,
		"/api/users/" + user.ID + "/qr.png",
	} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		response := httptest.NewRecorder()
		controller.ServeHTTP(response, request)
		if response.Code != http.StatusForbidden {
			t.Fatalf("unauthenticated %s = %d %s", path, response.Code, response.Body.String())
		}
	}

	// The plugin offers no HTTP/L4 egress or backend provider surface.
	services := runtimeServices()
	if len(services.HTTPBackendProviderIDs) != 0 || len(services.HTTPBackendHandlers) != 0 || len(services.UnavailableHTTPBackendProviders) != 0 {
		t.Fatalf("runtime services offer a backend provider surface: %+v", services)
	}
	manifest, err := os.ReadFile("plugin.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, banned := range []string{"http.backend-provider", "http_backend_providers", "http.rule", "l4.accept"} {
		if strings.Contains(string(manifest), banned) {
			t.Fatalf("plugin.yaml declares forbidden surface %q", banned)
		}
	}

	// The panel exposes no subscription or aggregate-share toggle.
	page, err := os.ReadFile(filepath.Join("assets", "ui", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	script, err := os.ReadFile(filepath.Join("assets", "ui", "app.js"))
	if err != nil {
		t.Fatal(err)
	}
	for _, banned := range []string{"订阅", "subscription", "api/subscription"} {
		if strings.Contains(string(page), banned) || strings.Contains(string(script), banned) {
			t.Fatalf("panel exposes a subscription/share-aggregate surface %q", banned)
		}
	}
}

func TestControlAPIUserRenameUpdatesSSAndAnyTLSShareAndValidates(t *testing.T) {
	fake := &managedRuntimeFake{certificates: []pluginsdk.PublicCertificateProjection{{ID: 7, Domain: "cert.example", Enabled: true, MaterialAvailable: true}}}
	host := &uiListenHost{online: true, node: NodeAddresses{DDNS: "ss.example.com"}}
	state := &uiMemoryListenState{}
	controller := newAnyTLSUIController(t, newHostCapabilityRuntime(fake), host, state)

	createdSS := uiJSON(t, controller, http.MethodPost, "/api/listens", `{"agent_id":"agent-1","name":"旧名称"}`)
	if createdSS.Code != http.StatusOK {
		t.Fatalf("create ss=%d %s", createdSS.Code, createdSS.Body.String())
	}
	ssListen := decodeListenAPI(t, createdSS).Listen
	if ssListen == nil || len(ssListen.Users) != 1 {
		t.Fatalf("ss listen=%+v", ssListen)
	}
	appended := uiJSON(t, controller, http.MethodPost, "/api/listens/"+ssListen.ID+"/users", `{"agent_id":"agent-1","name":"同行账号"}`)
	if appended.Code != http.StatusOK {
		t.Fatalf("append ss=%d %s", appended.Code, appended.Body.String())
	}
	ssListen = decodeListenAPI(t, appended).Listen
	user1Before, _ := controller.directory().User(ssListen.Users[0].ID)
	user2Before, _ := controller.directory().User(ssListen.Users[1].ID)

	// Rename SS2022 user with surrounding spaces and Chinese text.
	renamed := uiJSON(t, controller, http.MethodPost, "/api/users/"+user1Before.ID+"/rename", `{"agent_id":"agent-1","name":"  我的电脑  "}`)
	if renamed.Code != http.StatusOK {
		t.Fatalf("rename ss=%d %s", renamed.Code, renamed.Body.String())
	}
	payload := decodeListenAPI(t, renamed)
	if !payload.Ready || payload.Listen == nil || payload.User == nil {
		t.Fatalf("rename payload=%+v", payload)
	}
	if payload.User.ID != user1Before.ID || payload.User.Name != "我的电脑" || !payload.User.Enabled || !payload.User.ShareAvailable {
		t.Fatalf("renamed user=%+v", payload.User)
	}
	if !strings.HasPrefix(payload.User.URI, "ss://") || !strings.HasSuffix(payload.User.URI, "#%E6%88%91%E7%9A%84%E7%94%B5%E8%84%91") || payload.User.QRContent != payload.User.URI {
		t.Fatalf("renamed ss share=%+v", payload.User)
	}
	pngBytes, err := base64.StdEncoding.DecodeString(payload.User.QRPNGBase64)
	if err != nil || len(pngBytes) == 0 {
		t.Fatalf("qr b64 err=%v", err)
	}
	if _, err := png.Decode(bytes.NewReader(pngBytes)); err != nil {
		t.Fatalf("qr png decode=%v", err)
	}
	if len(payload.Listen.Users) != 2 || payload.Listen.Users[0].Name != "我的电脑" || payload.Listen.Users[1].Name != "同行账号" {
		t.Fatalf("listen users after rename=%+v", payload.Listen.Users)
	}
	user1After, _ := controller.directory().User(user1Before.ID)
	user2After, _ := controller.directory().User(user2Before.ID)
	if user1After.ID != user1Before.ID || user1After.SecretRef != user1Before.SecretRef || user1After.SecretVersion != user1Before.SecretVersion || user1After.Enabled != user1Before.Enabled {
		t.Fatalf("rename mutated immutable user fields: before=%+v after=%+v", user1Before, user1After)
	}
	if user2After != user2Before {
		t.Fatalf("rename mutated peer user: before=%+v after=%+v", user2Before, user2After)
	}

	// Rename AnyTLS user and verify anytls:// URI and QR refresh.
	createdAny := uiJSON(t, controller, http.MethodPost, "/api/listens", `{"agent_id":"agent-1","protocol":"anytls","certificate_id":7,"name":"old-any","password":"anytls-password"}`)
	if createdAny.Code != http.StatusOK {
		t.Fatalf("create anytls=%d %s", createdAny.Code, createdAny.Body.String())
	}
	anyListen := decodeListenAPI(t, createdAny).Listen
	anyUserBefore, _ := controller.directory().User(anyListen.Users[0].ID)
	renamedAny := uiJSON(t, controller, http.MethodPost, "/api/users/"+anyUserBefore.ID+"/rename", `{"agent_id":"agent-1","name":"家庭平板"}`)
	if renamedAny.Code != http.StatusOK {
		t.Fatalf("rename anytls=%d %s", renamedAny.Code, renamedAny.Body.String())
	}
	anyPayload := decodeListenAPI(t, renamedAny)
	if anyPayload.User == nil || anyPayload.Listen == nil || anyPayload.User.Name != "家庭平板" || !strings.HasPrefix(anyPayload.User.URI, "anytls://") || !strings.Contains(anyPayload.User.URI, "sni=cert.example") || !strings.HasSuffix(anyPayload.User.URI, "#%E5%AE%B6%E5%BA%AD%E5%B9%B3%E6%9D%BF") || anyPayload.User.QRContent != anyPayload.User.URI || anyPayload.User.QRPNGBase64 == "" {
		t.Fatalf("renamed anytls=%+v", anyPayload)
	}
	anyUserAfter, _ := controller.directory().User(anyUserBefore.ID)
	if anyUserAfter.SecretRef != anyUserBefore.SecretRef || anyUserAfter.SecretVersion != anyUserBefore.SecretVersion || anyUserAfter.Enabled != anyUserBefore.Enabled {
		t.Fatalf("anytls rename mutated secret/enabled: before=%+v after=%+v", anyUserBefore, anyUserAfter)
	}

	// Validation error cases.
	for _, tc := range []struct {
		name    string
		body    string
		wantErr string
	}{
		{"empty", `{"agent_id":"agent-1","name":""}`, "请填写显示名称"},
		{"spaces", `{"agent_id":"agent-1","name":"   "}`, "请填写显示名称"},
		{"newline", `{"agent_id":"agent-1","name":"a\nb"}`, "名称过长或包含非法字符"},
		{"cr", `{"agent_id":"agent-1","name":"a\rb"}`, "名称过长或包含非法字符"},
		{"nul", `{"agent_id":"agent-1","name":"a\u0000b"}`, "名称过长或包含非法字符"},
		{"too-long", fmt.Sprintf(`{"agent_id":"agent-1","name":%q}`, strings.Repeat("a", maxUserNameBytes+1)), "名称过长或包含非法字符"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := uiJSON(t, controller, http.MethodPost, "/api/users/"+user1Before.ID+"/rename", tc.body)
			if resp.Code != http.StatusBadRequest {
				t.Fatalf("status=%d body=%s", resp.Code, resp.Body.String())
			}
			if got := decodeListenAPI(t, resp).Error; got != tc.wantErr {
				t.Fatalf("error=%q want=%q", got, tc.wantErr)
			}
		})
	}
	// Exact maxUserNameBytes length succeeds.
	maxName := strings.Repeat("b", maxUserNameBytes)
	if resp := uiJSON(t, controller, http.MethodPost, "/api/users/"+user1Before.ID+"/rename", fmt.Sprintf(`{"agent_id":"agent-1","name":%q}`, maxName)); resp.Code != http.StatusOK {
		t.Fatalf("max len rename=%d %s", resp.Code, resp.Body.String())
	}

	// Method, auth, unknown user, wrong agent, offline agent checks.
	if resp := uiJSON(t, controller, http.MethodGet, "/api/users/"+user1Before.ID+"/rename", ""); resp.Code != http.StatusMethodNotAllowed {
		t.Fatalf("get rename=%d", resp.Code)
	}
	unauthReq := httptest.NewRequest(http.MethodPost, "/api/users/"+user1Before.ID+"/rename", strings.NewReader(`{"agent_id":"agent-1","name":"x"}`))
	unauthRec := httptest.NewRecorder()
	controller.ServeHTTP(unauthRec, unauthReq)
	if unauthRec.Code != http.StatusForbidden {
		t.Fatalf("unauth rename=%d", unauthRec.Code)
	}
	if resp := uiJSON(t, controller, http.MethodPost, "/api/users/acct-missing/rename", `{"agent_id":"agent-1","name":"x"}`); resp.Code != http.StatusNotFound {
		t.Fatalf("missing user=%d", resp.Code)
	}
	if resp := uiJSON(t, controller, http.MethodPost, "/api/users/"+user1Before.ID+"/rename", `{"agent_id":"agent-2","name":"x"}`); resp.Code != http.StatusNotFound {
		t.Fatalf("wrong agent=%d", resp.Code)
	}
	host.mu.Lock()
	host.online = false
	host.mu.Unlock()
	if resp := uiJSON(t, controller, http.MethodPost, "/api/users/"+user1Before.ID+"/rename", `{"agent_id":"agent-1","name":"x"}`); resp.Code != http.StatusConflict {
		t.Fatalf("offline rename=%d %s", resp.Code, resp.Body.String())
	}

	// Persisted state keeps the renamed values.
	storedListens, found, _ := state.LoadListens(t.Context())
	if !found || len(storedListens) != 2 {
		t.Fatalf("persisted listens=%+v", storedListens)
	}
}

func TestControlAPIListenUpdateShadowsocksAndAnyTLSWithRollback(t *testing.T) {
	fake := &managedRuntimeFake{certificates: []pluginsdk.PublicCertificateProjection{
		{ID: 7, Domain: "cert.example", Enabled: true, MaterialAvailable: true},
		{ID: 8, Domain: "new.example", Enabled: true, MaterialAvailable: true},
		{ID: 9, Domain: "disabled.example", Enabled: false, MaterialAvailable: true},
	}}
	host := &uiListenHost{online: true, node: NodeAddresses{DDNS: "ss.example.com"}}
	state := &uiMemoryListenState{}
	controller := newAnyTLSUIController(t, newHostCapabilityRuntime(fake), host, state)

	// Create two Shadowsocks listens on agent-1.
	firstResp := uiJSON(t, controller, http.MethodPost, "/api/listens", `{"agent_id":"agent-1","port":8388,"name":"alice"}`)
	if firstResp.Code != http.StatusOK {
		t.Fatalf("create first=%d %s", firstResp.Code, firstResp.Body.String())
	}
	first := decodeListenAPI(t, firstResp).Listen
	if resp := uiJSON(t, controller, http.MethodPost, "/api/listens/"+first.ID+"/users", `{"agent_id":"agent-1","name":"bob"}`); resp.Code != http.StatusOK {
		t.Fatalf("append bob=%d %s", resp.Code, resp.Body.String())
	}
	secondResp := uiJSON(t, controller, http.MethodPost, "/api/listens", `{"agent_id":"agent-1","port":8389,"method":"aes-256-gcm","name":"carol"}`)
	if secondResp.Code != http.StatusOK {
		t.Fatalf("create second=%d %s", secondResp.Code, secondResp.Body.String())
	}
	beforeRule, _ := controller.directory().Listen(first.ID)

	// Update SS2022 listen port while preserving method, server PSK, and all users + secrets.
	updatedResp := uiJSON(t, controller, http.MethodPost, "/api/listens/"+first.ID+"/update", `{"agent_id":"agent-1","port":9388,"protocol":"shadowsocks","method":"2022-blake3-aes-128-gcm"}`)
	if updatedResp.Code != http.StatusOK {
		t.Fatalf("update ss=%d %s", updatedResp.Code, updatedResp.Body.String())
	}
	updated := decodeListenAPI(t, updatedResp).Listen
	if updated == nil || updated.Port != 9388 || updated.HostPort != "ss.example.com:9388" || len(updated.Users) != 2 {
		t.Fatalf("updated ss=%+v", updated)
	}
	for _, user := range updated.Users {
		if !user.ShareAvailable || !strings.Contains(user.URI, ":9388") {
			t.Fatalf("updated user share=%+v", user)
		}
	}
	afterRule, _ := controller.directory().Listen(first.ID)
	if afterRule.Port != 9388 || afterRule.Method != beforeRule.Method || afterRule.ServerSecretRef != beforeRule.ServerSecretRef || afterRule.ServerSecretVersion != beforeRule.ServerSecretVersion || len(afterRule.Users) != len(beforeRule.Users) {
		t.Fatalf("ss update changed immutable fields: before=%+v after=%+v", beforeRule, afterRule)
	}
	for i := range beforeRule.Users {
		if afterRule.Users[i] != beforeRule.Users[i] {
			t.Fatalf("user %d mutated: before=%+v after=%+v", i, beforeRule.Users[i], afterRule.Users[i])
		}
	}

	// Port conflict on same agent returns 409 without changing state.
	conflict := uiJSON(t, controller, http.MethodPost, "/api/listens/"+first.ID+"/update", `{"agent_id":"agent-1","port":8389}`)
	if conflict.Code != http.StatusConflict || !strings.Contains(conflict.Body.String(), duplicatePortText) {
		t.Fatalf("conflict=%d %s", conflict.Code, conflict.Body.String())
	}

	// Invalid ports and mismatched protocol/method rejected with 400.
	for _, body := range []string{
		`{"agent_id":"agent-1","port":0}`,
		`{"agent_id":"agent-1","port":65536}`,
		`{"agent_id":"agent-1","port":9388,"protocol":"anytls"}`,
		`{"agent_id":"agent-1","port":9388,"method":"aes-256-gcm"}`,
		`{"agent_id":"agent-1","port":9388,"certificate_id":7}`,
	} {
		if resp := uiJSON(t, controller, http.MethodPost, "/api/listens/"+first.ID+"/update", body); resp.Code != http.StatusBadRequest {
			t.Fatalf("invalid update %s=%d %s", body, resp.Code, resp.Body.String())
		}
	}

	// Rollback on Agent bind failure restores directory and persisted state.
	host.mu.Lock()
	host.applyErr = ErrListenBind
	host.mu.Unlock()
	bindFail := uiJSON(t, controller, http.MethodPost, "/api/listens/"+first.ID+"/update", `{"agent_id":"agent-1","port":9399}`)
	if bindFail.Code != http.StatusConflict || !strings.Contains(bindFail.Body.String(), bindFailedText) {
		t.Fatalf("bind fail=%d %s", bindFail.Code, bindFail.Body.String())
	}
	host.mu.Lock()
	host.applyErr = nil
	host.mu.Unlock()
	rolledBack, _ := controller.directory().Listen(first.ID)
	if rolledBack.Port != 9388 {
		t.Fatalf("directory not rolled back: port=%d", rolledBack.Port)
	}
	persisted, _, _ := state.LoadListens(t.Context())
	for _, item := range persisted {
		if item.ID == first.ID && item.Port != 9388 {
			t.Fatalf("persisted state not rolled back: port=%d", item.Port)
		}
	}

	// AnyTLS listen update: port, certificate_id, and padding_scheme.
	anyCreate := uiJSON(t, controller, http.MethodPost, "/api/listens", `{"agent_id":"agent-1","protocol":"anytls","port":8443,"certificate_id":7,"name":"any-alice","password":"any-password"}`)
	if anyCreate.Code != http.StatusOK {
		t.Fatalf("create anytls=%d %s", anyCreate.Code, anyCreate.Body.String())
	}
	anyListen := decodeListenAPI(t, anyCreate).Listen
	anyBefore, _ := controller.directory().Listen(anyListen.ID)

	customPadding := "stop=1\n0=30-30"
	anyUpdateBody := fmt.Sprintf(`{"agent_id":"agent-1","port":8444,"certificate_id":8,"padding_scheme":%q}`, customPadding)
	anyUpdated := uiJSON(t, controller, http.MethodPost, "/api/listens/"+anyListen.ID+"/update", anyUpdateBody)
	if anyUpdated.Code != http.StatusOK {
		t.Fatalf("update anytls=%d %s", anyUpdated.Code, anyUpdated.Body.String())
	}
	anyView := decodeListenAPI(t, anyUpdated).Listen
	if anyView == nil || anyView.Port != 8444 || anyView.CertificateID != 8 || anyView.CertificateDomain != "new.example" || anyView.PaddingScheme != customPadding {
		t.Fatalf("updated anytls=%+v", anyView)
	}
	if len(anyView.Users) != 1 || !strings.Contains(anyView.Users[0].URI, ":8444/?sni=new.example") {
		t.Fatalf("updated anytls share=%+v", anyView.Users)
	}
	anyAfter, _ := controller.directory().Listen(anyListen.ID)
	if anyAfter.Users[0] != anyBefore.Users[0] {
		t.Fatalf("anytls update mutated user: before=%+v after=%+v", anyBefore.Users[0], anyAfter.Users[0])
	}

	// Empty padding_scheme resets to defaultAnyTLSPaddingScheme.
	anyReset := uiJSON(t, controller, http.MethodPost, "/api/listens/"+anyListen.ID+"/update", `{"agent_id":"agent-1","port":8444,"padding_scheme":""}`)
	if anyReset.Code != http.StatusOK {
		t.Fatalf("reset padding=%d %s", anyReset.Code, anyReset.Body.String())
	}
	if got := decodeListenAPI(t, anyReset).Listen.PaddingScheme; got != defaultAnyTLSPaddingScheme {
		t.Fatalf("padding=%q want default", got)
	}

	// Invalid padding_scheme and unavailable certificate rejected with 400.
	if resp := uiJSON(t, controller, http.MethodPost, "/api/listens/"+anyListen.ID+"/update", `{"agent_id":"agent-1","port":8444,"padding_scheme":"bad"}`); resp.Code != http.StatusBadRequest {
		t.Fatalf("bad padding=%d %s", resp.Code, resp.Body.String())
	}
	if resp := uiJSON(t, controller, http.MethodPost, "/api/listens/"+anyListen.ID+"/update", `{"agent_id":"agent-1","port":8444,"certificate_id":9}`); resp.Code != http.StatusBadRequest {
		t.Fatalf("disabled cert=%d %s", resp.Code, resp.Body.String())
	}

	// Auth, method, unknown listen, wrong agent, offline checks.
	if resp := uiJSON(t, controller, http.MethodGet, "/api/listens/"+first.ID+"/update", ""); resp.Code != http.StatusMethodNotAllowed {
		t.Fatalf("get update=%d", resp.Code)
	}
	unauthReq := httptest.NewRequest(http.MethodPost, "/api/listens/"+first.ID+"/update", strings.NewReader(`{"agent_id":"agent-1","port":9388}`))
	unauthRec := httptest.NewRecorder()
	controller.ServeHTTP(unauthRec, unauthReq)
	if unauthRec.Code != http.StatusForbidden {
		t.Fatalf("unauth update=%d", unauthRec.Code)
	}
	if resp := uiJSON(t, controller, http.MethodPost, "/api/listens/listen-missing/update", `{"agent_id":"agent-1","port":9388}`); resp.Code != http.StatusNotFound {
		t.Fatalf("missing listen=%d", resp.Code)
	}
	if resp := uiJSON(t, controller, http.MethodPost, "/api/listens/"+first.ID+"/update", `{"agent_id":"agent-2","port":9388}`); resp.Code != http.StatusNotFound {
		t.Fatalf("wrong agent=%d", resp.Code)
	}
	host.mu.Lock()
	host.online = false
	host.mu.Unlock()
	if resp := uiJSON(t, controller, http.MethodPost, "/api/listens/"+first.ID+"/update", `{"agent_id":"agent-1","port":9388}`); resp.Code != http.StatusConflict {
		t.Fatalf("offline update=%d", resp.Code)
	}
}

func TestControlAPIUpstreamDraftTestPreSaveAndReuse(t *testing.T) {
	fake := &managedRuntimeFake{}
	host := &uiListenHost{online: true, node: NodeAddresses{DDNS: "ss.example.com"}}
	state := &uiMemoryListenState{}
	controller := newAnyTLSUIController(t, newHostCapabilityRuntime(fake), host, state)

	// 1) Pre-save Shadowsocks draft probe with inline password: never persists routing or secrets.
	host.mu.Lock()
	host.testResult = upstreamTestResult{Reachable: true, RTTMillis: 15}
	host.mu.Unlock()
	draftResp := uiJSON(t, controller, http.MethodPost, "/api/upstreams/test", `{"agent_id":"agent-1","protocol":"shadowsocks","host":"203.0.113.10","port":8388,"method":"aes-256-gcm","password":"draft-secret-value","tcp":true,"udp":true}`)
	if draftResp.Code != http.StatusOK {
		t.Fatalf("draft ss test=%d %s", draftResp.Code, draftResp.Body.String())
	}
	if bytes.Contains(draftResp.Body.Bytes(), []byte("draft-secret-value")) {
		t.Fatalf("draft test echoed password: %s", draftResp.Body.String())
	}
	payload := decodeListenAPI(t, draftResp)
	if !payload.Ready || payload.Test == nil || !payload.Test.Reachable || payload.Test.RTTMillis != 15 || payload.Test.AgentID != "agent-1" || payload.Test.Failure != "" {
		t.Fatalf("draft ss payload=%+v", payload)
	}
	if fake.createCalls != 0 || state.routingFound || len(controller.directory().Routing.Upstreams) != 0 {
		t.Fatalf("draft probe persisted state: creates=%d routingFound=%v upstreams=%d", fake.createCalls, state.routingFound, len(controller.directory().Routing.Upstreams))
	}
	host.mu.Lock()
	if len(host.tests) != 1 || host.tests[0].Password != "draft-secret-value" || host.tests[0].Upstream.Host != "203.0.113.10" || host.tests[0].Upstream.Port != 8388 {
		host.mu.Unlock()
		t.Fatalf("recorded draft probe=%+v", host.tests)
	}
	host.mu.Unlock()

	// 2) Pre-save AnyTLS draft probe with domain host auto-filling SNI and default padding.
	anyDraftResp := uiJSON(t, controller, http.MethodPost, "/api/upstreams/test", `{"agent_id":"agent-1","protocol":"anytls","host":"edge.example.com","port":443,"password":"anytls-draft-secret","tcp":true,"udp":false}`)
	if anyDraftResp.Code != http.StatusOK {
		t.Fatalf("draft anytls test=%d %s", anyDraftResp.Code, anyDraftResp.Body.String())
	}
	if bytes.Contains(anyDraftResp.Body.Bytes(), []byte("anytls-draft-secret")) {
		t.Fatalf("draft anytls echoed password: %s", anyDraftResp.Body.String())
	}
	host.mu.Lock()
	if len(host.tests) != 2 || host.tests[1].Upstream.Protocol != ProtocolAnyTLS || host.tests[1].Upstream.SNI != "edge.example.com" || host.tests[1].Password != "anytls-draft-secret" {
		host.mu.Unlock()
		t.Fatalf("recorded anytls draft probe=%+v", host.tests)
	}
	host.mu.Unlock()

	// 3) Existing upstream edit with blank password reuses stored secret reference without sending plaintext or mutating saved upstream.
	created := uiJSON(t, controller, http.MethodPost, "/api/upstreams", `{"id":"edge","host":"203.0.113.10","port":8388,"method":"aes-256-gcm","password":"saved-edge-secret","tcp":true,"udp":true}`)
	if created.Code != http.StatusOK {
		t.Fatalf("create upstream=%d %s", created.Code, created.Body.String())
	}
	saved := decodeListenAPI(t, created).Routing.Upstreams[0]
	createsBefore := fake.createCalls

	reuseResp := uiJSON(t, controller, http.MethodPost, "/api/upstreams/test", `{"agent_id":"agent-1","id":"edge","host":"198.51.100.22","port":9443,"method":"aes-256-gcm","password":"","tcp":true,"udp":false}`)
	if reuseResp.Code != http.StatusOK {
		t.Fatalf("reuse test=%d %s", reuseResp.Code, reuseResp.Body.String())
	}
	if fake.createCalls != createsBefore {
		t.Fatalf("reuse probe created secret: %d -> %d", createsBefore, fake.createCalls)
	}
	if got := controller.directory().Routing.Upstreams[0]; got.Host != "203.0.113.10" || got.Port != 8388 {
		t.Fatalf("reuse probe mutated saved upstream=%+v", got)
	}
	host.mu.Lock()
	last := host.tests[len(host.tests)-1]
	host.mu.Unlock()
	if last.Password != "" || last.Upstream.SecretRef != saved.SecretRef || last.Upstream.SecretVersion != saved.SecretVersion || last.Upstream.Host != "198.51.100.22" || last.Upstream.Port != 9443 {
		t.Fatalf("reuse probe request=%+v", last)
	}

	// Incompatible method change when reusing existing legacy secret is rejected with 400.
	incompat := uiJSON(t, controller, http.MethodPost, "/api/upstreams/test", `{"agent_id":"agent-1","id":"edge","host":"198.51.100.22","port":9443,"method":"2022-blake3-aes-128-gcm","password":"","tcp":true,"udp":false}`)
	if incompat.Code != http.StatusBadRequest {
		t.Fatalf("incompatible reuse=%d %s", incompat.Code, incompat.Body.String())
	}

	// 4) Offline node degrades cleanly to test.failure="agent-offline".
	host.mu.Lock()
	host.testErr = ErrAgentOffline
	host.mu.Unlock()
	offline := uiJSON(t, controller, http.MethodPost, "/api/upstreams/test", `{"agent_id":"agent-1","id":"edge","host":"203.0.113.10","port":8388,"method":"aes-256-gcm","tcp":true,"udp":true}`)
	if offline.Code != http.StatusOK {
		t.Fatalf("offline draft test=%d %s", offline.Code, offline.Body.String())
	}
	if p := decodeListenAPI(t, offline); p.Test == nil || p.Test.Reachable || p.Test.Failure != "agent-offline" {
		t.Fatalf("offline draft payload=%+v", p)
	}
	host.mu.Lock()
	host.testErr = nil
	host.mu.Unlock()

	// 5) Input validation errors.
	for name, body := range map[string]string{
		"missing-agent":      `{"host":"203.0.113.10","port":8388,"method":"aes-256-gcm","password":"p","tcp":true,"udp":true}`,
		"bad-host":           `{"agent_id":"agent-1","host":"","port":8388,"method":"aes-256-gcm","password":"p","tcp":true,"udp":true}`,
		"bad-port-zero":      `{"agent_id":"agent-1","host":"203.0.113.10","port":0,"method":"aes-256-gcm","password":"p","tcp":true,"udp":true}`,
		"bad-port-high":      `{"agent_id":"agent-1","host":"203.0.113.10","port":70000,"method":"aes-256-gcm","password":"p","tcp":true,"udp":true}`,
		"tcp-disabled":       `{"agent_id":"agent-1","host":"203.0.113.10","port":8388,"method":"aes-256-gcm","password":"p","tcp":false,"udp":true}`,
		"bad-method":         `{"agent_id":"agent-1","host":"203.0.113.10","port":8388,"method":"rc4-md5","password":"p","tcp":true,"udp":true}`,
		"bad-ss2022-key":     `{"agent_id":"agent-1","host":"203.0.113.10","port":8388,"method":"2022-blake3-aes-128-gcm","password":"short","tcp":true,"udp":true}`,
		"anytls-ip-no-sni":   `{"agent_id":"agent-1","protocol":"anytls","host":"203.0.113.10","port":443,"password":"p","tcp":true,"udp":false}`,
		"blank-pass-no-id":   `{"agent_id":"agent-1","host":"203.0.113.10","port":8388,"method":"aes-256-gcm","password":"","tcp":true,"udp":true}`,
		"blank-pass-unknown": `{"agent_id":"agent-1","id":"ghost","host":"203.0.113.10","port":8388,"method":"aes-256-gcm","password":"","tcp":true,"udp":true}`,
		"unknown-field":      `{"agent_id":"agent-1","host":"203.0.113.10","port":8388,"method":"aes-256-gcm","password":"p","tcp":true,"extra":1}`,
	} {
		t.Run(name, func(t *testing.T) {
			resp := uiJSON(t, controller, http.MethodPost, "/api/upstreams/test", body)
			if resp.Code != http.StatusBadRequest {
				t.Fatalf("%s=%d %s", name, resp.Code, resp.Body.String())
			}
		})
	}
	if resp := uiJSON(t, controller, http.MethodGet, "/api/upstreams/test", ""); resp.Code != http.StatusMethodNotAllowed {
		t.Fatalf("get draft test=%d", resp.Code)
	}
	unauthReq := httptest.NewRequest(http.MethodPost, "/api/upstreams/test", strings.NewReader(`{"agent_id":"agent-1"}`))
	unauthRec := httptest.NewRecorder()
	controller.ServeHTTP(unauthRec, unauthReq)
	if unauthRec.Code != http.StatusForbidden {
		t.Fatalf("unauth draft test=%d", unauthRec.Code)
	}
}
