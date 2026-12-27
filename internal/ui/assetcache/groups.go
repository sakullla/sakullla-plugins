package assetcache

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"path"
	"strings"
)

// Group opts a known sequence of sibling stylesheets or deferred classic
// scripts into a single versioned request. Only use it for files that can
// share one stylesheet or script scope. The page defines execution order.
type Group struct {
	Name, First, Last string
}

type assetGroup struct {
	names                     []string
	prefix, suffix, separator string
	size                      int64
}

func (g *assetGroup) tag(name string) string {
	// The deferred entry points can download alongside the pre-paint
	// script and stylesheet without changing script execution order.
	if path.Ext(name) == ".js" {
		return g.prefix + name + `" defer fetchpriority="high"></script>`
	}
	return g.prefix + name + g.suffix
}

// Keep each identity representation below the host UI response cap. A
// changed tag, intervening markup, missing file or oversize group simply
// leaves the original individual references in place.
const maxGroupBytes = 1 << 20

func (spec Group) find(source fs.FS, root, page string) (*assetGroup, int, int) {
	ext := path.Ext(spec.Name)
	valid := func(name string) bool {
		return fs.ValidPath(name) && !strings.ContainsAny(name, `/\"?#`) && path.Ext(name) == ext
	}
	if !valid(spec.Name) || !valid(spec.First) || !valid(spec.Last) {
		return nil, 0, 0
	}
	if _, err := fs.Stat(source, path.Join(root, spec.Name)); !errors.Is(err, fs.ErrNotExist) {
		return nil, 0, 0
	}
	g := &assetGroup{}
	switch ext {
	case ".css":
		g.prefix, g.suffix, g.separator = `<link rel="stylesheet" href="`, `">`, "\n"
	case ".js":
		g.prefix, g.suffix, g.separator = `<script src="`, `" defer></script>`, "\n;\n"
	default:
		return nil, 0, 0
	}
	start := strings.Index(page, g.prefix+spec.First+g.suffix)
	if start < 0 {
		return nil, 0, 0
	}
	for pos := start; pos < len(page); {
		rest, ok := strings.CutPrefix(page[pos:], g.prefix)
		if !ok {
			break
		}
		name, tail, ok := strings.Cut(rest, g.suffix)
		if !ok || !valid(name) {
			break
		}
		info, err := fs.Stat(source, path.Join(root, name))
		if err != nil || !info.Mode().IsRegular() {
			break
		}
		if len(g.names) != 0 {
			g.size += int64(len(g.separator))
		}
		g.size += info.Size()
		if g.size >= maxGroupBytes {
			break
		}
		g.names = append(g.names, name)
		if name == spec.Last {
			return g, start, len(page) - len(tail)
		}
		pos = len(page) - len(strings.TrimLeft(tail, " \r\n\t"))
	}
	return nil, 0, 0
}

// Only gzip bytes stay resident. An identity/range request materializes
// one bounded response directly from the embedded files.
func (g *assetGroup) read(source fs.FS, root string) ([]byte, error) {
	var out bytes.Buffer
	out.Grow(int(g.size) + bytes.MinRead)
	for i, name := range g.names {
		if i > 0 {
			out.WriteString(g.separator)
		}
		f, err := source.Open(path.Join(root, name))
		if err != nil {
			return nil, err
		}
		_, err = io.Copy(&out, io.LimitReader(f, maxGroupBytes-int64(out.Len())))
		f.Close()
		if err != nil {
			return nil, err
		}
	}
	if int64(out.Len()) != g.size {
		return nil, io.ErrUnexpectedEOF
	}
	return out.Bytes(), nil
}
