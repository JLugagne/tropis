package domain

import "context"

// PagesInput configures the generation of a static documentation site.
type PagesInput struct {
	// OutDir is the output directory for the static site. A relative path
	// resolves inside the repository root.
	OutDir string
}

// PagesReport lists the files of a generated static documentation site.
type PagesReport struct {
	OutDir string
	Files  []string
}

// SiteExporter generates a static read-only copy of the Web UI.
type SiteExporter interface {
	GeneratePages(ctx context.Context, in PagesInput) (*PagesReport, error)
}
