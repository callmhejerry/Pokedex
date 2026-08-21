package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	cache map[string]cacheEntry
	mu    *sync.Mutex
}

func NewCache(interval time.Duration) *Cache {
	cache := Cache{
		cache: make(map[string]cacheEntry),
		mu:    &sync.Mutex{},
	}
	go func() {
		cache.reapLoop(interval)
	}()
	return &cache
}

func (c *Cache) Add(key string, val []byte) {
	defer c.mu.Unlock()
	c.mu.Lock()
	c.cache[key] = cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	defer c.mu.Unlock()
	c.mu.Lock()
	cacheEntry, ok := c.cache[key]
	return cacheEntry.val, ok
}

func (c *Cache) reapLoop(duration time.Duration) {
	ticker := time.NewTicker(duration)

	for range ticker.C {
		c.mu.Lock()
		for key, cacheEntry := range c.cache {
			timeToExpire := cacheEntry.createdAt.Add(duration)
			now := time.Now()

			if now.After(timeToExpire) {
				delete(c.cache, key)
			}
		}
		c.mu.Unlock()
	}
}
