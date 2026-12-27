package imagetar

import (
	"archive/tar"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/sakullla/sakullla-plugins/plugins/accelerator-sources/internal/streaming"
	"github.com/sakullla/sakullla-plugins/plugins/accelerator-sources/internal/upstream"
)

const (
	maxBatchWorkers   = 3
	inlineConfigBytes = 512 << 10
)

type prepareResponse struct {
	URL        string   `json:"download_url"`
	Expires    string   `json:"expires_at"`
	Validated  bool     `json:"validated,omitempty"`
	LayerBytes int64    `json:"layer_bytes,omitempty"`
	Platforms  []string `json:"platforms,omitempty"`
}

// Only manifest references survive preparation. In particular, a pile of
// unclaimed download links must not retain response bodies or temporary files.
func (result *prepareResponse) summarize(images []resolvedImage) []string {
	digests := make([]string, len(images))
	result.Validated = true
	result.Platforms = make([]string, len(images))
	counted := make(map[string]bool)
	for i, image := range images {
		digests[i] = image.manifestDigest
		result.Platforms[i] = image.actualPlatform
		for _, layer := range image.layers {
			if !counted[layer.Digest] {
				counted[layer.Digest] = true
				result.LayerBytes += layer.Size
			}
		}
	}
	return digests
}

// A tag may change between preparation and download. Reuse a matching
// cached manifest, otherwise fetch the exact digest that the caller checked.
// Keep the requested tag for the Docker archive.
func (handler *Handler) rootManifest(ctx context.Context, ref imageRef, pinned string) (upstream.ManifestEntry, error) {
	if pinned == "" {
		return handler.loadManifest(ctx, ref, ref.Reference)
	}
	if entry, ok := handler.upstream.Manifests().Peek(manifestKey(ref, ref.Reference)); ok && entry.Digest == pinned {
		return entry, nil
	}
	return handler.loadManifest(ctx, ref, pinned)
}

// Resolve independent repositories concurrently, bounded per request and
// per generation. Results stay in input order, including partial failures.
func (handler *Handler) resolveBatch(ctx context.Context, payload requestPayload, keepConfigs bool) ([]resolvedImage, []offlineError) {
	images := make([]resolvedImage, len(payload.Images))
	failures := make([]error, len(images))
	work := make(chan int, len(images))
	for i := range images {
		work <- i
	}
	close(work)
	worker := func() {
		for index := range work {
			if ctx.Err() != nil {
				return
			}
			select {
			case handler.resolutionSlots <- struct{}{}:
			case <-ctx.Done():
				return
			}
			pinned := ""
			if index < len(payload.ManifestDigests) {
				pinned = payload.ManifestDigests[index]
			}
			image, err := handler.resolveImage(ctx, payload.Images[index], payload.Platform, pinned, payload.ExplicitPlatform, payload.StrictPlatform)
			if err == nil {
				if !keepConfigs {
					image.configBody = nil
					image.paths = nil
					image.diffIDs = nil
				} else if len(image.configBody) > inlineConfigBytes {
					err = image.spoolConfig()
				}
			}
			images[index], failures[index] = image, err
			<-handler.resolutionSlots
		}
	}
	var wg sync.WaitGroup
	for i := 1; i < min(len(images), maxBatchWorkers); i++ {
		wg.Go(worker)
	}
	worker()
	wg.Wait()
	var issues []offlineError
	for i, err := range failures {
		if err == nil {
			continue
		}
		issue := offlineError{Status: http.StatusBadGateway, Code: "UPSTREAM_ERROR", Message: "unable to resolve image manifest"}
		var typed *offlineError
		if errors.As(err, &typed) {
			issue = *typed
		}
		issue.Image = payload.Images[i]
		issues = append(issues, issue)
	}
	return images, issues
}

func writePreparationIssues(w http.ResponseWriter, issues []offlineError) {
	first := issues[0]
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accelerator-Error-Code", first.Code)
	status := first.Status
	if status == 0 {
		status = http.StatusBadGateway
	}
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(struct {
		offlineError
		Issues []offlineError `json:"issues"`
	}{first, issues})
}

// Configs are immutable, verified by digest and only loaded as anonymous
// registry requests. Bound their lifetime and bytes with the metadata LRU.
func (handler *Handler) fetchConfig(ctx context.Context, ref imageRef, object descriptor) ([]byte, error) {
	if object.Size > inlineConfigBytes {
		return handler.fetchSmallObject(ctx, ref, object, maxConfigBytes)
	}
	key := strings.Join([]string{"offline-config", ref.Registry, ref.Source.Endpoint.String(), ref.Repository, object.Digest, strconv.FormatInt(object.Size, 10)}, "\x00")
	entry, err := handler.upstream.Metadata().GetOrLoad(ctx, key, func(ctx context.Context) (upstream.Loaded[upstream.MetadataEntry], error) {
		data, err := handler.fetchSmallObject(ctx, ref, object, maxConfigBytes)
		if err != nil {
			return upstream.Loaded[upstream.MetadataEntry]{}, err
		}
		return upstream.Loaded[upstream.MetadataEntry]{
			Value: upstream.MetadataEntry{Body: data}, Size: int64(len(data)), TTL: planTTL,
		}, nil
	})
	return entry.Body, err
}

// Prevent a batch of 16 large configs from occupying the entire process
// memory budget before the first byte of the tar can be sent.
func (image *resolvedImage) spoolConfig() error {
	file, err := os.CreateTemp("", "accelerator-config-*.json")
	if err != nil {
		return err
	}
	image.configSpool = file
	_, err = file.Write(image.configBody)
	image.configBody = nil
	if err != nil {
		return err
	}
	_, err = file.Seek(0, 0)
	return err
}

func (image *resolvedImage) writeConfig(archive *tar.Writer) error {
	name := digestHex(image.config.Digest) + ".json"
	if image.configSpool == nil {
		return writeBytes(archive, name, image.configBody)
	}
	if err := archive.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: image.config.Size, ModTime: time.Unix(0, 0)}); err != nil {
		return err
	}
	_, err := streaming.Copy(archive, image.configSpool, streaming.CopyOptions{ExpectedLength: image.config.Size, ExpectedDigest: image.config.Digest})
	return err
}

func closeConfigSpools(images []resolvedImage) {
	for i := range images {
		if file := images[i].configSpool; file != nil {
			_ = file.Close()
			_ = os.Remove(file.Name())
			images[i].configSpool = nil
		}
	}
}
