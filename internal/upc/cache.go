package upc

import (
	"sync"
	"time"
)

// Cache TTLs for Open Food Facts responses. Successful lookups change rarely,
// "not found" answers are cached for a shorter time, and failures are never
// cached. These keep repeated lookups well under OFF's per-IP rate limits
// (15 product lookups and 10 searches per minute).
const (
	lookupHitTTL  = 24 * time.Hour
	lookupMissTTL = 5 * time.Minute
	searchHitTTL  = time.Hour
	searchMissTTL = 5 * time.Minute
)

// maxCacheEntries bounds the cache map. When a set pushes past it, expired
// entries are purged first, so long-running servers do not accumulate entries
// for one-off queries forever (get() only evicts the key it reads).
const maxCacheEntries = 1000

type cacheEntry struct {
	value     any
	expiresAt time.Time
}

// responseCache is a small in-memory TTL cache. A nil *responseCache is valid
// and disables caching, which keeps tests that build a Client via struct
// literal deterministic.
type responseCache struct {
	mu  sync.Mutex
	now func() time.Time
	m   map[string]cacheEntry
}

func newResponseCache() *responseCache {
	return &responseCache{now: time.Now, m: make(map[string]cacheEntry)}
}

func (c *responseCache) get(key string) (any, bool) {
	if c == nil {
		return nil, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.m[key]
	if !ok {
		return nil, false
	}
	if c.now().After(e.expiresAt) {
		delete(c.m, key)
		return nil, false
	}
	return e.value, true
}

func (c *responseCache) set(key string, value any, ttl time.Duration) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.m) >= maxCacheEntries {
		now := c.now()
		for k, e := range c.m {
			if now.After(e.expiresAt) {
				delete(c.m, k)
			}
		}
	}
	c.m[key] = cacheEntry{value: value, expiresAt: c.now().Add(ttl)}
}
