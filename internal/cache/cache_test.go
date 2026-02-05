package cache_test

import (
	"sync"
	"testing"

	"github.com/adsremedy/countries-api/internal/cache"
	"github.com/stretchr/testify/require"
)

func TestInMemory_GetSet(t *testing.T) {
	c := cache.NewInMemory()
	c.Set("k", "v")
	v, ok := c.Get("k")
	require.True(t, ok)
	require.Equal(t, "v", v)
}

func TestInMemory_ConcurrentAccess(t *testing.T) {
	c := cache.NewInMemory()
	wg := sync.WaitGroup{}
	n := 200
	wg.Add(n * 2)
	for i := 0; i < n; i++ {
		go func(i int) {
			defer wg.Done()
			c.Set("k", i)
		}(i)
		go func() {
			defer wg.Done()
			_, _ = c.Get("k")
		}()
	}
	wg.Wait()
}
