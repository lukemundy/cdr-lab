// Package root is the composition root of the dataholder binary.
package root

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lukemundy/cdr-lab/pkg/platform/database"
	"github.com/lukemundy/cdr-lab/pkg/platform/httpserver"
	"github.com/lukemundy/cdr-lab/pkg/platform/jobs"
	"github.com/lukemundy/cdr-lab/pkg/platform/telemetry"
)

const (
	serviceName  = "dataholder"
	internalPort = 8080
	apiPort      = 8081
	securePort   = 8083
	bankSitePort = 8085
	// Together with the server shutdown, less than 10 seconds: the default wait before a container stop sends SIGKILL.
	telemetryShutdownTimeout = 3 * time.Second
	maxStatusInterval        = 4 * time.Minute
)

// Run runs the subcommand in the arguments, which are the command-line arguments without the program name.
func Run(ctx context.Context, args []string) error {
	m, serving := modeOf(args)

	process := telemetry.OneShot
	if serving {
		process = telemetry.LongRunning
	}

	shutdownTelemetry, err := telemetry.Setup(ctx, serviceName, process, os.Stdout)
	if err != nil {
		return fmt.Errorf("set up telemetry: %w", err)
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), telemetryShutdownTimeout)
		defer cancel()

		shutdownTelemetry(shutdownCtx)
	}()

	pool, err := database.Open(ctx, "")
	if err != nil {
		return fmt.Errorf("open the database: %w", err)
	}
	defer pool.Close()

	if serving {
		return serve(ctx, pool, m)
	}

	switch {
	case len(args) == 1 && args[0] == "migrate":
		return telemetry.RunSubcommand(ctx, "migrate", func(ctx context.Context) error {
			return migrate(ctx, pool)
		})
	case args[0] == "seed":
		return telemetry.RunSubcommand(ctx, "seed", func(ctx context.Context) error {
			return seed(ctx, pool, args[1:])
		})
	default:
		return fmt.Errorf(
			"unknown arguments %q; usage: dataholder [serve | api | worker | migrate | seed [-if-empty] [<file.json>]]",
			args,
		)
	}
}

// mode names the parts of the data holder that one process runs.
type mode struct{ api, workers bool }

func modeOf(args []string) (mode, bool) {
	if len(args) == 0 {
		args = []string{"serve"}
	}

	if len(args) != 1 {
		return mode{}, false
	}

	m, found := map[string]mode{
		"serve":  {api: true, workers: true},
		"api":    {api: true},
		"worker": {workers: true},
	}[args[0]]

	return m, found
}

func serve(ctx context.Context, pool *pgxpool.Pool, m mode) error {
	cfg, err := loadConfig(m)
	if err != nil {
		return err
	}

	if err := migrateOnStart(ctx, pool); err != nil {
		return fmt.Errorf("apply the database migrations: %w", err)
	}

	proc, err := newProcess(ctx, pool, cfg, m)
	if err != nil {
		return err
	}

	if proc.jobs == nil {
		return httpserver.ListenAndServe(ctx, proc.listeners)
	}

	return jobs.Run(ctx, proc.jobs, func(ctx context.Context) error {
		return httpserver.ListenAndServe(ctx, proc.listeners)
	})
}
