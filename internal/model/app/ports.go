package app

import "github.com/JLugagne/tropis/internal/model/domain/usecases/tropisuc"

var (
	_ tropisuc.TropisQueries  = (*App)(nil)
	_ tropisuc.TropisCommands = (*App)(nil)
)
