package shadowsocksserver

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

const (
	duplicatePortText = "该节点已使用此端口"
	agentRequiredText = "请先选择一台在线节点"
	offlineText       = "该节点离线，不能新增或改动监听"
	executionText     = "该节点暂时无法执行监听"
	bindFailedText    = "节点绑定失败，请改端口后重试"
	shareHostText     = "请填写可连接的域名或公网 IP"
)

type executionView struct {
	AgentID         string `json:"agent_id"`
	Online          bool   `json:"online"`
	Ready           bool   `json:"ready"`
	ShareHost       string `json:"share_host,omitempty"`
	ShareHostSource string `json:"share_host_source,omitempty"`
	ShareHostAuto   string `json:"share_host_auto,omitempty"`
}

type listenUserView struct {
	ID             string `json:"id"`
	Name           string `json:"name,omitempty"`
	Family         string `json:"family"`
	Method         string `json:"method"`
	Enabled        bool   `json:"enabled"`
	ShareAvailable bool   `json:"share_available"`
	URI            string `json:"uri,omitempty"`
	QRContent      string `json:"qr_content,omitempty"`
	QRPNGBase64    string `json:"qr_png_base64,omitempty"`
	HostPort       string `json:"host_port,omitempty"`
	Reason         string `json:"reason,omitempty"`
}

type listenAPIView struct {
	ID                 string           `json:"id"`
	AgentID            string           `json:"agent_id"`
	Port               int              `json:"port"`
	Protocol           string           `json:"protocol,omitempty"`
	Method             string           `json:"method"`
	Family             string           `json:"family"`
	CertificateID      int              `json:"certificate_id,omitempty"`
	CertificateDomain  string           `json:"certificate_domain,omitempty"`
	PaddingScheme      string           `json:"padding_scheme,omitempty"`
	Bound              bool             `json:"bound"`
	CertificatePending bool             `json:"certificate_pending,omitempty"`
	HostPort           string           `json:"host_port,omitempty"`
	Users              []listenUserView `json:"users"`
}

type publicCertificateView struct {
	ID                int    `json:"id"`
	Domain            string `json:"domain"`
	Enabled           bool   `json:"enabled"`
	MaterialAvailable bool   `json:"material_available"`
}

type listenDefaultsView struct {
	Method    string `json:"method"`
	Name      string `json:"name"`
	Port      int    `json:"port"`
	Password  string `json:"password"`
	ServerPSK string `json:"server_psk,omitempty"`
}

type listenWriteRequest struct {
	AgentID       string `json:"agent_id"`
	ListenID      string `json:"listen_id,omitempty"`
	Name          string `json:"name,omitempty"`
	Protocol      string `json:"protocol,omitempty"`
	Method        string `json:"method,omitempty"`
	Port          int    `json:"port,omitempty"`
	Password      string `json:"password,omitempty"`
	ServerPSK     string `json:"server_psk,omitempty"`
	CertificateID int    `json:"certificate_id,omitempty"`
	PaddingScheme string `json:"padding_scheme,omitempty"`
	DDNS          string `json:"ddns_domain,omitempty"`
	IPv4          string `json:"ipv4,omitempty"`
	IPv6          string `json:"ipv6,omitempty"`
	Host          string `json:"host,omitempty"`
}

type listenAPIResponse struct {
	Ready          bool                    `json:"ready"`
	Listens        []listenAPIView         `json:"listens,omitempty"`
	Listen         *listenAPIView          `json:"listen,omitempty"`
	User           *listenUserView         `json:"user,omitempty"`
	Defaults       *listenDefaultsView     `json:"defaults,omitempty"`
	Execution      *executionView          `json:"execution,omitempty"`
	Routing        *RoutingConfiguration   `json:"routing,omitempty"`
	RoutingApplied *bool                   `json:"routing_applied,omitempty"`
	RoutingError   string                  `json:"routing_error,omitempty"`
	RouteStatus    []RouteStatus           `json:"route_status,omitempty"`
	RouteSources   []RouteSourceStatus     `json:"route_sources,omitempty"`
	RemoteSources  []remoteSourceView      `json:"remote_sources,omitempty"`
	Refresh        *datasetRefreshReport   `json:"refresh,omitempty"`
	Test           *upstreamTestResult     `json:"test,omitempty"`
	Certificates   []publicCertificateView `json:"certificates,omitempty"`
	Error          string                  `json:"error,omitempty"`
	Access         struct {
		CanRead  bool `json:"can_read"`
		CanWrite bool `json:"can_write"`
	} `json:"access,omitempty"`
}

func (c *Controller) serveControlAPI(writer http.ResponseWriter, request *http.Request) bool {
	path := request.URL.Path
	if path == "/api/execution" {
		c.serveExecution(writer, request)
		return true
	}
	if path == "/api/share-host" {
		c.serveShareHost(writer, request)
		return true
	}
	if path == "/api/defaults" {
		c.serveDefaults(writer, request)
		return true
	}
	if path == "/api/public-certificates" {
		c.servePublicCertificates(writer, request)
		return true
	}
	if path == "/api/listens" {
		c.serveListenCollection(writer, request)
		return true
	}
	if path == "/api/routing" {
		c.serveRouting(writer, request)
		return true
	}
	if path == "/api/routing/refresh" {
		c.serveRoutingRefresh(writer, request)
		return true
	}
	if path == "/api/routing/export" {
		c.serveRoutingExport(writer, request)
		return true
	}
	if path == "/api/routing/import" {
		c.serveRoutingImport(writer, request)
		return true
	}
	if path == "/api/dataset-sources" {
		c.serveDatasetSources(writer, request)
		return true
	}
	if rest, found := strings.CutPrefix(path, "/api/dataset-sources/"); found {
		id, action, cut := strings.Cut(rest, "/")
		decoded, decodeErr := url.PathUnescape(id)
		if cut && action == "delete" && decodeErr == nil && decoded != "" {
			c.serveDatasetSourceDelete(writer, request, decoded)
			return true
		}
	}
	if path == "/api/upstreams" {
		c.serveUpstreamCollection(writer, request)
		return true
	}
	if path == "/api/upstreams/test" {
		c.serveUpstreamDraftTest(writer, request)
		return true
	}
	if rest, found := strings.CutPrefix(path, "/api/upstreams/"); found {
		id, action, cut := strings.Cut(rest, "/")
		if cut && (action == "enable" || action == "disable" || action == "delete" || action == "update" || action == "test") {
			c.serveUpstreamItem(writer, request, id, action)
			return true
		}
	}
	if listenID, action, ok := parseListenAPI(path); ok {
		c.serveListenItem(writer, request, listenID, action)
		return true
	}
	if userID, action, ok := parseUserAPI(path); ok {
		c.serveUserItem(writer, request, userID, action)
		return true
	}
	return false
}

func parseListenAPI(path string) (listenID, action string, ok bool) {
	rest, found := strings.CutPrefix(path, "/api/listens/")
	if !found || rest == "" {
		return "", "", false
	}
	listenID, action, cut := strings.Cut(rest, "/")
	decoded, err := url.PathUnescape(listenID)
	if err != nil || decoded == "" {
		return "", "", false
	}
	if !cut {
		return decoded, "get", true
	}
	if action == "users" || action == "delete" || action == "rotate-server" || action == "update" {
		return decoded, action, true
	}
	return "", "", false
}

func parseUserAPI(path string) (userID, action string, ok bool) {
	rest, found := strings.CutPrefix(path, "/api/users/")
	if !found || rest == "" {
		return "", "", false
	}
	userID, action, cut := strings.Cut(rest, "/")
	decoded, err := url.PathUnescape(userID)
	if err != nil || decoded == "" {
		return "", "", false
	}
	if !cut {
		return decoded, "get", true
	}
	switch action {
	case "enable", "disable", "delete", "rotate", "rename", "qr.png":
		return decoded, action, true
	default:
		return "", "", false
	}
}

func (c *Controller) uiReady() bool {
	if c == nil {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.epoch != nil && c.epoch.live.Load()
}

func (c *Controller) uiIdentity(request *http.Request) (string, error) {
	actor, ok := pluginsdk.PluginUIActor(request)
	if !ok {
		return "", ErrDenied
	}
	return actor, nil
}

func (c *Controller) serveExecution(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		writer.Header().Set("Allow", "GET, HEAD")
		writeListenJSON(writer, http.StatusMethodNotAllowed, listenAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := c.uiIdentity(request); err != nil {
		writeListenJSON(writer, http.StatusForbidden, listenAPIResponse{Error: "无权访问"})
		return
	}
	agentID := strings.TrimSpace(request.URL.Query().Get("agent_id"))
	if !validAgentID(agentID) {
		writeListenJSON(writer, http.StatusBadRequest, listenAPIResponse{Error: agentRequiredText})
		return
	}
	view := executionView{AgentID: agentID}
	report, err := c.ReportListen(request.Context(), agentID)
	if err == nil {
		view.Online = report.Online
		view.Ready = report.Online
	}
	writeListenJSON(writer, http.StatusOK, listenAPIResponse{Ready: true, Execution: c.executionShare(request.Context(), view), Access: readWriteAccess()})
}

func (c *Controller) serveShareHost(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", "POST")
		writeListenJSON(writer, http.StatusMethodNotAllowed, listenAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := c.uiIdentity(request); err != nil {
		writeListenJSON(writer, http.StatusForbidden, listenAPIResponse{Error: "无权访问"})
		return
	}
	body, err := decodeListenWrite(request)
	if err != nil {
		writeListenJSON(writer, http.StatusBadRequest, listenAPIResponse{Error: publicListenError(ErrInvalid)})
		return
	}
	if !validAgentID(body.AgentID) {
		writeListenJSON(writer, http.StatusBadRequest, listenAPIResponse{Error: agentRequiredText})
		return
	}
	if err := c.requireMutableAgent(request.Context(), body.AgentID); err != nil {
		writeListenJSON(writer, listenStatus(err), listenAPIResponse{Error: publicListenError(err)})
		return
	}
	host := strings.TrimSpace(body.Host)
	if host == "" {
		c.clearAgentNode(request.Context(), body.AgentID)
	} else {
		node, err := NodeFromShareHost(host)
		if err != nil {
			writeListenJSON(writer, http.StatusBadRequest, listenAPIResponse{Error: shareHostText})
			return
		}
		c.rememberAgentNode(request.Context(), body.AgentID, node)
	}
	views, err := c.projectListens(request.Context(), body.AgentID)
	if err != nil {
		writeListenJSON(writer, listenStatus(err), listenAPIResponse{Error: publicListenError(err)})
		return
	}
	writeListenJSON(writer, http.StatusOK, listenAPIResponse{
		Ready:     true,
		Listens:   views,
		Execution: c.executionShare(request.Context(), executionView{AgentID: body.AgentID, Online: true, Ready: true}),
		Access:    readWriteAccess(),
	})
}

func (c *Controller) serveDefaults(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		writer.Header().Set("Allow", "GET, HEAD")
		writeListenJSON(writer, http.StatusMethodNotAllowed, listenAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := c.uiIdentity(request); err != nil {
		writeListenJSON(writer, http.StatusForbidden, listenAPIResponse{Error: "无权访问"})
		return
	}
	agentID := strings.TrimSpace(request.URL.Query().Get("agent_id"))
	if !validAgentID(agentID) {
		writeListenJSON(writer, http.StatusBadRequest, listenAPIResponse{Error: agentRequiredText})
		return
	}
	defaults, err := c.listenDefaults(agentID, DefaultSS2022Method)
	if err != nil {
		writeListenJSON(writer, listenStatus(err), listenAPIResponse{Error: publicListenError(err)})
		return
	}
	writeListenJSON(writer, http.StatusOK, listenAPIResponse{Ready: true, Defaults: &defaults, Access: readWriteAccess()})
}

type listenerGrantContextKey struct{}

type listenerGrant struct {
	token  string
	id     string
	domain string
}

// The host binds a short-lived grant to the authorized mutation. Only state.put
// receives the token, including when the previous directory must be restored.
func listenerMutationContext(request *http.Request, deleteID string) (context.Context, error) {
	ctx := request.Context()
	g := listenerGrant{
		token:  request.Header.Get("X-NRE-Listener-Grant"),
		id:     request.Header.Get("X-NRE-Listener-ID"),
		domain: request.Header.Get("X-NRE-Listener-Certificate-Domain"),
	}
	if g == (listenerGrant{}) {
		return ctx, nil
	}
	if g.token == "" || len(g.token) > 64 || !refPattern.MatchString(g.id) ||
		(deleteID != "" && deleteID != g.id) || (deleteID == "" && !validCertificateDomain(g.domain)) {
		return ctx, ErrDenied
	}
	return context.WithValue(ctx, listenerGrantContextKey{}, g), nil
}

func (c *Controller) serveListenCollection(writer http.ResponseWriter, request *http.Request) {
	if _, err := c.uiIdentity(request); err != nil {
		writeListenJSON(writer, http.StatusForbidden, listenAPIResponse{Error: "无权访问"})
		return
	}
	switch request.Method {
	case http.MethodGet, http.MethodHead:
		agentID := strings.TrimSpace(request.URL.Query().Get("agent_id"))
		if !validAgentID(agentID) {
			writeListenJSON(writer, http.StatusBadRequest, listenAPIResponse{Error: agentRequiredText})
			return
		}
		views, err := c.projectListens(request.Context(), agentID)
		if err != nil {
			writeListenJSON(writer, listenStatus(err), listenAPIResponse{Error: publicListenError(err)})
			return
		}
		writeListenJSON(writer, http.StatusOK, listenAPIResponse{Ready: true, Listens: views, Access: readWriteAccess()})
	case http.MethodPost:
		body, err := decodeListenWrite(request)
		if err != nil {
			writeListenJSON(writer, http.StatusBadRequest, listenAPIResponse{Error: publicListenError(ErrInvalid)})
			return
		}
		ctx, err := listenerMutationContext(request, "")
		if err != nil {
			writeListenJSON(writer, listenStatus(err), listenAPIResponse{Error: publicListenError(err)})
			return
		}
		view, err := c.createListen(ctx, body)
		if err != nil {
			writeListenJSON(writer, listenStatus(err), listenAPIResponse{Error: publicListenError(err)})
			return
		}
		writeListenJSON(writer, http.StatusOK, listenAPIResponse{Ready: true, Listen: &view, Access: readWriteAccess()})
	default:
		writer.Header().Set("Allow", "GET, HEAD, POST")
		writeListenJSON(writer, http.StatusMethodNotAllowed, listenAPIResponse{Error: "method not allowed"})
	}
}

func (c *Controller) serveListenItem(writer http.ResponseWriter, request *http.Request, listenID, action string) {
	if _, err := c.uiIdentity(request); err != nil {
		writeListenJSON(writer, http.StatusForbidden, listenAPIResponse{Error: "无权访问"})
		return
	}
	switch action {
	case "get":
		if request.Method != http.MethodGet && request.Method != http.MethodHead {
			writer.Header().Set("Allow", "GET, HEAD")
			writeListenJSON(writer, http.StatusMethodNotAllowed, listenAPIResponse{Error: "method not allowed"})
			return
		}
		view, err := c.projectListen(request.Context(), listenID)
		if err != nil {
			writeListenJSON(writer, listenStatus(err), listenAPIResponse{Error: publicListenError(err)})
			return
		}
		writeListenJSON(writer, http.StatusOK, listenAPIResponse{Ready: true, Listen: &view, Access: readWriteAccess()})
	case "users":
		if request.Method != http.MethodPost {
			writer.Header().Set("Allow", "POST")
			writeListenJSON(writer, http.StatusMethodNotAllowed, listenAPIResponse{Error: "method not allowed"})
			return
		}
		body, err := decodeListenWrite(request)
		if err != nil {
			writeListenJSON(writer, http.StatusBadRequest, listenAPIResponse{Error: publicListenError(ErrInvalid)})
			return
		}
		view, err := c.appendListenUser(request.Context(), listenID, body)
		if err != nil {
			writeListenJSON(writer, listenStatus(err), listenAPIResponse{Error: publicListenError(err)})
			return
		}
		writeListenJSON(writer, http.StatusOK, listenAPIResponse{Ready: true, Listen: &view, Access: readWriteAccess()})
	case "delete":
		if request.Method != http.MethodPost {
			writer.Header().Set("Allow", "POST")
			writeListenJSON(writer, http.StatusMethodNotAllowed, listenAPIResponse{Error: "method not allowed"})
			return
		}
		body, _ := decodeListenWrite(request)
		c.rememberRequestNode(request.Context(), body.AgentID, requestNode(body))
		ctx, err := listenerMutationContext(request, listenID)
		if err != nil {
			writeListenJSON(writer, listenStatus(err), listenAPIResponse{Error: publicListenError(err)})
			return
		}
		if err := c.deleteListen(ctx, listenID, body.AgentID); err != nil {
			writeListenJSON(writer, listenStatus(err), listenAPIResponse{Error: publicListenError(err)})
			return
		}
		writeListenJSON(writer, http.StatusOK, listenAPIResponse{Ready: true, Access: readWriteAccess()})
	case "update":
		if request.Method != http.MethodPost {
			writer.Header().Set("Allow", "POST")
			writeListenJSON(writer, http.StatusMethodNotAllowed, listenAPIResponse{Error: "method not allowed"})
			return
		}
		body, err := decodeListenWrite(request)
		if err != nil {
			writeListenJSON(writer, http.StatusBadRequest, listenAPIResponse{Error: publicListenError(ErrInvalid)})
			return
		}
		ctx, err := listenerMutationContext(request, "")
		if err != nil {
			writeListenJSON(writer, listenStatus(err), listenAPIResponse{Error: publicListenError(err)})
			return
		}
		view, err := c.updateListen(ctx, listenID, body)
		if err != nil {
			writeListenJSON(writer, listenStatus(err), listenAPIResponse{Error: publicListenError(err)})
			return
		}
		writeListenJSON(writer, http.StatusOK, listenAPIResponse{Ready: true, Listen: &view, Access: readWriteAccess()})
	case "rotate-server":
		if request.Method != http.MethodPost {
			writer.Header().Set("Allow", "POST")
			writeListenJSON(writer, http.StatusMethodNotAllowed, listenAPIResponse{Error: "method not allowed"})
			return
		}
		body, _ := decodeListenWrite(request)
		view, err := c.rotateServerSecret(request.Context(), listenID, body.AgentID)
		if err != nil {
			writeListenJSON(writer, listenStatus(err), listenAPIResponse{Error: publicListenError(err)})
			return
		}
		writeListenJSON(writer, http.StatusOK, listenAPIResponse{Ready: true, Listen: &view, Access: readWriteAccess()})
	default:
		http.Error(writer, "Shadowsocks 管理面板未找到该页面", http.StatusNotFound)
	}
}

func (c *Controller) serveUserItem(writer http.ResponseWriter, request *http.Request, userID, action string) {
	if _, err := c.uiIdentity(request); err != nil {
		if action == "qr.png" {
			http.Error(writer, "无权访问", http.StatusForbidden)
			return
		}
		writeListenJSON(writer, http.StatusForbidden, listenAPIResponse{Error: "无权访问"})
		return
	}
	switch action {
	case "get":
		if request.Method != http.MethodGet && request.Method != http.MethodHead {
			writer.Header().Set("Allow", "GET, HEAD")
			writeListenJSON(writer, http.StatusMethodNotAllowed, listenAPIResponse{Error: "method not allowed"})
			return
		}
		view, err := c.projectUser(request.Context(), userID)
		if err != nil {
			writeListenJSON(writer, listenStatus(err), listenAPIResponse{Error: publicListenError(err)})
			return
		}
		writeListenJSON(writer, http.StatusOK, listenAPIResponse{Ready: true, User: &view, Access: readWriteAccess()})
	case "qr.png":
		if request.Method != http.MethodGet && request.Method != http.MethodHead {
			writer.Header().Set("Allow", "GET, HEAD")
			http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		view, err := c.projectUser(request.Context(), userID)
		if err != nil {
			http.Error(writer, publicListenError(err), listenStatus(err))
			return
		}
		if !view.ShareAvailable || view.QRPNGBase64 == "" {
			http.Error(writer, view.Reason, http.StatusConflict)
			return
		}
		png, err := base64.StdEncoding.DecodeString(view.QRPNGBase64)
		if err != nil || len(png) == 0 {
			http.Error(writer, shareUnavailable, http.StatusConflict)
			return
		}
		writer.Header().Set("Content-Type", "image/png")
		writer.Header().Set("Cache-Control", "no-store")
		writer.WriteHeader(http.StatusOK)
		if request.Method != http.MethodHead {
			_, _ = writer.Write(png)
		}
	case "rename":
		if request.Method != http.MethodPost {
			writer.Header().Set("Allow", "POST")
			writeListenJSON(writer, http.StatusMethodNotAllowed, listenAPIResponse{Error: "method not allowed"})
			return
		}
		body, err := decodeListenWrite(request)
		if err != nil {
			writeListenJSON(writer, http.StatusBadRequest, listenAPIResponse{Error: publicListenError(ErrInvalid)})
			return
		}
		listenView, userView, err := c.renameUser(request.Context(), userID, body)
		if err != nil {
			writeListenJSON(writer, listenStatus(err), listenAPIResponse{Error: publicListenError(err)})
			return
		}
		writeListenJSON(writer, http.StatusOK, listenAPIResponse{Ready: true, Listen: &listenView, User: &userView, Access: readWriteAccess()})
	case "enable", "disable", "delete", "rotate":
		if request.Method != http.MethodPost {
			writer.Header().Set("Allow", "POST")
			writeListenJSON(writer, http.StatusMethodNotAllowed, listenAPIResponse{Error: "method not allowed"})
			return
		}
		body, _ := decodeListenWrite(request)
		c.rememberRequestNode(request.Context(), body.AgentID, requestNode(body))
		var err error
		if action == "rotate" {
			view, rotateErr := c.rotateUserSecret(request.Context(), userID, body.AgentID)
			if rotateErr != nil {
				writeListenJSON(writer, listenStatus(rotateErr), listenAPIResponse{Error: publicListenError(rotateErr)})
				return
			}
			writeListenJSON(writer, http.StatusOK, listenAPIResponse{Ready: true, User: &view, Access: readWriteAccess()})
			return
		}
		if action == "delete" {
			err = c.deleteUser(request.Context(), userID, body.AgentID)
		} else {
			err = c.setUserEnabled(request.Context(), userID, body.AgentID, action == "enable")
		}
		if err != nil {
			writeListenJSON(writer, listenStatus(err), listenAPIResponse{Error: publicListenError(err)})
			return
		}
		if action == "delete" {
			writeListenJSON(writer, http.StatusOK, listenAPIResponse{Ready: true, Access: readWriteAccess()})
			return
		}
		view, err := c.projectUser(request.Context(), userID)
		if err != nil {
			writeListenJSON(writer, listenStatus(err), listenAPIResponse{Error: publicListenError(err)})
			return
		}
		writeListenJSON(writer, http.StatusOK, listenAPIResponse{Ready: true, User: &view, Access: readWriteAccess()})
	default:
		http.Error(writer, "Shadowsocks 管理面板未找到该页面", http.StatusNotFound)
	}
}

func (c *Controller) rotateUserSecret(ctx context.Context, userID, agentID string) (listenUserView, error) {
	if c.managedRuntime == nil {
		return listenUserView{}, ErrExecutionUnavailable
	}
	current := c.directory()
	listener, user, ok := current.userListener(userID)
	if !ok {
		return listenUserView{}, ErrDenied
	}
	if agentID == "" {
		agentID = listener.AgentID
	}
	if agentID != listener.AgentID {
		return listenUserView{}, ErrDenied
	}
	if err := c.requireMutableAgent(ctx, agentID); err != nil {
		return listenUserView{}, err
	}
	secretMethod := listener.Method
	if listener.AnyTLS() {
		secretMethod = DefaultLegacyMethod
	}
	reference, err := c.managedRuntime.createReplacementSecret(ctx, "user", secretMethod)
	if err != nil {
		return listenUserView{}, err
	}
	next, err := current.ReplaceUserSecret(user.ID, user.SecretVersion, reference.ID, reference.Version)
	if err != nil {
		c.managedRuntime.revokeReferences(ctx, []pluginsdk.ScopedSecretReference{reference})
		return listenUserView{}, err
	}
	if err = c.commitDirectory(ctx, next); err != nil {
		c.managedRuntime.revokeReferences(ctx, []pluginsdk.ScopedSecretReference{reference})
		return listenUserView{}, err
	}
	if err = c.applyAgentListens(ctx, agentID); err != nil {
		_ = c.commitDirectory(ctx, current)
		c.managedRuntime.revokeReferences(ctx, []pluginsdk.ScopedSecretReference{reference})
		return listenUserView{}, err
	}
	if err = c.finishSecretReplacement(ctx, agentID, current, next,
		pluginsdk.ScopedSecretReference{ID: user.SecretRef, Version: user.SecretVersion}, reference); err != nil {
		return listenUserView{}, err
	}
	return c.projectUser(ctx, userID)
}

func (c *Controller) rotateServerSecret(ctx context.Context, listenID, agentID string) (listenAPIView, error) {
	if c.managedRuntime == nil {
		return listenAPIView{}, ErrExecutionUnavailable
	}
	current := c.directory()
	listener, ok := current.Listen(listenID)
	if !ok || !SS2022Method(listener.Method) || listener.ServerSecretRef == "" {
		return listenAPIView{}, ErrDenied
	}
	if agentID == "" {
		agentID = listener.AgentID
	}
	if agentID != listener.AgentID {
		return listenAPIView{}, ErrDenied
	}
	if err := c.requireMutableAgent(ctx, agentID); err != nil {
		return listenAPIView{}, err
	}
	reference, err := c.managedRuntime.createReplacementSecret(ctx, "server", listener.Method)
	if err != nil {
		return listenAPIView{}, err
	}
	next := clone(current)
	for index := range next.Listeners {
		if next.Listeners[index].ID == listenID {
			next.Listeners[index].ServerSecretRef, next.Listeners[index].ServerSecretVersion = reference.ID, reference.Version
		}
	}
	if err = c.commitDirectory(ctx, next); err != nil {
		c.managedRuntime.revokeReferences(ctx, []pluginsdk.ScopedSecretReference{reference})
		return listenAPIView{}, err
	}
	if err = c.applyAgentListens(ctx, agentID); err != nil {
		_ = c.commitDirectory(ctx, current)
		c.managedRuntime.revokeReferences(ctx, []pluginsdk.ScopedSecretReference{reference})
		return listenAPIView{}, err
	}
	if err = c.finishSecretReplacement(ctx, agentID, current, next,
		pluginsdk.ScopedSecretReference{ID: listener.ServerSecretRef, Version: listener.ServerSecretVersion}, reference); err != nil {
		return listenAPIView{}, err
	}
	return c.projectListen(ctx, listenID)
}

func (c *Controller) finishSecretReplacement(ctx context.Context, agentID string, previous, next Configuration, oldReference, newReference pluginsdk.ScopedSecretReference) error {
	if err := c.managedRuntime.revokeSecret(ctx, oldReference.ID, oldReference.Version); err == nil {
		return nil
	}
	if err := c.commitDirectory(ctx, previous); err != nil {
		_ = c.commitDirectory(ctx, next)
		return ErrExecutionUnavailable
	}
	if err := c.applyAgentListens(ctx, agentID); err != nil {
		_ = c.commitDirectory(ctx, next)
		return ErrExecutionUnavailable
	}
	if err := c.managedRuntime.revokeSecret(ctx, newReference.ID, newReference.Version); err != nil {
		return ErrExecutionUnavailable
	}
	return ErrExecutionUnavailable
}

func (c *Controller) requireMutableAgent(ctx context.Context, agentID string) error {
	if !validAgentID(agentID) {
		return ErrAgentOffline
	}
	if c == nil || c.listenHost == nil {
		return ErrExecutionUnavailable
	}
	report, err := c.ReportListen(ctx, agentID)
	if err != nil {
		if errors.Is(err, ErrAgentOffline) {
			return err
		}
		return ErrExecutionUnavailable
	}
	if !report.Online {
		return ErrAgentOffline
	}
	return nil
}

func (c *Controller) directory() Configuration {
	c.mu.Lock()
	published := c.published
	cfg := clone(c.configuration)
	c.mu.Unlock()
	if published != nil {
		return published.Snapshot()
	}
	return cfg
}

func (c *Controller) commitDirectory(ctx context.Context, next Configuration) error {
	if err := next.Validate(); err != nil {
		return err
	}
	c.mu.Lock()
	state := c.listenState
	c.mu.Unlock()
	if state != nil {
		if err := state.StoreListens(ctx, next.Listeners); err != nil {
			// A dropped state.put response can still have committed on the host.
			stored, found, readErr := state.LoadListens(ctx)
			if readErr != nil {
				c.directoryUnconfirmed = true
				return err
			}
			if !found || !reflect.DeepEqual(cloneListeners(stored), cloneListeners(next.Listeners)) {
				return err
			}
		}
	}
	return c.publishDirectory(next)
}

func (c *Controller) publishDirectory(next Configuration) error {
	c.mu.Lock()
	published := c.published
	c.configuration = clone(next)
	c.mu.Unlock()
	if published != nil {
		return published.commitDirectory(next)
	}
	return nil
}

// A later writer must not replace a directory whose preceding commit is still
// indeterminate. The last in-memory directory is the initial state when no row exists.
func (c *Controller) confirmDirectory(ctx context.Context) error {
	if !c.directoryUnconfirmed {
		return nil
	}
	listeners, found, err := c.listenState.LoadListens(ctx)
	if err != nil {
		return err
	}
	if found {
		config := c.directory()
		config.Listeners = listeners
		if err := config.Validate(); err != nil {
			return err
		}
		if err := c.publishDirectory(config); err != nil {
			return err
		}
	}
	c.directoryUnconfirmed = false
	return nil
}

func (c *Controller) secrets() *issuedSecrets {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.published != nil {
		return c.published.issuedSecrets()
	}
	if c.controlSecrets == nil {
		c.controlSecrets = &issuedSecrets{items: map[string]string{}}
	}
	return c.controlSecrets
}

func (c *Controller) putSecret(ctx context.Context, agentID, ref, version, material string) (string, error) {
	if ref == "" || version == "" {
		return version, nil
	}
	if c.managedRuntime != nil {
		intent := listenerSecretIntent{AgentID: agentID, Ref: ref}
		if err := c.stageListenerSecrets(ctx, []listenerSecretIntent{intent}); err != nil {
			return "", err
		}
		value := []byte(material)
		reference, err := c.managedRuntime.importSecret(ctx, ref, value)
		clear(value)
		if err != nil || reference.ID != ref {
			return "", ErrTypedHandlesUnavailable
		}
		intent.Version = reference.Version
		if err := c.stageListenerSecrets(ctx, []listenerSecretIntent{intent}); err != nil {
			return "", err
		}
		return reference.Version, nil
	}
	c.secrets().put(ref, version, material)
	c.mu.Lock()
	state := c.listenState
	c.mu.Unlock()
	if state == nil {
		return version, nil
	}
	if err := state.StoreSecrets(ctx, c.secrets().snapshot()); err != nil {
		return "", err
	}
	return version, nil
}

// RememberAgentNode stores a shareable public identity for agentID.
func (c *Controller) RememberAgentNode(ctx context.Context, agentID string, node NodeAddresses) {
	c.rememberAgentNode(ctx, agentID, node)
}

func (c *Controller) rememberAgentNode(ctx context.Context, agentID string, node NodeAddresses) {
	if c == nil || c.listenHost == nil || !validAgentID(agentID) || !nodeHasAddr(node) {
		return
	}
	c.listenHost.SetAgentNode(agentID, node)
	if c.listenState == nil {
		return
	}
	_ = c.listenState.StoreNodes(ctx, c.listenHost.snapshotNodes())
}

func (c *Controller) rememberRequestNode(ctx context.Context, agentID string, node NodeAddresses) {
	if c == nil || c.listenHost == nil || !validAgentID(agentID) || !nodeHasAddr(node) {
		return
	}
	if nodeHasAddr(c.listenHost.overrideNode(agentID)) || nodeHasAddr(c.listenHost.CatalogNode(ctx, agentID)) {
		return
	}
	c.listenHost.setHint(agentID, node)
}

func (c *Controller) clearAgentNode(ctx context.Context, agentID string) {
	if c == nil || c.listenHost == nil || !validAgentID(agentID) {
		return
	}
	c.listenHost.clearOverride(agentID)
	if c.listenState == nil {
		return
	}
	_ = c.listenState.StoreNodes(ctx, c.listenHost.snapshotNodes())
}

func requestNode(body listenWriteRequest) NodeAddresses {
	return NodeAddresses{DDNS: strings.TrimSpace(body.DDNS), IPv4: strings.TrimSpace(body.IPv4), IPv6: strings.TrimSpace(body.IPv6)}
}

func (c *Controller) resolveMaterial(ctx context.Context, ref, version string) ([]byte, error) {
	if stored, ok := c.secrets().lookup(ref, version); ok {
		return []byte(stored), nil
	}
	if c.managedRuntime != nil {
		return c.managedRuntime.Resolve(ctx, ref, version)
	}
	c.mu.Lock()
	published := c.published
	c.mu.Unlock()
	if published == nil {
		return nil, ErrDenied
	}
	return published.resolveSecret(ctx, ref, version)
}

func (c *Controller) listenDefaults(agentID, method string) (listenDefaultsView, error) {
	if method == "" {
		method = DefaultSS2022Method
	}
	if !SupportedMethod(method) {
		return listenDefaultsView{}, ErrInvalid
	}
	userID, err := NewAccountID()
	if err != nil {
		return listenDefaultsView{}, err
	}
	port, err := c.directory().NextListenPort(agentID)
	if err != nil {
		return listenDefaultsView{}, err
	}
	view := listenDefaultsView{Method: method, Name: DefaultUserName(userID), Port: port}
	if SS2022Method(method) {
		serverPSK, userPSK, genErr := GenerateSS2022Identity(method)
		if genErr != nil {
			return listenDefaultsView{}, genErr
		}
		view.ServerPSK, view.Password = serverPSK, userPSK
		return view, nil
	}
	password, err := GenerateLegacyPassword()
	if err != nil {
		return listenDefaultsView{}, err
	}
	view.Password = password
	return view, nil
}

func (c *Controller) servePublicCertificates(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		writer.Header().Set("Allow", "GET, HEAD")
		writeListenJSON(writer, http.StatusMethodNotAllowed, listenAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := c.uiIdentity(request); err != nil {
		writeListenJSON(writer, http.StatusForbidden, listenAPIResponse{Error: "无权访问"})
		return
	}
	agentID := strings.TrimSpace(request.URL.Query().Get("agent_id"))
	certificates, err := c.publicCertificates(request.Context(), agentID)
	if err != nil {
		writeListenJSON(writer, listenStatus(err), listenAPIResponse{Error: publicListenError(err)})
		return
	}
	writeListenJSON(writer, http.StatusOK, listenAPIResponse{Ready: true, Certificates: certificates, Access: readWriteAccess()})
}

func (c *Controller) publicCertificates(ctx context.Context, agentID string) ([]publicCertificateView, error) {
	if !validAgentID(agentID) {
		return nil, ErrAgentOffline
	}
	if c.managedRuntime == nil {
		return nil, ErrPublicCertificate
	}
	listed, err := c.managedRuntime.listCertificates(ctx, agentID)
	if err != nil {
		return nil, err
	}
	views := make([]publicCertificateView, 0, len(listed))
	for _, certificate := range listed {
		if certificate.ID <= 0 || !validCertificateDomain(certificate.Domain) {
			continue
		}
		views = append(views, publicCertificateView{ID: certificate.ID, Domain: certificate.Domain, Enabled: certificate.Enabled, MaterialAvailable: certificate.MaterialAvailable})
	}
	return views, nil
}

func selectableCertificate(certificates []publicCertificateView, id int) (publicCertificateView, error) {
	if id <= 0 {
		return publicCertificateView{}, ErrPublicCertificate
	}
	for _, certificate := range certificates {
		if certificate.ID == id && certificate.Enabled && certificate.MaterialAvailable {
			return certificate, nil
		}
	}
	return publicCertificateView{}, ErrPublicCertificate
}

func (c *Controller) createListen(ctx context.Context, body listenWriteRequest) (view listenAPIView, resultErr error) {
	defer func() {
		if resultErr != nil {
			_ = c.completeListenerSecretMutation(ctx, "")
		} else {
			_ = c.completeListenerSecretMutation(ctx, body.AgentID)
		}
	}()
	if err := c.requireMutableAgent(ctx, body.AgentID); err != nil {
		return listenAPIView{}, err
	}
	if body.Protocol == ProtocolAnyTLS {
		return c.createAnyTLSListen(ctx, body)
	}
	if _, granted := ctx.Value(listenerGrantContextKey{}).(listenerGrant); granted {
		return listenAPIView{}, ErrDenied
	}
	if body.CertificateID != 0 || strings.TrimSpace(body.PaddingScheme) != "" || (body.Protocol != "" && body.Protocol != ProtocolShadowsocks) {
		return listenAPIView{}, ErrInvalid
	}
	c.rememberRequestNode(ctx, body.AgentID, requestNode(body))
	spec := ListenSpec{AgentID: body.AgentID, Name: strings.TrimSpace(body.Name), Method: strings.TrimSpace(body.Method), Port: body.Port, Password: body.Password, ServerPSK: body.ServerPSK}
	method, err := spec.resolveMethod()
	if err != nil {
		return listenAPIView{}, err
	}
	spec.Method = method
	userID, err := NewAccountID()
	if err != nil {
		return listenAPIView{}, err
	}
	user := User{ID: userID, Name: spec.Name, SecretRef: AccountSecretRef(userID), SecretVersion: InitialSecretVersion(), Enabled: true}
	if user.Name == "" {
		user.Name = DefaultUserName(userID)
	}
	password, serverPSK, err := mintListenSecrets(method, spec.ServerPSK, spec.Password)
	if err != nil {
		return listenAPIView{}, err
	}
	current := c.directory()
	serverRef, serverVersion := "", ""
	if SS2022Method(method) {
		listenID, idErr := NewListenID()
		if idErr != nil {
			return listenAPIView{}, idErr
		}
		spec.ListenID = listenID
		serverRef, serverVersion = ServerPSKSecretRefFor(listenID), InitialSecretVersion()
	}
	next, listener, user, err := current.CreateListen(spec, user, serverRef, serverVersion)
	if err != nil {
		return listenAPIView{}, err
	}
	previous := current
	userVersion, err := c.putSecret(ctx, body.AgentID, user.SecretRef, user.SecretVersion, password)
	if err != nil {
		return listenAPIView{}, err
	}
	if userVersion != user.SecretVersion {
		next, err = next.ReplaceUserSecret(user.ID, user.SecretVersion, user.SecretRef, userVersion)
		if err != nil {
			return listenAPIView{}, err
		}
		user.SecretVersion = userVersion
	}
	if SS2022Method(method) {
		serverVersion, secretErr := c.putSecret(ctx, body.AgentID, listener.ServerSecretRef, listener.ServerSecretVersion, serverPSK)
		if secretErr != nil {
			err = secretErr
			return listenAPIView{}, err
		}
		for index := range next.Listeners {
			if next.Listeners[index].ID == listener.ID {
				next.Listeners[index].ServerSecretVersion = serverVersion
				listener.ServerSecretVersion = serverVersion
			}
		}
	}
	if err = c.commitDirectory(ctx, next); err != nil {
		return listenAPIView{}, err
	}
	if err = c.applyAgentListens(ctx, body.AgentID); err != nil {
		_ = c.commitDirectory(ctx, previous)
		return listenAPIView{}, err
	}
	return c.projectListen(ctx, listener.ID)
}

func anyTLSUserPassword(password string) (string, error) {
	if password == "" {
		return GenerateLegacyPassword()
	}
	if strings.ContainsAny(password, "\r\n\x00") || strings.TrimSpace(password) == "" {
		return "", ErrInvalid
	}
	return password, nil
}

func (c *Controller) checkAnyTLSUserPassword(ctx context.Context, listener ListenRule, password string) error {
	candidate := anytlsPasswordHash([]byte(password))
	for _, user := range listener.Users {
		secret, err := c.resolveMaterial(ctx, user.SecretRef, user.SecretVersion)
		if err != nil {
			return err
		}
		hash := anytlsPasswordHash(secret)
		clear(secret)
		if candidate == hash {
			return ErrDuplicateAnyTLSPassword
		}
	}
	return nil
}

func (c *Controller) createAnyTLSListen(ctx context.Context, body listenWriteRequest) (listenAPIView, error) {
	if body.CertificateID <= 0 {
		return listenAPIView{}, ErrPublicCertificate
	}
	c.rememberRequestNode(ctx, body.AgentID, requestNode(body))
	grant, granted := ctx.Value(listenerGrantContextKey{}).(listenerGrant)
	domain := grant.domain
	if !granted {
		certificates, err := c.publicCertificates(ctx, body.AgentID)
		if err != nil {
			return listenAPIView{}, err
		}
		selected, err := selectableCertificate(certificates, body.CertificateID)
		if err != nil {
			return listenAPIView{}, err
		}
		domain = selected.Domain
	}
	scheme, err := canonicalPaddingScheme(body.PaddingScheme)
	if err != nil {
		return listenAPIView{}, err
	}
	password, err := anyTLSUserPassword(body.Password)
	if err != nil {
		return listenAPIView{}, err
	}
	userID, err := NewAccountID()
	if err != nil {
		return listenAPIView{}, err
	}
	user := User{ID: userID, Name: strings.TrimSpace(body.Name), SecretRef: AccountSecretRef(userID), SecretVersion: InitialSecretVersion(), Enabled: true}
	if user.Name == "" {
		user.Name = DefaultUserName(userID)
	}
	spec := ListenSpec{ListenID: grant.id, AgentID: body.AgentID, Protocol: ProtocolAnyTLS, Port: body.Port, CertificateID: body.CertificateID, CertificateDomain: domain, PaddingScheme: scheme}
	current := c.directory()
	next, listener, user, err := current.CreateListen(spec, user, "", "")
	if err != nil {
		return listenAPIView{}, err
	}
	userVersion, err := c.putSecret(ctx, body.AgentID, user.SecretRef, user.SecretVersion, password)
	if err != nil {
		return listenAPIView{}, err
	}
	if userVersion != user.SecretVersion {
		next, err = next.ReplaceUserSecret(user.ID, user.SecretVersion, user.SecretRef, userVersion)
		if err != nil {
			return listenAPIView{}, err
		}
	}
	if err = c.commitDirectory(ctx, next); err != nil {
		return listenAPIView{}, err
	}
	if err = c.applyAgentListens(ctx, body.AgentID); err != nil {
		_ = c.commitDirectory(ctx, current)
		return listenAPIView{}, err
	}
	return c.projectListen(ctx, listener.ID)
}

func (c *Controller) appendListenUser(ctx context.Context, listenID string, body listenWriteRequest) (listenAPIView, error) {
	confirmedAgent := ""
	defer func() { _ = c.completeListenerSecretMutation(ctx, confirmedAgent) }()
	current := c.directory()
	listener, ok := current.Listen(listenID)
	if !ok {
		return listenAPIView{}, ErrDenied
	}
	agentID := strings.TrimSpace(body.AgentID)
	if agentID == "" {
		agentID = listener.AgentID
	}
	if agentID != listener.AgentID {
		return listenAPIView{}, ErrDenied
	}
	if err := c.requireMutableAgent(ctx, agentID); err != nil {
		return listenAPIView{}, err
	}
	c.rememberRequestNode(ctx, agentID, requestNode(body))
	if !SS2022Method(listener.Method) && !listener.AnyTLS() {
		return listenAPIView{}, ErrTraditionalMultiUser
	}
	userID, err := NewAccountID()
	if err != nil {
		return listenAPIView{}, err
	}
	user := User{ID: userID, Name: strings.TrimSpace(body.Name), SecretRef: AccountSecretRef(userID), SecretVersion: InitialSecretVersion(), Enabled: true}
	if user.Name == "" {
		user.Name = DefaultUserName(userID)
	}
	var password string
	if listener.AnyTLS() {
		password, err = anyTLSUserPassword(body.Password)
		if err == nil {
			err = c.checkAnyTLSUserPassword(ctx, listener, password)
		}
	} else {
		serverPSK, resolveErr := c.resolveMappedPSK(ctx, listener.Method, listener.ServerSecretRef, listener.ServerSecretVersion)
		if resolveErr != nil {
			return listenAPIView{}, resolveErr
		}
		password, _, err = mintListenSecrets(listener.Method, serverPSK, body.Password)
	}
	if err != nil {
		return listenAPIView{}, err
	}
	next, _, user, err := current.AppendListenUser(listenID, user)
	if err != nil {
		return listenAPIView{}, err
	}
	previous := current
	userVersion, err := c.putSecret(ctx, agentID, user.SecretRef, user.SecretVersion, password)
	if err != nil {
		return listenAPIView{}, err
	}
	if userVersion != user.SecretVersion {
		next, err = next.ReplaceUserSecret(user.ID, user.SecretVersion, user.SecretRef, userVersion)
		if err != nil {
			return listenAPIView{}, err
		}
	}
	if err = c.commitDirectory(ctx, next); err != nil {
		return listenAPIView{}, err
	}
	if err = c.applyAgentListens(ctx, agentID); err != nil {
		_ = c.commitDirectory(ctx, previous)
		return listenAPIView{}, err
	}
	confirmedAgent = agentID
	return c.projectListen(ctx, listenID)
}

func (c *Controller) renameUser(ctx context.Context, userID string, body listenWriteRequest) (listenAPIView, listenUserView, error) {
	current := c.directory()
	listener, _, ok := current.userListener(userID)
	if !ok {
		return listenAPIView{}, listenUserView{}, ErrDenied
	}
	agentID := strings.TrimSpace(body.AgentID)
	if agentID == "" {
		agentID = listener.AgentID
	}
	if agentID != listener.AgentID {
		return listenAPIView{}, listenUserView{}, ErrDenied
	}
	if err := c.requireMutableAgent(ctx, agentID); err != nil {
		return listenAPIView{}, listenUserView{}, err
	}
	if strings.ContainsAny(body.Name, "\r\n\x00") {
		return listenAPIView{}, listenUserView{}, listenRejected("名称过长或包含非法字符")
	}
	name := strings.TrimSpace(body.Name)
	if name == "" {
		return listenAPIView{}, listenUserView{}, listenRejected("请填写显示名称")
	}
	if len(name) > maxUserNameBytes {
		return listenAPIView{}, listenUserView{}, listenRejected("名称过长或包含非法字符")
	}
	c.rememberRequestNode(ctx, agentID, requestNode(body))
	next, err := current.RenameUser(userID, name)
	if err != nil {
		return listenAPIView{}, listenUserView{}, err
	}
	if err := c.commitDirectory(ctx, next); err != nil {
		return listenAPIView{}, listenUserView{}, err
	}
	c.reconcileAgentListens(ctx, agentID)
	listenView, err := c.projectListen(ctx, listener.ID)
	if err != nil {
		return listenAPIView{}, listenUserView{}, err
	}
	for _, candidate := range listenView.Users {
		if candidate.ID == userID {
			return listenView, candidate, nil
		}
	}
	userView, err := c.projectUser(ctx, userID)
	if err != nil {
		return listenAPIView{}, listenUserView{}, err
	}
	return listenView, userView, nil
}

func (c *Controller) updateListen(ctx context.Context, listenID string, body listenWriteRequest) (listenAPIView, error) {
	current := c.directory()
	listener, ok := current.Listen(listenID)
	if !ok {
		return listenAPIView{}, ErrDenied
	}
	agentID := strings.TrimSpace(body.AgentID)
	if agentID == "" {
		agentID = listener.AgentID
	}
	if agentID != listener.AgentID {
		return listenAPIView{}, ErrDenied
	}
	if err := c.requireMutableAgent(ctx, agentID); err != nil {
		return listenAPIView{}, err
	}
	c.rememberRequestNode(ctx, agentID, requestNode(body))
	reqProtocol := strings.TrimSpace(body.Protocol)
	reqMethod := strings.TrimSpace(body.Method)
	var spec ListenSpec
	if listener.AnyTLS() {
		if reqProtocol != "" && reqProtocol != ProtocolAnyTLS {
			return listenAPIView{}, ErrInvalid
		}
		if reqMethod != "" {
			return listenAPIView{}, ErrInvalid
		}
		grant, granted := ctx.Value(listenerGrantContextKey{}).(listenerGrant)
		if granted && grant.id != listenID {
			return listenAPIView{}, ErrDenied
		}
		certID, certDomain := listener.CertificateID, listener.CertificateDomain
		if body.CertificateID < 0 {
			return listenAPIView{}, ErrPublicCertificate
		}
		if granted {
			if body.CertificateID > 0 {
				certID = body.CertificateID
			}
			certDomain = grant.domain
		} else if body.CertificateID > 0 && body.CertificateID != listener.CertificateID {
			certificates, err := c.publicCertificates(ctx, agentID)
			if err != nil {
				return listenAPIView{}, err
			}
			selected, err := selectableCertificate(certificates, body.CertificateID)
			if err != nil {
				return listenAPIView{}, err
			}
			certID, certDomain = selected.ID, selected.Domain
		}
		scheme, err := canonicalPaddingScheme(body.PaddingScheme)
		if err != nil {
			return listenAPIView{}, err
		}
		spec = ListenSpec{
			AgentID:           agentID,
			Protocol:          ProtocolAnyTLS,
			Port:              body.Port,
			CertificateID:     certID,
			CertificateDomain: certDomain,
			PaddingScheme:     scheme,
		}
	} else {
		if _, granted := ctx.Value(listenerGrantContextKey{}).(listenerGrant); granted {
			return listenAPIView{}, ErrDenied
		}
		if reqProtocol != "" && reqProtocol != ProtocolShadowsocks {
			return listenAPIView{}, ErrInvalid
		}
		if reqMethod != "" && reqMethod != listener.Method {
			return listenAPIView{}, ErrInvalid
		}
		if body.CertificateID != 0 || strings.TrimSpace(body.PaddingScheme) != "" {
			return listenAPIView{}, ErrInvalid
		}
		spec = ListenSpec{
			AgentID:  agentID,
			Protocol: reqProtocol,
			Method:   reqMethod,
			Port:     body.Port,
		}
	}
	next, _, err := current.UpdateListen(listenID, spec)
	if err != nil {
		return listenAPIView{}, err
	}
	previous := current
	if err := c.commitDirectory(ctx, next); err != nil {
		return listenAPIView{}, err
	}
	if err := c.applyAgentListens(ctx, agentID); err != nil {
		_ = c.commitDirectory(ctx, previous)
		return listenAPIView{}, err
	}
	return c.projectListen(ctx, listenID)
}

func (c *Controller) setUserEnabled(ctx context.Context, userID, agentID string, enabled bool) error {
	current := c.directory()
	listener, user, ok := current.userListener(userID)
	if !ok {
		return ErrDenied
	}
	if agentID == "" {
		agentID = listener.AgentID
	}
	if agentID != listener.AgentID {
		return ErrDenied
	}
	if err := c.requireMutableAgent(ctx, agentID); err != nil {
		return err
	}
	next, err := current.SetAccountEnabled(userID, enabled)
	if err != nil {
		return err
	}
	previous := current
	if err := c.stageUserMutation(ctx, agentID, user); err != nil {
		return err
	}
	if err = c.commitDirectory(ctx, next); err != nil {
		return err
	}
	if err = c.applyAgentListens(ctx, agentID); err != nil {
		_ = c.commitDirectory(ctx, previous)
		return err
	}
	_ = c.completeListenerSecretMutation(ctx, agentID)
	return nil
}

func (c *Controller) deleteUser(ctx context.Context, userID, agentID string) error {
	current := c.directory()
	listener, user, ok := current.userListener(userID)
	if !ok {
		return ErrDenied
	}
	if agentID == "" {
		agentID = listener.AgentID
	}
	if agentID != listener.AgentID {
		return ErrDenied
	}
	if err := c.requireMutableAgent(ctx, agentID); err != nil {
		return err
	}
	next, _, err := current.DeleteUser(userID)
	if err != nil {
		return err
	}
	previous := current
	if err := c.stageUserMutation(ctx, agentID, user); err != nil {
		return err
	}
	if err = c.commitDirectory(ctx, next); err != nil {
		return err
	}
	if err = c.applyAgentListens(ctx, agentID); err != nil {
		_ = c.commitDirectory(ctx, previous)
		return err
	}
	_ = c.completeListenerSecretMutation(ctx, agentID)
	return nil
}

func (c *Controller) deleteListen(ctx context.Context, listenID, agentID string) error {
	current := c.directory()
	listener, ok := current.Listen(listenID)
	if !ok {
		return ErrDenied
	}
	if agentID == "" {
		agentID = listener.AgentID
	}
	if agentID != listener.AgentID {
		return ErrDenied
	}
	if err := c.requireMutableAgent(ctx, agentID); err != nil {
		return err
	}
	next, _, err := current.DeleteListen(listenID)
	if err != nil {
		return err
	}
	previous := current
	if c.managedRuntime != nil {
		intents := make([]listenerSecretIntent, 0, len(listener.Users)+1)
		for _, user := range listener.Users {
			intents = append(intents, listenerSecretIntent{AgentID: agentID, Ref: user.SecretRef, Version: user.SecretVersion})
		}
		if listener.ServerSecretRef != "" {
			intents = append(intents, listenerSecretIntent{AgentID: agentID, Ref: listener.ServerSecretRef, Version: listener.ServerSecretVersion})
		}
		if err := c.stageListenerSecrets(ctx, intents); err != nil {
			return err
		}
	}
	if err = c.commitDirectory(ctx, next); err != nil {
		return err
	}
	if err = c.applyAgentListens(ctx, agentID); err != nil {
		_ = c.commitDirectory(ctx, previous)
		return err
	}
	_ = c.completeListenerSecretMutation(ctx, agentID)
	return nil
}

func (c *Controller) applyAgentListens(ctx context.Context, agentID string) error {
	if err := c.requireMutableAgent(ctx, agentID); err != nil {
		return err
	}
	items, err := c.listenApplyItems(ctx, agentID)
	if err != nil {
		return err
	}
	if err = c.ApplyListenRouting(ctx, agentID, items, c.directory().Routing); err != nil {
		if errors.Is(err, ErrAgentOffline) || errors.Is(err, ErrListenBind) || errors.Is(err, ErrExecutionUnavailable) {
			return err
		}
		if errors.Is(err, ErrTypedHandlesUnavailable) {
			return ErrExecutionUnavailable
		}
		return ErrListenBind
	}
	return nil
}

func (c *Controller) listenApplyItems(ctx context.Context, agentID string) ([]ListenApplyItem, error) {
	snapshot := c.directory()
	items := make([]ListenApplyItem, 0)
	for _, listener := range snapshot.Listeners {
		if listener.AgentID != agentID {
			continue
		}
		item := ListenApplyItem{ID: listener.ID, Port: listener.Port, Protocol: listener.Protocol, Method: listener.Method, CertificateID: listener.CertificateID, CertificateDomain: listener.CertificateDomain, PaddingScheme: listener.PaddingScheme, ServerSecretRef: listener.ServerSecretRef, ServerSecretVersion: listener.ServerSecretVersion}
		for _, user := range listener.Users {
			applyUser := ListenApplyUser{ID: user.ID, Enabled: user.Enabled, SecretRef: user.SecretRef, SecretVersion: user.SecretVersion}
			item.Users = append(item.Users, applyUser)
		}
		items = append(items, item)
	}
	return items, nil
}

func (c *Controller) projectListens(ctx context.Context, agentID string) ([]listenAPIView, error) {
	c.reconcileAgentListens(ctx, agentID)
	snapshot := c.directory()
	node := c.shareNode(ctx, agentID)
	views := make([]listenAPIView, 0)
	for _, listener := range snapshot.ListenersForAgent(agentID) {
		views = append(views, c.projectListenView(ctx, listener, node))
	}
	return views, nil
}

// listenReconcileInterval is how often a running control-plane plugin checks
// that each saved listen is still bound. Agent restarts drop the sockets
// without telling this process; the panel list path is not the only trigger.
const listenReconcileInterval = 15 * time.Second

func (c *Controller) startListenReconciler(restore bool) {
	if c == nil || c.listenHost == nil {
		return
	}
	c.stopListenReconciler()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	c.mu.Lock()
	c.reconcileStop = func() {
		cancel()
		<-done
	}
	c.mu.Unlock()
	go func() {
		defer close(done)
		if restore {
			c.directoryMu.Lock()
			if ctx.Err() == nil && c.confirmDirectory(ctx) == nil {
				c.reconcileStoredListens(ctx)
			}
			c.directoryMu.Unlock()
		}
		c.reconcileListensUntilStopped(ctx)
	}()
}

func (c *Controller) stopListenReconciler() {
	if c == nil {
		return
	}
	c.mu.Lock()
	stop := c.reconcileStop
	c.reconcileStop = nil
	c.mu.Unlock()
	if stop != nil {
		stop()
	}
}

func (c *Controller) reconcileListensUntilStopped(ctx context.Context) {
	ticker := time.NewTicker(listenReconcileInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.directoryMu.Lock()
			if c.confirmDirectory(ctx) == nil {
				c.reconcileStoredListens(ctx)
				_ = c.recoverListenerSecrets(ctx)
			}
			c.directoryMu.Unlock()
		}
	}
}

func (c *Controller) reconcileStoredListens(ctx context.Context) {
	if c == nil || c.listenHost == nil {
		return
	}
	seen := map[string]struct{}{}
	for _, listener := range c.directory().Listeners {
		if _, ok := seen[listener.AgentID]; ok || !validAgentID(listener.AgentID) {
			continue
		}
		seen[listener.AgentID] = struct{}{}
		c.reconcileAgentListens(ctx, listener.AgentID)
	}
}

// reconcileAgentListens refreshes process-local status after a control-plane
// restart and restores the persisted desired listeners after an Agent plugin
// generation is replaced. Reconciliation is best-effort so an offline Agent
// still leaves its saved configuration visible in the panel.
func (c *Controller) reconcileAgentListens(ctx context.Context, agentID string) {
	if c == nil || c.listenHost == nil || !validAgentID(agentID) {
		return
	}
	report, err := c.ReportListen(ctx, agentID)
	if err != nil {
		c.listenHost.setLive(agentID, nil)
		return
	}
	c.listenHost.setLive(agentID, report.Listens)
	configuration := c.directory()
	desired := configuration.ListenersForAgent(agentID)
	if !report.Online || (listenRuntimeMatchesDesired(desired, report.Listens) && report.RoutingDigest == routingDigest(configuration.Routing)) {
		return
	}
	items, err := c.listenApplyItems(ctx, agentID)
	if err != nil {
		return
	}
	_ = c.ApplyListenRouting(ctx, agentID, items, c.directory().Routing)
}

func listenRuntimeMatchesDesired(desired []ListenRule, live []ListenPortStatus) bool {
	if len(desired) != len(live) {
		return false
	}
	byID := make(map[string]ListenPortStatus, len(live))
	for _, item := range live {
		byID[item.ID] = item
	}
	for _, listener := range desired {
		item, ok := byID[listener.ID]
		if !ok || item.Port != listener.Port || !item.TCP || item.UDP == listener.AnyTLS() {
			return false
		}
	}
	return true
}

func (c *Controller) projectListen(ctx context.Context, listenID string) (listenAPIView, error) {
	listener, ok := c.directory().Listen(listenID)
	if !ok {
		return listenAPIView{}, ErrDenied
	}
	return c.projectListenView(ctx, listener, c.shareNode(ctx, listener.AgentID)), nil
}

func (c *Controller) projectUser(ctx context.Context, userID string) (listenUserView, error) {
	listener, user, ok := c.directory().userListener(userID)
	if !ok {
		return listenUserView{}, ErrDenied
	}
	return c.projectUserView(ctx, listener, user, c.shareNode(ctx, listener.AgentID), c.listenerCertificatePending(ctx, listener)), nil
}

func (c *Controller) listenerCertificatePending(ctx context.Context, listener ListenRule) bool {
	if !listener.AnyTLS() || c.managedRuntime == nil || c.managedRuntime.client == nil {
		return false
	}
	var state struct {
		Found bool `json:"found"`
		Value bool `json:"value"`
	}
	key := "listener-certificate-ready/" + listener.ID
	err := callHost(ctx, c.managedRuntime.client, "state.get", map[string]any{"key": key}, &state)
	return err != nil || (state.Found && !state.Value)
}

func (c *Controller) projectListenView(ctx context.Context, listener ListenRule, node NodeAddresses) listenAPIView {
	pending := c.listenerCertificatePending(ctx, listener)
	users := make([]listenUserView, 0, len(listener.Users))
	for _, user := range listener.Users {
		users = append(users, c.projectUserView(ctx, listener, user, node, pending))
	}
	bound := false
	if c.listenHost != nil {
		bound = c.listenHost.HasLiveListen(listener.AgentID, listener.ID)
	}
	endpoint := ProjectShareEndpoint(ListenBinding{Port: listener.Port, TCP: true, UDP: true}, node)
	family := AccountFamilyOf(listener.Method)
	protocol := listener.Protocol
	if listener.AnyTLS() {
		family = AccountFamilyAnyTLS
		protocol = ProtocolAnyTLS
	}
	return listenAPIView{
		ID:                 listener.ID,
		AgentID:            listener.AgentID,
		Port:               listener.Port,
		Protocol:           protocol,
		Method:             listener.Method,
		Family:             family,
		CertificateID:      listener.CertificateID,
		CertificateDomain:  listener.CertificateDomain,
		PaddingScheme:      listener.PaddingScheme,
		Bound:              bound && !pending,
		CertificatePending: pending,
		HostPort:           endpoint.HostPort,
		Users:              users,
	}
}

func (c *Controller) projectUserView(ctx context.Context, listener ListenRule, user User, node NodeAddresses, certificatePending bool) listenUserView {
	family := AccountFamilyOf(listener.Method)
	method := listener.Method
	if listener.AnyTLS() {
		family = AccountFamilyAnyTLS
		method = ""
	}
	view := listenUserView{
		ID:      user.ID,
		Name:    user.Name,
		Family:  family,
		Method:  method,
		Enabled: user.Enabled,
	}
	if !user.Enabled {
		view.Reason = disabledNoShare
		return view
	}
	if certificatePending {
		view.Reason = "等待节点确认证书"
		return view
	}
	endpoint := ProjectShareEndpoint(ListenBinding{Port: listener.Port, TCP: true, UDP: true}, node)
	if !endpoint.Available {
		view.Reason = missingPublicHost
		if endpoint.Reason != "" && endpoint.Reason != MissingShareHost {
			view.Reason = endpoint.Reason
		}
		return view
	}
	password, err := c.sharePassword(ctx, listener, user)
	if err != nil {
		view.Reason = shareUnavailable
		return view
	}
	if listener.AnyTLS() {
		share, shareErr := BuildAnyTLSShare(AnyTLSShareAccount{Password: password, Host: endpoint.Host, Port: listener.Port, SNI: listener.CertificateDomain, Name: user.Name})
		if shareErr != nil || share.URI == "" || share.QR.Content != share.URI || len(share.QR.PNG) == 0 {
			view.Reason = shareUnavailable
			return view
		}
		view.ShareAvailable = true
		view.URI = share.URI
		view.QRContent = share.QR.Content
		view.QRPNGBase64 = base64.StdEncoding.EncodeToString(share.QR.PNG)
		view.HostPort = endpoint.HostPort
		return view
	}
	account := SIP002Account{Method: listener.Method, Host: endpoint.Host, Port: listener.Port, Name: user.Name}
	if SS2022Method(listener.Method) {
		server, identity, ok := splitSS2022ClientPassword([]byte(password))
		if !ok {
			view.Reason = shareUnavailable
			return view
		}
		account.ServerPSK, account.IdentityPSK = string(server), string(identity)
	} else {
		account.Password = password
	}
	share, err := BuildSIP002(account)
	if err != nil || share.URI == "" || share.QR.Content != share.URI || len(share.QR.PNG) == 0 {
		view.Reason = shareUnavailable
		return view
	}
	view.ShareAvailable = true
	view.URI = share.URI
	view.QRContent = share.QR.Content
	view.QRPNGBase64 = base64.StdEncoding.EncodeToString(share.QR.PNG)
	view.HostPort = endpoint.HostPort
	return view
}

func (c *Controller) shareNode(ctx context.Context, agentID string) NodeAddresses {
	if c.listenHost == nil || !validAgentID(agentID) {
		return NodeAddresses{}
	}
	if stored := c.listenHost.overrideNode(agentID); nodeHasAddr(stored) {
		return stored
	}
	return c.autoNode(ctx, agentID)
}

func (c *Controller) autoNode(ctx context.Context, agentID string) NodeAddresses {
	if c.listenHost == nil || !validAgentID(agentID) {
		return NodeAddresses{}
	}
	if node := c.listenHost.CatalogNode(ctx, agentID); nodeHasAddr(node) {
		return node
	}
	if node := c.listenHost.hintNode(agentID); nodeHasAddr(node) {
		return node
	}
	if report, err := c.ReportListen(ctx, agentID); err == nil {
		if node := nodeFromReport(report); nodeHasAddr(node) {
			return node
		}
	}
	return NodeAddresses{}
}

func (c *Controller) executionShare(ctx context.Context, view executionView) *executionView {
	if c.listenHost != nil && validAgentID(view.AgentID) {
		autoHost, autoSource, autoOK := c.autoNode(ctx, view.AgentID).SelectHost()
		if stored := c.listenHost.overrideNode(view.AgentID); nodeHasAddr(stored) {
			if host, _, ok := stored.SelectHost(); ok {
				view.ShareHost = host
				view.ShareHostSource = "override"
				if autoOK {
					view.ShareHostAuto = autoHost
				}
				return &view
			}
		}
		if autoOK {
			view.ShareHost = autoHost
			view.ShareHostSource = autoSource
		}
	}
	return &view
}

func (c *Controller) sharePassword(ctx context.Context, listener ListenRule, user User) (string, error) {
	material, err := c.resolveMaterial(ctx, user.SecretRef, user.SecretVersion)
	if err != nil {
		return "", err
	}
	if !SS2022Method(listener.Method) {
		password := string(append([]byte(nil), material...))
		clear(material)
		return password, nil
	}
	if _, _, ok := splitSS2022ClientPassword(material); ok {
		password := string(append([]byte(nil), material...))
		clear(material)
		return password, nil
	}
	server, err := c.resolveMaterial(ctx, listener.ServerSecretRef, listener.ServerSecretVersion)
	if err != nil {
		clear(material)
		return "", err
	}
	password, err := SS2022ClientPassword(listener.Method, server, material)
	clear(material)
	clear(server)
	return password, err
}

func (c *Controller) resolveMappedPSK(ctx context.Context, method, ref, version string) (string, error) {
	material, err := c.resolveMaterial(ctx, ref, version)
	if err != nil {
		return "", err
	}
	mapped, err := MapSS2022PSK(method, string(material))
	clear(material)
	return mapped, err
}

func mintListenSecrets(method, serverIn, userIn string) (userMaterial, serverMaterial string, err error) {
	if !SupportedMethod(method) {
		return "", "", ErrInvalid
	}
	if !SS2022Method(method) {
		password := strings.TrimSpace(userIn)
		if password == "" {
			password, err = GenerateLegacyPassword()
			if err != nil {
				return "", "", err
			}
		}
		return password, "", nil
	}
	serverPSK := strings.TrimSpace(serverIn)
	userPSK := strings.TrimSpace(userIn)
	if serverPSK != "" {
		serverPSK, err = MapSS2022PSK(method, serverPSK)
		if err != nil {
			return "", "", err
		}
	}
	if userPSK != "" {
		userPSK, err = MapSS2022PSK(method, userPSK)
		if err != nil {
			return "", "", err
		}
	}
	if serverPSK != "" && userPSK != "" {
		if serverPSK == userPSK {
			return "", "", ErrInvalid
		}
		return userPSK, serverPSK, nil
	}
	for range 8 {
		genServer, genUser, genErr := GenerateSS2022Identity(method)
		if genErr != nil {
			return "", "", genErr
		}
		if serverPSK == "" {
			serverPSK = genServer
		}
		if userPSK == "" {
			userPSK = genUser
		}
		if serverPSK != userPSK {
			return userPSK, serverPSK, nil
		}
		if strings.TrimSpace(serverIn) != "" {
			userPSK = ""
		} else {
			serverPSK = ""
		}
	}
	return "", "", ErrInvalid
}

func decodeListenWrite(request *http.Request) (listenWriteRequest, error) {
	var body listenWriteRequest
	if request.Body == nil {
		return body, nil
	}
	defer request.Body.Close()
	payload, err := io.ReadAll(io.LimitReader(request.Body, 4096))
	if err != nil {
		return listenWriteRequest{}, ErrInvalid
	}
	if len(payload) == 0 {
		return body, nil
	}
	if err = json.Unmarshal(payload, &body); err != nil {
		return listenWriteRequest{}, ErrInvalid
	}
	return body, nil
}

func writeListenJSON(writer http.ResponseWriter, status int, body listenAPIResponse) {
	writer.Header().Set("Cache-Control", "no-store")
	_ = pluginsdk.WritePluginUIJSON(writer, status, body)
}

func readWriteAccess() struct {
	CanRead  bool `json:"can_read"`
	CanWrite bool `json:"can_write"`
} {
	return struct {
		CanRead  bool `json:"can_read"`
		CanWrite bool `json:"can_write"`
	}{CanRead: true, CanWrite: true}
}

type listenRequestError struct{ message string }

func (err *listenRequestError) Error() string { return err.message }

func listenRejected(message string) error {
	return &listenRequestError{message: message}
}

func listenStatus(err error) int {
	var rejected *listenRequestError
	if errors.As(err, &rejected) {
		return http.StatusBadRequest
	}
	switch {
	case errors.Is(err, ErrRevoked), errors.Is(err, ErrTypedHandlesUnavailable), errors.Is(err, ErrExecutionUnavailable), errors.Is(err, ErrDatasetRefreshFailed):
		return http.StatusServiceUnavailable
	case errors.Is(err, ErrDenied):
		return http.StatusNotFound
	case errors.Is(err, ErrAgentOffline), errors.Is(err, ErrPortConflict), errors.Is(err, ErrListenBind):
		return http.StatusConflict
	case errors.Is(err, ErrRouteDatasetUnavailable), errors.Is(err, ErrRouteUpstreamUnavailable):
		return http.StatusConflict
	case errors.Is(err, ErrInvalid), errors.Is(err, ErrTraditionalMultiUser), errors.Is(err, ErrPublicCertificate), errors.Is(err, ErrPaddingScheme):
		return http.StatusBadRequest
	default:
		return http.StatusBadRequest
	}
}

func publicListenError(err error) string {
	var rejected *listenRequestError
	if errors.As(err, &rejected) {
		return rejected.message
	}
	switch {
	case errors.Is(err, ErrRevoked):
		return serviceNotReady
	case errors.Is(err, ErrAgentOffline):
		return offlineText
	case errors.Is(err, ErrExecutionUnavailable), errors.Is(err, ErrTypedHandlesUnavailable):
		return executionText
	case errors.Is(err, ErrPortConflict):
		return duplicatePortText
	case errors.Is(err, ErrListenBind):
		return bindFailedText
	case errors.Is(err, ErrTraditionalMultiUser):
		return ErrTraditionalMultiUser.Error()
	case errors.Is(err, ErrDuplicateAnyTLSPassword):
		return ErrDuplicateAnyTLSPassword.Error()
	case errors.Is(err, ErrDenied):
		return "账号不存在或操作被拒绝"
	case errors.Is(err, ErrMissingShareHost):
		return missingPublicHost
	case errors.Is(err, ErrRouteDatasetUnavailable):
		return "数据集或分类不可用"
	case errors.Is(err, ErrDatasetRefreshFailed):
		return "数据集刷新失败，已保留当前版本"
	case errors.Is(err, ErrRouteUpstreamUnavailable):
		return "上游不可用或协议未启用"
	case errors.Is(err, ErrRouteRejected):
		return "路由已拒绝"
	case errors.Is(err, ErrPublicCertificate):
		return ErrPublicCertificate.Error()
	case errors.Is(err, ErrPaddingScheme):
		return ErrPaddingScheme.Error()
	case errors.Is(err, ErrInvalid):
		return "请求无效"
	default:
		if err != nil && (err.Error() == duplicatePortText || err.Error() == agentRequiredText) {
			return err.Error()
		}
		return "操作失败"
	}
}
