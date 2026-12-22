// Package tropisrepo declares the outbound persistence port for the specification
// repository: configuration, schemas and YAML documents.
package tropisrepo

import (
	"context"

	"github.com/JLugagne/tropis/internal/model/domain"
)

// Document is one YAML file loaded from the tropis root with its decoded
// domain value. Exactly one typed field matches Kind.
type Document struct {
	Kind      string
	Path      string // repository-relative slash path
	Raw       []byte
	Rule      *domain.Rule
	Ingress   *domain.Ingress
	Decision  *domain.Decision
	InboxItem *domain.InboxItem
	Comment   *domain.Comment
	Domain    *domain.DomainDef
	Glossary  *domain.Glossary
	DecodeErr error
}

// ConfigDocument is the raw .tropis.yaml plus its decoded configuration.
type ConfigDocument struct {
	Raw       []byte
	Config    domain.Config
	DecodeErr error
}

// Repository loads and saves the specification model from the filesystem.
// All write methods write atomically inside the configured repository root
// and the given tropis root.
type Repository interface {
	LoadConfig(ctx context.Context) (ConfigDocument, error)
	ReadSchemas(ctx context.Context, tropisRoot string) (map[string][]byte, error)
	List(ctx context.Context, tropisRoot string) ([]Document, error)
	// Decode parses raw YAML as the document kind inferred from relToTropis
	// (a path relative to the tropis root) without reading or writing a file.
	Decode(ctx context.Context, relToTropis string, raw []byte) (Document, error)
	FileExists(ctx context.Context, relPath string) (bool, error)

	SaveRule(ctx context.Context, tropisRoot string, r *domain.Rule) error
	SaveIngress(ctx context.Context, tropisRoot, domainName string, i *domain.Ingress) error
	SaveDecision(ctx context.Context, tropisRoot string, d *domain.Decision) error
	SaveInboxItem(ctx context.Context, tropisRoot string, it *domain.InboxItem) error
	SaveComment(ctx context.Context, tropisRoot string, c *domain.Comment) error
	SaveDomain(ctx context.Context, tropisRoot string, d domain.DomainDef) error
	SaveGlossary(ctx context.Context, tropisRoot string, g domain.Glossary) error
}
