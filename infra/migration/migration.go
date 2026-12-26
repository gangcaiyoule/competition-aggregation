package migration

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	projectdata "competition-aggregation/data"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const advisoryLockKey int64 = 0x434F4D5041474752 // "COMPAGGR"

const migrationTable = `CREATE TABLE IF NOT EXISTS schema_migrations (
    version INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
)`

type migrationFile struct {
	version int
	name    string
	path    string
}

// Run applies every SQL migration that has not yet been recorded. The lock and
// transaction make concurrent backend starts safe and prevent partial upgrades.
func Run(ctx context.Context, db *pgxpool.Pool) error {
	migrations, err := projectdata.MigrationFiles()
	if err != nil {
		return fmt.Errorf("open migration files: %w", err)
	}
	files, err := loadFiles(migrations)
	if err != nil {
		return err
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin migration transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, advisoryLockKey); err != nil {
		return fmt.Errorf("acquire migration lock: %w", err)
	}
	if _, err := tx.Exec(ctx, migrationTable); err != nil {
		return fmt.Errorf("create migration ledger: %w", err)
	}

	for _, file := range files {
		var applied int
		err := tx.QueryRow(ctx, `SELECT version FROM schema_migrations WHERE version=$1`, file.version).Scan(&applied)
		if err == nil {
			continue
		}
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("check migration %s: %w", file.name, err)
		}
		sql, err := fs.ReadFile(migrations, file.path)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", file.name, err)
		}
		if _, err := tx.Exec(ctx, string(sql)); err != nil {
			return fmt.Errorf("apply migration %s: %w", file.name, err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations (version,name,applied_at) VALUES ($1,$2,$3)`, file.version, file.name, time.Now().UTC()); err != nil {
			return fmt.Errorf("record migration %s: %w", file.name, err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit migrations: %w", err)
	}
	return nil
}

func loadFiles(files fs.FS) ([]migrationFile, error) {
	entries, err := fs.ReadDir(files, ".")
	if err != nil {
		return nil, fmt.Errorf("list migration files: %w", err)
	}
	result := make([]migrationFile, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".sql" {
			continue
		}
		parts := strings.SplitN(entry.Name(), "_", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("migration filename must start with a numeric version: %s", entry.Name())
		}
		version, err := strconv.Atoi(parts[0])
		if err != nil || version <= 0 {
			return nil, fmt.Errorf("invalid migration version in %s", entry.Name())
		}
		result = append(result, migrationFile{version: version, name: entry.Name(), path: entry.Name()})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].version < result[j].version })
	for i := 1; i < len(result); i++ {
		if result[i-1].version == result[i].version {
			return nil, fmt.Errorf("duplicate migration version %d", result[i].version)
		}
	}
	return result, nil
}
