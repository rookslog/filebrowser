package web

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gtsteffaniak/filebrowser/backend/pkg/settings"
)

func TestPrivateCacheControlAndRenderJSONNoStore(t *testing.T) {
	prev := settings.Config.Server.Privacy
	t.Cleanup(func() {
		settings.Config.Server.Privacy = prev
	})

	// Default behavior: unchanged.
	settings.Config.Server.Privacy.NoStoreResponses = false
	if got := privateCacheControl("private"); got != "private" {
		t.Fatalf("default privateCacheControl(private) = %q, want %q", got, "private")
	}
	if got := privateCacheControl("private, no-cache"); got != "private, no-cache" {
		t.Fatalf("default privateCacheControl(private, no-cache) = %q, want %q", got, "private, no-cache")
	}

	req := httptest.NewRequest(http.MethodGet, "/api/resources?path=/canary.jpg", nil)
	rec := httptest.NewRecorder()
	if _, err := RenderJSON(rec, req, map[string]string{"name": "canary.jpg"}); err != nil {
		t.Fatalf("RenderJSON default: %v", err)
	}
	if got := rec.Header().Get("Cache-Control"); got != "" {
		t.Fatalf("expected empty Cache-Control on default RenderJSON, got %q", got)
	}

	// NoStoreResponses enabled.
	settings.Config.Server.Privacy.NoStoreResponses = true
	if got := privateCacheControl("private"); got != "private, no-store" {
		t.Fatalf("noStore privateCacheControl(private) = %q, want %q", got, "private, no-store")
	}
	if got := privateCacheControl("private, no-cache"); got != "private, no-store" {
		t.Fatalf("noStore privateCacheControl(private, no-cache) = %q, want %q", got, "private, no-store")
	}

	rec2 := httptest.NewRecorder()
	if _, err := RenderJSON(rec2, req, map[string]string{"name": "canary.jpg"}); err != nil {
		t.Fatalf("RenderJSON noStore: %v", err)
	}
	if got := rec2.Header().Get("Cache-Control"); got != "private, no-store" {
		t.Fatalf("expected Cache-Control %q on RenderJSON with noStoreResponses, got %q", "private, no-store", got)
	}
}

func TestRedactLogHelpers(t *testing.T) {
	prev := settings.Config.Server.Privacy
	t.Cleanup(func() {
		settings.Config.Server.Privacy = prev
	})

	req := httptest.NewRequest(http.MethodGet, "/api/resources/preview?source=vault&path=/secret-canary-42.jpg", nil)

	settings.Config.Server.Privacy.RedactLogPaths = false
	if got := redactLogURL(req); got != "/api/resources/preview?source=vault&path=/secret-canary-42.jpg" {
		t.Fatalf("default redactLogURL = %q", got)
	}
	if got := redactLogIdentifier("secret-canary-42.jpg"); got != "secret-canary-42.jpg" {
		t.Fatalf("default redactLogIdentifier = %q", got)
	}

	settings.Config.Server.Privacy.RedactLogPaths = true
	if got := redactLogURL(req); got != "/api/resources/preview" {
		t.Fatalf("redacted redactLogURL = %q, want /api/resources/preview", got)
	}
	if got := redactLogIdentifier("secret-canary-42.jpg"); got != "[redacted]" {
		t.Fatalf("redacted redactLogIdentifier = %q, want [redacted]", got)
	}
}

// CI workflow trigger after enabling fork Actions.
