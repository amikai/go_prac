package sqlcex

import (
	"context"
	_ "embed"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"testing"

	embeddedpostgres "github.com/fergusstrange/embedded-postgres"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amikai/go_prac/dbex/sqlcex/db"
)

//go:embed schema.sql
var schema string

// pool connects to one PostgreSQL server shared by every test in the package.
var pool *pgxpool.Pool

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	ctx := context.Background()

	port, err := freePort()
	if err != nil {
		log.Print(err)
		return 1
	}
	// A temp runtime dir keeps concurrent runs from sharing a data directory.
	// Downloaded binaries stay cached in ~/.embedded-postgres-go.
	runtimeDir, err := os.MkdirTemp("", "sqlcex-pg-")
	if err != nil {
		log.Print(err)
		return 1
	}
	defer os.RemoveAll(runtimeDir)

	cfg := embeddedpostgres.DefaultConfig().
		Version(embeddedpostgres.V17).
		Port(port).
		RuntimePath(runtimeDir).
		Logger(io.Discard)
	pg := embeddedpostgres.NewDatabase(cfg)
	if err := pg.Start(); err != nil {
		log.Printf("start embedded postgres: %v", err)
		return 1
	}
	defer func() {
		if err := pg.Stop(); err != nil {
			log.Printf("stop embedded postgres: %v", err)
		}
	}()

	pool, err = pgxpool.New(ctx, cfg.GetConnectionURL()+"?sslmode=disable")
	if err != nil {
		log.Print(err)
		return 1
	}
	defer pool.Close()

	// Exec without arguments uses the simple protocol, which accepts a
	// multi-statement script.
	if _, err := pool.Exec(ctx, schema); err != nil {
		log.Printf("apply schema: %v", err)
		return 1
	}

	return m.Run()
}

func freePort() (uint32, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, fmt.Errorf("find free port: %w", err)
	}
	defer l.Close()
	return uint32(l.Addr().(*net.TCPAddr).Port), nil
}

// newQueries returns Queries bound to a transaction that is rolled back when
// the test ends, so every test starts from an empty table.
func newQueries(t *testing.T) *db.Queries {
	t.Helper()
	tx, err := pool.Begin(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() {
		// t.Context() is already canceled during Cleanup.
		_ = tx.Rollback(context.Background())
	})
	return db.New(tx)
}

func TestCreateAndGetAuthor(t *testing.T) {
	q := newQueries(t)

	created, err := q.CreateAuthor(t.Context(), db.CreateAuthorParams{
		Name: "amy",
		Bio:  pgtype.Text{String: "writes Go", Valid: true},
	})
	require.NoError(t, err)
	assert.NotZero(t, created.ID)

	got, err := q.GetAuthor(t.Context(), created.ID)
	require.NoError(t, err)
	assert.Equal(t, created, got)
}

func TestGetAuthorNotFound(t *testing.T) {
	q := newQueries(t)

	_, err := q.GetAuthor(t.Context(), 42)
	assert.ErrorIs(t, err, pgx.ErrNoRows)
}

// A mock cannot catch this: the UNIQUE constraint lives in the real schema.
func TestCreateAuthorDuplicateName(t *testing.T) {
	q := newQueries(t)

	_, err := q.CreateAuthor(t.Context(), db.CreateAuthorParams{Name: "amy"})
	require.NoError(t, err)

	_, err = q.CreateAuthor(t.Context(), db.CreateAuthorParams{Name: "amy"})
	var pgErr *pgconn.PgError
	require.ErrorAs(t, err, &pgErr)
	assert.Equal(t, "23505", pgErr.Code) // unique_violation
	assert.Equal(t, "authors_name_key", pgErr.ConstraintName)
}

func TestListAuthorsOrderedByName(t *testing.T) {
	q := newQueries(t)

	for _, name := range []string{"carol", "amy", "bob"} {
		_, err := q.CreateAuthor(t.Context(), db.CreateAuthorParams{Name: name})
		require.NoError(t, err)
	}

	authors, err := q.ListAuthors(t.Context())
	require.NoError(t, err)

	var names []string
	for _, a := range authors {
		names = append(names, a.Name)
	}
	assert.Equal(t, []string{"amy", "bob", "carol"}, names)
}

func TestUpdateAuthorBioToNull(t *testing.T) {
	q := newQueries(t)

	a, err := q.CreateAuthor(t.Context(), db.CreateAuthorParams{
		Name: "amy",
		Bio:  pgtype.Text{String: "old bio", Valid: true},
	})
	require.NoError(t, err)

	// A zero pgtype.Text is SQL NULL.
	updated, err := q.UpdateAuthorBio(t.Context(), db.UpdateAuthorBioParams{ID: a.ID})
	require.NoError(t, err)
	assert.False(t, updated.Bio.Valid)
}

func TestDeleteAuthor(t *testing.T) {
	q := newQueries(t)

	a, err := q.CreateAuthor(t.Context(), db.CreateAuthorParams{Name: "amy"})
	require.NoError(t, err)

	require.NoError(t, q.DeleteAuthor(t.Context(), a.ID))

	_, err = q.GetAuthor(t.Context(), a.ID)
	assert.ErrorIs(t, err, pgx.ErrNoRows)
}

// Every test above inserts "amy" into a UNIQUE column. They pass only because
// each test's transaction is rolled back; this test checks that directly.
func TestRollbackIsolatesTests(t *testing.T) {
	t.Run("insert", func(t *testing.T) {
		q := newQueries(t)
		_, err := q.CreateAuthor(t.Context(), db.CreateAuthorParams{Name: "amy"})
		require.NoError(t, err)
	})

	t.Run("table is empty again", func(t *testing.T) {
		q := newQueries(t)
		authors, err := q.ListAuthors(t.Context())
		require.NoError(t, err)
		assert.Empty(t, authors)
	})
}
