// Package sitewriter declares the outbound port that writes the files of a
// generated static documentation site.
package sitewriter

import "context"

// Writer writes a static documentation site to an output directory.
type Writer interface {
	WriteSite(ctx context.Context, outDir string, files map[string][]byte) ([]string, error)
}
