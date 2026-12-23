package reqcache_test

import (
	"context"
	"errors"
	"testing"

	"github.com/JLugagne/tropis/internal/pkg/reqcache"
)

func TestWithoutCacheLoadRunsEveryTime(t *testing.T) {
	ctx := context.Background()
	calls := 0
	load := func() (int, error) {
		calls++
		return calls, nil
	}
	v1, err := reqcache.GetOrLoad(ctx, "key", load)
	if err != nil || v1 != 1 {
		t.Fatalf("first load = %d, %v", v1, err)
	}
	v2, err := reqcache.GetOrLoad(ctx, "key", load)
	if err != nil || v2 != 2 {
		t.Fatalf("second load = %d, %v", v2, err)
	}
}

func TestWithCacheSharesValueWithinRequest(t *testing.T) {
	ctx := context.Background()
	cached := reqcache.WithCache(ctx)
	calls := 0
	load := func() (int, error) {
		calls++
		return calls, nil
	}
	v1, err := reqcache.GetOrLoad(cached, "key", load)
	if err != nil || v1 != 1 {
		t.Fatalf("first load = %d, %v", v1, err)
	}
	nested := reqcache.WithCache(cached)
	v2, err := reqcache.GetOrLoad(nested, "key", load)
	if err != nil || v2 != 1 {
		t.Fatalf("second load = %d, %v", v2, err)
	}
	if calls != 1 {
		t.Fatalf("load calls = %d, want 1", calls)
	}
}

func TestCacheDoesNotLeakAcrossRequests(t *testing.T) {
	calls := 0
	load := func() (int, error) {
		calls++
		return calls, nil
	}
	first, err := reqcache.GetOrLoad(reqcache.WithCache(context.Background()), "key", load)
	if err != nil || first != 1 {
		t.Fatalf("first request = %d, %v", first, err)
	}
	second, err := reqcache.GetOrLoad(reqcache.WithCache(context.Background()), "key", load)
	if err != nil || second != 2 {
		t.Fatalf("second request = %d, %v", second, err)
	}
}

func TestErrorsAreNotCached(t *testing.T) {
	ctx := reqcache.WithCache(context.Background())
	wantErr := errors.New("boom")
	calls := 0
	load := func() (int, error) {
		calls++
		if calls == 1 {
			return 0, wantErr
		}
		return 42, nil
	}
	if _, err := reqcache.GetOrLoad(ctx, "key", load); !errors.Is(err, wantErr) {
		t.Fatalf("first error = %v, want %v", err, wantErr)
	}
	v, err := reqcache.GetOrLoad(ctx, "key", load)
	if err != nil || v != 42 {
		t.Fatalf("second load = %d, %v, want 42", v, err)
	}
}
