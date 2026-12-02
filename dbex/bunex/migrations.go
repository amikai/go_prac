package bunex

import (
	"embed"

	"github.com/uptrace/bun/migrate"
)

// SQL migrations named <version>_<comment>.up.sql / .down.sql. A "--bun:split"
// line separates statements that must run one at a time.
//
//go:embed migrations/*.sql
var migrationFiles embed.FS

// Migrations is the collection a migrate.Migrator runs. Go migrations can be
// added to the same collection with Migrations.MustRegister.
var Migrations = migrate.NewMigrations()

func init() {
	if err := Migrations.Discover(migrationFiles); err != nil {
		panic(err)
	}
}
