package dockerapp

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"go.yaml.in/yaml/v4"
)

const (
	BundleFormatVersion        = 1
	BundleFormatName           = "nre-docker-app-bundle"
	MaxBundleZipBytes          = 2 << 20 // 2 MiB compressed upload limit
	MaxBundleUncompressedBytes = 2 << 20 // 2 MiB total decompressed budget
	MaxBundleEntries           = 16

	bundleManifestFile = "bundle.json"
	bundleComposeFile  = "compose.yaml"
	bundleMetaFile     = "meta.json"
	bundleEnvFile      = ".env"
)

var (
	// ErrBundleInvalid reports a malformed or missing-compose ZIP archive.
	ErrBundleInvalid = errors.New("bundle archive is invalid")
	// ErrBundleTooLarge reports a bundle exceeding compressed or decompressed byte limits.
	ErrBundleTooLarge = errors.New("bundle exceeds 2 MiB size limit")
	// ErrBundleTooManyEntries reports a bundle exceeding MaxBundleEntries.
	ErrBundleTooManyEntries = errors.New("bundle exceeds maximum entry limit")
	// ErrBundleUnsafeEntry reports Zip Slip, symlink, directory, or non-regular entries.
	ErrBundleUnsafeEntry = errors.New("bundle contains unsafe entry")
	// ErrBundleInvalidUTF8 reports binary or non-UTF-8 content inside a bundle.
	ErrBundleInvalidUTF8 = errors.New("bundle contains non-UTF-8 content")
)

// BundleManifest is stored as bundle.json inside exported local config bundles.
type BundleManifest struct {
	Version          int      `json:"version"`
	Format           string   `json:"format"`
	AppID            string   `json:"app_id"`
	ExportedAt       string   `json:"exported_at"`
	IncludeEnvValues bool     `json:"include_env_values"`
	EnvKeys          []string `json:"env_keys,omitempty"`
	AutoUpdate       bool     `json:"auto_update,omitempty"`
}

// BundleAppMeta stores optional workbench presentation metadata inside meta.json.
type BundleAppMeta struct {
	AppID       string   `json:"app_id,omitempty"`
	DisplayName string   `json:"display_name,omitempty"`
	Group       string   `json:"group,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	Note        string   `json:"note,omitempty"`
	Icon        string   `json:"icon,omitempty"`
	Pinned      bool     `json:"pinned,omitempty"`
}

// BundleImportResult is the validated draft returned by POST /api/compose/bundle/import.
// Importing a bundle never deploys automatically; it populates the deploy drawer.
type BundleImportResult struct {
	AppID         string            `json:"app_id,omitempty"`
	Compose       string            `json:"compose"`
	Env           string            `json:"env,omitempty"`
	AutoUpdate    bool              `json:"auto_update,omitempty"`
	Meta          *BundleAppMeta    `json:"meta,omitempty"`
	RedactedEnv   bool              `json:"redacted_env,omitempty"`
	EnvKeys       []string          `json:"env_keys,omitempty"`
	Variables     []ComposeVariable `json:"variables,omitempty"`
	Warnings      []string          `json:"warnings,omitempty"`
	IncludedFiles []string          `json:"included_files,omitempty"`
}

type bundleExportRequest struct {
	IncludeEnvValues bool `json:"include_env_values,omitempty"`
}

type bundleImportRequest struct {
	Filename string `json:"filename,omitempty"`
	Data     string `json:"data"`
}

// buildRedactedEnvSkeleton constructs a secret-free .env skeleton containing
// only variable keys and safe non-sensitive comments derived from compose/env.
func buildRedactedEnvSkeleton(compose, rawEnv string) (string, []string) {
	analyzed := AnalyzeComposeVariables(compose, rawEnv)
	byName := make(map[string]ComposeVariable, len(analyzed))
	keySet := make(map[string]struct{}, len(analyzed))
	for _, v := range analyzed {
		byName[v.Name] = v
		keySet[v.Name] = struct{}{}
	}
	parsedEnv := parseComposeEnvironment(rawEnv)
	for k := range parsedEnv {
		keySet[k] = struct{}{}
	}
	if len(keySet) == 0 {
		return "", nil
	}
	keys := make([]string, 0, len(keySet))
	for k := range keySet {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var out strings.Builder
	out.WriteString("# NRE Docker App .env skeleton (secret values omitted)\n")
	for _, key := range keys {
		info, hasInfo := byName[key]
		isSensitive := sensitiveEnvironmentName(key) || (hasInfo && info.Sensitive)
		if isSensitive {
			out.WriteString("# sensitive variable: fill in before deploying\n")
		} else if hasInfo && info.Default != "" && !strings.ContainsAny(info.Default, "\r\n\x00") {
			out.WriteString("# default: ")
			out.WriteString(info.Default)
			out.WriteByte('\n')
		}
		out.WriteString(key)
		out.WriteString("=\n")
	}
	return out.String(), keys
}

func collectBundleEnvKeys(compose, rawEnv string) []string {
	keySet := make(map[string]struct{})
	for _, v := range AnalyzeComposeVariables(compose, rawEnv) {
		keySet[v.Name] = struct{}{}
	}
	for k := range parseComposeEnvironment(rawEnv) {
		keySet[k] = struct{}{}
	}
	if len(keySet) == 0 {
		return nil
	}
	keys := make([]string, 0, len(keySet))
	for k := range keySet {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// ExportAppBundle packages an app's Compose document, metadata, and either a
// redacted .env skeleton (default) or explicit plaintext .env into a ZIP archive.
func ExportAppBundle(app App, meta *AppMeta, includeEnvValues bool, now time.Time) ([]byte, error) {
	if !validID(app.ID) {
		return nil, fmt.Errorf("%w: invalid app id", ErrBundleInvalid)
	}
	if !boundedCompose(app.Compose, MaxConfigBytes) {
		return nil, fmt.Errorf("%w: invalid compose document", ErrBundleInvalid)
	}
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}

	var (
		envContent string
		envKeys    []string
	)
	if includeEnvValues {
		envContent = app.Env
		envKeys = collectBundleEnvKeys(app.Compose, app.Env)
	} else {
		envContent, envKeys = buildRedactedEnvSkeleton(app.Compose, app.Env)
	}

	autoUpdate := app.AutoUpdate != nil && *app.AutoUpdate
	manifest := BundleManifest{
		Version:          BundleFormatVersion,
		Format:           BundleFormatName,
		AppID:            app.ID,
		ExportedAt:       now.Format(time.RFC3339),
		IncludeEnvValues: includeEnvValues,
		EnvKeys:          envKeys,
		AutoUpdate:       autoUpdate,
	}
	manifestBytes, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return nil, err
	}
	manifestBytes = append(manifestBytes, '\n')

	bundleMeta := BundleAppMeta{AppID: app.ID}
	if meta != nil {
		bundleMeta.DisplayName = meta.DisplayName
		bundleMeta.Group = meta.Group
		if len(meta.Tags) > 0 {
			bundleMeta.Tags = append([]string(nil), meta.Tags...)
		}
		bundleMeta.Note = meta.Note
		bundleMeta.Icon = meta.Icon
		bundleMeta.Pinned = meta.Pinned
	}
	metaBytes, err := json.MarshalIndent(bundleMeta, "", "  ")
	if err != nil {
		return nil, err
	}
	metaBytes = append(metaBytes, '\n')

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	writeEntry := func(name string, content []byte) error {
		header := &zip.FileHeader{
			Name:     name,
			Method:   zip.Deflate,
			Modified: now,
		}
		header.SetMode(0o644)
		w, err := zw.CreateHeader(header)
		if err != nil {
			return err
		}
		_, err = w.Write(content)
		return err
	}

	if err := writeEntry(bundleManifestFile, manifestBytes); err != nil {
		return nil, err
	}
	if err := writeEntry(bundleComposeFile, []byte(app.Compose)); err != nil {
		return nil, err
	}
	if err := writeEntry(bundleMetaFile, metaBytes); err != nil {
		return nil, err
	}
	if envContent != "" {
		if err := writeEntry(bundleEnvFile, []byte(envContent)); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	if buf.Len() > MaxBundleZipBytes {
		return nil, ErrBundleTooLarge
	}
	return buf.Bytes(), nil
}

func validateSafeBundleEntry(f *zip.File) (string, error) {
	if f == nil {
		return "", ErrBundleUnsafeEntry
	}
	name := f.Name
	if name == "" || len(name) > 256 {
		return "", fmt.Errorf("%w: invalid entry name", ErrBundleUnsafeEntry)
	}
	if strings.ContainsRune(name, '\x00') || strings.ContainsRune(name, '\\') {
		return "", fmt.Errorf("%w: illegal path separator or null byte", ErrBundleUnsafeEntry)
	}
	if strings.HasPrefix(name, "/") || strings.HasSuffix(name, "/") {
		return "", fmt.Errorf("%w: absolute or directory entry is forbidden", ErrBundleUnsafeEntry)
	}
	// Reject Windows drive prefix like C:...
	if len(name) >= 2 && ((name[0] >= 'A' && name[0] <= 'Z') || (name[0] >= 'a' && name[0] <= 'z')) && name[1] == ':' {
		return "", fmt.Errorf("%w: drive-prefixed path is forbidden", ErrBundleUnsafeEntry)
	}
	// Inspect file mode for symlinks, directories, or other non-regular files.
	mode := f.Mode()
	if mode&os.ModeSymlink != 0 {
		return "", fmt.Errorf("%w: symlink entry %q is forbidden", ErrBundleUnsafeEntry, name)
	}
	if f.FileInfo().IsDir() || !mode.IsRegular() {
		return "", fmt.Errorf("%w: non-regular entry %q is forbidden", ErrBundleUnsafeEntry, name)
	}
	for _, seg := range strings.Split(name, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return "", fmt.Errorf("%w: path traversal segment in %q", ErrBundleUnsafeEntry, name)
		}
	}
	cleaned := path.Clean(name)
	if cleaned != name || strings.HasPrefix(cleaned, "/") || strings.HasPrefix(cleaned, "..") {
		return "", fmt.Errorf("%w: non-canonical entry path %q", ErrBundleUnsafeEntry, name)
	}
	return cleaned, nil
}

// ImportAppBundle strictly validates a ZIP archive (size, entry count, Zip Slip,
// symlinks/non-regular files, UTF-8, and Compose syntax) and extracts a deploy
// drawer draft without persisting or deploying anything.
func ImportAppBundle(zipBytes []byte) (BundleImportResult, error) {
	if len(zipBytes) == 0 {
		return BundleImportResult{}, fmt.Errorf("%w: archive is empty", ErrBundleInvalid)
	}
	if len(zipBytes) > MaxBundleZipBytes {
		return BundleImportResult{}, ErrBundleTooLarge
	}
	zr, err := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	if err != nil {
		return BundleImportResult{}, fmt.Errorf("%w: cannot open zip archive", ErrBundleInvalid)
	}
	if len(zr.File) == 0 {
		return BundleImportResult{}, fmt.Errorf("%w: archive contains no entries", ErrBundleInvalid)
	}
	if len(zr.File) > MaxBundleEntries {
		return BundleImportResult{}, ErrBundleTooManyEntries
	}

	files := make(map[string][]byte, len(zr.File))
	included := make([]string, 0, len(zr.File))
	var totalUncompressed int64

	for _, entry := range zr.File {
		name, err := validateSafeBundleEntry(entry)
		if err != nil {
			return BundleImportResult{}, err
		}
		if _, dup := files[name]; dup {
			return BundleImportResult{}, fmt.Errorf("%w: duplicate entry %q", ErrBundleUnsafeEntry, name)
		}
		if entry.UncompressedSize64 > uint64(MaxBundleUncompressedBytes) {
			return BundleImportResult{}, ErrBundleTooLarge
		}
		remaining := int64(MaxBundleUncompressedBytes) - totalUncompressed
		if remaining < 0 {
			return BundleImportResult{}, ErrBundleTooLarge
		}
		rc, err := entry.Open()
		if err != nil {
			return BundleImportResult{}, fmt.Errorf("%w: cannot read entry %q", ErrBundleInvalid, name)
		}
		data, readErr := io.ReadAll(io.LimitReader(rc, remaining+1))
		closeErr := rc.Close()
		if readErr != nil || closeErr != nil {
			return BundleImportResult{}, fmt.Errorf("%w: corrupt entry %q", ErrBundleInvalid, name)
		}
		if int64(len(data)) > remaining {
			return BundleImportResult{}, ErrBundleTooLarge
		}
		totalUncompressed += int64(len(data))
		if !utf8.Valid(data) || bytes.ContainsRune(data, '\x00') {
			return BundleImportResult{}, fmt.Errorf("%w: entry %q must be valid UTF-8 text", ErrBundleInvalidUTF8, name)
		}
		files[name] = data
		included = append(included, name)
	}
	sort.Strings(included)

	// Locate compose document (primary compose.yaml, fallback standard names).
	var composeBytes []byte
	for _, candidate := range []string{bundleComposeFile, "compose.yml", "docker-compose.yaml", "docker-compose.yml"} {
		if content, ok := files[candidate]; ok {
			composeBytes = content
			break
		}
	}
	if len(composeBytes) == 0 {
		return BundleImportResult{}, fmt.Errorf("%w: missing compose.yaml", ErrBundleInvalid)
	}
	compose := string(composeBytes)
	if !boundedCompose(compose, MaxConfigBytes) {
		return BundleImportResult{}, ErrInvalidCompose
	}
	var parsedCompose struct {
		Services map[string]any `yaml:"services"`
	}
	if err := yaml.Unmarshal(composeBytes, &parsedCompose); err != nil || len(parsedCompose.Services) == 0 {
		return BundleImportResult{}, ErrInvalidCompose
	}

	result := BundleImportResult{
		Compose:       compose,
		IncludedFiles: included,
	}

	// Optional bundle.json manifest.
	var manifest BundleManifest
	hasManifest := false
	if rawManifest, ok := files[bundleManifestFile]; ok {
		dec := json.NewDecoder(bytes.NewReader(rawManifest))
		if err := dec.Decode(&manifest); err != nil {
			return BundleImportResult{}, fmt.Errorf("%w: invalid bundle.json", ErrBundleInvalid)
		}
		hasManifest = true
		if validID(strings.TrimSpace(manifest.AppID)) {
			result.AppID = strings.TrimSpace(manifest.AppID)
		}
		result.AutoUpdate = manifest.AutoUpdate
		if !manifest.IncludeEnvValues {
			result.RedactedEnv = true
		}
	}

	// Optional meta.json.
	if rawMeta, ok := files[bundleMetaFile]; ok {
		var raw BundleAppMeta
		if err := json.Unmarshal(rawMeta, &raw); err != nil {
			return BundleImportResult{}, fmt.Errorf("%w: invalid meta.json", ErrBundleInvalid)
		}
		metaAppID := strings.TrimSpace(raw.AppID)
		if result.AppID == "" && validID(metaAppID) {
			result.AppID = metaAppID
		}
		candidateID := result.AppID
		if !validID(candidateID) {
			candidateID = "bundle-app"
		}
		if normalized, normErr := normalizeAppMeta(AppMeta{
			AppID:       candidateID,
			DisplayName: raw.DisplayName,
			Group:       raw.Group,
			Tags:        raw.Tags,
			Note:        raw.Note,
			Icon:        raw.Icon,
			Pinned:      raw.Pinned,
		}); normErr == nil {
			result.Meta = &BundleAppMeta{
				AppID:       result.AppID,
				DisplayName: normalized.DisplayName,
				Group:       normalized.Group,
				Tags:        normalized.Tags,
				Note:        normalized.Note,
				Icon:        normalized.Icon,
				Pinned:      normalized.Pinned,
			}
		} else {
			result.Warnings = append(result.Warnings, "meta.json 包含无效字段，已跳过元信息还原")
		}
	}

	// Optional .env.
	if rawEnv, ok := files[bundleEnvFile]; ok {
		if len(rawEnv) > MaxConfigBytes {
			return BundleImportResult{}, ErrBundleTooLarge
		}
		result.Env = string(rawEnv)
	}

	result.EnvKeys = collectBundleEnvKeys(result.Compose, result.Env)
	result.Variables = AnalyzeComposeVariables(result.Compose, result.Env)

	if !hasManifest && len(result.EnvKeys) > 0 {
		// Detect skeleton-style .env (all keys empty) even if bundle.json was omitted.
		parsed := parseComposeEnvironment(result.Env)
		allEmpty := len(parsed) > 0
		for _, v := range parsed {
			if strings.TrimSpace(v) != "" {
				allEmpty = false
				break
			}
		}
		if allEmpty {
			result.RedactedEnv = true
		}
	}
	if result.RedactedEnv && len(result.EnvKeys) > 0 {
		result.Warnings = append(result.Warnings, "此配置包以脱敏骨架模式导出，部署前请补全 .env 中的密钥与必填变量")
	}

	return result, nil
}

func (controller *Controller) serveAppBundleExport(writer http.ResponseWriter, request *http.Request, app App) {
	body, err := decodeStrictJSON[bundleExportRequest](request)
	if err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "导出配置包请求格式无效"})
		return
	}
	var metaPtr *AppMeta
	if controller.appMetaStore != nil {
		if meta, found, getErr := controller.appMetaStore.Get(request.Context(), app.ID); getErr == nil && found {
			copied := meta
			metaPtr = &copied
		}
	}
	zipBytes, err := ExportAppBundle(app, metaPtr, body.IncludeEnvValues, controller.activityClock())
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, ErrBundleTooLarge) {
			status = http.StatusRequestEntityTooLarge
		}
		writeAppJSON(writer, status, appAPIResponse{Error: "导出配置包失败：" + sanitizeBoundedText(err.Error(), 160)})
		return
	}
	filename := app.ID + "-bundle.zip"
	writer.Header().Set("Content-Type", "application/zip")
	writer.Header().Set("Content-Length", strconv.Itoa(len(zipBytes)))
	writer.Header().Set("Content-Disposition", workspaceContentDisposition(filename))
	writer.Header().Set("X-Content-Type-Options", "nosniff")
	writer.WriteHeader(http.StatusOK)
	_, _ = writer.Write(zipBytes)
}

func (controller *Controller) serveComposeBundleImport(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", http.MethodPost)
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := controller.uiIdentity(request); err != nil {
		writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
		return
	}
	maxRequestBytes := int64(base64.StdEncoding.EncodedLen(MaxBundleZipBytes)) + (64 << 10)
	decoder := json.NewDecoder(http.MaxBytesReader(nil, request.Body, maxRequestBytes))
	decoder.DisallowUnknownFields()
	var body bundleImportRequest
	if err := decoder.Decode(&body); err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "导入配置包请求无效或超出 2 MiB 大小限制"})
		return
	}
	encoded := strings.TrimSpace(body.Data)
	if encoded == "" {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "请选择有效的配置包文件"})
		return
	}
	zipBytes, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "配置包编码无效"})
		return
	}
	result, err := ImportAppBundle(zipBytes)
	if err != nil {
		msg := "配置包解析失败"
		switch {
		case errors.Is(err, ErrBundleTooLarge):
			msg = "配置包超过 2 MiB 大小上限，已拒绝导入"
		case errors.Is(err, ErrBundleTooManyEntries):
			msg = fmt.Sprintf("配置包条目数量超过上限（最多 %d 个文件），已拒绝导入", MaxBundleEntries)
		case errors.Is(err, ErrBundleUnsafeEntry):
			msg = "配置包包含不安全的路径穿越、符号链接或非常规条目，已拒绝导入"
		case errors.Is(err, ErrBundleInvalidUTF8):
			msg = "配置包包含非 UTF-8 文本或二进制内容，已拒绝导入"
		case errors.Is(err, ErrInvalidCompose):
			msg = "配置包中的 compose.yaml 格式无效"
		case errors.Is(err, ErrBundleInvalid):
			msg = "配置包不是有效的 Docker 应用 ZIP 归档"
		}
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: msg})
		return
	}
	writeAppJSON(writer, http.StatusOK, appAPIResponse{ImportedBundle: &result})
}
