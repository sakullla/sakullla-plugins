// Package web owns the embedded accelerator-sources user interface.
package web

import (
	"embed"
	"net/http"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
	"github.com/sakullla/sakullla-plugins/internal/ui/assetcache"
)

//go:embed static/*
var assets embed.FS

var bundle = assetcache.New(assets, "static")

type Handler struct{}

func NewHandler() *Handler { return &Handler{} }

func (*Handler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	pluginsdk.SetPluginUIResponseHeaders(writer.Header())
	if !bundle.Serve(writer, request) {
		http.NotFound(writer, request)
	}
}
