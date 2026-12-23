package app_test

import (
	"context"
	"testing"

	"github.com/JLugagne/tropis/internal/model/app"
	"github.com/JLugagne/tropis/internal/model/domain"
	"github.com/JLugagne/tropis/internal/model/domain/repositories/tropisrepo"
	"github.com/JLugagne/tropis/internal/model/domain/repositories/tropisrepo/tropisrepotest"
	"github.com/JLugagne/tropis/internal/pkg/reqcache"
)

func TestLoadSharesReferentialWithinRequestCache(t *testing.T) {
	configCalls, listCalls := 0, 0
	repo := &tropisrepotest.MockRepository{
		LoadConfigFn: func(ctx context.Context) (tropisrepo.ConfigDocument, error) {
			configCalls++
			return tropisrepo.ConfigDocument{Raw: []byte("root: docs/specs\n"), Config: domain.DefaultConfig()}, nil
		},
		ListFn: func(ctx context.Context, tropisRoot string) ([]tropisrepo.Document, error) {
			listCalls++
			return nil, nil
		},
	}
	a := app.New(app.Deps{Repo: repo})
	cached := reqcache.WithCache(context.Background())
	if _, err := a.Load(cached); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Load(cached); err != nil {
		t.Fatal(err)
	}
	if configCalls != 1 || listCalls != 1 {
		t.Fatalf("within request: configCalls=%d listCalls=%d, want 1 and 1", configCalls, listCalls)
	}
	if _, err := a.Load(reqcache.WithCache(context.Background())); err != nil {
		t.Fatal(err)
	}
	if configCalls != 2 || listCalls != 2 {
		t.Fatalf("new request: configCalls=%d listCalls=%d, want 2 and 2", configCalls, listCalls)
	}
	if _, err := a.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	if configCalls != 3 || listCalls != 3 {
		t.Fatalf("uncached context: configCalls=%d listCalls=%d, want 3 and 3", configCalls, listCalls)
	}
}

func TestConfigAtAndLoadAtShareConfigWithinRequestCache(t *testing.T) {
	configCalls, listCalls := 0, 0
	repo := &tropisrepotest.MockRepository{
		LoadConfigFn: func(ctx context.Context) (tropisrepo.ConfigDocument, error) {
			configCalls++
			return tropisrepo.ConfigDocument{Raw: []byte("root: docs/specs\n"), Config: domain.DefaultConfig()}, nil
		},
		ListFn: func(ctx context.Context, tropisRoot string) ([]tropisrepo.Document, error) {
			listCalls++
			return nil, nil
		},
	}
	a := app.New(app.Deps{Repo: repo})
	ctx := reqcache.WithCache(context.Background())
	if _, err := a.ConfigAt(ctx, "/work/repo"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.LoadAt(ctx, "/work/repo"); err != nil {
		t.Fatal(err)
	}
	if configCalls != 1 || listCalls != 1 {
		t.Fatalf("configCalls=%d listCalls=%d, want 1 and 1", configCalls, listCalls)
	}
}
