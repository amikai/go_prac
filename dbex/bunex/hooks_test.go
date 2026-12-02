package bunex

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
)

type Article struct {
	bun.BaseModel `bun:"table:articles"`

	ID        int64 `bun:",pk,autoincrement"`
	Title     string
	Slug      string    `bun:",notnull"`
	CreatedAt time.Time `bun:",notnull"`
	UpdatedAt time.Time `bun:",notnull"`

	Loaded bool `bun:"-"`
}

var (
	_ bun.BeforeAppendModelHook = (*Article)(nil)
	_ bun.AfterScanRowHook      = (*Article)(nil)
)

func (a *Article) BeforeAppendModel(ctx context.Context, query bun.Query) error {
	now := time.Now()
	switch query.(type) {
	case *bun.InsertQuery:
		a.CreatedAt = now
		a.UpdatedAt = now
		a.Slug = strings.ReplaceAll(strings.ToLower(a.Title), " ", "-")
	case *bun.UpdateQuery:
		a.UpdatedAt = now
	}
	return nil
}

func (a *Article) AfterScanRow(ctx context.Context) error {
	a.Loaded = true
	return nil
}

func TestModelHooks(t *testing.T) {
	t.Parallel()
	db := newEmptyDB(t)
	ctx := t.Context()
	createTables(t, db, (*Article)(nil))

	a := &Article{Title: "Hello Bun World"}
	_, err := db.NewInsert().Model(a).Exec(ctx)
	require.NoError(t, err)
	assert.Equal(t, "hello-bun-world", a.Slug, "set by BeforeAppendModel")
	assert.False(t, a.CreatedAt.IsZero())
	created := a.UpdatedAt

	time.Sleep(10 * time.Millisecond)
	_, err = db.NewUpdate().Model(a).WherePK().Exec(ctx)
	require.NoError(t, err)
	assert.True(t, a.UpdatedAt.After(created), "UpdatedAt bumped on UPDATE")

	got := &Article{ID: a.ID}
	require.NoError(t, db.NewSelect().Model(got).WherePK().Scan(ctx))
	assert.True(t, got.Loaded, "set by AfterScanRow")
	assert.Equal(t, "hello-bun-world", got.Slug)
}

type queryRecorder struct {
	mu      sync.Mutex
	queries []string
}

func (r *queryRecorder) BeforeQuery(ctx context.Context, e *bun.QueryEvent) context.Context {
	return ctx
}

func (r *queryRecorder) AfterQuery(ctx context.Context, e *bun.QueryEvent) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.queries = append(r.queries, e.Operation()+" "+time.Since(e.StartTime).Round(time.Hour).String())
}

func TestQueryHook(t *testing.T) {
	t.Parallel()
	rec := &queryRecorder{}
	db := newDB(t).WithQueryHook(rec)
	ctx := t.Context()

	_, err := db.NewInsert().Model(&User{Name: "amy"}).Exec(ctx)
	require.NoError(t, err)
	_, err = db.NewSelect().Model((*User)(nil)).Count(ctx)
	require.NoError(t, err)

	assert.Equal(t, []string{"INSERT 0s", "SELECT 0s"}, rec.queries)
}
