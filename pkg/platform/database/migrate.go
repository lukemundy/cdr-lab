package database

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

const MigrateOnStartEnv = "DATABASE_MIGRATE_ON_START"

// MigrateOnStart treats an empty value as false.
func MigrateOnStart() (bool, error) {
	v := os.Getenv(MigrateOnStartEnv)
	if v == "" {
		return false, nil
	}

	on, err := strconv.ParseBool(v)
	if err != nil {
		return false, fmt.Errorf("%s: %w", MigrateOnStartEnv, err)
	}

	return on, nil
}

// Migrate holds an advisory lock, so services that start together migrate one at a time.
func Migrate(ctx context.Context, pool *pgxpool.Pool, migrations fs.FS) error {
	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return err
	}

	db := stdlib.OpenDBFromPool(pool)
	defer func() { _ = db.Close() }()

	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations, goose.WithSessionLocker(locker))
	if err != nil {
		return err
	}

	results, err := provider.Up(ctx)
	if err != nil {
		return err
	}

	if len(results) > 0 {
		slog.InfoContext(ctx, "database migrations applied")
	}

	return nil
}
