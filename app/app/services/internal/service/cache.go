package service

import (
	"sync"
	"time"
)

type cacheItem struct {
	data      any
	expiresAt time.Time
}

// Cache представляет собой потокобезопасную реализацию In-memory кэша с TTL
type Cache struct {
	mu    sync.RWMutex
	items map[string]cacheItem
}

// NewCache создает новый экземпляр кэша
func NewCache() *Cache {
	return &Cache{
		items: make(map[string]cacheItem),
	}
}

// Set сохраняет значение в кэш с заданным временем жизни
func (c *Cache) Set(key string, data any, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.items[key] = cacheItem{
		data:      data,
		expiresAt: time.Now().Add(ttl),
	}
}

// Get извлекает значение из кэша, проверяя его актуальность по времени
func (c *Cache) Get(key string) (any, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	item, ok := c.items[key]
	if !ok {
		return nil, false
	}

	if time.Now().After(item.expiresAt) {
		return nil, false
	}

	return item.data, true
}

// Delete удаляет конкретную запись из кэша по ключу
func (c *Cache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.items, key)
}

// Clear полностью очищает кэш (инвалидация)
func (c *Cache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items = make(map[string]cacheItem)
}
