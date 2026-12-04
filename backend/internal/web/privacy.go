package web

import (
	"net/http"

	"github.com/gtsteffaniak/filebrowser/backend/pkg/settings"
)

// privateCacheControl returns "private, no-store" when server.privacy.noStoreResponses
// is enabled, instructing browsers not to persist responses to disk cache.
// Otherwise it returns defaultValue unchanged.
func privateCacheControl(defaultValue string) string {
	if settings.Config.Server.Privacy.NoStoreResponses {
		return "private, no-store"
	}
	return defaultValue
}

// applyNoStoreJSONHeader sets Cache-Control: private, no-store on JSON API
// responses when server.privacy.noStoreResponses is enabled.
func applyNoStoreJSONHeader(w http.ResponseWriter) {
	if !settings.Config.Server.Privacy.NoStoreResponses {
		return
	}
	if w.Header().Get("Cache-Control") == "" {
		w.Header().Set("Cache-Control", "private, no-store")
	}
}

// redactLogURL omits query parameters (such as ?path=...&source=...) from logged URLs
// when server.privacy.redactLogPaths is enabled.
func redactLogURL(r *http.Request) string {
	if r == nil || r.URL == nil {
		return ""
	}
	if settings.Config.Server.Privacy.RedactLogPaths {
		return r.URL.Path
	}
	if r.URL.RawQuery != "" {
		return r.URL.Path + "?" + redactAccessToken(r.URL.RawQuery)
	}
	return r.URL.Path
}

// redactLogIdentifier replaces a filename or path with "[redacted]" when
// server.privacy.redactLogPaths is enabled.
func redactLogIdentifier(val string) string {
	if settings.Config.Server.Privacy.RedactLogPaths {
		return "[redacted]"
	}
	return val
}
