package repository

import (
	"context"
	"sync"
	"time"
	"travel-aggregator/internal/domain/model"
)

type item struct {
	flights    []model.Flight
	expiration int64
}

type MemoryCache struct {
	mu    sync.RWMutex
	items map[string]item
}

func NewMemoryCache() *MemoryCache {
	return &MemoryCache{
		items: make(map[string]item),
	}
}

func (c *MemoryCache) Get(ctx context.Context, key string) ([]model.Flight, bool) {
	c.mu.RLock() // Bloqueo de lectura (múltiples lectores permitidos)
	defer c.mu.RUnlock()

	it, found := c.items[key]
	if !found || time.Now().UnixNano() > it.expiration {
		return nil, false
	}
	return it.flights, true
}

func (c *MemoryCache) Set(ctx context.Context, key string, flights []model.Flight, ttl time.Duration) error {
	c.mu.Lock() // Bloqueo total (solo un escritor a la vez)
	defer c.mu.Unlock()

	c.items[key] = item{
		flights:    flights,
		expiration: time.Now().Add(ttl).UnixNano(),
	}
	return nil
}
