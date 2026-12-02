package bunex

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dbfixture"
	"github.com/uptrace/bun/migrate"
)

func tableColumns(t *testing.T, db *bun.DB, table string) []string {
	t.Helper()
	var cols []string
	err := db.NewSelect().
		TableExpr("pragma_table_info(?)", table).
		Column("name").
		Scan(t.Context(), &cols)
	require.NoError(t, err)
	return cols
}

func TestMigrate(t *testing.T) {
	t.Parallel()
	db := newEmptyDB(t)
	ctx := t.Context()

	m := migrate.NewMigrator(db, Migrations)
	require.NoError(t, m.Init(ctx))

	require.NoError(t, m.Lock(ctx))
	group, err := m.Migrate(ctx)
	require.NoError(t, m.Unlock(ctx))
	require.NoError(t, err)

	assert.EqualValues(t, 1, group.ID)
	assert.Len(t, group.Migrations, 2)
	assert.Equal(t, []string{"id", "name", "slogan"}, tableColumns(t, db, "teams"))

	status, err := m.MigrationsWithStatus(ctx)
	require.NoError(t, err)
	assert.Len(t, status.Applied(), 2)
	assert.Empty(t, status.Unapplied())

	group, err = m.Migrate(ctx)
	require.NoError(t, err)
	assert.True(t, group.IsZero())

	_, err = m.Rollback(ctx)
	require.NoError(t, err)
	assert.Empty(t, tableColumns(t, db, "teams"), "table dropped")
}

func TestFixtures(t *testing.T) {
	t.Parallel()
	db := newEmptyDB(t)
	ctx := t.Context()

	// dbfixture looks models up by name, so they must be registered.
	db.RegisterModel((*User)(nil), (*Post)(nil))
	fixture := dbfixture.New(db, dbfixture.WithRecreateTables())
	require.NoError(t, fixture.Load(ctx, os.DirFS("testdata"), "fixture.yml"))

	amy := fixture.MustRow("User.amy").(*User)
	bobsPost := fixture.MustRow("Post.bobs").(*Post)
	assert.Equal(t, "amy@example.com", amy.Email)
	assert.Equal(t, "hello from bob", bobsPost.Title)

	u := new(User)
	err := db.NewSelect().Model(u).Relation("Posts").Where("user.id = ?", amy.ID).Scan(ctx)
	require.NoError(t, err)
	assert.Len(t, u.Posts, 2)
}
