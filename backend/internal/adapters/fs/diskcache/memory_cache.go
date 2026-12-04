package diskcache

import (
	"container/list"
	"context"
	"sync"
	"time"
)

type memoryCacheEntry struct {
	key       string
	value     []byte
	expiresAt time.Time
}

// MemoryCache is a bounded, LRU-evicting, TTL-expiring in-memory implementation
// of diskcache.Interface. It never writes preview blobs to disk and zeroes
// cached byte slices on eviction, expiry, deletion, or Clear (best-effort in Go).
type MemoryCache struct {
	mu       sync.Mutex
	maxBytes int64
	curBytes int64
	ttl      time.Duration
	now      func() time.Time
	items    map[string]*list.Element
	lru      *list.List
}

// NewMemoryCache creates an in-memory cache bounded to maxBytes with optional TTL.
// If maxBytes <= 0, Store becomes a no-op. If ttl <= 0, entries do not expire by time.
func NewMemoryCache(maxBytes int64, ttl time.Duration) *MemoryCache {
	return &MemoryCache{
		maxBytes: maxBytes,
		ttl:      ttl,
		now:      time.Now,
		items:    make(map[string]*list.Element),
		lru:      list.New(),
	}
}

func (m *MemoryCache) Store(_ context.Context, key string, value []byte) error {
	if m.maxBytes <= 0 {
		return nil
	}
	size := int64(len(value))
	if size > m.maxBytes {
		return nil
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	now := m.now()
	m.purgeExpiredLocked(now)

	if elem, ok := m.items[key]; ok {
		m.removeElementLocked(elem)
	}

	for m.curBytes+size > m.maxBytes {
		back := m.lru.Back()
		if back == nil {
			break
		}
		m.removeElementLocked(back)
	}

	copied := make([]byte, len(value))
	copy(copied, value)

	var exp time.Time
	if m.ttl > 0 {
		exp = now.Add(m.ttl)
	}
	elem := m.lru.PushFront(&memoryCacheEntry{
		key:       key,
		value:     copied,
		expiresAt: exp,
	})
	m.items[key] = elem
	m.curBytes += size
	return nil
}

func (m *MemoryCache) Load(_ context.Context, key string) ([]byte, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	elem, ok := m.items[key]
	if !ok {
		return nil, false, nil
	}
	entry, ok := elem.Value.(*memoryCacheEntry)
	if !ok || entry == nil {
		m.lru.Remove(elem)
		delete(m.items, key)
		return nil, false, nil
	}
	if !entry.expiresAt.IsZero() && m.now().After(entry.expiresAt) {
		m.removeElementLocked(elem)
		return nil, false, nil
	}

	m.lru.MoveToFront(elem)
	out := make([]byte, len(entry.value))
	copy(out, entry.value)
	return out, true, nil
}

func (m *MemoryCache) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if elem, ok := m.items[key]; ok {
		m.removeElementLocked(elem)
	}
	return nil
}

// Clear removes and zeroes all cached entries.
func (m *MemoryCache) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for elem := m.lru.Back(); elem != nil; {
		prev := elem.Prev()
		m.removeElementLocked(elem)
		elem = prev
	}
}

// PurgeExpired removes all entries whose TTL has elapsed.
func (m *MemoryCache) PurgeExpired() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.purgeExpiredLocked(m.now())
}

// SizeBytes returns the current number of bytes stored in the cache.
func (m *MemoryCache) SizeBytes() int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.curBytes
}

// Len returns the current number of entries stored in the cache.
func (m *MemoryCache) Len() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.items)
}

func (m *MemoryCache) purgeExpiredLocked(now time.Time) int {
	if m.ttl <= 0 {
		return 0
	}
	removed := 0
	for elem := m.lru.Back(); elem != nil; {
		prev := elem.Prev()
		entry, ok := elem.Value.(*memoryCacheEntry)
		if !ok || entry == nil {
			m.lru.Remove(elem)
			elem = prev
			continue
		}
		if !entry.expiresAt.IsZero() && now.After(entry.expiresAt) {
			m.removeElementLocked(elem)
			removed++
		}
		elem = prev
	}
	return removed
}

func (m *MemoryCache) removeElementLocked(elem *list.Element) {
	entry, ok := elem.Value.(*memoryCacheEntry)
	if !ok || entry == nil {
		m.lru.Remove(elem)
		return
	}
	m.curBytes -= int64(len(entry.value))
	clear(entry.value)
	entry.value = nil
	delete(m.items, entry.key)
	m.lru.Remove(elem)
}
