package cache_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/therenotomorrow/cache"
)

const epsilon = 1e-6

type Cache interface {
	Set(key string, value any)
	Get(key string) any
	Delete(key string)
}

func TestImplements(t *testing.T) {
	t.Parallel()

	cacher := cache.New()

	assert.Implements(t, (*Cache)(nil), cacher)
}

func TestNew(t *testing.T) {
	t.Parallel()

	cacher := cache.New()

	assert.Zero(t, cacher.Size())
}

func TestCacheDelete(t *testing.T) {
	t.Parallel()

	cacher := cache.New()

	cacher.Delete("1") // no panics on empty cache

	assert.Zero(t, cacher.Size()) // no negative value on cache size

	cacher.Set("1", 1)
	cacher.Set("2", "2")
	cacher.Set("3", 3.14)

	assert.Equal(t, 3, cacher.Size())

	cacher.Delete("2")

	assert.Equal(t, 2, cacher.Size())
	assert.Nil(t, cacher.Get("2"))
}

func TestCacheGet(t *testing.T) {
	t.Parallel()

	cacher := cache.New()

	assert.Nil(t, cacher.Get("1")) // no panics on empty cache

	cacher.Set("1", 1)
	cacher.Set("2", "2")
	cacher.Set("3", 3.14)

	assert.Equal(t, "2", cacher.Get("2"))
	assert.Equal(t, 1, cacher.Get("1"))
	assert.InEpsilon(t, 3.14, cacher.Get("3"), epsilon)

	assert.Nil(t, cacher.Get("4"))
}

func TestCacheSet(t *testing.T) {
	t.Parallel()

	cacher := cache.New()

	cacher.Set("1", 1)
	cacher.Set("2", "2")
	cacher.Set("3", 3.14)
	cacher.Set("2", true)
	cacher.Set("1", struct{}{})

	assert.Equal(t, 3, cacher.Size())

	assert.Equal(t, true, cacher.Get("2"))
	assert.Equal(t, struct{}{}, cacher.Get("1"))
	assert.InEpsilon(t, 3.14, cacher.Get("3"), epsilon)
}

func TestCacheSize(t *testing.T) {
	t.Parallel()

	cacher := cache.New()
	assert.Zero(t, cacher.Size())

	cacher.Set("1", 1)
	assert.Equal(t, 1, cacher.Size())

	cacher.Delete("1")
	assert.Zero(t, cacher.Size())
}
