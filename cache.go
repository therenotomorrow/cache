package cache

type Cache struct {
	storage map[string]any
}

func New() *Cache {
	return &Cache{storage: make(map[string]any)}
}

func (c *Cache) Set(key string, value any) {
	c.storage[key] = value
}

func (c *Cache) Get(key string) any {
	return c.storage[key]
}

func (c *Cache) Delete(key string) {
	delete(c.storage, key)
}

func (c *Cache) Size() int {
	return len(c.storage)
}
