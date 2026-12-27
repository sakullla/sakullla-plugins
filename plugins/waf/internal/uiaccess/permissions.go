// Package uiaccess interprets Host-projected permissions for the WAF UI.
package uiaccess

import (
	"net/http"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

// CanWrite preserves compatibility with older Hosts that only send the
// actor. Callers must still verify that actor for every management request.
func CanWrite(request *http.Request) bool {
	allowed, present := pluginsdk.PluginCanWrite(request)
	return !present || allowed
}
