package app

import "github.com/JLugagne/tropis/internal/review/domain/usecases/reviewuc"

var (
	_ reviewuc.ReviewCommands = (*App)(nil)
	_ reviewuc.ReviewQueries  = (*App)(nil)
)
