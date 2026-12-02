package bunex

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/extra/bundebug"
	"modernc.org/sqlite"
)

func newDB(t *testing.T) *bun.DB {
	t.Helper()
	db := newEmptyDB(t)
	require.NoError(t, CreateSchema(t.Context(), db))
	return db
}

func newEmptyDB(t *testing.T) *bun.DB {
	t.Helper()
	// A ":memory:" DSN is per connection: every new connection in the pool sees a
	// different empty database. A file in t.TempDir() avoids that trap.
	db, err := Open(filepath.Join(t.TempDir(), "test.db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	// WithQueryHook returns a copy; the original db is left without the hook.
	// Run with BUNDEBUG=2 go test -v to print every query.
	return db.WithQueryHook(bundebug.NewQueryHook(bundebug.FromEnv("BUNDEBUG")))
}

func createTables(t *testing.T, db bun.IDB, models ...any) {
	t.Helper()
	for _, m := range models {
		_, err := db.NewCreateTable().Model(m).Exec(t.Context())
		require.NoError(t, err)
	}
}

func sqliteCode(err error) int {
	if e, ok := errors.AsType[*sqlite.Error](err); ok {
		return e.Code()
	}
	return 0
}
