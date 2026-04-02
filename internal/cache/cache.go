package cache

import (
	"fmt"
	"log"
	"sync"
	"time"
)

type Cache struct {
	data map[string]Item
	mu   sync.RWMutex
}

func (c *Cache) GetItem(key string) (string, bool) {
	c.mu.RLock()

	item, exists := c.data[key]

	c.mu.RUnlock()

	if !exists {
		return "", false
	}

	fmt.Println(item)

	return item.Value, true
}

func (c *Cache) SetItem(key, value string, ttl time.Duration) {
	c.mu.Lock()

	defer c.mu.Unlock()

	var exp int64

	if ttl > 0 {
		exp = time.Now().Add(ttl).UnixNano()
	}

	c.data[key] = Item{
		Value:      value,
		Expiration: exp,
	}

}

func (c *Cache) StartJanitor(interval time.Duration) {
	go func() {
		log.Println("Janitor RODANDO")
		ticker := time.NewTicker(interval)

		for range ticker.C {
			c.cleanup()
		}

	}()
}

func (c *Cache) cleanup() {
	now := time.Now().UnixNano()

	c.mu.Lock()

	defer c.mu.Unlock()

	for key, item := range c.data {
		if item.Expiration > 0 && now > item.Expiration {
			delete(c.data, key)
		}
	}
}

func (c *Cache) Delete(key string) bool {
	c.mu.Lock()

	defer c.mu.Unlock()

	_, exists := c.data[key]

	if !exists {
		return false
	}

	delete(c.data, key)

	return true

}

func NewCache() *Cache {

	cache := &Cache{
		data: map[string]Item{},
		mu:   sync.RWMutex{},
	}

	cache.StartJanitor(30 * time.Second)

	return cache
}
