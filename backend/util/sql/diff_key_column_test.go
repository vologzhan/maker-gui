package sql

import (
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	linkPostId = uuid.MustParse("00000000-0000-0000-0000-000000000031")
	linkTagId  = uuid.MustParse("00000000-0000-0000-0000-000000000032")
	selfRefId  = uuid.MustParse("00000000-0000-0000-0000-000000000033")
)

// postTag — связка post_tag: с ключом id или (pkOff) с составным ключом из связующих колонок.
func postTag(pkOff bool, extra ...Column) Table {
	columns := []Column{
		{Id: linkPostId, Name: "post_id", Type: "integer", Pk: pkOff},
		{Id: linkTagId, Name: "tag_id", Type: "integer", Pk: pkOff},
	}
	if !pkOff {
		columns = append([]Column{idColumn()}, columns...)
	}
	return Table{Id: tableId, Name: "post_tag", Columns: append(columns, extra...)}
}

// refX — таблица x; ref — её колонка post_tag_id: со ссылкой на post_tag.id, без неё или nil.
func refX(ref *Column) Table {
	columns := []Column{{Id: otherPk, Name: "id", Type: "serial", Pk: true}}
	if ref != nil {
		columns = append(columns, *ref)
	}
	return Table{Id: otherId, Name: "x", Columns: columns}
}

func fkToId() *Column {
	return &Column{Id: fkColId, Name: "post_tag_id", Type: "integer", FkTable: "post_tag", FkColumn: "id"}
}

// assertOrder — first встречается в sql ровно один раз и раньше then.
func assertOrder(t *testing.T, sql, first, then string) {
	t.Helper()
	require.Equal(t, 1, strings.Count(sql, first), "%s\n%s", first, sql)
	assert.Less(t, strings.Index(sql, first), strings.Index(sql, then), sql)
}

// Р8, №13: удаление колонки, на которую ссылаются (отключение PK связки) — ограничение снимается
// до DROP COLUMN, в down ставится после ADD COLUMN; порядок таблиц в схеме не важен.
func TestDiffDroppedKeyColumn(t *testing.T) {
	unlinked := fkToId()
	unlinked.FkTable, unlinked.FkColumn = "", ""
	for _, after := range []*Column{unlinked, nil} {
		for _, xFirst := range []bool{true, false} {
			base := schema(postTag(false), refX(fkToId()))
			cur := schema(postTag(true), refX(after))
			if xFirst {
				base = schema(refX(fkToId()), postTag(false))
				cur = schema(refX(after), postTag(true))
			}
			up, down := Diff(base, cur)
			assertOrder(t, up, "ALTER TABLE x DROP CONSTRAINT x_post_tag_id_fkey", "ALTER TABLE post_tag DROP COLUMN id")
			assertOrder(t, down, "ALTER TABLE post_tag ADD COLUMN id", "ALTER TABLE x ADD CONSTRAINT x_post_tag_id_fkey")
		}
	}
}

// Ссылка таблицы на себя: ограничение parent_id снимается до DROP COLUMN id и ставится после ADD.
func TestDiffDroppedKeyColumnSelf(t *testing.T) {
	parent := Column{Id: selfRefId, Name: "parent_id", Type: "integer", Nullable: true, FkTable: "post_tag", FkColumn: "id"}
	unlinked := parent
	unlinked.FkTable, unlinked.FkColumn = "", ""
	up, down := Diff(schema(postTag(false, parent)), schema(postTag(true, unlinked)))
	assertOrder(t, up, "ALTER TABLE post_tag DROP CONSTRAINT post_tag_parent_id_fkey", "ALTER TABLE post_tag DROP COLUMN id")
	assertOrder(t, down, "ALTER TABLE post_tag ADD COLUMN id", "ALTER TABLE post_tag ADD CONSTRAINT post_tag_parent_id_fkey")
}
