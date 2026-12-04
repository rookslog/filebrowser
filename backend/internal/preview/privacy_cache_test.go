package preview

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/gtsteffaniak/filebrowser/backend/internal/adapters/fs/diskcache"
	"github.com/gtsteffaniak/filebrowser/backend/pkg/settings"
)

func TestNewPreviewGenerator_MemoryAndNoneCacheModesWriteNoDiskCache(t *testing.T) {
	prevPrivacy := settings.Config.Server.Privacy
	t.Cleanup(func() {
		settings.Config.Server.Privacy = prevPrivacy
	})

	t.Run("memory mode uses bounded MemoryCache and creates no diskcache dir", func(t *testing.T) {
		cacheDir := t.TempDir()
		settings.Config.Server.Privacy = settings.PrivacyConfig{
			PreviewCacheMode:      settings.PreviewCacheModeMemory,
			MemoryCacheMaxSizeMB:  1,
			MemoryCacheTTLSeconds: 60,
		}

		svc := NewPreviewGenerator(1, cacheDir)
		mc, ok := svc.fileCache.(*diskcache.MemoryCache)
		if !ok {
			t.Fatalf("expected *diskcache.MemoryCache, got %T", svc.fileCache)
		}

		if err := mc.Store(context.Background(), "canary-key", []byte("synthetic-thumb-bytes")); err != nil {
			t.Fatalf("Store: %v", err)
		}
		if _, err := os.Stat(filepath.Join(cacheDir, "diskcache")); !os.IsNotExist(err) {
			t.Fatalf("expected no diskcache directory in memory mode, stat err=%v", err)
		}
		if mc.Len() != 1 {
			t.Fatalf("expected 1 cached entry in memory, got %d", mc.Len())
		}
	})

	t.Run("none mode uses NoOp cache and creates no diskcache dir", func(t *testing.T) {
		cacheDir := t.TempDir()
		settings.Config.Server.Privacy = settings.PrivacyConfig{
			PreviewCacheMode: settings.PreviewCacheModeNone,
		}

		svc := NewPreviewGenerator(1, cacheDir)
		if _, ok := svc.fileCache.(*diskcache.NoOp); !ok {
			t.Fatalf("expected *diskcache.NoOp, got %T", svc.fileCache)
		}
		if _, err := os.Stat(filepath.Join(cacheDir, "diskcache")); !os.IsNotExist(err) {
			t.Fatalf("expected no diskcache directory in none mode, stat err=%v", err)
		}
	})
}
