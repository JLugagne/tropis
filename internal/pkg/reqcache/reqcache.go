// Package reqcache provides a request-scoped memoization map carried in a
// context. A caller opts in with WithCache; the cache lives only for the
// lifetime of that context and is never shared across requests.
package reqcache

import (
	"context"
	"sync"
)

type cacheKey struct{}

// Cache stores values computed during one request.
type Cache struct {
	mu     sync.Mutex
	values map[string]any
}

// WithCache attaches a request cache to ctx. When ctx already carries a cache,
// WithCache returns ctx unchanged so nested callers share the same request.
func WithCache(ctx context.Context) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if _, ok := ctx.Value(cacheKey{}).(*Cache); ok {
		return ctx
	}
	return context.WithValue(ctx, cacheKey{}, &Cache{values: map[string]any{}})
}

// GetOrLoad returns the cached value for key, or calls load and caches its
// result when ctx carries a request cache. Errors are not cached. Without a
// request cache in ctx, load runs every time.
func GetOrLoad[T any](ctx context.Context, key string, load func() (T, error)) (T, error) {
	var zero T
	if ctx == nil {
		return load()
	}
	cache, ok := ctx.Value(cacheKey{}).(*Cache)
	if !ok {
		return load()
	}
	cache.mu.Lock()
	if value, ok := cache.values[key]; ok {
		cache.mu.Unlock()
		typed, ok := value.(T)
		if !ok {
			return zero, nil
		}
		return typed, nil
	}
	cache.mu.Unlock()

	value, err := load()
	if err != nil {
		return zero, err
	}
	cache.mu.Lock()
	if existing, ok := cache.values[key]; ok {
		cache.mu.Unlock()
		typed, ok := existing.(T)
		if !ok {
			return zero, nil
		}
		return typed, nil
	}
	cache.values[key] = value
	cache.mu.Unlock()
	return value, nil
}
