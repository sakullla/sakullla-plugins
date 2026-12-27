package doh

import (
	"context"
	"sync"
)

// The insertion list keeps FIFO eviction independent of cache capacity. Published
// response bytes are immutable, so readers can copy them after unlocking.
type memoryCacheRecord struct {
	key          string
	entry        CacheEntry
	older, newer *memoryCacheRecord
}

// MemoryCache is the process-owned TTL cache. Keys must include the actual ECS
// source so answers from request ECS, forwarded IP, and no-ECS stay isolated.
type MemoryCache struct {
	mu             sync.Mutex
	entries        map[string]*memoryCacheRecord
	oldest, newest *memoryCacheRecord
	maxEntries     int
	maxBytes       int
	bytes          int
}

func NewMemoryCache(maxEntries, maxBytes int) *MemoryCache {
	return &MemoryCache{entries: make(map[string]*memoryCacheRecord), maxEntries: maxEntries, maxBytes: maxBytes}
}

func (cache *MemoryCache) remove(record *memoryCacheRecord) {
	if record.older == nil {
		cache.oldest = record.newer
	} else {
		record.older.newer = record.newer
	}
	if record.newer == nil {
		cache.newest = record.older
	} else {
		record.newer.older = record.older
	}
	delete(cache.entries, record.key)
	cache.bytes -= len(record.key) + len(record.entry.Response)
}

func (cache *MemoryCache) Get(ctx context.Context, key string, now uint64) (CacheEntry, bool, error) {
	if err := ctx.Err(); err != nil {
		return CacheEntry{}, false, err
	}
	cache.mu.Lock()
	record := cache.entries[key]
	if record == nil {
		cache.mu.Unlock()
		return CacheEntry{}, false, nil
	}
	entry := record.entry
	if now >= entry.ExpiresAt {
		cache.remove(record)
		cache.mu.Unlock()
		return CacheEntry{}, false, nil
	}
	cache.mu.Unlock()
	entry.Response = append([]byte(nil), entry.Response...)
	return entry, true, nil
}

func (cache *MemoryCache) Put(ctx context.Context, key string, entry CacheEntry) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(key) == 0 || cache.maxEntries <= 0 || len(key) > cache.maxBytes || len(entry.Response) > cache.maxBytes-len(key) {
		return ErrCacheUnavailable
	}
	size := len(key) + len(entry.Response)
	entry.Response = append([]byte(nil), entry.Response...)
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	record := cache.entries[key]
	if record != nil {
		cache.remove(record)
	}
	for len(cache.entries) >= cache.maxEntries || cache.bytes > cache.maxBytes-size {
		record = cache.oldest
		cache.remove(record)
	}
	if record == nil {
		record = new(memoryCacheRecord)
	}
	*record = memoryCacheRecord{key: key, entry: entry, older: cache.newest}
	if cache.newest == nil {
		cache.oldest = record
	} else {
		cache.newest.newer = record
	}
	cache.newest = record
	cache.entries[key] = record
	cache.bytes += size
	return nil
}

func (cache *MemoryCache) Reset(ctx context.Context, _ string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	cache.mu.Lock()
	cache.entries = make(map[string]*memoryCacheRecord)
	cache.oldest, cache.newest = nil, nil
	cache.bytes = 0
	cache.mu.Unlock()
	return nil
}

func (cache *MemoryCache) Stats() (int, int) {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	return len(cache.entries), cache.bytes
}
