package bunex

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/extra/bundebug"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// newDB gives each test its own database file, so tests can run in parallel.
//
// A ":memory:" DSN is per connection: every new connection in the pool sees a
// different empty database. A file in t.TempDir() avoids that trap.
// Run with BUNDEBUG=2 to print every query.
func newDB(t *testing.T) *bun.DB {
	t.Helper()
	db, err := Open(filepath.Join(t.TempDir(), "test.db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	// WithQueryHook returns a copy; the original db is left without the hook.
	db = db.WithQueryHook(bundebug.NewQueryHook(bundebug.FromEnv("BUNDEBUG")))
	require.NoError(t, CreateSchema(t.Context(), db))
	return db
}

func sqliteCode(err error) int {
	if e, ok := errors.AsType[*sqlite.Error](err); ok {
		return e.Code()
	}
	return 0
}

func TestInsertAndSelect(t *testing.T) {
	t.Parallel()
	db := newDB(t)
	ctx := t.Context()

	u := &User{Name: "amy", Email: "amy@example.com"}
	_, err := db.NewInsert().Model(u).Exec(ctx)
	require.NoError(t, err)
	assert.NotZero(t, u.ID, "bun fills the autoincrement ID back into the model")

	got := new(User)
	err = db.NewSelect().Model(got).Where("id = ?", u.ID).Scan(ctx)
	require.NoError(t, err)
	assert.Equal(t, "amy", got.Name)
	// The column default ran in SQLite and bun scanned it into time.Time.
	assert.WithinDuration(t, time.Now(), got.CreatedAt, time.Minute)
}

func TestSelectNotFound(t *testing.T) {
	t.Parallel()
	db := newDB(t)

	err := db.NewSelect().Model(new(User)).Where("id = ?", 42).Scan(t.Context())
	assert.ErrorIs(t, err, sql.ErrNoRows)
}

func TestNullZero(t *testing.T) {
	t.Parallel()
	db := newDB(t)
	ctx := t.Context()

	_, err := db.NewInsert().Model(&User{Name: "amy"}).Exec(ctx)
	require.NoError(t, err)

	n, err := db.NewSelect().Model((*User)(nil)).Where("email IS NULL").Count(ctx)
	require.NoError(t, err)
	assert.EqualValues(t, 1, n, `nullzero stores "" as NULL`)
}

func TestBulkInsertQueryAndCount(t *testing.T) {
	t.Parallel()
	db := newDB(t)
	ctx := t.Context()

	users := []User{{Name: "dave"}, {Name: "amy"}, {Name: "carol"}, {Name: "bob"}}
	_, err := db.NewInsert().Model(&users).Exec(ctx)
	require.NoError(t, err)
	for _, u := range users {
		assert.NotZero(t, u.ID)
	}

	var page []User
	total, err := db.NewSelect().Model(&page).
		Where("name != ?", "dave").
		Order("name ASC").
		Limit(2).
		ScanAndCount(ctx)
	require.NoError(t, err)
	assert.EqualValues(t, 3, total, "count ignores LIMIT")
	require.Len(t, page, 2)
	assert.Equal(t, "amy", page[0].Name)
	assert.Equal(t, "bob", page[1].Name)

	// Scan a single column into a plain slice.
	var names []string
	err = db.NewSelect().Model((*User)(nil)).Column("name").Order("name").Scan(ctx, &names)
	require.NoError(t, err)
	assert.Equal(t, []string{"amy", "bob", "carol", "dave"}, names)
}

func TestUpdateAndDelete(t *testing.T) {
	t.Parallel()
	db := newDB(t)
	ctx := t.Context()

	u := &User{Name: "amy"}
	_, err := db.NewInsert().Model(u).Exec(ctx)
	require.NoError(t, err)

	// Update only the email column; WherePK uses the model's ID.
	u.Email = "new@example.com"
	_, err = db.NewUpdate().Model(u).Column("email").WherePK().Exec(ctx)
	require.NoError(t, err)

	// Or update with an explicit SET and no model instance.
	res, err := db.NewUpdate().Model((*User)(nil)).
		Set("name = ?", "amelia").
		Where("id = ?", u.ID).
		Exec(ctx)
	require.NoError(t, err)
	affected, _ := res.RowsAffected()
	assert.EqualValues(t, 1, affected)

	got := &User{ID: u.ID}
	require.NoError(t, db.NewSelect().Model(got).WherePK().Scan(ctx))
	assert.Equal(t, "amelia", got.Name)
	assert.Equal(t, "new@example.com", got.Email)

	_, err = db.NewDelete().Model(got).WherePK().Exec(ctx)
	require.NoError(t, err)
	exists, err := db.NewSelect().Model((*User)(nil)).Where("id = ?", u.ID).Exists(ctx)
	require.NoError(t, err)
	assert.False(t, exists)
}

func TestUniqueViolation(t *testing.T) {
	t.Parallel()
	db := newDB(t)
	ctx := t.Context()

	_, err := db.NewInsert().Model(&User{Name: "amy"}).Exec(ctx)
	require.NoError(t, err)

	_, err = db.NewInsert().Model(&User{Name: "amy"}).Exec(ctx)
	assert.Equal(t, sqlite3.SQLITE_CONSTRAINT_UNIQUE, sqliteCode(err))
}

func TestUpsert(t *testing.T) {
	t.Parallel()
	db := newDB(t)
	ctx := t.Context()

	_, err := db.NewInsert().Model(&User{Name: "amy", Email: "old@example.com"}).Exec(ctx)
	require.NoError(t, err)

	_, err = db.NewInsert().Model(&User{Name: "amy", Email: "new@example.com"}).
		On("CONFLICT (name) DO UPDATE").
		Set("email = EXCLUDED.email").
		Exec(ctx)
	require.NoError(t, err)

	var users []User
	require.NoError(t, db.NewSelect().Model(&users).Scan(ctx))
	require.Len(t, users, 1)
	assert.Equal(t, "new@example.com", users[0].Email)
}

func TestRelations(t *testing.T) {
	t.Parallel()
	db := newDB(t)
	ctx := t.Context()

	amy := &User{Name: "amy"}
	bob := &User{Name: "bob"}
	_, err := db.NewInsert().Model(&[]*User{amy, bob}).Exec(ctx)
	require.NoError(t, err)
	posts := []*Post{
		{UserID: amy.ID, Title: "b-post"},
		{UserID: amy.ID, Title: "a-post"},
		{UserID: bob.ID, Title: "bob-post"},
	}
	_, err = db.NewInsert().Model(&posts).Exec(ctx)
	require.NoError(t, err)

	t.Run("has-many", func(t *testing.T) {
		// bun runs a second query: SELECT ... FROM posts WHERE user_id IN (...).
		u := new(User)
		err := db.NewSelect().Model(u).
			Relation("Posts", func(q *bun.SelectQuery) *bun.SelectQuery {
				return q.Order("title")
			}).
			Where("name = ?", "amy").
			Scan(ctx)
		require.NoError(t, err)
		require.Len(t, u.Posts, 2)
		assert.Equal(t, "a-post", u.Posts[0].Title)
		assert.Equal(t, "b-post", u.Posts[1].Title)
	})

	t.Run("belongs-to", func(t *testing.T) {
		// bun JOINs users and fills Post.User.
		p := new(Post)
		err := db.NewSelect().Model(p).Relation("User").Where("title = ?", "bob-post").Scan(ctx)
		require.NoError(t, err)
		require.NotNil(t, p.User)
		assert.Equal(t, "bob", p.User.Name)
	})
}

func TestForeignKeys(t *testing.T) {
	t.Parallel()
	db := newDB(t)
	ctx := t.Context()

	t.Run("reject orphan post", func(t *testing.T) {
		_, err := db.NewInsert().Model(&Post{UserID: 999, Title: "orphan"}).Exec(ctx)
		assert.Equal(t, sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY, sqliteCode(err),
			"fails only because Open sets _pragma=foreign_keys(1)")
	})

	t.Run("cascade delete", func(t *testing.T) {
		u := &User{Name: "amy"}
		_, err := db.NewInsert().Model(u).Exec(ctx)
		require.NoError(t, err)
		_, err = db.NewInsert().Model(&Post{UserID: u.ID, Title: "hello"}).Exec(ctx)
		require.NoError(t, err)

		_, err = db.NewDelete().Model(u).WherePK().Exec(ctx)
		require.NoError(t, err)

		n, err := db.NewSelect().Model((*Post)(nil)).Count(ctx)
		require.NoError(t, err)
		assert.Zero(t, n)
	})
}

func TestRunInTx(t *testing.T) {
	t.Parallel()
	db := newDB(t)
	ctx := t.Context()
	errAbort := errors.New("abort")

	// Returning an error rolls the transaction back.
	err := db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		u := &User{Name: "amy"}
		if _, err := tx.NewInsert().Model(u).Exec(ctx); err != nil {
			return err
		}
		if _, err := tx.NewInsert().Model(&Post{UserID: u.ID, Title: "hi"}).Exec(ctx); err != nil {
			return err
		}
		return errAbort
	})
	require.ErrorIs(t, err, errAbort)

	n, err := db.NewSelect().Model((*User)(nil)).Count(ctx)
	require.NoError(t, err)
	assert.Zero(t, n, "rolled back")

	// Returning nil commits.
	err = db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		_, err := tx.NewInsert().Model(&User{Name: "amy"}).Exec(ctx)
		return err
	})
	require.NoError(t, err)

	n, err = db.NewSelect().Model((*User)(nil)).Count(ctx)
	require.NoError(t, err)
	assert.EqualValues(t, 1, n, "committed")
}

func TestRawQuery(t *testing.T) {
	t.Parallel()
	db := newDB(t)
	ctx := t.Context()

	_, err := db.NewInsert().Model(&[]User{{Name: "amy"}, {Name: "bob"}}).Exec(ctx)
	require.NoError(t, err)

	// ? placeholders are formatted by bun; ?TableName etc. are also available.
	var users []User
	err = db.NewRaw("SELECT * FROM ? WHERE name LIKE ? ORDER BY name", bun.Ident("users"), "a%").Scan(ctx, &users)
	require.NoError(t, err)
	require.Len(t, users, 1)
	assert.Equal(t, "amy", users[0].Name)
}
