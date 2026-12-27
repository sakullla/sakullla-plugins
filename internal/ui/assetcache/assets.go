// Package assetcache prepares static representations for the public SDK's
// UI asset handler. It never caches API responses or request-specific data.
package assetcache

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"net/http"
	"path"
	"strconv"
	"strings"
	"sync"

	sdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

type Bundle struct {
	source fs.FS
	root   string
	index  func() map[string]asset
}

type asset struct {
	version string
	html    []byte
	gzip    []byte
	gzipTag string
	group   *assetGroup
}

// New is cheap for agents that never serve the management page. The first
// asset request builds a single immutable index shared by all instances.
func New(source fs.FS, root string, groups ...Group) *Bundle {
	return &Bundle{source: source, root: root, index: sync.OnceValue(func() map[string]asset { return build(source, root, groups) })}
}

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func build(source fs.FS, root string, groups []Group) map[string]asset {
	entries, err := fs.ReadDir(source, root)
	if err != nil {
		return nil
	}
	items := make(map[string]asset, len(entries))
	var out bytes.Buffer
	encoder := gzip.NewWriter(&out)
	encode := func(data []byte) asset {
		file := asset{version: digest(data)}
		out.Reset()
		encoder.Reset(&out)
		_, _ = encoder.Write(data)
		_ = encoder.Close()
		if out.Len() < len(data) {
			file.gzip = bytes.Clone(out.Bytes())
			file.gzipTag = digest(file.gzip)
		}
		return file
	}
	data, err := fs.ReadFile(source, path.Join(root, "index.html"))
	if err != nil {
		return nil
	}
	page := string(data)
	grouped := make(map[string]bool)
	for _, spec := range groups {
		group, start, end := spec.find(source, root, page)
		if group == nil {
			continue
		}
		raw, err := group.read(source, root)
		if err != nil {
			continue
		}
		file := encode(raw)
		file.group = group
		items[spec.Name] = file
		page = page[:start] + group.tag(spec.Name) + page[end:]
		// Leave the original routes to the SDK without a second gzip copy.
		for _, name := range group.names {
			grouped[name] = true
		}
	}
	for _, entry := range entries {
		name := entry.Name()
		if grouped[name] || !entry.Type().IsRegular() || (path.Ext(name) != ".css" && path.Ext(name) != ".js") {
			continue
		}
		data, err := fs.ReadFile(source, path.Join(root, name))
		if err != nil {
			return nil
		}
		items[name] = encode(data)
	}
	// Only rewrite references to known sibling files, preserving relative
	// mount points as well as the standalone accelerator's absolute paths.
	var refs []string
	for name, file := range items {
		attr := `src="`
		if path.Ext(name) == ".css" {
			attr = `href="`
		}
		for _, prefix := range []string{attr, attr + "/"} {
			ref := prefix + name
			refs = append(refs, ref+`"`, ref+"?v="+file.version+`"`)
		}
	}
	var html bytes.Buffer
	_, _ = strings.NewReplacer(refs...).WriteString(&html, page)
	index := encode(html.Bytes())
	index.html = html.Bytes()
	items["index.html"] = index
	return items
}

// Serve leaves routing, method checks, ranges and HTTP preconditions to the
// SDK. HTML must always revalidate, including when just one script changed.
func (b *Bundle) Serve(w http.ResponseWriter, r *http.Request) bool {
	name := strings.TrimPrefix(r.URL.Path, "/")
	if name == "" {
		name = "index.html"
	}
	if strings.Contains(name, "/") {
		return sdk.ServePluginUIAsset(w, r, b.source, b.root)
	}
	file, ok := b.index()[name]
	if !ok {
		return sdk.ServePluginUIAsset(w, r, b.source, b.root)
	}
	if file.group != nil {
		// Let the SDK resolve permissions, media type and metadata from the
		// first real sibling, with the group's representation and size below.
		r = withPath(r, "/"+file.group.names[0])
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return sdk.ServePluginUIAsset(w, r, b.source, b.root)
	}
	if name == "index.html" && r.URL.Path != "/" {
		r = withPath(r, "/")
	}
	header := w.Header()
	header.Set("Cache-Control", "private, no-cache")
	if name != "index.html" && r.URL.RawQuery == "v="+file.version {
		header.Set("Cache-Control", "private, max-age=31536000, immutable")
	}
	body, tag := file.html, file.version
	if file.gzip != nil {
		header.Add("Vary", "Accept-Encoding")
		if r.Header.Get("Range") == "" && acceptsGzip(r.Header.Values("Accept-Encoding")) {
			header.Set("Content-Encoding", "gzip")
			body, tag = file.gzip, file.gzipTag
		}
	}
	if file.group != nil {
		name = file.group.names[0]
		if body == nil {
			var err error
			body, err = file.group.read(b.source, b.root)
			if err != nil {
				http.Error(w, "asset unavailable", http.StatusInternalServerError)
				return true
			}
		}
	}
	header.Set("ETag", `"`+tag+`"`)
	source := b.source
	if body != nil {
		source = representation{FS: b.source, name: path.Join(b.root, name), data: body}
	}
	return sdk.ServePluginUIAsset(w, r, source, b.root)
}

func withPath(r *http.Request, target string) *http.Request {
	copyReq := new(http.Request)
	*copyReq = *r
	url := *r.URL
	url.Path, url.RawPath = target, ""
	copyReq.URL = &url
	return copyReq
}

// ServeFile supports the DoH page's prefixed mounts. The caller resolves
// the route to a fixed embedded file before this adapter is invoked.
func (b *Bundle) ServeFile(w http.ResponseWriter, r *http.Request, name string) bool {
	return b.Serve(w, withPath(r, "/"+path.Base(name)))
}

func acceptsGzip(headers []string) bool {
	wildcard := false
	for _, line := range headers {
		for item := range strings.SplitSeq(line, ",") {
			name, params, hasParams := strings.Cut(item, ";")
			name = strings.TrimSpace(name)
			if name != "*" && !strings.EqualFold(name, "gzip") {
				continue
			}
			accepted := true
			if hasParams {
				key, value, _ := strings.Cut(params, "=")
				q, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
				accepted = strings.EqualFold(strings.TrimSpace(key), "q") && err == nil && q > 0 && q <= 1
			}
			if name != "*" {
				return accepted
			}
			wildcard = accepted
		}
	}
	return wildcard
}

// The SDK opens a new seekable file per request. Only the rewritten page
// and compressed bytes need an alternate reader; raw assets stay embedded.
type representation struct {
	fs.FS
	name string
	data []byte
}

func (r representation) Open(name string) (fs.File, error) {
	if name != r.name {
		return r.FS.Open(name)
	}
	info, err := fs.Stat(r.FS, name)
	if err != nil {
		return nil, err
	}
	return &assetFile{Reader: bytes.NewReader(r.data), FileInfo: info}, nil
}

type assetFile struct {
	*bytes.Reader
	fs.FileInfo
}

func (f *assetFile) Stat() (fs.FileInfo, error) { return f, nil }
func (f *assetFile) Size() int64                { return f.Reader.Size() }
func (f *assetFile) Close() error               { return nil }
