package bunex

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
)

func seedUsersAndPosts(t *testing.T, db *bun.DB) {
	t.Helper()
	ctx := t.Context()
	users := []*User{{Name: "amy"}, {Name: "bob"}, {Name: "carol"}}
	_, err := db.NewInsert().Model(&users).Exec(ctx)
	require.NoError(t, err)
	posts := []*Post{
		{UserID: users[0].ID, Title: "a1"},
		{UserID: users[0].ID, Title: "a2"},
		{UserID: users[0].ID, Title: "a3"},
		{UserID: users[1].ID, Title: "b1"},
	}
	_, err = db.NewInsert().Model(&posts).Exec(ctx)
	require.NoError(t, err)
}

func TestGroupByHaving(t *testing.T) {
	t.Parallel()
	db := newDB(t)
	seedUsersAndPosts(t, db)

	var rows []struct {
		UserID    int64
		PostCount int
	}
	err := db.NewSelect().Model((*Post)(nil)).
		Column("user_id").
		ColumnExpr("count(*) AS post_count").
		Group("user_id").
		Having("count(*) > ?", 1).
		Scan(t.Context(), &rows)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, 3, rows[0].PostCount)
}

func TestSubquery(t *testing.T) {
	t.Parallel()
	db := newDB(t)
	seedUsersAndPosts(t, db)
	ctx := t.Context()

	authors := db.NewSelect().Model((*Post)(nil)).Column("user_id")
	var names []string
	err := db.NewSelect().Model((*User)(nil)).
		Column("name").
		Where("id IN (?)", authors).
		Order("name").
		Scan(ctx, &names)
	require.NoError(t, err)
	assert.Equal(t, []string{"amy", "bob"}, names)

	counts := db.NewSelect().Model((*Post)(nil)).
		Column("user_id").
		ColumnExpr("count(*) AS n").
		Group("user_id")
	var maxPosts int
	err = db.NewSelect().
		TableExpr("(?) AS counts", counts).
		ColumnExpr("max(n)").
		Scan(ctx, &maxPosts)
	require.NoError(t, err)
	assert.Equal(t, 3, maxPosts)
}

type Category struct {
	bun.BaseModel `bun:"table:categories"`

	ID       int64 `bun:",pk,autoincrement"`
	ParentID int64 `bun:",nullzero"`
	Name     string
}

func TestRecursiveCTE(t *testing.T) {
	t.Parallel()
	db := newEmptyDB(t)
	ctx := t.Context()
	createTables(t, db, (*Category)(nil))

	root := &Category{Name: "root"}
	_, err := db.NewInsert().Model(root).Exec(ctx)
	require.NoError(t, err)
	golang := &Category{ParentID: root.ID, Name: "go"}
	_, err = db.NewInsert().Model(golang).Exec(ctx)
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&[]Category{
		{ParentID: golang.ID, Name: "generics"},
		{ParentID: root.ID, Name: "rust"},
	}).Exec(ctx)
	require.NoError(t, err)

	anchor := db.NewSelect().Model((*Category)(nil)).
		Column("id", "name").
		ColumnExpr("0 AS depth").
		Where("id = ?", golang.ID)
	step := db.NewSelect().
		TableExpr("categories AS c").
		ColumnExpr("c.id, c.name, subtree.depth + 1").
		Join("JOIN subtree ON c.parent_id = subtree.id")

	var tree []struct {
		Name  string
		Depth int
	}
	err = db.NewSelect().
		WithRecursive("subtree", anchor.UnionAll(step)).
		Table("subtree").
		Column("name", "depth").
		Order("depth").
		Scan(ctx, &tree)
	require.NoError(t, err)
	require.Len(t, tree, 2)
	assert.Equal(t, "go", tree[0].Name)
	assert.Equal(t, "generics", tree[1].Name)
	assert.Equal(t, 1, tree[1].Depth)
}

func TestWindowFunction(t *testing.T) {
	t.Parallel()
	db := newDB(t)
	seedUsersAndPosts(t, db)

	var rows []struct {
		Title string
		Rank  int
	}
	err := db.NewSelect().Model((*Post)(nil)).
		Column("title").
		ColumnExpr("row_number() OVER (PARTITION BY user_id ORDER BY title DESC) AS rank").
		OrderExpr("user_id, rank").
		Scan(t.Context(), &rows)
	require.NoError(t, err)
	require.Len(t, rows, 4)
	assert.Equal(t, "a3", rows[0].Title)
	assert.Equal(t, 1, rows[0].Rank)
	assert.Equal(t, "b1", rows[3].Title)
	assert.Equal(t, 1, rows[3].Rank)
}

func withNamePrefix(prefix string) func(*bun.SelectQuery) *bun.SelectQuery {
	return func(q *bun.SelectQuery) *bun.SelectQuery {
		return q.Where("?TableAlias.name LIKE ?", prefix+"%")
	}
}

func paginate(page, size int64) func(*bun.SelectQuery) *bun.SelectQuery {
	return func(q *bun.SelectQuery) *bun.SelectQuery {
		return q.Limit(size).Offset((page - 1) * size)
	}
}

func TestApplyScopes(t *testing.T) {
	t.Parallel()
	db := newDB(t)
	ctx := t.Context()
	_, err := db.NewInsert().Model(&[]User{{Name: "ann"}, {Name: "amy"}, {Name: "abe"}, {Name: "bob"}}).Exec(ctx)
	require.NoError(t, err)

	var users []User
	err = db.NewSelect().Model(&users).
		Apply(withNamePrefix("a"), paginate(2, 2)).
		Order("name").
		Scan(ctx)
	require.NoError(t, err)
	require.Len(t, users, 1)
	assert.Equal(t, "ann", users[0].Name, "page 2 of [abe amy ann]")
}

func TestPlaceholders(t *testing.T) {
	t.Parallel()
	db := newDB(t)
	seedUsersAndPosts(t, db)
	ctx := t.Context()

	t.Run("bun.List expands a slice for IN", func(t *testing.T) {
		var users []User
		err := db.NewSelect().Model(&users).
			Where("name IN (?)", bun.List([]string{"amy", "carol"})).
			Order("name").
			Scan(ctx)
		require.NoError(t, err)
		require.Len(t, users, 2)
	})

	t.Run("named args from a struct or the DB", func(t *testing.T) {
		// A single struct argument supplies ?column_name placeholders.
		// Maps are NOT supported: ?wanted would stay in the SQL unreplaced.
		args := struct{ Wanted string }{Wanted: "bob"}
		n, err := db.NewSelect().Model((*User)(nil)).Where("name = ?wanted", args).Count(ctx)
		require.NoError(t, err)
		assert.EqualValues(t, 1, n)

		n, err = db.WithNamedArg("wanted", "amy").NewSelect().Model((*User)(nil)).
			Where("name = ?wanted").
			Count(ctx)
		require.NoError(t, err)
		assert.EqualValues(t, 1, n)
	})

	t.Run("bun.Ident quotes identifiers, bun.Safe inserts raw SQL", func(t *testing.T) {
		var names []string
		err := db.NewSelect().Model((*User)(nil)).
			ColumnExpr("?", bun.Ident("name")).
			OrderExpr("? ?", bun.Ident("name"), bun.Safe("DESC")).
			Scan(ctx, &names)
		require.NoError(t, err)
		assert.Equal(t, []string{"carol", "bob", "amy"}, names)
	})
}

func TestScanTargets(t *testing.T) {
	t.Parallel()
	db := newDB(t)
	seedUsersAndPosts(t, db)
	ctx := t.Context()

	t.Run("into a map", func(t *testing.T) {
		m := map[string]any{}
		err := db.NewSelect().Model((*User)(nil)).Column("id", "name").Where("name = ?", "amy").Scan(ctx, &m)
		require.NoError(t, err)
		assert.Equal(t, "amy", m["name"])
	})

	t.Run("into a slice of maps without a model", func(t *testing.T) {
		var rows []map[string]any
		err := db.NewSelect().Table("posts").Column("title").Order("title").Scan(ctx, &rows)
		require.NoError(t, err)
		require.Len(t, rows, 4)
		assert.Equal(t, "a1", rows[0]["title"])
	})

	t.Run("into separate variables", func(t *testing.T) {
		var name string
		var posts int
		err := db.NewSelect().Model((*User)(nil)).
			Column("user.name").
			ColumnExpr("(SELECT count(*) FROM posts WHERE posts.user_id = user.id)").
			Where("user.name = ?", "amy").
			Scan(ctx, &name, &posts)
		require.NoError(t, err)
		assert.Equal(t, "amy", name)
		assert.Equal(t, 3, posts)
	})

	t.Run("columns into parallel slices", func(t *testing.T) {
		var ids []int64
		var names []string
		err := db.NewSelect().Model((*User)(nil)).Column("id", "name").Order("id").Scan(ctx, &ids, &names)
		require.NoError(t, err)
		assert.Equal(t, []string{"amy", "bob", "carol"}, names)
		assert.Len(t, ids, 3)
	})

	t.Run("stream rows one by one", func(t *testing.T) {
		rows, err := db.NewSelect().Model((*Post)(nil)).Order("title").Rows(ctx)
		require.NoError(t, err)
		defer rows.Close()

		var titles []string
		for rows.Next() {
			p := new(Post)
			require.NoError(t, db.ScanRow(ctx, rows, p))
			titles = append(titles, p.Title)
		}
		require.NoError(t, rows.Err())
		assert.Equal(t, []string{"a1", "a2", "a3", "b1"}, titles)
	})
}

func TestUnion(t *testing.T) {
	t.Parallel()
	db := newDB(t)
	seedUsersAndPosts(t, db)

	var names []string
	users := db.NewSelect().Model((*User)(nil)).ColumnExpr("name AS label")
	posts := db.NewSelect().Model((*Post)(nil)).ColumnExpr("title AS label")
	err := db.NewSelect().
		TableExpr("(?) AS u", users.Union(posts)).
		Column("label").
		Order("label").
		Limit(3).
		Scan(t.Context(), &names)
	require.NoError(t, err)
	assert.Equal(t, []string{"a1", "a2", "a3"}, names)
}
