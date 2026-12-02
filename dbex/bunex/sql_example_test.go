package bunex

import (
	"database/sql"
	"fmt"
	"regexp"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/sqlitedialect"
)

// sqlOnlyDB builds queries without ever connecting: sql.Open is lazy and
// String() only renders the SQL.
func sqlOnlyDB() *bun.DB {
	sqldb, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		panic(err)
	}
	return bun.NewDB(sqldb, sqlitedialect.New())
}

func Example_selectSQL() {
	db := sqlOnlyDB()
	q := db.NewSelect().
		Model((*User)(nil)).
		Column("id", "name").
		Where("name LIKE ?", "a%").
		WhereOr("email IS NULL").
		Order("name ASC").
		Limit(10)
	fmt.Println(q.String())
	// Output:
	// SELECT "user"."id", "user"."name" FROM "users" AS "user" WHERE (name LIKE 'a%') OR (email IS NULL) ORDER BY "name" ASC LIMIT 10
}

func Example_whereGroupSQL() {
	db := sqlOnlyDB()
	q := db.NewSelect().
		Model((*User)(nil)).
		Column("id").
		Where("id > ?", 10).
		WhereGroup(" AND ", func(q *bun.SelectQuery) *bun.SelectQuery {
			return q.Where("name = ?", "amy").WhereOr("name = ?", "bob")
		})
	fmt.Println(q.String())
	// Output:
	// SELECT "user"."id" FROM "users" AS "user" WHERE (id > 10) AND ((name = 'amy') OR (name = 'bob'))
}

func Example_relationJoinSQL() {
	db := sqlOnlyDB()
	q := db.NewSelect().
		Model((*Post)(nil)).
		Relation("User", func(q *bun.SelectQuery) *bun.SelectQuery { return q.Column("name") }).
		Where("post.id = ?", 1)
	fmt.Println(q.String())
	// Output:
	// SELECT "post"."id", "post"."user_id", "post"."title", "user"."name" AS "user__name" FROM "posts" AS "post" LEFT JOIN "users" AS "user" ON ("user"."id" = "post"."user_id") WHERE (post.id = 1)
}

func Example_insertOnConflictSQL() {
	db := sqlOnlyDB()
	q := db.NewInsert().
		Model(&User{Name: "amy", Email: "amy@example.com"}).
		On("CONFLICT (name) DO UPDATE").
		Set("email = EXCLUDED.email").
		Returning("id")
	fmt.Println(q.String())
	// Output:
	// INSERT INTO "users" AS "user" ("name", "email") VALUES ('amy', 'amy@example.com') ON CONFLICT (name) DO UPDATE SET email = EXCLUDED.email RETURNING id
}

func Example_softDeleteSQL() {
	db := sqlOnlyDB()
	now := regexp.MustCompile(`'\d{4}-[^']*'`)
	fmt.Println(now.ReplaceAllString(db.NewDelete().Model((*Note)(nil)).Where("id = ?", 1).String(), "<now>"))
	fmt.Println(db.NewDelete().Model((*Note)(nil)).Where("id = ?", 1).ForceDelete().String())
	fmt.Println(db.NewSelect().Model((*Note)(nil)).Column("id").String())
	// Output:
	// UPDATE "notes" AS "note" SET "deleted_at" = <now> WHERE (id = 1) AND "note"."deleted_at" IS NULL
	// DELETE FROM "notes" AS "note" WHERE (id = 1)
	// SELECT "note"."id" FROM "notes" AS "note" WHERE "note"."deleted_at" IS NULL
}
