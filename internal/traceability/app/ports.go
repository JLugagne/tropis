package app

import "github.com/JLugagne/tropis/internal/traceability/domain/usecases/verifyuc"

var (
	_ verifyuc.VerifyQueries = (*App)(nil)
	_ verifyuc.AckCommands   = (*App)(nil)
)
