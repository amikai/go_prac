package bunex

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
)

type Author struct {
	bun.BaseModel `bun:"table:authors"`

	ID   int64 `bun:",pk,autoincrement"`
	Name string

	Profile *Profile `bun:"rel:has-one,join:id=author_id"`
	Books   []*Book  `bun:"rel:has-many,join:id=author_id"`
}

type Profile struct {
	bun.BaseModel `bun:"table:profiles"`

	ID       int64 `bun:",pk,autoincrement"`
	AuthorID int64
	Bio      string
}

type Book struct {
	bun.BaseModel `bun:"table:books"`

	ID       int64 `bun:",pk,autoincrement"`
	AuthorID int64
	Title    string

	Author *Author `bun:"rel:belongs-to,join:author_id=id"`
	Tags   []*Tag  `bun:"m2m:book_tags,join:Book=Tag"`
}

type Tag struct {
	bun.BaseModel `bun:"table:tags"`

	ID   int64 `bun:",pk,autoincrement"`
	Name string

	Books []*Book `bun:"m2m:book_tags,join:Tag=Book"`
}

// BookTag's two belongs-to fields are what the "join:Book=Tag" tag above
// refers to.
type BookTag struct {
	bun.BaseModel `bun:"table:book_tags"`

	BookID int64 `bun:",pk"`
	Book   *Book `bun:"rel:belongs-to,join:book_id=id"`
	TagID  int64 `bun:",pk"`
	Tag    *Tag  `bun:"rel:belongs-to,join:tag_id=id"`
}

func newLibraryDB(t *testing.T) *bun.DB {
	t.Helper()
	db := newEmptyDB(t)
	// m2m join models must be registered before they are used.
	db.RegisterModel((*BookTag)(nil))
	createTables(t, db, (*Author)(nil), (*Profile)(nil), (*Book)(nil), (*Tag)(nil), (*BookTag)(nil))

	ctx := t.Context()
	authors := []*Author{{Name: "tolkien"}, {Name: "martin"}}
	_, err := db.NewInsert().Model(&authors).Exec(ctx)
	require.NoError(t, err)

	_, err = db.NewInsert().Model(&Profile{AuthorID: authors[0].ID, Bio: "philologist"}).Exec(ctx)
	require.NoError(t, err)

	books := []*Book{
		{AuthorID: authors[0].ID, Title: "the hobbit"},
		{AuthorID: authors[0].ID, Title: "the silmarillion"},
		{AuthorID: authors[1].ID, Title: "a game of thrones"},
	}
	_, err = db.NewInsert().Model(&books).Exec(ctx)
	require.NoError(t, err)

	tags := []*Tag{{Name: "fantasy"}, {Name: "classic"}}
	_, err = db.NewInsert().Model(&tags).Exec(ctx)
	require.NoError(t, err)

	links := []BookTag{
		{BookID: books[0].ID, TagID: tags[0].ID},
		{BookID: books[0].ID, TagID: tags[1].ID},
		{BookID: books[1].ID, TagID: tags[0].ID},
		{BookID: books[2].ID, TagID: tags[0].ID},
	}
	_, err = db.NewInsert().Model(&links).Exec(ctx)
	require.NoError(t, err)
	return db
}

func TestHasOne(t *testing.T) {
	t.Parallel()
	db := newLibraryDB(t)

	var authors []Author
	err := db.NewSelect().Model(&authors).Relation("Profile").Order("author.name").Scan(t.Context())
	require.NoError(t, err)
	require.Len(t, authors, 2)
	assert.Nil(t, authors[0].Profile, "martin has no profile")
	require.NotNil(t, authors[1].Profile)
	assert.Equal(t, "philologist", authors[1].Profile.Bio)
}

func TestManyToMany(t *testing.T) {
	t.Parallel()
	db := newLibraryDB(t)
	ctx := t.Context()

	book := new(Book)
	err := db.NewSelect().Model(book).
		Relation("Tags", func(q *bun.SelectQuery) *bun.SelectQuery { return q.Order("tag.name") }).
		Where("title = ?", "the hobbit").
		Scan(ctx)
	require.NoError(t, err)
	assert.Equal(t, []string{"classic", "fantasy"}, tagNames(book.Tags))

	tag := new(Tag)
	err = db.NewSelect().Model(tag).
		Relation("Books", func(q *bun.SelectQuery) *bun.SelectQuery { return q.Order("book.title") }).
		Where("name = ?", "fantasy").
		Scan(ctx)
	require.NoError(t, err)
	require.Len(t, tag.Books, 3)
	assert.Equal(t, "a game of thrones", tag.Books[0].Title)
}

func TestNestedRelations(t *testing.T) {
	t.Parallel()
	db := newLibraryDB(t)

	author := new(Author)
	err := db.NewSelect().Model(author).
		Relation("Profile").
		Relation("Books", func(q *bun.SelectQuery) *bun.SelectQuery { return q.Order("book.title") }).
		Relation("Books.Tags").
		Where("author.name = ?", "tolkien").
		Scan(t.Context())
	require.NoError(t, err)

	require.NotNil(t, author.Profile)
	require.Len(t, author.Books, 2)
	assert.Equal(t, "the hobbit", author.Books[0].Title)
	assert.Len(t, author.Books[0].Tags, 2)
	assert.Len(t, author.Books[1].Tags, 1)
}

func TestFilterByRelation(t *testing.T) {
	t.Parallel()
	db := newLibraryDB(t)

	// belongs-to relations are JOINed, so their columns work in WHERE.
	var books []Book
	err := db.NewSelect().Model(&books).
		Relation("Author", func(q *bun.SelectQuery) *bun.SelectQuery {
			return q.Column("name")
		}).
		Where("author.name = ?", "martin").
		Scan(t.Context())
	require.NoError(t, err)
	require.Len(t, books, 1)
	assert.Equal(t, "martin", books[0].Author.Name)
	assert.Zero(t, books[0].Author.ID, "author.id was not selected")
}

func tagNames(tags []*Tag) []string {
	var names []string
	for _, t := range tags {
		names = append(names, t.Name)
	}
	return names
}
