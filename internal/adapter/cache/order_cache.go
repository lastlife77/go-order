package cache

import (
	"errors"
	"sync"
	"time"

	"github.com/lastlife77/go-order/internal/domain"
)

type OrderCache struct {
	sync.RWMutex
	defaultExpiration time.Duration
	cleanupInterval   time.Duration
	items             map[string]Item
}

type Item struct {
	Value      domain.Order
	Created    time.Time
	Expiration int64
}

func New(defaultExpiration, cleanupInterval time.Duration) *OrderCache {

	items := make(map[string]Item)

	cache := OrderCache{
		items:             items,
		defaultExpiration: defaultExpiration,
		cleanupInterval:   cleanupInterval,
	}

	if cleanupInterval > 0 {
		cache.StartGC()
	}

	return &cache
}

func (c *OrderCache) Init(items []domain.Order) {
	for _, item := range items {
		c.Set(item.OrderUID, item)
	}
}

func (c *OrderCache) Set(key string, value domain.Order) {

	var expiration int64

	duration := c.defaultExpiration

	if duration > 0 {
		expiration = time.Now().Add(duration).UnixNano()
	}

	c.Lock()

	defer c.Unlock()

	c.items[key] = Item{
		Value:      value,
		Expiration: expiration,
		Created:    time.Now(),
	}

}

func (c *OrderCache) Get(key string) (domain.Order, bool) {

	c.RLock()

	defer c.RUnlock()

	item, found := c.items[key]

	if !found {
		return item.Value, false
	}

	if item.Expiration > 0 {

		if time.Now().UnixNano() > item.Expiration {
			return item.Value, false
		}

	}

	return item.Value, true
}

func (c *OrderCache) Delete(key string) error {

	c.Lock()

	defer c.Unlock()

	if _, found := c.items[key]; !found {
		return errors.New("key not found")
	}

	delete(c.items, key)

	return nil
}

func (c *OrderCache) StartGC() {
	go c.GC()
}

func (c *OrderCache) GC() {

	for {
		<-time.After(c.cleanupInterval)

		if c.items == nil {
			return
		}

		if keys := c.expiredKeys(); len(keys) != 0 {
			c.clearItems(keys)

		}

	}

}

func (c *OrderCache) expiredKeys() (keys []string) {

	c.RLock()

	defer c.RUnlock()

	for k, i := range c.items {
		if time.Now().UnixNano() > i.Expiration && i.Expiration > 0 {
			keys = append(keys, k)
		}
	}

	return
}

func (c *OrderCache) clearItems(keys []string) {

	c.Lock()

	defer c.Unlock()

	for _, k := range keys {
		delete(c.items, k)
	}
}
