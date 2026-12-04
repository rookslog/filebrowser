package indexing

import (
	"os"
	"path/filepath"
	"testing"

	dbsql "github.com/gtsteffaniak/filebrowser/backend/internal/database/sql"
	"github.com/gtsteffaniak/filebrowser/backend/pkg/indexing/iteminfo"
	"github.com/gtsteffaniak/filebrowser/backend/pkg/settings"
)

func setupUnindexedPreviewTestIndex(t *testing.T, root string) (*Index, *dbsql.IndexDB) {
	t.Helper()

	prevCacheDir := settings.Config.Server.CacheDir
	settings.Config.Server.CacheDir = t.TempDir()
	t.Cleanup(func() {
		settings.Config.Server.CacheDir = prevCacheDir
	})

	prevVideoMap := settings.Config.Integrations.Media.Convert.VideoPreview
	prevImageMap := settings.Config.Integrations.Media.Convert.ImagePreview
	prevFFmpegAvail := settings.Env.FFmpegAvailable

	tTrue := true
	tFalse := false
	settings.Config.Integrations.Media.Convert.VideoPreview = map[settings.VideoPreviewType]*bool{
		settings.MP4VideoPreview: &tTrue,
		settings.MKVVideoPreview: &tFalse,
	}
	settings.Config.Integrations.Media.Convert.ImagePreview = map[settings.ImagePreviewType]*bool{
		settings.HEICImagePreview: &tFalse,
	}
	settings.Env.FFmpegAvailable = true
	t.Cleanup(func() {
		settings.Config.Integrations.Media.Convert.VideoPreview = prevVideoMap
		settings.Config.Integrations.Media.Convert.ImagePreview = prevImageMap
		settings.Env.FFmpegAvailable = prevFFmpegAvail
	})

	db, _, err := dbsql.NewIndexDB("test_unindexed_previews", "OFF", 1000, 32, true)
	if err != nil {
		t.Fatalf("failed to create test index db: %v", err)
	}
	t.Cleanup(func() {
		db.Close()
	})

	idx := &Index{
		Source: settings.Source{
			Name: "test_unindexed_previews",
			Path: root,
			Config: settings.SourceConfig{
				UseLogicalSize: true,
				ResolvedRules: settings.ResolvedRulesConfig{
					IndexingDisabled: true,
					FolderPaths: map[string]settings.ConditionalRule{
						"/": {FolderPath: "/", Viewable: true},
					},
				},
			},
		},
		db:                  db,
		scanUpdatedPaths:    make(map[string]bool),
		folderSizes:         make(map[string]uint64),
		folderSizesUnsynced: make(map[string]struct{}),
	}
	return idx, db
}

func TestGetFileInfo_UnindexedSourceComputesMetadataOnlyPreviewsWithoutPersisting(t *testing.T) {
	root := t.TempDir()

	// Synthetic fixtures: supported image, enabled video, disabled video, audio, empty file, unsupported file, subfolder with image.
	filesToCreate := map[string][]byte{
		"canary-photo.jpg":    []byte("\xff\xd8\xff\xe0synthetic-jpeg-data"),
		"canary-clip.mp4":     []byte("synthetic-mp4-data"),
		"canary-disabled.mkv": []byte("synthetic-mkv-data"),
		"canary-track.mp3":    []byte("ID3\x03\x00\x00\x00\x00\x00\x20APICsynthetic-audio"),
		"canary-empty.jpg":    {},
		"canary-raw.bin":      []byte("synthetic-binary-blob"),
	}
	for name, data := range filesToCreate {
		if err := os.WriteFile(filepath.Join(root, name), data, 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	subDir := filepath.Join(root, "canary-subdir")
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatalf("mkdir subdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(subDir, "nested.jpg"), []byte("\xff\xd8\xff\xe0nested"), 0o644); err != nil {
		t.Fatalf("write nested.jpg: %v", err)
	}

	idx, db := setupUnindexedPreviewTestIndex(t, root)

	listing, err := idx.GetFileInfo(FileInfoRequest{
		IndexPath:         "/",
		Expand:            true,
		SkipExtendedAttrs: false,
	})
	if err != nil {
		t.Fatalf("GetFileInfo(/): %v", err)
	}

	byName := make(map[string]iteminfo.ExtendedItemInfo, len(listing.Files))
	for _, f := range listing.Files {
		byName[f.Name] = f
	}

	wantPreview := map[string]bool{
		"canary-photo.jpg":    true,
		"canary-clip.mp4":     true,
		"canary-disabled.mkv": false, // disabled in server video preview config
		"canary-track.mp3":    false, // metadata-only mode skips audio file opens
		"canary-empty.jpg":    false, // zero-byte files are never previewable
		"canary-raw.bin":      false, // unsupported format
	}
	for name, want := range wantPreview {
		got, ok := byName[name]
		if !ok {
			t.Fatalf("expected file %q in listing", name)
		}
		if got.HasPreview != want {
			t.Errorf("file %q: HasPreview = %v, want %v (type=%q, size=%d)", name, got.HasPreview, want, got.Type, got.Size)
		}
	}

	// Subfolders must NOT trigger recursive inspection or claim folder previews when unindexed.
	if len(listing.Folders) != 1 || listing.Folders[0].Name != "canary-subdir" {
		t.Fatalf("expected single folder canary-subdir, got %+v", listing.Folders)
	}
	if listing.Folders[0].HasPreview {
		t.Errorf("expected unindexed subfolder HasPreview=false, got true")
	}

	// Verify zero rows were persisted to the index database.
	if _, exists := idx.GetMetadataInfo("/", true, false); exists {
		t.Errorf("expected no index DB metadata for unindexed source root")
	}
	if children, err := db.GetDirectoryChildren(idx.Name, "/"); err != nil {
		t.Fatalf("GetDirectoryChildren: %v", err)
	} else if len(children) != 0 {
		t.Errorf("expected 0 persisted index rows for unindexed source, got %d", len(children))
	}
	if _, ok := idx.GetFolderSize("/"); ok {
		t.Errorf("expected no in-memory folder size entry for unindexed source")
	}
}

func TestGetFileInfo_UnindexedRespectsExplicitSkipExtendedAttrs(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "photo.jpg"), []byte("\xff\xd8\xff\xe0jpeg"), 0o644); err != nil {
		t.Fatal(err)
	}

	idx, _ := setupUnindexedPreviewTestIndex(t, root)

	listing, err := idx.GetFileInfo(FileInfoRequest{
		IndexPath:         "/",
		Expand:            true,
		SkipExtendedAttrs: true,
	})
	if err != nil {
		t.Fatalf("GetFileInfo(/): %v", err)
	}
	if len(listing.Files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(listing.Files))
	}
	if listing.Files[0].HasPreview {
		t.Errorf("expected HasPreview=false when caller explicitly requests SkipExtendedAttrs=true")
	}
}

func TestSetFilePreviewFlagsMetadataOnly_SizeAndRawRules(t *testing.T) {
	large := iteminfo.LargeFileSizeThreshold + 1
	tests := []struct {
		name string
		item iteminfo.ItemInfo
		want bool
	}{
		{"small jpeg", iteminfo.ItemInfo{Name: "a.jpg", Type: "image/jpeg", Size: 1024}, true},
		{"oversized jpeg", iteminfo.ItemInfo{Name: "big.jpg", Type: "image/jpeg", Size: int64(large)}, false},
		{"oversized raw", iteminfo.ItemInfo{Name: "big.dng", Type: "image/x-adobe-dng", Size: int64(large)}, true},
		{"zero byte jpeg", iteminfo.ItemInfo{Name: "empty.jpg", Type: "image/jpeg", Size: 0}, false},
		{"audio skipped without file open", iteminfo.ItemInfo{Name: "song.mp3", Type: "audio/mpeg", Size: 4096}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info := tt.item
			setFilePreviewFlagsMetadataOnly(&info)
			if info.HasPreview != tt.want {
				t.Errorf("HasPreview = %v, want %v", info.HasPreview, tt.want)
			}
		})
	}
}

// CI workflow trigger after enabling fork Actions.
