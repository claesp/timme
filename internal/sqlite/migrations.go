package sqlite

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"

	"github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var migrations embed.FS

// ErrIncompatibleSchema identifies an unknown, newer, or inconsistent schema.
var ErrIncompatibleSchema = errors.New(
	"database schema is not supported by this Timme version: use a compatible release or restore a backup",
)

func initialize(ctx context.Context, db *sql.DB) error {
	migrationFS, err := fs.Sub(migrations, "migrations")
	if err != nil {
		return fmt.Errorf("read migrations: %w", err)
	}
	return migrate(ctx, db, migrationFS)
}

func migrate(ctx context.Context, db *sql.DB, migrationFS fs.FS) error {
	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("connect database: %w", err)
	}
	provider, err := goose.NewProvider(
		goose.DialectSQLite3,
		db,
		migrationFS,
		goose.WithDisableGlobalRegistry(true),
	)
	if err != nil {
		return fmt.Errorf("prepare migrations: %w", err)
	}
	// Goose's version methods can create history, so inspect it before any writes.
	if err := checkSchema(ctx, db, provider.ListSources()); err != nil {
		return err
	}
	if _, err := db.ExecContext(ctx, "PRAGMA journal_mode=WAL"); err != nil {
		return fmt.Errorf("enable wal: %w", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("migrate database: %w", err)
	}
	return nil
}

func checkSchema(ctx context.Context, db *sql.DB, sources []*goose.Source) (resultErr error) {
	var revision, tables int
	var hasHistory bool
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&revision); err != nil {
		return fmt.Errorf("read schema marker: %w", err)
	}
	if err := db.QueryRowContext(ctx, `SELECT count(*), coalesce(max(name='goose_db_version'), 0)
		FROM sqlite_schema WHERE type='table' AND name NOT LIKE 'sqlite_%'`).Scan(&tables, &hasHistory); err != nil {
		return fmt.Errorf("inspect schema: %w", err)
	}
	if tables == 0 && revision == 0 {
		return nil
	}
	if !hasHistory {
		return ErrIncompatibleSchema
	}
	known := map[int64]bool{0: true}
	for _, source := range sources {
		known[source.Version] = true
	}
	rows, err := db.QueryContext(ctx, "SELECT version_id, is_applied FROM goose_db_version ORDER BY id")
	if err != nil {
		return errors.Join(ErrIncompatibleSchema, fmt.Errorf("read migration history: %w", err))
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()
	applied := map[int64]bool{}
	for rows.Next() {
		var version int64
		var isApplied bool
		if err := rows.Scan(&version, &isApplied); err != nil {
			return fmt.Errorf("read migration record: %w", err)
		}
		isInvalidVersion := !known[version] || applied[version]
		if isInvalidVersion || !isApplied {
			return ErrIncompatibleSchema
		}
		applied[version] = true
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("read migration history: %w", err)
	}
	if !applied[0] {
		return ErrIncompatibleSchema
	}
	var latest int64
	isMissing := false
	for _, source := range sources {
		if !applied[source.Version] {
			isMissing = true
			continue
		}
		if isMissing {
			return ErrIncompatibleSchema
		}
		latest = source.Version
	}
	isEmptyHistory := latest == 0 && tables == 1
	switch {
	case isEmptyHistory && revision == 0:
		// A failed initial migration can leave only Goose's version-zero record.
		return nil
	case latest == 1 && revision == 2:
		return nil
	case latest >= 2 && revision == 3:
		// Marker 3 identifies migration-aware releases. Goose tracks later changes.
		return nil
	default:
		return ErrIncompatibleSchema
	}
}
