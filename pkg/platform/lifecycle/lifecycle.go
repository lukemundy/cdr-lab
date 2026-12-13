// Package lifecycle controls the start and stop of a service process.
package lifecycle

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

// Run cancels the context of fn at SIGINT, SIGTERM or the end of ctx. After the first signal, a second signal stops
// the process immediately.
func Run(ctx context.Context, fn func(context.Context) error) error {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	context.AfterFunc(ctx, stop)

	return fn(ctx)
}
