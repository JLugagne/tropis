package app

import "github.com/JLugagne/tropis/internal/cli/domain/usecases/cliuc"

var (
	_ cliuc.Queries  = (*App)(nil)
	_ cliuc.Commands = (*App)(nil)
)
