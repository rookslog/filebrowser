package diskcache

import (
	"bytes"
	"context"
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestMemoryCache_StoreLoadDeleteAndClear(t *testing.T) {
	ctx := context.Background()
	c := NewMemoryCache(1024, time.Minute)

	payload := []byte("synthetic-preview-jpeg-bytes")
	if err := c.Store(ctx, "k1", payload); err != nil {
		t.Fatalf("Store: %v", err)
	}
	// Mutating caller slice must not affect cached copy.
	payload[0] = 'X'

	got, ok, err := c.Load(ctx, "k1")
	if err != nil || !ok {
		t.Fatalf("Load(k1): ok=%v err=%v", ok, err)
	}
	if !bytes.Equal(got, []byte("synthetic-preview-jpeg-bytes")) {
		t.Fatalf("unexpected cached value: %q", got)
	}

	if err := c.Delete(ctx, "k1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, ok, _ := c.Load(ctx, "k1"); ok {
		t.Fatal("expected k1 to be absent after Delete")
	}

	_ = c.Store(ctx, "k2", []byte("abc"))
	_ = c.Store(ctx, "k3", []byte("def"))
	c.Clear()
	if c.Len() != 0 || c.SizeBytes() != 0 {
		t.Fatalf("expected empty cache after Clear, len=%d bytes=%d", c.Len(), c.SizeBytes())
	}
}

func TestMemoryCache_LRUEvictionAndOversizedItem(t *testing.T) {
	ctx := context.Background()
	c := NewMemoryCache(10, 0)

	_ = c.Store(ctx, "a", []byte("12345")) // 5 bytes
	_ = c.Store(ctx, "b", []byte("67890")) // 10 bytes total

	// Access "a" so "b" becomes LRU.
	if _, ok, _ := c.Load(ctx, "a"); !ok {
		t.Fatal("expected a to exist")
	}

	// Store "c" (4 bytes) -> must evict "b", keeping "a" and "c" (9 bytes).
	_ = c.Store(ctx, "c", []byte("abcd"))
	if _, ok, _ := c.Load(ctx, "b"); ok {
		t.Fatal("expected b to be evicted as LRU")
	}
	if _, ok, _ := c.Load(ctx, "a"); !ok {
		t.Fatal("expected a to remain")
	}
	if _, ok, _ := c.Load(ctx, "c"); !ok {
		t.Fatal("expected c to remain")
	}
	if c.SizeBytes() != 9 {
		t.Fatalf("expected SizeBytes=9, got %d", c.SizeBytes())
	}

	// Item larger than maxBytes is silently skipped without evicting existing items.
	_ = c.Store(ctx, "huge", bytes.Repeat([]byte("z"), 11))
	if _, ok, _ := c.Load(ctx, "huge"); ok {
		t.Fatal("expected oversized item not to be stored")
	}
	if c.SizeBytes() != 9 {
		t.Fatalf("expected existing entries preserved after oversized Store, got %d bytes", c.SizeBytes())
	}
}

func TestMemoryCache_TTLExpiry(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	c := NewMemoryCache(1024, 5*time.Second)
	c.now = func() time.Time { return now }

	_ = c.Store(ctx, "ephemeral", []byte("secret-thumb"))
	if _, ok, _ := c.Load(ctx, "ephemeral"); !ok {
		t.Fatal("expected entry before TTL expiry")
	}

	now = now.Add(6 * time.Second)
	if _, ok, _ := c.Load(ctx, "ephemeral"); ok {
		t.Fatal("expected entry to expire after TTL")
	}
	if c.Len() != 0 || c.SizeBytes() != 0 {
		t.Fatalf("expected expired entry reclaimed, len=%d bytes=%d", c.Len(), c.SizeBytes())
	}
}

func TestMemoryCache_ConcurrentAccess(t *testing.T) {
	ctx := context.Background()
	c := NewMemoryCache(4096, time.Minute)
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				k := fmt.Sprintf("k-%d-%d", id, i%16)
				_ = c.Store(ctx, k, bytes.Repeat([]byte{byte(id)}, 64))
				_, _, _ = c.Load(ctx, k)
				if i%5 == 0 {
					_ = c.Delete(ctx, k)
				}
			}
		}(g)
	}
	wg.Wait()
	if c.SizeBytes() > 4096 {
		t.Fatalf("cache exceeded maxBytes: %d", c.SizeBytes())
	}
}
