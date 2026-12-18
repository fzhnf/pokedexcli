// Package pokecache provides an in-memory cache for PokeAPI responses.
// It stores data so that future requests for that data can be served
// faster, avoiding duplicate network requests.
package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	val       []byte
	createdAt time.Time
}

type Cache struct {
	entries map[string]cacheEntry
	mu      sync.Mutex
}

func (cache *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		cache.mu.Lock()
		for key, value := range cache.entries {
			if time.Since(value.createdAt) > interval {
				delete(cache.entries, key)
			}
		}
		cache.mu.Unlock()
	}
}

func NewCache(interval time.Duration) *Cache {
	cache := &Cache{entries: map[string]cacheEntry{}}
	go cache.reapLoop(interval)
	return cache
}

func (cache *Cache) Add(key string, val []byte) {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	cache.entries[key] = cacheEntry{val, time.Now()}
}

func (cache *Cache) Get(key string) ([]byte, bool) {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	val, ok := cache.entries[key]
	return val.val, ok
}
