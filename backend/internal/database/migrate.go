package database

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Migrate applies each migration once, in a single transaction protected by a lock.
// Legacy databases created manually require an explicit opt-in to baseline 001–005.
func Migrate(ctx context.Context, pool *pgxpool.Pool, dir string, baselineLegacy bool) error {
	files, err := filepath.Glob(filepath.Join(dir, "*.sql"))
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("no SQL migrations found in %s", dir)
	}
	sort.Strings(files)
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	if _, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(73688901)"); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, "CREATE TABLE IF NOT EXISTS schema_migrations (version TEXT PRIMARY KEY, applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW())"); err != nil {
		return err
	}
	var count, legacy int
	if err = tx.QueryRow(ctx, "SELECT COUNT(*) FROM schema_migrations").Scan(&count); err != nil {
		return err
	}
	if err = tx.QueryRow(ctx, `SELECT COUNT(*) FROM information_schema.tables WHERE table_schema='public' AND table_name IN ('applications','telemetry','ml_models','anomalies','alerts')`).Scan(&legacy); err != nil {
		return err
	}
	if count == 0 && legacy > 0 {
		if !baselineLegacy || legacy != 5 {
			return fmt.Errorf("existing legacy schema detected; back up and verify migrations 001–005, then set SENTINEL_BASELINE_LEGACY=true for one startup")
		}
		for _, path := range files {
			name := filepath.Base(path)
			if strings.HasPrefix(name, "001_") || strings.HasPrefix(name, "002_") || strings.HasPrefix(name, "003_") || strings.HasPrefix(name, "004_") || strings.HasPrefix(name, "005_") {
				if _, err = tx.Exec(ctx, "INSERT INTO schema_migrations(version) VALUES ($1)", name); err != nil {
					return err
				}
			}
		}
	}
	for _, path := range files {
		name := filepath.Base(path)
		var exists bool
		if err = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=$1)", name).Scan(&exists); err != nil {
			return err
		}
		if exists {
			continue
		}
		sql, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, string(sql)); err != nil {
			return fmt.Errorf("migration %s: %w", name, err)
		}
		if _, err = tx.Exec(ctx, "INSERT INTO schema_migrations(version) VALUES($1)", name); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// ExpireTelemetry keeps 30 days of raw readings and prediction rows.
// Incident and alert snapshots are deliberately retained.
func ExpireTelemetry(ctx context.Context, pool *pgxpool.Pool) (int64, error) {
	tag, err := pool.Exec(ctx, "DELETE FROM telemetry WHERE timestamp < NOW() - INTERVAL '30 days'")
	return tag.RowsAffected(), err
}
