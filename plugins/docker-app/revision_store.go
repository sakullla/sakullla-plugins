package dockerapp

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	pluginAppRevisionsStateKey = "app-revisions"

	MaxAppRevisionsPerApp   = 20
	MaxRevisionComposeBytes = 64 * 1024
	MaxRevisionActorRunes   = 64
	MaxRevisionSummaryRunes = 160

	RevisionSourceDeploy      = "deploy"
	RevisionSourceEdit        = "edit"
	RevisionSourceQuickConfig = "quick_config"
	RevisionSourceUpdate      = "update"
	RevisionSourceRollback    = "rollback"
	RevisionSourceMigrate     = "migrate"
)

var (
	// ErrRevisionInvalid rejects malformed revision entries.
	ErrRevisionInvalid = errors.New("app revision is invalid")
	// ErrRevisionNotFound reports a requested revision version/id that does not exist.
	ErrRevisionNotFound = errors.New("app revision is not found")
)

// AppRevision records one Compose configuration snapshot for history diffing
// and rollback. Plaintext .env values are NEVER stored — only EnvKeys and a
// non-reversible EnvSHA256 digest are retained.
type AppRevision struct {
	ID        string   `json:"id"`
	Version   int      `json:"version"`
	AppID     string   `json:"app_id"`
	CreatedAt string   `json:"created_at"`
	Actor     string   `json:"actor,omitempty"`
	Source    string   `json:"source"`
	Summary   string   `json:"summary,omitempty"`
	Compose   string   `json:"compose"`
	EnvKeys   []string `json:"env_keys,omitempty"`
	EnvSHA256 string   `json:"env_sha256,omitempty"`
}

func (rev AppRevision) Validate() error {
	if strings.TrimSpace(rev.ID) == "" || rev.Version <= 0 || !validID(rev.AppID) {
		return ErrRevisionInvalid
	}
	if strings.TrimSpace(rev.Compose) == "" || len(rev.Compose) > MaxRevisionComposeBytes {
		return ErrRevisionInvalid
	}
	if strings.TrimSpace(rev.CreatedAt) == "" {
		return ErrRevisionInvalid
	}
	if _, err := time.Parse(time.RFC3339, rev.CreatedAt); err != nil {
		return ErrRevisionInvalid
	}
	for _, key := range rev.EnvKeys {
		if !validComposeVariableName(key) {
			return ErrRevisionInvalid
		}
	}
	return nil
}

func cloneAppRevision(rev AppRevision) AppRevision {
	out := rev
	out.EnvKeys = slices.Clone(rev.EnvKeys)
	return out
}

type appRevisionHistory struct {
	NextVersion int           `json:"next_version"`
	Items       []AppRevision `json:"items"`
}

type revisionStoreSnapshot struct {
	Apps map[string]appRevisionHistory `json:"apps"`
}

func emptyRevisionStoreSnapshot() revisionStoreSnapshot {
	return revisionStoreSnapshot{Apps: map[string]appRevisionHistory{}}
}

func cloneRevisionStoreSnapshot(src revisionStoreSnapshot) revisionStoreSnapshot {
	out := emptyRevisionStoreSnapshot()
	for appID, hist := range src.Apps {
		copied := appRevisionHistory{
			NextVersion: hist.NextVersion,
			Items:       make([]AppRevision, len(hist.Items)),
		}
		for i, item := range hist.Items {
			copied.Items[i] = cloneAppRevision(item)
		}
		out.Apps[appID] = copied
	}
	return out
}

type revisionSnapshotStore interface {
	LoadRevisions(context.Context) (revisionStoreSnapshot, bool, error)
	StoreRevisions(context.Context, revisionStoreSnapshot) error
}

type memoryRevisionSnapshotStore struct {
	mu    sync.Mutex
	found bool
	data  revisionStoreSnapshot
}

func (m *memoryRevisionSnapshotStore) LoadRevisions(context.Context) (revisionStoreSnapshot, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.found {
		return revisionStoreSnapshot{}, false, nil
	}
	return cloneRevisionStoreSnapshot(m.data), true, nil
}

func (m *memoryRevisionSnapshotStore) StoreRevisions(_ context.Context, snap revisionStoreSnapshot) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data = cloneRevisionStoreSnapshot(snap)
	m.found = true
	return nil
}

type persistedRevisionStore struct {
	mu      sync.Mutex
	backend revisionSnapshotStore
	now     func() time.Time
}

func newPersistedRevisionStore(backend revisionSnapshotStore) *persistedRevisionStore {
	return &persistedRevisionStore{backend: backend, now: time.Now}
}

func normalizeRevisionSource(source string) string {
	switch strings.ToLower(strings.TrimSpace(source)) {
	case RevisionSourceDeploy, RevisionSourceEdit, RevisionSourceQuickConfig, RevisionSourceUpdate, RevisionSourceRollback, RevisionSourceMigrate:
		return strings.ToLower(strings.TrimSpace(source))
	default:
		return RevisionSourceEdit
	}
}

func hashNormalizedEnv(rawEnv string) string {
	if strings.TrimSpace(rawEnv) == "" {
		return ""
	}
	parsed := parseComposeEnvironment(rawEnv)
	if len(parsed) == 0 {
		return ""
	}
	keys := make([]string, 0, len(parsed))
	for k := range parsed {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	h := sha256.New()
	for _, k := range keys {
		_, _ = h.Write([]byte(k))
		_, _ = h.Write([]byte("="))
		_, _ = h.Write([]byte(parsed[k]))
		_, _ = h.Write([]byte("\n"))
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Record appends one secret-free Compose revision for appID, enforcing the
// per-app limit (<=20) and global 1MiB KV store budget via oldest-first eviction.
func (s *persistedRevisionStore) Record(ctx context.Context, appID, compose, rawEnv, actor, source, summary string) (AppRevision, error) {
	if s == nil {
		return AppRevision{}, ErrTypedHandlesUnavailable
	}
	appID = strings.TrimSpace(appID)
	if !validID(appID) || strings.TrimSpace(compose) == "" {
		return AppRevision{}, ErrRevisionInvalid
	}
	if len(compose) > MaxRevisionComposeBytes {
		// Oversized compose still deploys fine, just skip history snapshot cleanly.
		return AppRevision{}, ErrBoundExceeded
	}
	envKeys := StripEnvValues(rawEnv)
	envDigest := hashNormalizedEnv(rawEnv)
	nowFn := s.now
	if nowFn == nil {
		nowFn = time.Now
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	snap, err := s.loadSnapshot(ctx)
	if err != nil {
		return AppRevision{}, err
	}
	hist := snap.Apps[appID]
	nextVer := hist.NextVersion
	if nextVer <= 0 {
		for _, item := range hist.Items {
			if item.Version >= nextVer {
				nextVer = item.Version + 1
			}
		}
		if nextVer <= 0 {
			nextVer = 1
		}
	}
	rev := AppRevision{
		ID:        fmt.Sprintf("rev-%d", nextVer),
		Version:   nextVer,
		AppID:     appID,
		CreatedAt: nowFn().UTC().Format(time.RFC3339),
		Actor:     sanitizeBoundedText(actor, MaxRevisionActorRunes),
		Source:    normalizeRevisionSource(source),
		Summary:   sanitizeBoundedText(summary, MaxRevisionSummaryRunes),
		Compose:   compose,
		EnvKeys:   envKeys,
		EnvSHA256: envDigest,
	}
	if err := rev.Validate(); err != nil {
		return AppRevision{}, err
	}

	// Prepend newest-first and cap per-app length at MaxAppRevisionsPerApp.
	hist.NextVersion = nextVer + 1
	hist.Items = append([]AppRevision{rev}, hist.Items...)
	if len(hist.Items) > MaxAppRevisionsPerApp {
		hist.Items = hist.Items[:MaxAppRevisionsPerApp]
	}
	snap.Apps[appID] = hist

	// Enforce total 1MiB KV payload budget via global oldest-revision FIFO pruning.
	if err := trimRevisionSnapshotToBudget(&snap, MaxConfigBytes); err != nil {
		return AppRevision{}, err
	}
	if err := s.persist(ctx, snap); err != nil {
		return AppRevision{}, err
	}
	return cloneAppRevision(rev), nil
}

// List returns revisions for appID ordered newest-first.
func (s *persistedRevisionStore) List(ctx context.Context, appID string) ([]AppRevision, error) {
	if s == nil {
		return nil, ErrTypedHandlesUnavailable
	}
	appID = strings.TrimSpace(appID)
	if !validID(appID) {
		return []AppRevision{}, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	snap, err := s.loadSnapshot(ctx)
	if err != nil {
		return nil, err
	}
	hist, ok := snap.Apps[appID]
	if !ok || len(hist.Items) == 0 {
		return []AppRevision{}, nil
	}
	out := make([]AppRevision, len(hist.Items))
	for i, item := range hist.Items {
		out[i] = cloneAppRevision(item)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Version > out[j].Version
	})
	return out, nil
}

// Get locates a specific revision by revisionID (e.g. "rev-2") or version number.
func (s *persistedRevisionStore) Get(ctx context.Context, appID, revisionID string, version int) (AppRevision, error) {
	items, err := s.List(ctx, appID)
	if err != nil {
		return AppRevision{}, err
	}
	revisionID = strings.TrimSpace(revisionID)
	for _, item := range items {
		if (revisionID != "" && item.ID == revisionID) || (version > 0 && item.Version == version) {
			return cloneAppRevision(item), nil
		}
	}
	return AppRevision{}, ErrRevisionNotFound
}

// DeleteApp removes all stored revisions for appID.
func (s *persistedRevisionStore) DeleteApp(ctx context.Context, appID string) error {
	if s == nil {
		return nil
	}
	appID = strings.TrimSpace(appID)
	if !validID(appID) {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	snap, err := s.loadSnapshot(ctx)
	if err != nil {
		return err
	}
	if _, exists := snap.Apps[appID]; !exists {
		return nil
	}
	delete(snap.Apps, appID)
	return s.persist(ctx, snap)
}

func trimRevisionSnapshotToBudget(snap *revisionStoreSnapshot, limit int) error {
	for {
		encoded, err := json.Marshal(snap)
		if err != nil {
			return ErrRevisionInvalid
		}
		if len(encoded) <= limit {
			return nil
		}
		// Find the globally oldest revision across all apps (last item in each newest-first list).
		oldestApp := ""
		oldestTime := ""
		for appID, hist := range snap.Apps {
			if len(hist.Items) == 0 {
				delete(snap.Apps, appID)
				continue
			}
			tail := hist.Items[len(hist.Items)-1]
			if oldestApp == "" || tail.CreatedAt < oldestTime || (tail.CreatedAt == oldestTime && appID < oldestApp) {
				oldestApp = appID
				oldestTime = tail.CreatedAt
			}
		}
		if oldestApp == "" {
			return ErrBoundExceeded
		}
		hist := snap.Apps[oldestApp]
		hist.Items = hist.Items[:len(hist.Items)-1]
		if len(hist.Items) == 0 {
			delete(snap.Apps, oldestApp)
		} else {
			snap.Apps[oldestApp] = hist
		}
	}
}

func (s *persistedRevisionStore) loadSnapshot(ctx context.Context) (revisionStoreSnapshot, error) {
	if s.backend == nil {
		return revisionStoreSnapshot{}, ErrTypedHandlesUnavailable
	}
	snap, found, err := s.backend.LoadRevisions(ctx)
	if err != nil {
		return revisionStoreSnapshot{}, err
	}
	if !found {
		return emptyRevisionStoreSnapshot(), nil
	}
	return cloneRevisionStoreSnapshot(snap), nil
}

func (s *persistedRevisionStore) persist(ctx context.Context, snap revisionStoreSnapshot) error {
	if s.backend == nil {
		return ErrTypedHandlesUnavailable
	}
	return s.backend.StoreRevisions(ctx, cloneRevisionStoreSnapshot(snap))
}

func (runtime *hostCapabilityRuntime) LoadRevisions(ctx context.Context) (revisionStoreSnapshot, bool, error) {
	if runtime == nil || runtime.client == nil {
		return revisionStoreSnapshot{}, false, ErrTypedHandlesUnavailable
	}
	var response struct {
		Found bool            `json:"found"`
		Value json.RawMessage `json:"value"`
	}
	if err := callHost(ctx, runtime.client, "state.get", map[string]any{"key": pluginAppRevisionsStateKey}, &response); err != nil {
		return revisionStoreSnapshot{}, false, err
	}
	if !response.Found {
		return revisionStoreSnapshot{}, false, nil
	}
	var snap revisionStoreSnapshot
	if len(response.Value) == 0 || json.Unmarshal(response.Value, &snap) != nil {
		return revisionStoreSnapshot{}, false, ErrTypedHandlesUnavailable
	}
	cleaned := emptyRevisionStoreSnapshot()
	for appID, hist := range snap.Apps {
		if !validID(appID) {
			continue
		}
		validItems := make([]AppRevision, 0, min(len(hist.Items), MaxAppRevisionsPerApp))
		for _, item := range hist.Items {
			if item.AppID == appID && item.Validate() == nil {
				validItems = append(validItems, cloneAppRevision(item))
				if len(validItems) >= MaxAppRevisionsPerApp {
					break
				}
			}
		}
		if len(validItems) > 0 {
			cleaned.Apps[appID] = appRevisionHistory{
				NextVersion: max(hist.NextVersion, validItems[0].Version+1),
				Items:       validItems,
			}
		}
	}
	return cleaned, true, nil
}

func (runtime *hostCapabilityRuntime) StoreRevisions(ctx context.Context, snap revisionStoreSnapshot) error {
	if runtime == nil || runtime.client == nil {
		return ErrTypedHandlesUnavailable
	}
	cloned := cloneRevisionStoreSnapshot(snap)
	value, err := json.Marshal(cloned)
	if err != nil || len(value) > MaxConfigBytes {
		return ErrBoundExceeded
	}
	var response struct {
		Stored bool `json:"stored"`
	}
	if err := callHost(ctx, runtime.client, "state.put", map[string]any{"key": pluginAppRevisionsStateKey, "value": json.RawMessage(value)}, &response); err != nil {
		return err
	}
	if !response.Stored {
		return ErrTypedHandlesUnavailable
	}
	return nil
}

// recordAppRevisionBestEffort persists a Compose revision snapshot after a
// successful deploy/edit/quick-config/update/rollback without failing the main
// mutation if history storage is temporarily unavailable.
func (controller *Controller) recordAppRevisionBestEffort(ctx context.Context, app App, actor, source, summary string) {
	if controller == nil || controller.revisionStore == nil {
		return
	}
	_, _ = controller.revisionStore.Record(context.WithoutCancel(ctx), app.ID, app.Compose, app.Env, actor, source, summary)
}

type revisionRollbackRequest struct {
	RevisionID string `json:"revision_id,omitempty"`
	Version    int    `json:"version,omitempty"`
	Confirm    string `json:"confirm,omitempty"`
	Env        string `json:"env,omitempty"`
	KeepEnv    *bool  `json:"keep_env,omitempty"`
}

func (controller *Controller) serveAppRevisions(writer http.ResponseWriter, request *http.Request, app App) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		writer.Header().Set("Allow", "GET, HEAD")
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	if controller.revisionStore == nil {
		writeAppJSON(writer, http.StatusOK, appAPIResponse{Revisions: []AppRevision{}})
		return
	}
	items, err := controller.revisionStore.List(request.Context(), app.ID)
	if err != nil {
		writeAppJSON(writer, http.StatusServiceUnavailable, appAPIResponse{Error: "暂时无法读取配置版本历史"})
		return
	}
	writeAppJSON(writer, http.StatusOK, appAPIResponse{Revisions: items})
}

func (controller *Controller) serveAppRevisionRollback(writer http.ResponseWriter, request *http.Request, app App) {
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", http.MethodPost)
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	if controller.revisionStore == nil {
		writeAppJSON(writer, http.StatusServiceUnavailable, appAPIResponse{Error: "配置版本历史不可用"})
		return
	}
	body, err := decodeStrictJSON[revisionRollbackRequest](request)
	if err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "版本回滚请求格式无效"})
		return
	}
	if strings.TrimSpace(body.RevisionID) == "" && body.Version <= 0 {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "请指定要回滚的历史版本"})
		return
	}
	rev, err := controller.revisionStore.Get(request.Context(), app.ID, body.RevisionID, body.Version)
	if err != nil {
		if errors.Is(err, ErrRevisionNotFound) {
			writeAppJSON(writer, http.StatusNotFound, appAPIResponse{Error: "指定的历史版本不存在"})
			return
		}
		writeAppJSON(writer, http.StatusServiceUnavailable, appAPIResponse{Error: "暂时无法读取历史版本"})
		return
	}

	releaseLock, locked := controller.tryLockAppExclusive(app.ID, "revision-rollback:"+app.ID)
	if !locked {
		writeAppJSON(writer, http.StatusConflict, appAPIResponse{Error: "应用已有操作正在执行，请等待完成。"})
		return
	}
	defer releaseLock()

	env := app.Env
	if body.KeepEnv != nil && !*body.KeepEnv {
		env = body.Env
	} else if body.Env != "" {
		env = body.Env
	}

	vars := AnalyzeComposeVariables(rev.Compose, env)
	if err := validateRequiredComposeVariables(rev.Compose, env); err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{
			Error:     "历史版本所需的必填环境变量在当前 .env 中缺失，请补充后再回滚",
			Variables: vars,
		})
		return
	}

	preview, previewErr := PreviewComposeDocument(app.ID, app.Generation, rev.Compose, app.RuleRef)
	if previewErr != nil {
		writeAppJSON(writer, appStatus(previewErr), appAPIResponse{Error: publicAppActionError(previewErr, "rollback")})
		return
	}
	if RequiresRiskConfirmation(preview) && body.Confirm != preview.Digest {
		writeRiskDenied(writer, preview, ErrInvalidPreview, "rollback")
		return
	}

	report, err := controller.observeAgent(request.Context(), app.AgentID)
	if err != nil {
		writeAppJSON(writer, appStatus(err), appAPIResponse{Error: publicAppActionError(err, "rollback")})
		return
	}

	startedAt := controller.activityClock()
	controller.pinComposeSaveObservation(app.ID)
	next, err := DeployComposeAppForAgent(request.Context(), controller.Apps(), ComposeDeploySpec{
		AppID:       app.ID,
		AgentID:     app.AgentID,
		Generation:  app.Generation,
		Compose:     rev.Compose,
		RuleRef:     app.RuleRef,
		WorkDirRoot: controller.uiWorkDirRoot,
		Env:         env,
		Confirm:     body.Confirm,
	}, report, controller.uiApply, controller.uiAuditor)
	if err != nil {
		controller.allowImageObservation(app.ID)
		errMsg := publicAppActionError(err, "rollback")
		controller.recordSyncActivity(request.Context(), TaskKindAppRollback, ActivitySourceManual, ActivityStatusFailed, app.ID, app.AgentID, fmt.Sprintf("回滚应用 %s 至 v%d 失败", app.ID, rev.Version), errMsg, startedAt)
		writeAppJSON(writer, appStatus(err), appAPIResponse{Error: errMsg})
		return
	}

	autoUpdate := app.AutoUpdate != nil && *app.AutoUpdate
	actor := sanitizeBoundedText(request.Header.Get(appActorHeader), MaxRevisionActorRunes)
	if err := controller.persistDeployedAppWithRevision(request.Context(), app.ID, next, app, autoUpdate, actor, RevisionSourceRollback, fmt.Sprintf("回滚至版本 v%d", rev.Version)); err != nil {
		controller.allowImageObservation(app.ID)
		errMsg := publicAppActionError(err, "persist")
		controller.recordSyncActivity(request.Context(), TaskKindAppRollback, ActivitySourceManual, ActivityStatusFailed, app.ID, app.AgentID, fmt.Sprintf("回滚应用 %s 至 v%d 失败", app.ID, rev.Version), errMsg, startedAt)
		writePersistError(writer, err)
		return
	}
	controller.allowImageObservation(app.ID)
	controller.recordSyncActivity(request.Context(), TaskKindAppRollback, ActivitySourceManual, ActivityStatusSucceeded, app.ID, app.AgentID, fmt.Sprintf("已将应用 %s 回滚至版本 v%d", app.ID, rev.Version), "", startedAt)

	resp := controller.appCollectionResponse(request.Context(), app.AgentID)
	resp.Revision = &rev
	writeAppJSON(writer, http.StatusOK, resp)
}
