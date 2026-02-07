package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

type Cache struct {
	cacheEntries map[string]cacheEntry
	interval     time.Duration
	mu           sync.Mutex
}

func NewCache(interval time.Duration) *Cache {
	return &Cache{
		cacheEntries: make(map[string]cacheEntry),
		interval:     interval,
	}
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	cacheEntry := cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
	c.cacheEntries[key] = cacheEntry
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	val, ok := c.cacheEntries[key]

	if !ok {
		return []byte{}, ok
	}

	return val.val, ok
}
