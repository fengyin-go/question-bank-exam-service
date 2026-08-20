package reportcache

import (
	"exam/internal/model"
	"sync"
)

type Cache struct {
	mu     sync.RWMutex
	values map[string]*model.ScoreSnapshot
}

func New() *Cache { return &Cache{values: make(map[string]*model.ScoreSnapshot)} }

// Put stores an independent copy so the caller retains no handle into the
// cached value: mutating the source after Put must not change what is cached.
func (c *Cache) Put(key string, value *model.ScoreSnapshot) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.values[key] = value.Clone()
}

// Get returns an independent copy so callers cannot mutate the cached value.
// Each read therefore reflects exactly what was Put, regardless of later edits.
func (c *Cache) Get(key string) *model.ScoreSnapshot {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.values[key].Clone()
}
