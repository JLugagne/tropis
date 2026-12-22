// Command tropis manages the YAML specification referential.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/JLugagne/tropis/cmd/tropis"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	os.Exit(tropis.Execute(ctx, os.Args[1:], os.Stdout, os.Stderr))
}
