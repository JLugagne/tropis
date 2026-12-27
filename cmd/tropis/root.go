// Package tropis builds the CLI context and executes cobra commands.
package tropis

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"time"

	"github.com/JLugagne/tropis/internal/cli"
	"github.com/JLugagne/tropis/internal/lsp"
	"github.com/JLugagne/tropis/internal/model"
	"github.com/JLugagne/tropis/internal/review"
	"github.com/JLugagne/tropis/internal/traceability"
	"github.com/JLugagne/tropis/internal/web"
)

// Execute runs the tropis CLI with args and returns the process exit code.
func Execute(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	cwd, err := os.Getwd()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tropis: cannot determine the working directory: %v\n", err)
		return 1
	}
	root, err := model.FindRepoRoot(cwd)
	if err != nil {
		// init and skill commands can run outside an initialized repository.
		root = cwd
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	modelModule, err := model.New(model.Deps{RepoRoot: root, Logger: logger})
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tropis: %v\n", err)
		return 1
	}
	traceModule, err := traceability.New(traceability.Deps{
		RepoRoot: root, Model: modelModule.Queries(), Now: time.Now,
	})
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tropis: %v\n", err)
		return 1
	}
	reviewModule, err := review.New(review.Deps{
		Model: modelModule.Queries(), ModelCommands: modelModule.Commands(), Now: time.Now,
	})
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tropis: %v\n", err)
		return 1
	}
	webModule, err := web.New(web.Deps{
		RepoRoot:       root,
		Model:          modelModule.Queries(),
		Review:         reviewModule.Queries(),
		ReviewCommands: reviewModule.Commands(),
		Verify:         traceModule.Queries(),
		Now:            time.Now,
		Logger:         logger,
	})
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tropis: %v\n", err)
		return 1
	}
	lspModule, err := lsp.New(lsp.Deps{Model: modelModule.Queries()})
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tropis: %v\n", err)
		return 1
	}
	cliModule, err := cli.New(cli.Deps{
		RepoRoot:       root,
		Model:          modelModule.Queries(),
		ModelCommands:  modelModule.Commands(),
		Review:         reviewModule.Queries(),
		ReviewCommands: reviewModule.Commands(),
		Trace:          traceModule.Queries(),
		Ack:            traceModule.Commands(),
		Web:            webModule,
		Pages:          webModule,
		LSP:            lspModule,
		Version:        ResolveVersion(Version),
	})
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tropis: %v\n", err)
		return 1
	}
	return cliModule.Execute(ctx, args, stdout, stderr)
}
