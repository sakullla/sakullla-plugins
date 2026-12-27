// Package imagetar streams Docker-compatible image archives without invoking
// Docker or materializing the archive on disk.
package imagetar

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/klauspost/compress/zstd"
	"github.com/sakullla/sakullla-plugins/plugins/accelerator-sources/internal/streaming"
	"github.com/sakullla/sakullla-plugins/plugins/accelerator-sources/internal/upstream"
)

const (
	maxManifestBytes = 16 << 20
	maxTokenBytes    = 1 << 20
	maxImages        = 16
	maxRedirects     = 5
	planTTL          = 5 * time.Minute
	maxConfigBytes   = 16 << 20
	maxLayerBytes    = int64(64 << 30)
	// defaultPlatform is used whenever an offline request leaves the
	// platform empty. It deliberately ignores the host running the service.
	defaultPlatform = "linux/amd64"
)

const manifestAccept = "application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.list.v2+json, application/vnd.oci.image.manifest.v1+json, application/vnd.docker.distribution.manifest.v2+json"

var (
	namePartPattern = regexp.MustCompile(`^[a-z0-9]+(?:[._-][a-z0-9]+)*$`)
	tagPattern      = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]{0,127}$`)
	digestPattern   = regexp.MustCompile(`^sha256:[a-f0-9]{64}$`)
)

type Source struct {
	Endpoint     *url.URL
	TokenHosts   []string
	BlobHosts    []string
	AllowHTTP    bool
	AllowPrivate bool
}

type Options struct {
	Upstream *upstream.Manager
	Sources  map[string]Source
}

type Handler struct {
	upstream        *upstream.Manager
	sources         map[string]Source
	plansMu         sync.Mutex
	plans           map[string]downloadPlan
	resolutionSlots chan struct{}
}

type downloadPlan struct {
	ManifestDigests  []string
	Images           []string
	Platform         string
	ExplicitPlatform bool
	StrictPlatform   bool
	CompressedLayers bool
	Expires          time.Time
}

type tokenLease struct {
	entry upstream.TokenEntry
	key   string
}

type requestPayload struct {
	Validate         bool     `json:"validate,omitempty"`
	ManifestDigests  []string `json:"-"`
	Images           []string `json:"images"`
	Image            string   `json:"image"`
	Platform         string   `json:"platform"`
	ExplicitPlatform bool     `json:"-"`
	StrictPlatform   bool     `json:"strict_platform,omitempty"`
	// CompressedLayers keeps the upstream layer bytes verbatim inside the
	// docker archive. It is optional and defaults to enabled; a nil value
	// means the caller did not state a preference.
	CompressedLayers *bool `json:"compressed_layers,omitempty"`
}

type offlineError struct {
	Status             int      `json:"-"`
	Code               string   `json:"code"`
	Message            string   `json:"error"`
	Image              string   `json:"image,omitempty"`
	AvailablePlatforms []string `json:"available_platforms,omitempty"`
}

func (err *offlineError) Error() string {
	return err.Message
}

func (payload requestPayload) keepCompressedLayers() bool {
	return payload.CompressedLayers == nil || *payload.CompressedLayers
}

type imageRef struct {
	Registry, Repository, Reference, Tag string
	Source                               Source
	pull                                 *atomic.Pointer[pullHint]
}

// A hint belongs to a single image resolution and its subsequent layer reads.
// Store only the key, never a second copy of the token. Cache refreshes may
// complete on another goroutine after a waiting client leaves.
type pullHint struct {
	registry, repository, key string
	endpoint                  *url.URL
}

type descriptor struct {
	MediaType string   `json:"mediaType"`
	Digest    string   `json:"digest"`
	Size      int64    `json:"size"`
	Platform  platform `json:"platform,omitempty"`
}

type platform struct {
	Architecture string `json:"architecture"`
	OS           string `json:"os"`
	Variant      string `json:"variant,omitempty"`
}

type manifestDocument struct {
	SchemaVersion int          `json:"schemaVersion"`
	MediaType     string       `json:"mediaType"`
	Manifests     []descriptor `json:"manifests"`
	Config        descriptor   `json:"config"`
	Layers        []descriptor `json:"layers"`
}

type imageConfig struct {
	OS           string `json:"os"`
	Architecture string `json:"architecture"`
	Variant      string `json:"variant"`
	RootFS       struct {
		Type    string   `json:"type"`
		DiffIDs []string `json:"diff_ids"`
	} `json:"rootfs"`
}

type resolvedImage struct {
	ref            imageRef
	manifestDigest string
	actualPlatform string
	configSpool    *os.File
	config         descriptor
	configBody     []byte
	diffIDs        []string
	layers         []descriptor
	paths          []string
}

func NewHandler(options Options) (*Handler, error) {
	if options.Upstream == nil {
		return nil, errors.New("offline image service requires shared upstream manager")
	}
	if len(options.Sources) == 0 {
		options.Sources = defaultSources()
	}
	sources := make(map[string]Source, len(options.Sources))
	for name, source := range options.Sources {
		name = strings.ToLower(name)
		if source.Endpoint == nil || source.Endpoint.Hostname() == "" || source.Endpoint.User != nil || source.Endpoint.RawQuery != "" || source.Endpoint.Fragment != "" || (source.Endpoint.Scheme != "https" && !(source.AllowHTTP && source.Endpoint.Scheme == "http")) {
			return nil, fmt.Errorf("invalid offline registry %q", name)
		}
		clone := *source.Endpoint
		source.Endpoint = &clone
		sources[name] = source
	}
	return &Handler{upstream: options.Upstream, sources: sources, plans: make(map[string]downloadPlan), resolutionSlots: make(chan struct{}, 4)}, nil
}

func defaultSources() map[string]Source {
	return map[string]Source{
		"docker.io":           {Endpoint: &url.URL{Scheme: "https", Host: "registry-1.docker.io"}, TokenHosts: []string{"auth.docker.io"}, BlobHosts: []string{"docker.io", "docker.com", "cloudflarestorage.com"}},
		"ghcr.io":             {Endpoint: &url.URL{Scheme: "https", Host: "ghcr.io"}, TokenHosts: []string{"ghcr.io"}, BlobHosts: []string{"ghcr.io", "githubusercontent.com"}},
		"gcr.io":              {Endpoint: &url.URL{Scheme: "https", Host: "gcr.io"}, BlobHosts: []string{"gcr.io", "googleapis.com", "pkg.dev"}},
		"quay.io":             {Endpoint: &url.URL{Scheme: "https", Host: "quay.io"}, BlobHosts: []string{"quay.io", "amazonaws.com"}},
		"registry.k8s.io":     {Endpoint: &url.URL{Scheme: "https", Host: "registry.k8s.io"}, BlobHosts: []string{"k8s.io", "pkg.dev", "googleapis.com", "amazonaws.com"}},
		"mcr.microsoft.com":   {Endpoint: &url.URL{Scheme: "https", Host: "mcr.microsoft.com"}, BlobHosts: []string{"mcr.microsoft.com", "azureedge.net", "azurefd.net"}},
		"nvcr.io":             {Endpoint: &url.URL{Scheme: "https", Host: "nvcr.io"}, TokenHosts: []string{"nvcr.io", "authn.nvidia.com"}, BlobHosts: []string{"nvcr.io", "cloudfront.net", "amazonaws.com"}},
		"lscr.io":             {Endpoint: &url.URL{Scheme: "https", Host: "lscr.io"}, TokenHosts: []string{"lscr.io", "ghcr.io"}, BlobHosts: []string{"lscr.io", "ghcr.io", "githubusercontent.com"}},
		"public.ecr.aws":      {Endpoint: &url.URL{Scheme: "https", Host: "public.ecr.aws"}, TokenHosts: []string{"public.ecr.aws"}, BlobHosts: []string{"public.ecr.aws", "amazonaws.com", "cloudfront.net"}},
		"registry.gitlab.com": {Endpoint: &url.URL{Scheme: "https", Host: "registry.gitlab.com"}, TokenHosts: []string{"gitlab.com", "registry.gitlab.com"}, BlobHosts: []string{"registry.gitlab.com", "gitlab-static.net", "googleapis.com", "amazonaws.com"}},
	}
}

func (handler *Handler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	if request.URL.Path == "/api/offline/prepare" {
		handler.prepare(writer, request)
		return
	}
	if strings.HasPrefix(request.URL.Path, "/api/offline/") {
		handler.downloadPrepared(writer, request)
		return
	}
	if request.URL.Path != "/api/offline" {
		http.NotFound(writer, request)
		return
	}
	payload, err := parsePayload(request)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err.Error())
		return
	}
	handler.stream(writer, request, payload)
}

func (handler *Handler) prepare(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", "POST")
		writeError(writer, http.StatusMethodNotAllowed, "offline prepare requires POST")
		return
	}
	payload, err := parsePayload(request)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err.Error())
		return
	}
	result := prepareResponse{}
	var digests []string
	if payload.Validate {
		images, issues := handler.resolveBatch(request.Context(), payload, false)
		if request.Context().Err() != nil {
			return
		}
		if len(issues) != 0 {
			writePreparationIssues(writer, issues)
			return
		}
		digests = result.summarize(images)
	}
	var tokenBytes [24]byte
	if _, err := rand.Read(tokenBytes[:]); err != nil {
		writeError(writer, http.StatusInternalServerError, "download token unavailable")
		return
	}
	token := hex.EncodeToString(tokenBytes[:])
	handler.plansMu.Lock()
	handler.expirePlansLocked()
	if len(handler.plans) >= 128 {
		handler.plansMu.Unlock()
		writeError(writer, http.StatusServiceUnavailable, "too many prepared downloads")
		return
	}
	deadline := handler.upstream.Now().Add(planTTL)
	result.Expires = deadline.UTC().Format(time.RFC3339Nano)
	handler.plans[token] = downloadPlan{ManifestDigests: digests, Images: append([]string(nil), payload.Images...), Platform: payload.Platform, ExplicitPlatform: payload.ExplicitPlatform, StrictPlatform: payload.StrictPlatform, CompressedLayers: payload.keepCompressedLayers(), Expires: deadline}
	handler.plansMu.Unlock()
	// Keep the prepared URL same-origin. The public authority can be rewritten
	// by any number of reverse proxies between prepare and download.
	result.URL = "/api/offline/" + token
	writer.Header().Set("Content-Type", "application/json")
	writer.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(writer).Encode(result)
}

func (handler *Handler) downloadPrepared(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		writer.Header().Set("Allow", "GET, HEAD")
		writeError(writer, http.StatusMethodNotAllowed, "prepared download requires GET or HEAD")
		return
	}
	token := strings.TrimPrefix(request.URL.Path, "/api/offline/")
	if len(token) != 48 || strings.Contains(token, "/") {
		writeError(writer, http.StatusNotFound, "download token not found")
		return
	}
	handler.plansMu.Lock()
	handler.expirePlansLocked()
	plan, found := handler.plans[token]
	if found && request.Method == http.MethodGet {
		delete(handler.plans, token)
	}
	handler.plansMu.Unlock()
	if !found {
		writeError(writer, http.StatusNotFound, "download token not found")
		return
	}
	handler.stream(writer, request, requestPayload{ManifestDigests: plan.ManifestDigests, Images: plan.Images, Platform: plan.Platform, ExplicitPlatform: plan.ExplicitPlatform, StrictPlatform: plan.StrictPlatform, CompressedLayers: &plan.CompressedLayers})
}

func (handler *Handler) expirePlansLocked() {
	now := handler.upstream.Now()
	for token, plan := range handler.plans {
		if !plan.Expires.After(now) {
			delete(handler.plans, token)
		}
	}
}

func parsePayload(request *http.Request) (requestPayload, error) {
	var payload requestPayload
	switch request.Method {
	case http.MethodGet, http.MethodHead:
		payload.Images = request.URL.Query()["image"]
		payload.Platform = request.URL.Query().Get("platform")
		if raw := request.URL.Query().Get("strict_platform"); raw != "" {
			value, err := strconv.ParseBool(raw)
			if err != nil {
				return payload, errors.New("strict_platform must be a boolean")
			}
			payload.StrictPlatform = value
		}
		if raw := request.URL.Query().Get("compressed_layers"); raw != "" {
			value, err := strconv.ParseBool(raw)
			if err != nil {
				return payload, errors.New("compressed_layers must be a boolean")
			}
			payload.CompressedLayers = &value
		}
	case http.MethodPost:
		const maxPayload = 64 << 10
		input := &io.LimitedReader{R: request.Body, N: maxPayload + 1}
		decoder := json.NewDecoder(input)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&payload); err != nil || decoder.Decode(new(any)) != io.EOF || input.N == 0 {
			return payload, errors.New("invalid offline request")
		}
		if payload.Image != "" {
			payload.Images = append(payload.Images, payload.Image)
		}
	default:
		return payload, errors.New("offline requests support GET, HEAD and POST")
	}
	if len(payload.Images) == 0 || len(payload.Images) > maxImages {
		return payload, fmt.Errorf("offline request requires 1-%d images", maxImages)
	}
	if strings.TrimSpace(payload.Platform) != "" {
		payload.ExplicitPlatform = true
	} else {
		payload.Platform = defaultPlatform
	}
	if _, err := parsePlatform(payload.Platform); err != nil {
		return payload, err
	}
	return payload, nil
}

func (handler *Handler) stream(writer http.ResponseWriter, request *http.Request, payload requestPayload) {
	resolved, issues := handler.resolveBatch(request.Context(), payload, request.Method != http.MethodHead)
	defer closeConfigSpools(resolved)
	if request.Context().Err() != nil {
		return
	}
	if len(issues) > 0 {
		writeOfflineError(writer, issues[0].Image, &issues[0])
		return
	}
	writer.Header().Set("Content-Type", "application/x-tar")
	writer.Header().Set("Content-Disposition", `attachment; filename="images.tar"`)
	writer.Header().Set("X-Content-Type-Options", "nosniff")
	writer.WriteHeader(http.StatusOK)
	if request.Method == http.MethodHead {
		return
	}
	archive := tar.NewWriter(writer)
	if err := handler.writeArchive(request.Context(), archive, writer, resolved, payload.keepCompressedLayers()); err != nil {
		panic(http.ErrAbortHandler)
	}
	if err := archive.Close(); err != nil {
		panic(http.ErrAbortHandler)
	}
}

func (handler *Handler) resolveImage(ctx context.Context, value, platformValue, pinned string, explicitPlatform bool, strictPlatform bool) (resolvedImage, error) {
	ref, err := handler.parseImageRef(value)
	if err != nil {
		return resolvedImage{}, err
	}
	entry, err := handler.rootManifest(ctx, ref, pinned)
	if err != nil {
		return resolvedImage{}, err
	}
	body := entry.Body
	var document manifestDocument
	if err := json.Unmarshal(body, &document); err != nil || document.SchemaVersion != 2 {
		return resolvedImage{}, errors.New("invalid image manifest")
	}
	wasIndex := false
	switch {
	case supportedIndexManifestType(document.MediaType):
		wasIndex = true
		if len(document.Manifests) == 0 || document.Config != (descriptor{}) || len(document.Layers) != 0 {
			return resolvedImage{}, errors.New("invalid image index document")
		}
		selected, err := selectPlatform(document.Manifests, platformValue, strictPlatform)
		if err != nil {
			return resolvedImage{}, err
		}
		body, _, err = handler.fetchManifest(ctx, ref, selected.Digest)
		if err != nil {
			return resolvedImage{}, err
		}
		// Decode the image independently: omitted fields must not retain the
		// parent index's manifests (or its schema/version metadata).
		document = manifestDocument{}
		if err := json.Unmarshal(body, &document); err != nil || document.SchemaVersion != 2 {
			return resolvedImage{}, errors.New("invalid selected manifest")
		}
		if int64(len(body)) != selected.Size {
			return resolvedImage{}, errors.New("selected manifest size mismatch")
		}
		if document.MediaType != selected.MediaType {
			return resolvedImage{}, errors.New("selected manifest media type mismatch")
		}
		if len(document.Manifests) != 0 {
			return resolvedImage{}, errors.New("selected image manifest contains index descriptors")
		}
	case supportedImageManifestType(document.MediaType):
		if len(document.Manifests) != 0 {
			return resolvedImage{}, errors.New("image manifest contains index descriptors")
		}
	default:
		return resolvedImage{}, errors.New("unsupported manifest media type")
	}
	if err := validateDescriptor(document.Config); err != nil || !supportedConfigType(document.Config.MediaType) || len(document.Layers) == 0 {
		return resolvedImage{}, errors.New("manifest lacks config or layers")
	}
	configBody, err := handler.fetchConfig(ctx, ref, document.Config)
	if err != nil {
		return resolvedImage{}, err
	}
	var config imageConfig
	if err := json.Unmarshal(configBody, &config); err != nil || config.RootFS.Type != "layers" || len(config.RootFS.DiffIDs) != len(document.Layers) {
		return resolvedImage{}, errors.New("config rootfs does not match manifest layers")
	}
	if !wasIndex && explicitPlatform && config.OS != "" && config.Architecture != "" {
		want, parseErr := parsePlatform(platformValue)
		if parseErr == nil && !platformMatches(platform{OS: strings.ToLower(config.OS), Architecture: strings.ToLower(config.Architecture), Variant: strings.ToLower(config.Variant)}, want) {
			actual := formatPlatform(platform{OS: strings.ToLower(config.OS), Architecture: strings.ToLower(config.Architecture), Variant: strings.ToLower(config.Variant)})
			return resolvedImage{}, &offlineError{
				Status:             http.StatusBadRequest,
				Code:               "PLATFORM_UNSUPPORTED",
				Message:            fmt.Sprintf("image only supports %s, not %s", actual, platformValue),
				Image:              value,
				AvailablePlatforms: []string{actual},
			}
		}
	}
	for _, diffID := range config.RootFS.DiffIDs {
		if !digestPattern.MatchString(strings.ToLower(diffID)) {
			return resolvedImage{}, errors.New("config contains invalid diff ID")
		}
	}
	paths := make([]string, len(document.Layers))
	for index, layer := range document.Layers {
		if err := validateDescriptor(layer); err != nil {
			return resolvedImage{}, err
		}
		if !supportedLayerType(layer.MediaType) || layer.Size > maxLayerBytes {
			return resolvedImage{}, errors.New("unsupported layer media type or size")
		}
		paths[index] = digestHex(layer.Digest) + "/layer.tar"
	}
	actualPlatform := ""
	if config.OS != "" && config.Architecture != "" {
		value := formatPlatform(platform{OS: config.OS, Architecture: config.Architecture, Variant: config.Variant})
		if parsed, err := parsePlatform(value); err == nil && len(value) <= 128 {
			actualPlatform = formatPlatform(parsed)
		}
	}
	return resolvedImage{ref: ref, manifestDigest: entry.Digest, actualPlatform: actualPlatform, config: document.Config, configBody: configBody, diffIDs: config.RootFS.DiffIDs, layers: document.Layers, paths: paths}, nil
}

func (handler *Handler) writeArchive(ctx context.Context, archive *tar.Writer, response http.ResponseWriter, images []resolvedImage, keepCompressed bool) error {
	type archiveManifest struct {
		Config   string   `json:"Config"`
		RepoTags []string `json:"RepoTags"`
		Layers   []string `json:"Layers"`
	}
	manifest := make([]archiveManifest, 0, len(images))
	for _, image := range images {
		var repoTags []string
		if image.ref.Tag != "" {
			repoTags = []string{image.ref.Tag}
		}
		manifest = append(manifest, archiveManifest{Config: digestHex(image.config.Digest) + ".json", RepoTags: repoTags, Layers: image.paths})
	}
	manifestBody, err := json.Marshal(manifest)
	if err != nil {
		return err
	}
	if err := writeBytes(archive, "manifest.json", manifestBody); err != nil {
		return err
	}
	written := make(map[string]bool)
	for _, image := range images {
		if !written[image.config.Digest] {
			written[image.config.Digest] = true
			if err := image.writeConfig(archive); err != nil {
				return err
			}
		}
	}
	if err := streaming.FlushFunc(response)(); err != nil && !errors.Is(err, http.ErrNotSupported) {
		return err
	}
	type verifiedLayer struct {
		diffID         string
		size           int64
		path           string
		compressedSize int64
		mediaType      string
	}
	verified := make(map[string]verifiedLayer)
	for _, image := range images {
		for index, layer := range image.layers {
			expectedDiffID := strings.ToLower(image.diffIDs[index])
			if existing, found := verified[layer.Digest]; found {
				if existing.diffID != expectedDiffID || existing.size <= 0 || existing.path != image.paths[index] || existing.compressedSize != layer.Size || existing.mediaType != layer.MediaType {
					return streaming.ErrDigestMismatch
				}
				continue
			}
			spool, size, diffID, err := handler.spoolLayer(ctx, image.ref, layer, keepCompressed)
			if err != nil {
				return err
			}
			if diffID != expectedDiffID {
				spool.Close()
				os.Remove(spool.Name())
				return streaming.ErrDigestMismatch
			}
			storedDigest := diffID
			if keepCompressed {
				storedDigest = layer.Digest
			}
			verified[layer.Digest] = verifiedLayer{diffID: diffID, size: size, path: image.paths[index], compressedSize: layer.Size, mediaType: layer.MediaType}
			written[layer.Digest] = true
			if err := archive.WriteHeader(&tar.Header{Name: image.paths[index], Mode: 0o644, Size: size, ModTime: time.Unix(0, 0)}); err != nil {
				spool.Close()
				os.Remove(spool.Name())
				return err
			}
			_, copyErr := streaming.Copy(archive, spool, streaming.CopyOptions{ExpectedLength: size, ExpectedDigest: storedDigest, Flush: streaming.FlushFunc(response)})
			closeErr := spool.Close()
			removeErr := os.Remove(spool.Name())
			if copyErr != nil {
				return copyErr
			}
			if closeErr != nil {
				return closeErr
			}
			if removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
				return removeErr
			}
		}
	}
	return nil
}

func (handler *Handler) fetchSmallObject(ctx context.Context, ref imageRef, object descriptor, maximum int64) ([]byte, error) {
	if object.Size > maximum {
		return nil, errors.New("image config exceeds size limit")
	}
	body, length, err := handler.fetchBlob(ctx, ref, object.Digest)
	if err != nil {
		return nil, err
	}
	defer body.Close()
	if length >= 0 && length != object.Size {
		return nil, streaming.ErrLengthMismatch
	}
	value, err := io.ReadAll(io.LimitReader(body, object.Size+1))
	if err != nil || int64(len(value)) != object.Size {
		return nil, streaming.ErrLengthMismatch
	}
	if digestBytes(value) != strings.ToLower(object.Digest) {
		return nil, streaming.ErrDigestMismatch
	}
	return value, nil
}

func (handler *Handler) spoolLayer(ctx context.Context, ref imageRef, layer descriptor, keepCompressed bool) (*os.File, int64, string, error) {
	body, length, err := handler.fetchBlob(ctx, ref, layer.Digest)
	if err != nil {
		return nil, 0, "", err
	}
	defer body.Close()
	if length >= 0 && length != layer.Size {
		return nil, 0, "", streaming.ErrLengthMismatch
	}
	compressed := &digestReader{reader: body, hasher: sha256.New()}
	// Use a single temporary file per layer to avoid doubling /tmp disk
	// usage. When keepCompressed is true, spool the compressed blob first,
	// verify its digest, then stream-decompress from the same file to verify
	// tar structure and uncompressed diff_id in memory.
	stored, err := os.CreateTemp("", "accelerator-layer-*.tar")
	if err != nil {
		return nil, 0, "", err
	}
	storedCleanup := func() {
		stored.Close()
		os.Remove(stored.Name())
	}
	if keepCompressed {
		written, copyErr := io.CopyBuffer(stored, io.LimitReader(compressed, maxLayerBytes+1), make([]byte, 64*1024))
		if copyErr != nil || written > maxLayerBytes {
			storedCleanup()
			return nil, 0, "", errors.New("unable to spool image layer")
		}
		if compressed.read != layer.Size || "sha256:"+hex.EncodeToString(compressed.hasher.Sum(nil)) != strings.ToLower(layer.Digest) {
			storedCleanup()
			return nil, 0, "", streaming.ErrDigestMismatch
		}
		if _, err := stored.Seek(0, io.SeekStart); err != nil {
			storedCleanup()
			return nil, 0, "", err
		}
		reader, closeReader, err := layerReader(stored, layer.MediaType)
		if err != nil {
			_ = closeReader()
			storedCleanup()
			return nil, 0, "", err
		}
		uncompressedHash := sha256.New()
		counting := &countingReader{reader: io.LimitReader(reader, maxLayerBytes+1)}
		tee := io.TeeReader(counting, uncompressedHash)
		if err := validateLayerTar(tee); err != nil {
			_ = closeReader()
			storedCleanup()
			return nil, 0, "", err
		}
		// Drain trailing tar zero blocks so the uncompressed diff_id covers
		// the full decompressed stream.
		if _, err := io.Copy(io.Discard, tee); err != nil {
			_ = closeReader()
			storedCleanup()
			return nil, 0, "", errors.New("unable to unpack image layer")
		}
		if counting.read > maxLayerBytes {
			_ = closeReader()
			storedCleanup()
			return nil, 0, "", errors.New("unable to unpack image layer")
		}
		if err := closeReader(); err != nil {
			storedCleanup()
			return nil, 0, "", err
		}
		if _, err := stored.Seek(0, io.SeekStart); err != nil {
			storedCleanup()
			return nil, 0, "", err
		}
		return stored, compressed.read, "sha256:" + hex.EncodeToString(uncompressedHash.Sum(nil)), nil
	}

	reader, closeReader, err := layerReader(compressed, layer.MediaType)
	if err != nil {
		_ = closeReader()
		storedCleanup()
		return nil, 0, "", err
	}
	uncompressedHash := sha256.New()
	written, err := io.CopyBuffer(io.MultiWriter(stored, uncompressedHash), io.LimitReader(reader, maxLayerBytes+1), make([]byte, 64*1024))
	if err != nil || written > maxLayerBytes {
		_ = closeReader()
		storedCleanup()
		return nil, 0, "", errors.New("unable to unpack image layer")
	}
	if err := closeReader(); err != nil {
		storedCleanup()
		return nil, 0, "", err
	}
	if compressed.read != layer.Size || "sha256:"+hex.EncodeToString(compressed.hasher.Sum(nil)) != strings.ToLower(layer.Digest) {
		storedCleanup()
		return nil, 0, "", streaming.ErrDigestMismatch
	}
	if _, err := stored.Seek(0, io.SeekStart); err != nil {
		storedCleanup()
		return nil, 0, "", err
	}
	if err := validateLayerTar(stored); err != nil {
		storedCleanup()
		return nil, 0, "", err
	}
	if _, err := stored.Seek(0, io.SeekStart); err != nil {
		storedCleanup()
		return nil, 0, "", err
	}
	return stored, written, "sha256:" + hex.EncodeToString(uncompressedHash.Sum(nil)), nil
}

type countingReader struct {
	reader io.Reader
	read   int64
}

func (reader *countingReader) Read(buffer []byte) (int, error) {
	count, err := reader.reader.Read(buffer)
	reader.read += int64(count)
	return count, err
}

type digestReader struct {
	reader io.Reader
	hasher hash.Hash
	read   int64
}

func (reader *digestReader) Read(buffer []byte) (int, error) {
	count, err := reader.reader.Read(buffer)
	if count > 0 {
		_, _ = reader.hasher.Write(buffer[:count])
		reader.read += int64(count)
	}
	return count, err
}

func layerReader(source io.Reader, mediaType string) (io.Reader, func() error, error) {
	switch mediaType {
	case "application/vnd.oci.image.layer.v1.tar", "application/vnd.oci.image.layer.nondistributable.v1.tar":
		return source, func() error { return nil }, nil
	case "application/vnd.oci.image.layer.v1.tar+gzip", "application/vnd.oci.image.layer.nondistributable.v1.tar+gzip", "application/vnd.docker.image.rootfs.diff.tar.gzip", "application/vnd.docker.image.rootfs.foreign.diff.tar.gzip":
		reader, err := gzip.NewReader(source)
		if err != nil {
			return nil, func() error { return nil }, err
		}
		return reader, reader.Close, nil
	case "application/vnd.oci.image.layer.v1.tar+zstd", "application/vnd.oci.image.layer.nondistributable.v1.tar+zstd":
		reader, err := zstd.NewReader(source, zstd.WithDecoderConcurrency(1), zstd.WithDecoderLowmem(true))
		if err != nil {
			return nil, func() error { return nil }, err
		}
		return reader, func() error { reader.Close(); return nil }, nil
	default:
		return nil, func() error { return nil }, errors.New("unsupported layer media type")
	}
}

func validateLayerTar(source io.Reader) error {
	reader := tar.NewReader(source)
	for {
		header, err := reader.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return errors.New("layer content is not a tar archive")
		}
		clean := path.Clean(strings.ReplaceAll(header.Name, "\\", "/"))
		if strings.HasPrefix(header.Name, "/") || clean == ".." || strings.HasPrefix(clean, "../") {
			return errors.New("layer tar contains unsafe path")
		}
	}
}

func writeBytes(archive *tar.Writer, name string, body []byte) error {
	if err := archive.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body)), ModTime: time.Unix(0, 0)}); err != nil {
		return err
	}
	_, err := archive.Write(body)
	return err
}

func (handler *Handler) parseImageRef(value string) (imageRef, error) {
	value = strings.TrimSpace(value)
	if value == "" || strings.ContainsAny(value, "?#\\") {
		return imageRef{}, errors.New("invalid image")
	}
	registry := "docker.io"
	parts := strings.Split(value, "/")
	if len(parts) > 1 && (strings.Contains(parts[0], ".") || strings.Contains(parts[0], ":")) {
		registry = strings.ToLower(parts[0])
		parts = parts[1:]
	}
	source, found := handler.sources[registry]
	if !found || len(parts) == 0 {
		return imageRef{}, &offlineError{Status: http.StatusBadGateway, Code: "REGISTRY_UNSUPPORTED", Message: "unsupported registry", Image: value}
	}
	reference := "latest"
	last := parts[len(parts)-1]
	if at := strings.LastIndex(last, "@"); at >= 0 {
		reference = strings.ToLower(last[at+1:])
		parts[len(parts)-1] = last[:at]
	} else if colon := strings.LastIndex(last, ":"); colon >= 0 {
		reference = last[colon+1:]
		parts[len(parts)-1] = last[:colon]
	}
	if registry == "docker.io" && len(parts) == 1 {
		parts = append([]string{"library"}, parts...)
	}
	for index, part := range parts {
		part = strings.ToLower(part)
		parts[index] = part
		if !namePartPattern.MatchString(part) {
			return imageRef{}, errors.New("invalid repository")
		}
	}
	if !tagPattern.MatchString(reference) && !digestPattern.MatchString(reference) {
		return imageRef{}, errors.New("invalid reference")
	}
	repository := strings.Join(parts, "/")
	tag := ""
	if tagPattern.MatchString(reference) {
		tag = registry + "/" + repository + ":" + reference
		if registry == "docker.io" {
			tag = repository + ":" + reference
		}
	}
	return imageRef{Registry: registry, Repository: repository, Reference: reference, Tag: tag, Source: source, pull: new(atomic.Pointer[pullHint])}, nil
}

func (handler *Handler) fetchManifest(ctx context.Context, ref imageRef, reference string) ([]byte, http.Header, error) {
	entry, err := handler.loadManifest(ctx, ref, reference)
	if err != nil {
		return nil, nil, err
	}
	return entry.Body, entry.Header, nil
}

func manifestKey(ref imageRef, reference string) string {
	return strings.Join([]string{"offline", ref.Registry, ref.Source.Endpoint.String(), ref.Repository, reference, manifestAccept, "anonymous"}, "\\x00")
}

func (handler *Handler) loadManifest(ctx context.Context, ref imageRef, reference string) (upstream.ManifestEntry, error) {
	return handler.upstream.Manifests().GetOrLoad(ctx, manifestKey(ref, reference), func(ctx context.Context) (upstream.Loaded[upstream.ManifestEntry], error) {
		response, err := handler.fetch(ctx, ref, "/v2/"+ref.Repository+"/manifests/"+reference, manifestAccept)
		if err != nil {
			return upstream.Loaded[upstream.ManifestEntry]{}, err
		}
		if response.StatusCode < 200 || response.StatusCode >= 300 {
			drainAndClose(response.Body)
			switch response.StatusCode {
			case http.StatusNotFound:
				return upstream.Loaded[upstream.ManifestEntry]{}, upstream.PermanentCacheError(&offlineError{Status: http.StatusNotFound, Code: "IMAGE_NOT_FOUND", Message: "image or tag not found"})
			case http.StatusUnauthorized, http.StatusForbidden:
				return upstream.Loaded[upstream.ManifestEntry]{}, upstream.PermanentCacheError(&offlineError{Status: response.StatusCode, Code: "AUTH_REQUIRED", Message: "registry authentication is required"})
			case http.StatusTooManyRequests:
				return upstream.Loaded[upstream.ManifestEntry]{}, &offlineError{Status: http.StatusTooManyRequests, Code: "UPSTREAM_RATE_LIMITED", Message: "upstream registry rate limited the request"}
			}
			if response.StatusCode >= 500 {
				return upstream.Loaded[upstream.ManifestEntry]{}, errors.New("manifest upstream temporarily unavailable")
			}
			return upstream.Loaded[upstream.ManifestEntry]{}, upstream.PermanentCacheError(errors.New("manifest request failed"))
		}
		defer response.Body.Close()
		body, err := io.ReadAll(io.LimitReader(response.Body, maxManifestBytes+1))
		if err != nil || len(body) > maxManifestBytes {
			return upstream.Loaded[upstream.ManifestEntry]{}, upstream.PermanentCacheError(errors.New("manifest too large"))
		}
		var document manifestDocument
		if err := json.Unmarshal(body, &document); err != nil || document.SchemaVersion != 2 || !supportedManifestType(document.MediaType) {
			return upstream.Loaded[upstream.ManifestEntry]{}, upstream.PermanentCacheError(errors.New("invalid manifest"))
		}
		contentType, _, parseErr := mime.ParseMediaType(response.Header.Get("Content-Type"))
		if parseErr != nil || contentType != document.MediaType {
			return upstream.Loaded[upstream.ManifestEntry]{}, upstream.PermanentCacheError(errors.New("manifest media type mismatch"))
		}
		bodyDigest := digestBytes(body)
		if digestPattern.MatchString(reference) && bodyDigest != strings.ToLower(reference) {
			return upstream.Loaded[upstream.ManifestEntry]{}, upstream.PermanentCacheError(errors.New("manifest digest mismatch"))
		}
		if advertised := strings.ToLower(response.Header.Get("Docker-Content-Digest")); advertised != "" && advertised != bodyDigest {
			return upstream.Loaded[upstream.ManifestEntry]{}, upstream.PermanentCacheError(errors.New("manifest digest header mismatch"))
		}
		ttl := time.Minute
		swr := 30 * time.Second
		sie := 5 * time.Minute
		if digestPattern.MatchString(reference) {
			ttl = 10 * time.Minute
			swr = 5 * time.Minute
			sie = 30 * time.Minute
		}
		header := response.Header.Clone()
		return upstream.Loaded[upstream.ManifestEntry]{Value: upstream.ManifestEntry{Status: response.StatusCode, Header: header, Body: body, Digest: bodyDigest}, Size: int64(len(body)), TTL: ttl, StaleWhileRevalidate: swr, StaleIfError: sie}, nil
	})
}

func (handler *Handler) fetchBlob(ctx context.Context, ref imageRef, digest string) (io.ReadCloser, int64, error) {
	response, err := handler.fetch(ctx, ref, "/v2/"+ref.Repository+"/blobs/"+digest, "application/octet-stream")
	if err != nil {
		return nil, 0, err
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		drainAndClose(response.Body)
		if response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden {
			return nil, 0, &offlineError{Status: response.StatusCode, Code: "AUTH_REQUIRED", Message: "registry authentication is required"}
		}
		return nil, 0, errors.New("blob request failed")
	}
	return response.Body, response.ContentLength, nil
}

func isBearerChallenge(value string) bool {
	trimmed := strings.TrimSpace(value)
	return len(trimmed) >= 7 && strings.EqualFold(trimmed[:7], "Bearer ")
}

func (handler *Handler) fetch(ctx context.Context, ref imageRef, requestPath, accept string) (*http.Response, error) {
	target := *ref.Source.Endpoint
	target.Path = strings.TrimSuffix(ref.Source.Endpoint.Path, "/") + requestPath
	var lease tokenLease
	var hint *pullHint
	if ref.pull != nil {
		hint = ref.pull.Load()
		if hint != nil && hint.endpoint == ref.Source.Endpoint && hint.registry == ref.Registry && hint.repository == ref.Repository {
			if entry, ok := handler.upstream.Tokens().Get(hint.key); ok && entry.ExpiresAt.After(handler.upstream.Now()) {
				lease = tokenLease{entry: entry, key: hint.key}
			}
		}
	}

	// First use normally takes an anonymous GET and the challenge response.
	// Later layers can start with the same fresh pull credential. Either
	// path has a hard ceiling of three registry attempts, including rotation.
	var challenge string
	for attempt := 1; ; attempt++ {
		var authorization string
		if lease.key != "" {
			authorization = "Bearer " + lease.entry.Value
		}
		response, err := handler.doFollowing(ctx, ref, &target, accept, authorization)
		if err != nil {
			return nil, err
		}
		if response.StatusCode != http.StatusUnauthorized {
			if response.StatusCode >= 200 && response.StatusCode < 300 && lease.key != "" && ref.pull != nil && (hint == nil || hint.key != lease.key) {
				ref.pull.CompareAndSwap(hint, &pullHint{registry: ref.Registry, repository: ref.Repository, key: lease.key, endpoint: ref.Source.Endpoint})
			}
			return response, nil
		}
		if lease.key != "" {
			handler.upstream.Tokens().CompareAndDelete(lease.key, func(current upstream.TokenEntry) bool { return current.Version == lease.entry.Version })
		}
		next := response.Header.Get("WWW-Authenticate")
		if attempt == 3 || (next != "" && !isBearerChallenge(next)) {
			return response, nil
		}
		if next != "" {
			challenge = next
		}
		if challenge == "" {
			if lease.key == "" {
				return response, nil
			}
			// A reused token was rejected without a replacement challenge.
			// Rediscover the challenge once, without sending a credential.
			drainAndClose(response.Body)
			lease = tokenLease{}
			continue
		}
		drainAndClose(response.Body)
		lease, err = handler.fetchToken(ctx, ref, challenge)
		if err != nil {
			return nil, err
		}
	}
}

func (handler *Handler) doFollowing(ctx context.Context, ref imageRef, target *url.URL, accept, authorization string) (*http.Response, error) {
	current := target
	for redirects := 0; redirects <= maxRedirects; redirects++ {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, current.String(), nil)
		if err != nil {
			return nil, err
		}
		request.Header.Set("Accept", accept)
		if authorization != "" && current.Scheme == ref.Source.Endpoint.Scheme && strings.EqualFold(current.Host, ref.Source.Endpoint.Host) {
			request.Header.Set("Authorization", authorization)
		}
		response, err := handler.upstream.Do(request, upstream.Policy{AllowHTTP: ref.Source.AllowHTTP, AllowPrivate: ref.Source.AllowPrivate})
		if err != nil {
			return nil, err
		}
		if response.StatusCode < 300 || response.StatusCode > 399 {
			return response, nil
		}
		location, err := response.Location()
		drainAndClose(response.Body)
		if err != nil || !handler.allowedRegistryRedirect(ref, location) {
			return nil, errors.New("unsafe registry redirect")
		}
		current = location
	}
	return nil, errors.New("too many registry redirects")
}

func (handler *Handler) allowedRegistryRedirect(ref imageRef, target *url.URL) bool {
	if target == nil || target.User != nil || target.Fragment != "" || (target.Scheme != "https" && !(ref.Source.AllowHTTP && target.Scheme == "http")) {
		return false
	}
	if strings.EqualFold(target.Host, ref.Source.Endpoint.Host) {
		return true
	}
	host := strings.ToLower(target.Hostname())
	for _, allowed := range ref.Source.BlobHosts {
		allowed = strings.ToLower(strings.TrimSpace(allowed))
		if allowed != "" && (host == allowed || strings.HasSuffix(host, "."+allowed)) {
			return true
		}
	}
	for _, suffix := range []string{
		"docker.io", "docker.com", "cloudflarestorage.com", "amazonaws.com",
		"googleapis.com", "pkg.dev", "quay.io", "githubusercontent.com", "k8s.io",
		"mcr.microsoft.com", "azureedge.net", "azurefd.net", "nvcr.io",
		"cloudfront.net", "ghcr.io", "lscr.io", "gitlab-static.net", "gitlab.com", "fastly.net",
	} {
		if host == suffix || strings.HasSuffix(host, "."+suffix) {
			return true
		}
	}
	return false
}

func (handler *Handler) fetchToken(ctx context.Context, ref imageRef, challenge string) (tokenLease, error) {
	realm, service, scope, err := parseChallenge(challenge)
	if err != nil {
		return tokenLease{}, err
	}
	parsed, err := url.Parse(realm)
	if err != nil || !handler.allowedTokenHost(ref, parsed) {
		return tokenLease{}, errors.New("unsafe token service")
	}
	expectedScope := "repository:" + ref.Repository + ":pull"
	if scope != "" && scope != expectedScope {
		return tokenLease{}, errors.New("unexpected token scope")
	}
	query := parsed.Query()
	query.Set("scope", expectedScope)
	if service != "" {
		query.Set("service", service)
	}
	parsed.RawQuery = query.Encode()
	cacheKey := strings.Join([]string{parsed.String(), service, expectedScope, ref.Registry, ref.Repository, "anonymous", strconv.FormatBool(ref.Source.AllowHTTP), strconv.FormatBool(ref.Source.AllowPrivate)}, "\x00")
	entry, err := handler.upstream.Tokens().GetOrLoad(ctx, cacheKey, func(ctx context.Context) (upstream.Loaded[upstream.TokenEntry], error) {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
		if err != nil {
			return upstream.Loaded[upstream.TokenEntry]{}, err
		}
		response, err := handler.upstream.Do(request, upstream.Policy{AllowHTTP: ref.Source.AllowHTTP, AllowPrivate: ref.Source.AllowPrivate})
		if err != nil {
			return upstream.Loaded[upstream.TokenEntry]{}, err
		}
		if response.StatusCode < 200 || response.StatusCode >= 300 {
			drainAndClose(response.Body)
			if response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden {
				return upstream.Loaded[upstream.TokenEntry]{}, &offlineError{Status: response.StatusCode, Code: "AUTH_REQUIRED", Message: "registry authentication is required"}
			}
			if response.StatusCode == http.StatusTooManyRequests {
				return upstream.Loaded[upstream.TokenEntry]{}, &offlineError{Status: http.StatusTooManyRequests, Code: "UPSTREAM_RATE_LIMITED", Message: "upstream registry rate limited the request"}
			}
			return upstream.Loaded[upstream.TokenEntry]{}, errors.New("token request failed")
		}
		defer response.Body.Close()
		body, err := io.ReadAll(io.LimitReader(response.Body, maxTokenBytes+1))
		if err != nil || len(body) > maxTokenBytes {
			return upstream.Loaded[upstream.TokenEntry]{}, errors.New("token response too large")
		}
		var payload struct {
			Token       string          `json:"token"`
			AccessToken string          `json:"access_token"`
			ExpiresIn   json.RawMessage `json:"expires_in"`
			IssuedAt    string          `json:"issued_at"`
		}
		if err := json.Unmarshal(body, &payload); err != nil {
			return upstream.Loaded[upstream.TokenEntry]{}, err
		}
		if payload.Token == "" {
			payload.Token = payload.AccessToken
		}
		if payload.Token == "" {
			return upstream.Loaded[upstream.TokenEntry]{}, errors.New("token is missing")
		}
		var expiresIn int64
		if len(payload.ExpiresIn) > 0 {
			_ = json.Unmarshal(payload.ExpiresIn, &expiresIn)
		}
		receivedAt := handler.upstream.Now()
		expiresAt, refreshAt, timingErr := tokenCacheTiming(receivedAt, payload.IssuedAt, expiresIn)
		if timingErr != nil {
			return upstream.Loaded[upstream.TokenEntry]{}, timingErr
		}
		ttl, swr := tokenCacheWindows(receivedAt, refreshAt, expiresAt)
		entry := handler.upstream.NewTokenEntry(payload.Token, expiresAt)
		return upstream.Loaded[upstream.TokenEntry]{Value: entry, Size: int64(len(payload.Token)), TTL: ttl, StaleWhileRevalidate: swr}, nil
	})
	if err != nil {
		return tokenLease{}, err
	}
	if !entry.ExpiresAt.After(handler.upstream.Now()) {
		handler.upstream.Tokens().CompareAndDelete(cacheKey, func(current upstream.TokenEntry) bool { return current.Version == entry.Version })
		return tokenLease{}, errors.New("token expired")
	}
	return tokenLease{entry: entry, key: cacheKey}, nil
}

func (handler *Handler) allowedTokenHost(ref imageRef, target *url.URL) bool {
	if target == nil || target.User != nil || target.Hostname() == "" || target.Fragment != "" || (target.Scheme != "https" && !(ref.Source.AllowHTTP && target.Scheme == "http")) {
		return false
	}
	if ref.Source.AllowPrivate && strings.EqualFold(target.Host, ref.Source.Endpoint.Host) {
		return true
	}
	if strings.EqualFold(target.Hostname(), ref.Source.Endpoint.Hostname()) {
		return true
	}
	for _, host := range ref.Source.TokenHosts {
		if strings.EqualFold(target.Hostname(), host) {
			return true
		}
	}
	return false
}

func parseChallenge(value string) (realm, service, scope string, err error) {
	value = strings.TrimSpace(value)
	if len(value) < 7 || !strings.EqualFold(value[:7], "Bearer ") {
		return "", "", "", errors.New("invalid bearer challenge")
	}
	for _, item := range splitComma(value[7:]) {
		key, raw, found := strings.Cut(strings.TrimSpace(item), "=")
		if !found {
			return "", "", "", errors.New("invalid bearer challenge")
		}
		decoded, decodeErr := strconv.Unquote(strings.TrimSpace(raw))
		if decodeErr != nil {
			return "", "", "", decodeErr
		}
		switch strings.ToLower(key) {
		case "realm":
			realm = decoded
		case "service":
			service = decoded
		case "scope":
			scope = decoded
		}
	}
	if realm == "" {
		return "", "", "", errors.New("bearer realm is missing")
	}
	return realm, service, scope, nil
}

func splitComma(value string) []string {
	var result []string
	start := 0
	quoted := false
	for index, character := range value {
		if character == '"' {
			quoted = !quoted
		} else if character == ',' && !quoted {
			result = append(result, value[start:index])
			start = index + 1
		}
	}
	return append(result, value[start:])
}

func selectPlatform(descriptors []descriptor, value string, strict bool) (descriptor, error) {
	want, err := parsePlatform(value)
	if err != nil {
		return descriptor{}, err
	}
	for index := range descriptors {
		candidate := descriptors[index]
		if platformMatches(candidate.Platform, want) {
			if err := validIndexDescriptor(candidate); err != nil {
				return descriptor{}, err
			}
			return candidate, nil
		}
	}
	if strict {
		available := make([]string, 0, len(descriptors))
		for _, candidate := range descriptors {
			if err := validIndexDescriptor(candidate); err == nil && candidate.Platform.OS != "" && candidate.Platform.OS != "unknown" && candidate.Platform.Architecture != "" && candidate.Platform.Architecture != "unknown" {
				available = append(available, formatPlatform(candidate.Platform))
			}
		}
		if len(available) > 0 {
			return descriptor{}, &offlineError{
				Status:             http.StatusBadRequest,
				Code:               "PLATFORM_UNSUPPORTED",
				Message:            fmt.Sprintf("requested platform %s is not available", value),
				AvailablePlatforms: available,
			}
		}
	}
	// The exact platform is not listed. Mirror indices are ordered by
	// preference, so fall back to the first descriptor that survives the
	// regular validation instead of failing the request.
	for index := range descriptors {
		candidate := descriptors[index]
		if err := validIndexDescriptor(candidate); err == nil {
			return candidate, nil
		}
	}
	return descriptor{}, errors.New("no usable platform in image index")
}

func platformMatches(candidate platform, want platform) bool {
	return strings.EqualFold(candidate.OS, want.OS) &&
		strings.EqualFold(candidate.Architecture, want.Architecture) &&
		(want.Variant == "" || strings.EqualFold(candidate.Variant, want.Variant))
}

func formatPlatform(value platform) string {
	if value.Variant != "" {
		return value.OS + "/" + value.Architecture + "/" + value.Variant
	}
	return value.OS + "/" + value.Architecture
}

func validIndexDescriptor(value descriptor) error {
	if err := validateDescriptor(value); err != nil {
		return err
	}
	if value.Size <= 0 {
		return errors.New("selected manifest descriptor size is invalid")
	}
	if !supportedImageManifestType(value.MediaType) {
		return errors.New("selected manifest descriptor media type is unsupported")
	}
	return nil
}

func parsePlatform(value string) (platform, error) {
	parts := strings.Split(strings.ToLower(value), "/")
	if len(parts) < 2 || len(parts) > 3 || !namePartPattern.MatchString(parts[0]) || !namePartPattern.MatchString(parts[1]) {
		return platform{}, errors.New("platform must be os/architecture[/variant]")
	}
	result := platform{OS: parts[0], Architecture: parts[1]}
	if len(parts) == 3 {
		if !namePartPattern.MatchString(parts[2]) {
			return platform{}, errors.New("invalid platform variant")
		}
		result.Variant = parts[2]
	}
	return result, nil
}

func validateDescriptor(value descriptor) error {
	if !digestPattern.MatchString(value.Digest) || value.Size < 0 {
		return errors.New("invalid image descriptor")
	}
	return nil
}

func supportedManifestType(value string) bool {
	switch value {
	case "application/vnd.oci.image.index.v1+json", "application/vnd.docker.distribution.manifest.list.v2+json", "application/vnd.oci.image.manifest.v1+json", "application/vnd.docker.distribution.manifest.v2+json":
		return true
	default:
		return false
	}
}

func supportedImageManifestType(value string) bool {
	return value == "application/vnd.oci.image.manifest.v1+json" || value == "application/vnd.docker.distribution.manifest.v2+json"
}

func supportedIndexManifestType(value string) bool {
	return value == "application/vnd.oci.image.index.v1+json" || value == "application/vnd.docker.distribution.manifest.list.v2+json"
}

func supportedConfigType(value string) bool {
	return value == "application/vnd.oci.image.config.v1+json" || value == "application/vnd.docker.container.image.v1+json"
}

func supportedLayerType(value string) bool {
	switch value {
	case "application/vnd.oci.image.layer.v1.tar", "application/vnd.oci.image.layer.v1.tar+gzip", "application/vnd.oci.image.layer.v1.tar+zstd", "application/vnd.oci.image.layer.nondistributable.v1.tar", "application/vnd.oci.image.layer.nondistributable.v1.tar+gzip", "application/vnd.oci.image.layer.nondistributable.v1.tar+zstd", "application/vnd.docker.image.rootfs.diff.tar.gzip", "application/vnd.docker.image.rootfs.foreign.diff.tar.gzip":
		return true
	default:
		return false
	}
}

func digestBytes(value []byte) string {
	sum := sha256.Sum256(value)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func digestHex(value string) string { return strings.TrimPrefix(strings.ToLower(value), "sha256:") }

func minDuration(left, right time.Duration) time.Duration {
	if left < right {
		return left
	}
	return right
}

func tokenCacheWindows(receivedAt, refreshAt, expiresAt time.Time) (time.Duration, time.Duration) {
	remaining := expiresAt.Sub(receivedAt)
	if remaining <= 0 {
		return 0, 0
	}
	fresh := refreshAt.Sub(receivedAt)
	if fresh <= 0 {
		fresh = minDuration(time.Nanosecond, remaining)
	}
	if fresh > remaining {
		fresh = remaining
	}
	return fresh, remaining - fresh
}

func tokenCacheTiming(receivedAt time.Time, issuedRaw string, expiresIn int64) (time.Time, time.Time, error) {
	lifetime := time.Duration(expiresIn) * time.Second
	if lifetime <= 0 {
		lifetime = time.Minute
	}
	issuedAt := receivedAt
	if issuedRaw != "" {
		parsed, err := time.Parse(time.RFC3339, issuedRaw)
		if err != nil {
			return time.Time{}, time.Time{}, errors.New("invalid token issued_at")
		}
		issuedAt = parsed
	}
	expiresAt := issuedAt.Add(lifetime)
	if !expiresAt.After(receivedAt) {
		return time.Time{}, time.Time{}, errors.New("token already expired")
	}
	refreshAt := issuedAt.Add(lifetime * 4 / 5)
	if beforeExpiry := expiresAt.Add(-30 * time.Second); beforeExpiry.Before(refreshAt) {
		refreshAt = beforeExpiry
	}
	return expiresAt, refreshAt, nil
}

func drainAndClose(body io.ReadCloser) {
	if body == nil {
		return
	}
	_, _ = io.CopyN(io.Discard, body, (64<<10)+1)
	_ = body.Close()
}

func writeOfflineError(writer http.ResponseWriter, image string, err error) {
	var typed *offlineError
	if errors.As(err, &typed) {
		payload := *typed
		if payload.Image == "" {
			payload.Image = image
		}
		status := payload.Status
		if status == 0 {
			status = http.StatusBadGateway
		}
		writer.Header().Set("Content-Type", "application/json")
		if payload.Code != "" {
			writer.Header().Set("X-Accelerator-Error-Code", payload.Code)
		}
		writer.WriteHeader(status)
		_ = json.NewEncoder(writer).Encode(payload)
		return
	}
	writer.Header().Set("Content-Type", "application/json")
	writer.Header().Set("X-Accelerator-Error-Code", "UPSTREAM_ERROR")
	writer.WriteHeader(http.StatusBadGateway)
	_ = json.NewEncoder(writer).Encode(offlineError{
		Code:    "UPSTREAM_ERROR",
		Message: "unable to resolve image manifest",
		Image:   image,
	})
}

func writeError(writer http.ResponseWriter, status int, message string) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	_, _ = fmt.Fprintf(writer, `{"error":%q}`, message)
}
