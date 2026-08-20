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

func (c *Cache) Put(key string, value *model.ScoreSnapshot) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.values[key] = value
}

func (c *Cache) Get(key string) *model.ScoreSnapshot {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.values[key]
}
