package cache

import "sync"

// Cache is a simple thread-safe in-memory cache.
type Cache interface {
	Get(key string) (interface{}, bool)
	Set(key string, value interface{})
}

// InMemory is a very small, safe in-memory cache implementation.
type InMemory struct {
	mu    sync.RWMutex
	items map[string]interface{}
}

// NewInMemory creates an initialized in-memory cache.
func NewInMemory() *InMemory {
	return &InMemory{items: make(map[string]interface{})}
}

// Get returns a value and true if present.
func (c *InMemory) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.items[key]
	return v, ok
}

// Set stores a value.
func (c *InMemory) Set(key string, value interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[key] = value
}
