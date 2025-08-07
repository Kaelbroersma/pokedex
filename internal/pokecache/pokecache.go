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
	mu       sync.RWMutex
	interval time.Duration
	store    map[string]cacheEntry
}

func NewCache(t time.Duration) *Cache {
	c := &Cache{
		store:    make(map[string]cacheEntry),
		interval: t,
	}

	go c.reapLoop()
	return c
}

func (c *Cache) Add(key string, value []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.store[key] = cacheEntry{
		createdAt: time.Now(),
		val:       value,
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	cachedValue, ok := c.store[key]
	if !ok {
		return nil, false
	}

	byteslice := cachedValue.val

	return byteslice, true
}

func (c *Cache) reapLoop() {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()
	for range ticker.C {
		c.mu.Lock()
		for i, entry := range c.store {
			if time.Since(entry.createdAt) > c.interval {
				delete(c.store, i)
			}
		}
		c.mu.Unlock()
	}
}
