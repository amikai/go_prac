package bunex

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
)

type Note struct {
	bun.BaseModel `bun:"table:notes"`

	ID        int64 `bun:",pk,autoincrement"`
	Body      string
	DeletedAt time.Time `bun:",soft_delete,nullzero"`
}

func TestSoftDelete(t *testing.T) {
	t.Parallel()
	db := newEmptyDB(t)
	ctx := t.Context()
	createTables(t, db, (*Note)(nil))

	notes := []Note{{Body: "keep"}, {Body: "trash"}}
	_, err := db.NewInsert().Model(&notes).Exec(ctx)
	require.NoError(t, err)

	_, err = db.NewDelete().Model(&notes[1]).WherePK().Exec(ctx)
	require.NoError(t, err)

	var visible []Note
	require.NoError(t, db.NewSelect().Model(&visible).Scan(ctx))
	require.Len(t, visible, 1, "deleted rows are hidden by default")
	assert.Equal(t, "keep", visible[0].Body)

	var deleted []Note
	require.NoError(t, db.NewSelect().Model(&deleted).WhereDeleted().Scan(ctx))
	require.Len(t, deleted, 1)
	assert.Equal(t, "trash", deleted[0].Body)
	assert.False(t, deleted[0].DeletedAt.IsZero())

	all, err := db.NewSelect().Model((*Note)(nil)).WhereAllWithDeleted().Count(ctx)
	require.NoError(t, err)
	assert.EqualValues(t, 2, all)

	// WhereAllWithDeleted lets UPDATE see the row.
	_, err = db.NewUpdate().Model((*Note)(nil)).
		Set("deleted_at = NULL").
		Where("id = ?", notes[1].ID).
		WhereAllWithDeleted().
		Exec(ctx)
	require.NoError(t, err)
	n, err := db.NewSelect().Model((*Note)(nil)).Count(ctx)
	require.NoError(t, err)
	assert.EqualValues(t, 2, n, "restored")

	_, err = db.NewDelete().Model(&notes[1]).WherePK().ForceDelete().Exec(ctx)
	require.NoError(t, err)
	all, err = db.NewSelect().Model((*Note)(nil)).WhereAllWithDeleted().Count(ctx)
	require.NoError(t, err)
	assert.EqualValues(t, 1, all)
}
