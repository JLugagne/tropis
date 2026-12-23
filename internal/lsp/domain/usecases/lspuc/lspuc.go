// Package lspuc declares the inbound use-case ports of the LSP context.
package lspuc

import (
	"context"

	"github.com/JLugagne/tropis/internal/lsp/domain"
)

// Session handles one language server session over a protocol transport.
type Session interface {
	Initialize(params domain.InitializeParams) domain.InitializeResult
	Initialized(ctx context.Context) *domain.RegistrationParams
	DidOpen(ctx context.Context, params domain.DidOpenTextDocumentParams) []domain.PublishDiagnosticsParams
	DidChange(ctx context.Context, params domain.DidChangeTextDocumentParams) []domain.PublishDiagnosticsParams
	DidSave(ctx context.Context, params domain.DidSaveTextDocumentParams) []domain.PublishDiagnosticsParams
	DidClose(ctx context.Context, params domain.DidCloseTextDocumentParams) []domain.PublishDiagnosticsParams
	DidChangeWatchedFiles(ctx context.Context, params domain.DidChangeWatchedFilesParams) []domain.PublishDiagnosticsParams
	Hover(ctx context.Context, params domain.HoverParams) *domain.Hover
}
