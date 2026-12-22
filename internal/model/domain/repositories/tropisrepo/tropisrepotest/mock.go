// Package tropisrepotest provides function-based test doubles for the tropisrepo
// ports. An unset func panics so unexpected calls surface.
package tropisrepotest

import (
	"context"

	"github.com/JLugagne/tropis/internal/model/domain"
	"github.com/JLugagne/tropis/internal/model/domain/repositories/tropisrepo"
)

type MockRepository struct {
	LoadConfigFn    func(ctx context.Context) (tropisrepo.ConfigDocument, error)
	ReadSchemasFn   func(ctx context.Context, tropisRoot string) (map[string][]byte, error)
	ListFn          func(ctx context.Context, tropisRoot string) ([]tropisrepo.Document, error)
	DecodeFn        func(ctx context.Context, relToTropis string, raw []byte) (tropisrepo.Document, error)
	FileExistsFn    func(ctx context.Context, relPath string) (bool, error)
	SaveRuleFn      func(ctx context.Context, tropisRoot string, r *domain.Rule) error
	SaveIngressFn   func(ctx context.Context, tropisRoot, domainName string, i *domain.Ingress) error
	SaveDecisionFn  func(ctx context.Context, tropisRoot string, d *domain.Decision) error
	SaveInboxItemFn func(ctx context.Context, tropisRoot string, it *domain.InboxItem) error
	SaveCommentFn   func(ctx context.Context, tropisRoot string, c *domain.Comment) error
	SaveDomainFn    func(ctx context.Context, tropisRoot string, d domain.DomainDef) error
	SaveGlossaryFn  func(ctx context.Context, tropisRoot string, g domain.Glossary) error
}

var _ tropisrepo.Repository = (*MockRepository)(nil)

func (m *MockRepository) LoadConfig(ctx context.Context) (tropisrepo.ConfigDocument, error) {
	if m.LoadConfigFn == nil {
		panic("MockRepository.LoadConfigFn not set")
	}
	return m.LoadConfigFn(ctx)
}

func (m *MockRepository) ReadSchemas(ctx context.Context, tropisRoot string) (map[string][]byte, error) {
	if m.ReadSchemasFn == nil {
		panic("MockRepository.ReadSchemasFn not set")
	}
	return m.ReadSchemasFn(ctx, tropisRoot)
}

func (m *MockRepository) List(ctx context.Context, tropisRoot string) ([]tropisrepo.Document, error) {
	if m.ListFn == nil {
		panic("MockRepository.ListFn not set")
	}
	return m.ListFn(ctx, tropisRoot)
}

func (m *MockRepository) Decode(ctx context.Context, relToTropis string, raw []byte) (tropisrepo.Document, error) {
	if m.DecodeFn == nil {
		panic("MockRepository.DecodeFn not set")
	}
	return m.DecodeFn(ctx, relToTropis, raw)
}

func (m *MockRepository) FileExists(ctx context.Context, relPath string) (bool, error) {
	if m.FileExistsFn == nil {
		panic("MockRepository.FileExistsFn not set")
	}
	return m.FileExistsFn(ctx, relPath)
}

func (m *MockRepository) SaveRule(ctx context.Context, tropisRoot string, r *domain.Rule) error {
	if m.SaveRuleFn == nil {
		panic("MockRepository.SaveRuleFn not set")
	}
	return m.SaveRuleFn(ctx, tropisRoot, r)
}

func (m *MockRepository) SaveIngress(ctx context.Context, tropisRoot, domainName string, i *domain.Ingress) error {
	if m.SaveIngressFn == nil {
		panic("MockRepository.SaveIngressFn not set")
	}
	return m.SaveIngressFn(ctx, tropisRoot, domainName, i)
}

func (m *MockRepository) SaveDecision(ctx context.Context, tropisRoot string, d *domain.Decision) error {
	if m.SaveDecisionFn == nil {
		panic("MockRepository.SaveDecisionFn not set")
	}
	return m.SaveDecisionFn(ctx, tropisRoot, d)
}

func (m *MockRepository) SaveInboxItem(ctx context.Context, tropisRoot string, it *domain.InboxItem) error {
	if m.SaveInboxItemFn == nil {
		panic("MockRepository.SaveInboxItemFn not set")
	}
	return m.SaveInboxItemFn(ctx, tropisRoot, it)
}

func (m *MockRepository) SaveComment(ctx context.Context, tropisRoot string, c *domain.Comment) error {
	if m.SaveCommentFn == nil {
		panic("MockRepository.SaveCommentFn not set")
	}
	return m.SaveCommentFn(ctx, tropisRoot, c)
}

func (m *MockRepository) SaveDomain(ctx context.Context, tropisRoot string, d domain.DomainDef) error {
	if m.SaveDomainFn == nil {
		panic("MockRepository.SaveDomainFn not set")
	}
	return m.SaveDomainFn(ctx, tropisRoot, d)
}

func (m *MockRepository) SaveGlossary(ctx context.Context, tropisRoot string, g domain.Glossary) error {
	if m.SaveGlossaryFn == nil {
		panic("MockRepository.SaveGlossaryFn not set")
	}
	return m.SaveGlossaryFn(ctx, tropisRoot, g)
}
