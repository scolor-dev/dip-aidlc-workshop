// Package dbtest provides shared helpers for repository-layer tests that
// exercise a real PostgreSQL instance via pgx (round-trip / integration
// tests — PBT-02, "DB write/read round-trip").
//
// These tests require a migrated database reachable at TEST_DATABASE_URL.
// They are skipped automatically when that variable is not set, so `go
// test ./...` remains runnable in environments without PostgreSQL (e.g.
// this sandbox); see build-and-test/integration-test-instructions.md for
// how to provision the database in CI / local development.
package dbtest

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	dialTimeout  = 5 * time.Second
	queryTimeout = 10 * time.Second
)

// Pool connects to TEST_DATABASE_URL and returns a pool for the test to
// use, or skips the test if the variable is unset or the database is
// unreachable. The pool is closed automatically via t.Cleanup.
func Pool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping repository integration test (see build-and-test/integration-test-instructions.md)")
	}

	ctx, cancel := context.WithTimeout(context.Background(), dialTimeout)
	defer cancel()

	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Skipf("failed to create pool for TEST_DATABASE_URL: %v", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		t.Skipf("failed to reach TEST_DATABASE_URL: %v", err)
	}

	t.Cleanup(pool.Close)
	return pool
}

// Reset truncates the given tables (and anything that cascades from them),
// restarting identity sequences, so each test starts from a clean slate
// without needing to re-run migrations.
func Reset(t *testing.T, pool *pgxpool.Pool, tables ...string) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)
	defer cancel()

	for _, table := range tables {
		if _, err := pool.Exec(ctx, "TRUNCATE TABLE "+table+" RESTART IDENTITY CASCADE"); err != nil {
			t.Fatalf("failed to truncate table %q: %v", table, err)
		}
	}
}
