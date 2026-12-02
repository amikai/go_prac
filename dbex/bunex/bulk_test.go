package bunex

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReturning(t *testing.T) {
	t.Parallel()
	db := newDB(t)
	ctx := t.Context()
	_, err := db.NewInsert().Model(&[]User{{Name: "amy"}, {Name: "bob"}, {Name: "carol"}}).Exec(ctx)
	require.NoError(t, err)

	// DELETE ... RETURNING: get the deleted rows back in one round trip.
	var deleted []User
	err = db.NewDelete().Model(&deleted).
		Where("name != ?", "amy").
		Returning("id, name").
		Scan(ctx)
	require.NoError(t, err)
	assert.Len(t, deleted, 2)

	// UPDATE ... RETURNING into plain variables.
	var name string
	err = db.NewUpdate().Model((*User)(nil)).
		Set("name = upper(name)").
		Where("name = ?", "amy").
		Returning("name").
		Scan(ctx, &name)
	require.NoError(t, err)
	assert.Equal(t, "AMY", name)
}

func TestBulkUpdate(t *testing.T) {
	t.Parallel()
	db := newDB(t)
	ctx := t.Context()

	users := []User{{Name: "amy"}, {Name: "bob"}}
	_, err := db.NewInsert().Model(&users).Exec(ctx)
	require.NoError(t, err)

	// Bulk updates every row from the slice in ONE statement:
	//   WITH _data (id, name, email, created_at) AS (VALUES (1, ...), (2, ...))
	//   UPDATE users AS user SET email = _data.email FROM _data
	//   WHERE user.id = _data.id
	// Column("email") limits the SET clause; the CTE still carries every column.
	users[0].Email = "amy@example.com"
	users[1].Email = "bob@example.com"
	_, err = db.NewUpdate().Model(&users).Column("email").Bulk().Exec(ctx)
	require.NoError(t, err)

	var emails []string
	require.NoError(t, db.NewSelect().Model((*User)(nil)).Column("email").Order("name").Scan(ctx, &emails))
	assert.Equal(t, []string{"amy@example.com", "bob@example.com"}, emails)
}

func TestValuesCTE(t *testing.T) {
	t.Parallel()
	db := newDB(t)
	ctx := t.Context()
	_, err := db.NewInsert().Model(&[]User{{Name: "amy"}, {Name: "bob"}}).Exec(ctx)
	require.NoError(t, err)

	// NewValues turns a Go slice into a VALUES list you can join against,
	// for example to look up many keys in one query.
	wanted := []User{{Name: "bob"}, {Name: "zed"}}
	var found []string
	err = db.NewSelect().
		With("wanted", db.NewValues(&wanted).Column("name")).
		Model((*User)(nil)).
		Column("user.name").
		Join("JOIN wanted ON wanted.name = user.name").
		Scan(ctx, &found)
	require.NoError(t, err)
	assert.Equal(t, []string{"bob"}, found)
}
