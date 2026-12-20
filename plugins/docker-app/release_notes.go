package dockerapp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	releaseNotesSuccessTTL       = 30 * time.Minute
	releaseNotesFailureTTL       = 5 * time.Minute
	maxReleaseNotesCacheEntries  = 256
	maxReleaseNotesResponseBytes = 512 << 10 // 512 KiB
	maxReleaseNotesSummaryBytes  = 4096      // 4 KiB
	defaultGitHubAPIBase         = "https://api.github.com"
)

var (
	// ErrInvalidImportURL reports a malformed or SSRF-rejected Compose import URL.
	ErrInvalidImportURL = errors.New("compose import URL is invalid")
	// ErrImportPayloadTooLarge reports a remote Compose file exceeding MaxConfigBytes.
	ErrImportPayloadTooLarge = errors.New("remote compose document exceeds size limit")
	// ErrImportInvalidUTF8 reports a non-UTF-8 remote Compose response.
	ErrImportInvalidUTF8 = errors.New("remote compose document is not valid UTF-8")

	htmlTagStripPattern  = regexp.MustCompile(`<[^>]+>`)
	semverMajorPattern   = regexp.MustCompile(`^v?(\d+)(?:\.(\d+))?(?:\.(\d+))?`)
	validGitHubSlugRegex = regexp.MustCompile(`^[A-Za-z0-9._-]{1,100}$`)
)

// ReleaseNotesItem summarizes one upstream release entry.
type ReleaseNotesItem struct {
	Tag         string `json:"tag"`
	Name        string `json:"name,omitempty"`
	PublishedAt string `json:"published_at,omitempty"`
	URL         string `json:"url,omitempty"`
	Summary     string `json:"summary,omitempty"`
	Prerelease  bool   `json:"prerelease,omitempty"`
}

// ReleaseNotesReport is returned by GET /api/images/release-notes.
type ReleaseNotesReport struct {
	Image          string             `json:"image"`
	FromTag        string             `json:"from_tag,omitempty"`
	ToTag          string             `json:"to_tag,omitempty"`
	VersionSpan    string             `json:"version_span,omitempty"`
	MajorUpgrade   bool               `json:"major_upgrade,omitempty"`
	Available      bool               `json:"available"`
	Cached         bool               `json:"cached,omitempty"`
	DegradedReason string             `json:"degraded_reason,omitempty"`
	SourceRepo     string             `json:"source_repo,omitempty"`
	ReleaseURL     string             `json:"release_url,omitempty"`
	Summary        string             `json:"summary,omitempty"`
	Releases       []ReleaseNotesItem `json:"releases,omitempty"`
}

// ComposeURLImportResult is returned by POST /api/compose/import-url.
type ComposeURLImportResult struct {
	SourceURL     string                `json:"source_url"`
	NormalizedURL string                `json:"normalized_url"`
	Compose       string                `json:"compose"`
	Variables     []ComposeVariable     `json:"variables,omitempty"`
	LintFindings  []ComposeLintFinding  `json:"lint_findings,omitempty"`
	YAMLError     *composeYAMLErrorView `json:"yaml_error,omitempty"`
}

type cachedReleaseNotes struct {
	report    ReleaseNotesReport
	expiresAt time.Time
}

type releaseNotesFlight struct {
	done   chan struct{}
	report ReleaseNotesReport
}

type releaseNotesFetcher struct {
	mu       sync.Mutex
	cache    map[string]cachedReleaseNotes
	inFlight map[string]*releaseNotesFlight
	client   *http.Client
	apiBase  string
	now      func() time.Time
}

func newReleaseNotesFetcher(client *http.Client, apiBase string, now func() time.Time) *releaseNotesFetcher {
	if client == nil {
		client = NewSSRFHTTPClient(SSRFClientOptions{
			Policy:  SSRFPolicyStrictPublic,
			Timeout: 8 * time.Second,
		})
	}
	if strings.TrimSpace(apiBase) == "" {
		apiBase = defaultGitHubAPIBase
	}
	if now == nil {
		now = time.Now
	}
	return &releaseNotesFetcher{
		cache:    map[string]cachedReleaseNotes{},
		inFlight: map[string]*releaseNotesFlight{},
		client:   client,
		apiBase:  strings.TrimRight(apiBase, "/"),
		now:      now,
	}
}

func (f *releaseNotesFetcher) Reset() {
	if f == nil {
		return
	}
	f.mu.Lock()
	f.cache = map[string]cachedReleaseNotes{}
	f.mu.Unlock()
}

var curatedImageGitHubRepos = map[string][2]string{
	"jellyfin/jellyfin":              {"jellyfin", "jellyfin"},
	"louislam/uptime-kuma":           {"louislam", "uptime-kuma"},
	"vaultwarden/server":             {"dani-garcia", "vaultwarden"},
	"gitea/gitea":                    {"go-gitea", "gitea"},
	"n8nio/n8n":                      {"n8n-io", "n8n"},
	"amir20/dozzle":                  {"amir20", "dozzle"},
	"henrygd/beszel":                 {"henrygd", "beszel"},
	"henrygd/beszel-agent":           {"henrygd", "beszel"},
	"glanceapp/glance":               {"glanceapp", "glance"},
	"homeassistant/home-assistant":   {"home-assistant", "core"},
	"nextcloud":                      {"nextcloud", "server"},
	"library/nextcloud":              {"nextcloud", "server"},
	"paperlessngx/paperless-ngx":     {"paperless-ngx", "paperless-ngx"},
	"jc21/nginx-proxy-manager":       {"NginxProxyManager", "nginx-proxy-manager"},
	"traefik":                        {"traefik", "traefik"},
	"library/traefik":                {"traefik", "traefik"},
	"caddy":                          {"caddyserver", "caddy"},
	"library/caddy":                  {"caddyserver", "caddy"},
	"nginx":                          {"nginx", "nginx"},
	"library/nginx":                  {"nginx", "nginx"},
	"redis":                          {"redis", "redis"},
	"library/redis":                  {"redis", "redis"},
	"postgres":                       {"postgres", "postgres"},
	"library/postgres":               {"postgres", "postgres"},
	"mariadb":                        {"MariaDB", "server"},
	"library/mariadb":                {"MariaDB", "server"},
	"mysql":                          {"mysql", "mysql-server"},
	"library/mysql":                  {"mysql", "mysql-server"},
	"adguard/adguardhome":            {"AdguardTeam", "AdGuardHome"},
	"neosmemo/memos":                 {"usememos", "memos"},
	"portainer/portainer-ce":         {"portainer", "portainer"},
	"containrrr/watchtower":          {"containrrr", "watchtower"},
	"tailscale/tailscale":            {"tailscale", "tailscale"},
	"cloudflare/cloudflared":         {"cloudflare", "cloudflared"},
	"syncthing/syncthing":            {"syncthing", "syncthing"},
	"filebrowser/filebrowser":        {"filebrowser", "filebrowser"},
	"xhofe/alist":                    {"AlistGo", "alist"},
	"openlistteam/openlist":          {"OpenListTeam", "OpenList"},
	"immich-app/immich-server":       {"immich-app", "immich"},
	"immich-app/immich-machine-learning": {"immich-app", "immich"},
}

// ResolveImageGitHubRepo maps a container image reference to its public GitHub
// owner/repo when known.
func ResolveImageGitHubRepo(image string) (owner, repo string, ok bool) {
	ref := strings.TrimSpace(image)
	if ref == "" {
		return "", "", false
	}
	if idx := strings.IndexByte(ref, '@'); idx >= 0 {
		ref = ref[:idx]
	}
	lastSlash := strings.LastIndexByte(ref, '/')
	if lastColon := strings.LastIndexByte(ref, ':'); lastColon > lastSlash {
		ref = ref[:lastColon]
	}
	ref = strings.Trim(strings.ToLower(ref), "/")
	if ref == "" {
		return "", "", false
	}
	parts := strings.Split(ref, "/")
	if len(parts) >= 3 && parts[0] == "ghcr.io" {
		key := parts[1] + "/" + parts[2]
		if mapped, exists := curatedImageGitHubRepos[key]; exists {
			return mapped[0], mapped[1], true
		}
		if validGitHubSlugRegex.MatchString(parts[1]) && validGitHubSlugRegex.MatchString(parts[2]) {
			return parts[1], parts[2], true
		}
		return "", "", false
	}
	if len(parts) == 3 && parts[0] == "lscr.io" && parts[1] == "linuxserver" && validGitHubSlugRegex.MatchString(parts[2]) {
		return "linuxserver", "docker-" + parts[2], true
	}
	if len(parts) >= 2 && (parts[0] == "docker.io" || parts[0] == "index.docker.io" || parts[0] == "registry-1.docker.io") {
		ref = strings.Join(parts[1:], "/")
	}
	if mapped, exists := curatedImageGitHubRepos[ref]; exists {
		return mapped[0], mapped[1], true
	}
	return "", "", false
}

func detectMajorVersionUpgrade(fromTag, toTag string) (span string, major bool) {
	f := strings.TrimSpace(fromTag)
	t := strings.TrimSpace(toTag)
	if f != "" && t != "" {
		span = f + " -> " + t
	} else if t != "" {
		span = t
	} else if f != "" {
		span = f
	}
	fm := semverMajorPattern.FindStringSubmatch(f)
	tm := semverMajorPattern.FindStringSubmatch(t)
	if len(fm) >= 2 && len(tm) >= 2 {
		fMaj, err1 := strconv.Atoi(fm[1])
		tMaj, err2 := strconv.Atoi(tm[1])
		if err1 == nil && err2 == nil && tMaj > fMaj {
			major = true
		}
	}
	return span, major
}

// Fetch retrieves cached or live public GitHub Release Notes for image between
// fromTag and toTag, degrading gracefully when unmapped, offline, or rate-limited.
func (f *releaseNotesFetcher) Fetch(ctx context.Context, image, fromTag, toTag string) ReleaseNotesReport {
	image = strings.TrimSpace(image)
	fromTag = strings.TrimSpace(fromTag)
	toTag = strings.TrimSpace(toTag)
	span, major := detectMajorVersionUpgrade(fromTag, toTag)
	baseReport := ReleaseNotesReport{
		Image:        image,
		FromTag:      fromTag,
		ToTag:        toTag,
		VersionSpan:  span,
		MajorUpgrade: major,
		ReleaseURL:   imageReleaseURL(image),
	}
	owner, repo, ok := ResolveImageGitHubRepo(image)
	if !ok {
		baseReport.DegradedReason = "no_github_mapping"
		return baseReport
	}
	baseReport.SourceRepo = owner + "/" + repo
	if baseReport.ReleaseURL == "" || strings.Contains(baseReport.ReleaseURL, "hub.docker.com") {
		baseReport.ReleaseURL = fmt.Sprintf("https://github.com/%s/%s/releases", owner, repo)
	}

	cacheKey := strings.ToLower(owner + "/" + repo + "|" + fromTag + "|" + toTag)
	now := f.now()

	f.mu.Lock()
	if cached, found := f.cache[cacheKey]; found && now.Before(cached.expiresAt) {
		f.mu.Unlock()
		res := cached.report
		res.Image = image
		res.Cached = true
		return res
	}
	if flight, running := f.inFlight[cacheKey]; running {
		f.mu.Unlock()
		select {
		case <-flight.done:
			res := flight.report
			res.Image = image
			res.Cached = true
			return res
		case <-ctx.Done():
			baseReport.DegradedReason = "timeout"
			return baseReport
		}
	}
	flight := &releaseNotesFlight{done: make(chan struct{})}
	f.inFlight[cacheKey] = flight
	f.mu.Unlock()

	result := f.fetchFromGitHub(ctx, baseReport, owner, repo, fromTag, toTag)
	ttl := releaseNotesFailureTTL
	if result.Available {
		ttl = releaseNotesSuccessTTL
	}

	f.mu.Lock()
	if len(f.cache) >= maxReleaseNotesCacheEntries {
		f.pruneCacheLocked(f.now())
	}
	f.cache[cacheKey] = cachedReleaseNotes{
		report:    result,
		expiresAt: f.now().Add(ttl),
	}
	flight.report = result
	close(flight.done)
	delete(f.inFlight, cacheKey)
	f.mu.Unlock()

	return result
}

func (f *releaseNotesFetcher) pruneCacheLocked(now time.Time) {
	for k, v := range f.cache {
		if !now.Before(v.expiresAt) {
			delete(f.cache, k)
		}
	}
	if len(f.cache) >= maxReleaseNotesCacheEntries {
		f.cache = map[string]cachedReleaseNotes{}
	}
}

type githubReleaseAPIItem struct {
	TagName     string `json:"tag_name"`
	Name        string `json:"name"`
	Body        string `json:"body"`
	HTMLURL     string `json:"html_url"`
	PublishedAt string `json:"published_at"`
	Draft       bool   `json:"draft"`
	Prerelease  bool   `json:"prerelease"`
}

func (f *releaseNotesFetcher) fetchFromGitHub(ctx context.Context, base ReleaseNotesReport, owner, repo, fromTag, toTag string) ReleaseNotesReport {
	endpoint := fmt.Sprintf("%s/repos/%s/%s/releases?per_page=10", f.apiBase, url.PathEscape(owner), url.PathEscape(repo))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		base.DegradedReason = "fetch_failed"
		return base
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "nre-docker-app")

	resp, err := f.client.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			base.DegradedReason = "timeout"
		} else {
			base.DegradedReason = "fetch_failed"
		}
		return base
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests {
		base.DegradedReason = "rate_limited"
		return base
	}
	if resp.StatusCode == http.StatusNotFound {
		base.DegradedReason = "not_found"
		return base
	}
	if resp.StatusCode != http.StatusOK {
		base.DegradedReason = "fetch_failed"
		return base
	}

	raw, _, err := ReadBoundedResponseBody(resp.Body, maxReleaseNotesResponseBytes)
	if err != nil || len(raw) == 0 {
		base.DegradedReason = "fetch_failed"
		return base
	}
	var items []githubReleaseAPIItem
	if err := json.Unmarshal(raw, &items); err != nil {
		base.DegradedReason = "parse_failed"
		return base
	}

	selected := selectRelevantGitHubReleases(items, fromTag, toTag)
	if len(selected) == 0 {
		base.DegradedReason = "no_matching_releases"
		return base
	}

	var summaryParts []string
	outItems := make([]ReleaseNotesItem, 0, len(selected))
	for _, rel := range selected {
		body := cleanReleaseNotesText(rel.Body, 1200)
		item := ReleaseNotesItem{
			Tag:         sanitizeBoundedText(rel.TagName, 64),
			Name:        sanitizeBoundedText(rel.Name, 128),
			PublishedAt: sanitizeBoundedText(rel.PublishedAt, 64),
			URL:         sanitizeReleaseHTMLURL(rel.HTMLURL),
			Summary:     body,
			Prerelease:  rel.Prerelease,
		}
		outItems = append(outItems, item)
		header := item.Tag
		if item.Name != "" && item.Name != item.Tag {
			header = item.Tag + " — " + item.Name
		}
		if body != "" {
			summaryParts = append(summaryParts, header+"\n"+body)
		} else {
			summaryParts = append(summaryParts, header)
		}
	}

	combined := truncateUTF8String(strings.Join(summaryParts, "\n\n"), maxReleaseNotesSummaryBytes)
	base.Available = true
	base.Summary = combined
	base.Releases = outItems
	if len(outItems) > 0 && outItems[0].URL != "" {
		base.ReleaseURL = outItems[0].URL
	}
	return base
}

func normalizeReleaseTagForMatch(tag string) string {
	return strings.ToLower(strings.TrimPrefix(strings.TrimSpace(tag), "v"))
}

func selectRelevantGitHubReleases(items []githubReleaseAPIItem, fromTag, toTag string) []githubReleaseAPIItem {
	normFrom := normalizeReleaseTagForMatch(fromTag)
	normTo := normalizeReleaseTagForMatch(toTag)

	var published []githubReleaseAPIItem
	for _, item := range items {
		if item.Draft || strings.TrimSpace(item.TagName) == "" {
			continue
		}
		published = append(published, item)
	}
	if len(published) == 0 {
		return nil
	}

	// If toTag matches a specific release, start there and include up to 3 releases until fromTag.
	startIdx := -1
	if normTo != "" {
		for i, item := range published {
			nt := normalizeReleaseTagForMatch(item.TagName)
			if nt == normTo || strings.HasPrefix(nt, normTo+"-") || strings.HasPrefix(normTo, nt+"-") {
				startIdx = i
				break
			}
		}
	}

	var out []githubReleaseAPIItem
	if startIdx >= 0 {
		for i := startIdx; i < len(published) && len(out) < 3; i++ {
			if normFrom != "" && i > startIdx && normalizeReleaseTagForMatch(published[i].TagName) == normFrom {
				break
			}
			out = append(out, published[i])
		}
		return out
	}

	// Otherwise return up to 3 latest non-prerelease releases newer than fromTag.
	for _, item := range published {
		if item.Prerelease {
			continue
		}
		if normFrom != "" && normalizeReleaseTagForMatch(item.TagName) == normFrom {
			break
		}
		out = append(out, item)
		if len(out) >= 3 {
			break
		}
	}
	if len(out) == 0 && len(published) > 0 {
		out = append(out, published[0])
	}
	return out
}

func cleanReleaseNotesText(raw string, maxBytes int) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}
	stripped := htmlTagStripPattern.ReplaceAllString(raw, "")
	stripped = redactSecretText(stripped)
	lines := strings.Split(strings.ReplaceAll(stripped, "\r\n", "\n"), "\n")
	var cleaned []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var b strings.Builder
		for _, r := range line {
			if r < 0x20 || r == 0x7f {
				continue
			}
			b.WriteRune(r)
		}
		if s := strings.TrimSpace(b.String()); s != "" {
			cleaned = append(cleaned, s)
		}
	}
	joined := strings.Join(cleaned, "\n")
	if len(joined) > maxBytes {
		return strings.TrimSpace(truncateUTF8String(joined, maxBytes)) + "…"
	}
	return joined
}

func sanitizeReleaseHTMLURL(raw string) string {
	parsed, err := ValidateSSRFURL(raw, SSRFPolicyStrictPublic)
	if err != nil || parsed == nil {
		return ""
	}
	return parsed.String()
}

// ============================================================================
// Controlled Remote Compose URL Import (R4)
// ============================================================================

// NormalizeComposeImportURL validates rawURL under SSRFPolicyStrictPublic and
// rewrites GitHub blob URLs to raw.githubusercontent.com URLs.
func NormalizeComposeImportURL(rawURL string) (string, error) {
	parsed, err := ValidateSSRFURL(rawURL, SSRFPolicyStrictPublic)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrInvalidImportURL, err)
	}
	host := strings.ToLower(parsed.Hostname())
	if host == "github.com" {
		segments := strings.Split(strings.TrimPrefix(parsed.Path, "/"), "/")
		// github.com/<owner>/<repo>/blob/<ref>/<path...>
		if len(segments) >= 5 && segments[2] == "blob" && segments[0] != "" && segments[1] != "" && segments[3] != "" {
			rawPath := "/" + segments[0] + "/" + segments[1] + "/" + strings.Join(segments[3:], "/")
			normalized := (&url.URL{
				Scheme: "https",
				Host:   "raw.githubusercontent.com",
				Path:   rawPath,
			}).String()
			if _, checkErr := ValidateSSRFURL(normalized, SSRFPolicyStrictPublic); checkErr != nil {
				return "", fmt.Errorf("%w: %v", ErrInvalidImportURL, checkErr)
			}
			return normalized, nil
		}
	}
	return parsed.String(), nil
}

// ImportComposeFromURL fetches a public HTTPS Compose YAML document using the
// DNS-aware SSRF-safe HTTP client, validates size/UTF-8/YAML, and returns a
// draft without deploying it.
func (controller *Controller) ImportComposeFromURL(ctx context.Context, rawURL string) (ComposeURLImportResult, error) {
	sourceURL := strings.TrimSpace(rawURL)
	normalized, err := NormalizeComposeImportURL(sourceURL)
	if err != nil {
		return ComposeURLImportResult{}, err
	}
	client := controller.strictPublicHTTPClient()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, normalized, nil)
	if err != nil {
		return ComposeURLImportResult{}, fmt.Errorf("%w: %v", ErrInvalidImportURL, err)
	}
	req.Header.Set("Accept", "text/yaml, text/plain, application/x-yaml, */*")
	req.Header.Set("User-Agent", "nre-docker-app")

	resp, err := client.Do(req)
	if err != nil {
		if errors.Is(err, ErrSSRFBlocked) || errors.Is(err, ErrSSRFTooManyRedirects) {
			return ComposeURLImportResult{}, fmt.Errorf("%w: %v", ErrInvalidImportURL, err)
		}
		return ComposeURLImportResult{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return ComposeURLImportResult{}, fmt.Errorf("远程 URL 返回状态码 %d", resp.StatusCode)
	}
	raw, exceeded, err := ReadBoundedResponseBody(resp.Body, MaxConfigBytes)
	if err != nil {
		return ComposeURLImportResult{}, err
	}
	if exceeded {
		return ComposeURLImportResult{}, ErrImportPayloadTooLarge
	}
	if !utf8.Valid(raw) {
		return ComposeURLImportResult{}, ErrImportInvalidUTF8
	}
	compose := strings.ReplaceAll(string(raw), "\r\n", "\n")
	if strings.TrimSpace(compose) == "" {
		return ComposeURLImportResult{}, ErrInvalidCompose
	}
	yamlErr := diagnoseComposeYAML(compose)
	vars := AnalyzeComposeVariables(compose, "")
	lint := LintComposeDocument(compose, "")
	return ComposeURLImportResult{
		SourceURL:     sourceURL,
		NormalizedURL: normalized,
		Compose:       compose,
		Variables:     vars,
		LintFindings:  lint,
		YAMLError:     yamlErr,
	}, nil
}

func (controller *Controller) strictPublicHTTPClient() *http.Client {
	if controller != nil && controller.ssrfPublicClient != nil {
		return controller.ssrfPublicClient
	}
	return NewSSRFHTTPClient(SSRFClientOptions{
		Policy:  SSRFPolicyStrictPublic,
		Timeout: 10 * time.Second,
	})
}

func (controller *Controller) releaseNotesClient() *releaseNotesFetcher {
	if controller != nil && controller.releaseNotes != nil {
		return controller.releaseNotes
	}
	return newReleaseNotesFetcher(controller.strictPublicHTTPClient(), "", nil)
}

func (controller *Controller) serveImageReleaseNotes(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		writer.Header().Set("Allow", "GET, HEAD")
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := controller.uiIdentity(request); err != nil {
		writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
		return
	}
	q := request.URL.Query()
	image := strings.TrimSpace(q.Get("image"))
	if image == "" || len(image) > 512 {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "请提供有效的镜像名称"})
		return
	}
	fromTag := strings.TrimSpace(q.Get("from"))
	toTag := strings.TrimSpace(q.Get("to"))
	report := controller.releaseNotesClient().Fetch(request.Context(), image, fromTag, toTag)
	writeAppJSON(writer, http.StatusOK, appAPIResponse{ReleaseNotes: &report})
}

type composeImportURLRequest struct {
	URL string `json:"url"`
}

func (controller *Controller) serveComposeImportURL(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", http.MethodPost)
		writeAppJSON(writer, http.StatusMethodNotAllowed, appAPIResponse{Error: "method not allowed"})
		return
	}
	if _, err := controller.uiIdentity(request); err != nil {
		writeAppJSON(writer, http.StatusForbidden, appAPIResponse{Error: ErrUnauthorized.Error()})
		return
	}
	body, err := decodeStrictJSON[composeImportURLRequest](request)
	if err != nil {
		writeAppJSON(writer, http.StatusBadRequest, appAPIResponse{Error: "URL 导入请求格式无效"})
		return
	}
	result, err := controller.ImportComposeFromURL(request.Context(), body.URL)
	if err != nil {
		status := http.StatusBadGateway
		msg := "无法从远程 URL 获取 Compose 文件"
		switch {
		case errors.Is(err, ErrInvalidImportURL), errors.Is(err, ErrSSRFBlocked):
			status = http.StatusBadRequest
			msg = "远程 URL 被安全策略拒绝：仅允许公开 HTTPS 链接，禁止访问环回、内网或云元数据地址"
		case errors.Is(err, ErrImportPayloadTooLarge):
			status = http.StatusBadRequest
			msg = "远程 Compose 文件超过 1 MiB 大小限制"
		case errors.Is(err, ErrImportInvalidUTF8), errors.Is(err, ErrInvalidCompose):
			status = http.StatusBadRequest
			msg = "远程文件内容不是有效的 UTF-8 Compose YAML 文本"
		case errors.Is(err, context.DeadlineExceeded):
			status = http.StatusGatewayTimeout
			msg = "抓取远程 Compose URL 超时，请稍后重试"
		default:
			if clean := sanitizeBoundedText(err.Error(), 180); clean != "" {
				msg = clean
			}
		}
		writeAppJSON(writer, status, appAPIResponse{Error: msg})
		return
	}
	writeAppJSON(writer, http.StatusOK, appAPIResponse{ImportedCompose: &result})
}
