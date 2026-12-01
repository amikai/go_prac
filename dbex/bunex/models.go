// Package bunex shows the bun ORM on top of modernc.org/sqlite, a pure Go
// (cgo-free) SQLite driver.
package bunex

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/sqlitedialect"
	_ "modernc.org/sqlite" // registers the "sqlite" database/sql driver
)

type User struct {
	bun.BaseModel `bun:"table:users"`

	ID        int64     `bun:",pk,autoincrement"`
	Name      string    `bun:",notnull,unique"`
	Email     string    `bun:",nullzero"` // "" is stored as NULL
	CreatedAt time.Time `bun:",nullzero,notnull,default:current_timestamp"`

	Posts []*Post `bun:"rel:has-many,join:id=user_id"`
}

type Post struct {
	bun.BaseModel `bun:"table:posts"`

	ID     int64  `bun:",pk,autoincrement"`
	UserID int64  `bun:",notnull"`
	Title  string `bun:",notnull"`

	User *User `bun:"rel:belongs-to,join:user_id=id"`
}

// Open opens a SQLite database through modernc.org/sqlite and wraps it in bun.
//
// SQLite does not enforce foreign keys unless each connection turns them on,
// so the DSN sets the pragma for every connection the pool opens.
func Open(dsn string) (*bun.DB, error) {
	sqldb, err := sql.Open("sqlite", dsn+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	return bun.NewDB(sqldb, sqlitedialect.New()), nil
}

// CreateSchema creates the tables. Real projects usually use bun/migrate.
func CreateSchema(ctx context.Context, db bun.IDB) error {
	if _, err := db.NewCreateTable().Model((*User)(nil)).Exec(ctx); err != nil {
		return fmt.Errorf("create users: %w", err)
	}
	_, err := db.NewCreateTable().Model((*Post)(nil)).
		ForeignKey(`("user_id") REFERENCES "users" ("id") ON DELETE CASCADE`).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("create posts: %w", err)
	}
	return nil
}
