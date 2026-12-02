package bunex

import (
	"database/sql/driver"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
)

type Settings struct {
	Theme    string   `json:"theme"`
	Beta     bool     `json:"beta"`
	Features []string `json:"features"`
}

type Status int

const (
	StatusActive Status = iota + 1
	StatusBanned
)

var statusNames = map[Status]string{StatusActive: "active", StatusBanned: "banned"}

func (s Status) Value() (driver.Value, error) {
	name, ok := statusNames[s]
	if !ok {
		return nil, fmt.Errorf("invalid status %d", s)
	}
	return name, nil
}

func (s *Status) Scan(src any) error {
	var name string
	switch v := src.(type) {
	case string:
		name = v
	case []byte:
		name = string(v)
	default:
		return fmt.Errorf("unexpected status type %T", src)
	}
	for k, n := range statusNames {
		if n == name {
			*s = k
			return nil
		}
	}
	return fmt.Errorf("unknown status %q", name)
}

type Account struct {
	bun.BaseModel `bun:"table:accounts"`

	ID          int64 `bun:",pk,autoincrement"`
	Status      Status
	Settings    Settings          `bun:"type:json"`
	Labels      map[string]string `bun:"type:json"`
	DisplayName string            `bun:"display_name"`
}

func TestJSONAndCustomTypes(t *testing.T) {
	t.Parallel()
	db := newEmptyDB(t)
	ctx := t.Context()
	createTables(t, db, (*Account)(nil))

	a := &Account{
		Status:      StatusBanned,
		Settings:    Settings{Theme: "dark", Beta: true, Features: []string{"search"}},
		Labels:      map[string]string{"team": "core"},
		DisplayName: "amy",
	}
	_, err := db.NewInsert().Model(a).Exec(ctx)
	require.NoError(t, err)

	got := &Account{ID: a.ID}
	require.NoError(t, db.NewSelect().Model(got).WherePK().Scan(ctx))
	assert.Equal(t, a, got, "JSON and Status round-trip")

	var settingsJSON, status string
	err = db.NewSelect().Model((*Account)(nil)).Column("settings", "status").
		Where("id = ?", a.ID).Scan(ctx, &settingsJSON, &status)
	require.NoError(t, err)
	assert.JSONEq(t, `{"theme":"dark","beta":true,"features":["search"]}`, settingsJSON)
	assert.Equal(t, "banned", status)

	var beta []int64
	err = db.NewSelect().Model((*Account)(nil)).Column("id").
		Where("json_extract(settings, '$.beta') = 1").Scan(ctx, &beta)
	require.NoError(t, err)
	assert.Equal(t, []int64{a.ID}, beta)
}

func TestCreateTableDDL(t *testing.T) {
	t.Parallel()
	db := newEmptyDB(t)

	ddl := db.NewCreateTable().Model((*Account)(nil)).IfNotExists().String()
	assert.True(t, strings.HasPrefix(ddl, `CREATE TABLE IF NOT EXISTS "accounts"`), ddl)
	assert.Contains(t, ddl, `"settings" json`)
	// bun infers the column type from the Go kind (int), not from Value().
	// SQLite's flexible typing still accepts the text that Value() returns.
	assert.Contains(t, ddl, `"status" INTEGER`)
	assert.Contains(t, ddl, `"display_name" VARCHAR`)
}
