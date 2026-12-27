package webadapter

import (
	"context"

	clidom "github.com/JLugagne/tropis/internal/cli/domain"
	"github.com/JLugagne/tropis/internal/cli/domain/pagesport"
	webdom "github.com/JLugagne/tropis/internal/web/domain"
)

type pagesAdapter struct {
	site webdom.SiteExporter
}

var _ pagesport.Pages = (*pagesAdapter)(nil)

// NewPages creates a static site bridge for the CLI context.
func NewPages(site webdom.SiteExporter) pagesport.Pages {
	return &pagesAdapter{site: site}
}

func (a *pagesAdapter) Generate(ctx context.Context, in clidom.PagesInput) (*clidom.PagesReport, error) {
	report, err := a.site.GeneratePages(ctx, webdom.PagesInput{OutDir: in.Out})
	if err != nil {
		return nil, err
	}
	return &clidom.PagesReport{
		Out:   report.OutDir,
		Files: append([]string(nil), report.Files...),
	}, nil
}
