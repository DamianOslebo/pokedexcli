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
	cache       map[string]cacheEntry
	evictionDur time.Duration
	mu          sync.Mutex
}

func NewCache(duration time.Duration) *Cache {
	var c Cache
	c.cache = make(map[string]cacheEntry)
	c.evictionDur = duration
	go c.readLoop()
	return &c
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry := cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
	c.cache[key] = entry
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	val, ok := c.cache[key]
	return val.val, ok
}

func (c *Cache) readLoop() {
	ticker := time.NewTicker(c.evictionDur)
	for range ticker.C {
		c.mu.Lock()
		for k, v := range c.cache {
			if time.Since(v.createdAt) > c.evictionDur {
				delete(c.cache, k)
			}
		}
		c.mu.Unlock()
	}
}
