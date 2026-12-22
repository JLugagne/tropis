package app

import (
	"github.com/JLugagne/tropis/internal/web/domain/usecases/webuc"
)

var (
	_ webuc.Queries  = (*App)(nil)
	_ webuc.Commands = (*App)(nil)
)
