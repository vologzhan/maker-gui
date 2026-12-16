package sql

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

// userProfile — user с ключом pkType и profile со ссылкой user_id того же типа.
func userProfile(pkType string, nullable bool) Schema {
	fkType := pkType
	if pkType == "serial" {
		fkType = "integer"
	}
	return schema(
		table("user", Column{Id: idColId, Name: "id", Type: pkType, Pk: true}),
		Table{Id: otherId, Name: "profile", Columns: []Column{
			{Id: otherPk, Name: "id", Type: "serial", Pk: true},
			{Id: fkColId, Name: "user_id", Type: fkType, FkTable: "user", FkColumn: "id", Nullable: nullable},
		}},
	)
}

// №15, №24, Р6: ссылки, которые миграция пересоздаёт вместе с ключом.
func TestRecreatedRefs(t *testing.T) {
	n, notNull := RecreatedRefs(userProfile("serial", false), userProfile("uuid", false), tableId)
	assert.Equal(t, 1, n)
	assert.True(t, notNull)

	n, notNull = RecreatedRefs(userProfile("serial", true), userProfile("uuid", true), tableId)
	assert.Equal(t, 1, n)
	assert.False(t, notNull)

	n, _ = RecreatedRefs(Schema{}, userProfile("uuid", false), tableId)
	assert.Equal(t, 0, n, "новая таблица")

	base := userProfile("serial", false)
	base.Tables[1].Columns = base.Tables[1].Columns[:1]
	n, _ = RecreatedRefs(base, userProfile("uuid", false), tableId)
	assert.Equal(t, 0, n, "колонка добавлена этой же миграцией")

	n, _ = RecreatedRefs(userProfile("serial", false), userProfile("serial", false), tableId)
	assert.Equal(t, 0, n, "int → uuid → int")

	n, _ = RecreatedRefs(userProfile("serial", false), userProfile("uuid", false), otherId)
	assert.Equal(t, 0, n, "ключ таблицы не пересоздаётся")

	cur := userProfile("uuid", false)
	cur.Tables[0].Columns[0].Id = colId
	n, _ = RecreatedRefs(userProfile("serial", false), cur, tableId)
	assert.Equal(t, 1, n, "ключ удалён и добавлен заново с другим типом")

	cur.Tables[0].Id = authorId
	n, _ = RecreatedRefs(userProfile("serial", false), cur, authorId)
	assert.Equal(t, 1, n, "таблица удалена и создана заново с другим типом ключа")
}

// Схема после правки ключа: ключ и ссылки на него с новым именем и типом; исходная не меняется.
func TestWithKey(t *testing.T) {
	cur := userProfile("serial", false)
	after := WithKey(cur, tableId, "uuid", "uuid", "uuid")
	assert.Equal(t, userProfile("serial", false), cur)
	key := after.Tables[0].Columns[0]
	assert.Equal(t, "uuid", key.Name)
	assert.Equal(t, "uuid", key.Type)
	ref := after.Tables[1].Columns[1]
	assert.Equal(t, "uuid", ref.FkColumn)
	assert.Equal(t, "uuid", ref.Type)
	assert.Equal(t, "serial", after.Tables[1].Columns[0].Type)
	n, _ := RecreatedRefs(cur, after, tableId)
	assert.Equal(t, 1, n)
}

// Колонки EK (FAQ 10): ссылки в схеме нет, тип задаёт цель из другого сервиса.
func TestRecreatedColumns(t *testing.T) {
	cur := userProfile("serial", false)
	columns := []uuid.UUID{fkColId}
	n, notNull := RecreatedColumns(cur, cur, columns, "uuid")
	assert.Equal(t, 1, n)
	assert.True(t, notNull)
	assert.Equal(t, userProfile("serial", false), cur)

	n, notNull = RecreatedColumns(cur, userProfile("serial", true), columns, "uuid")
	assert.Equal(t, 1, n)
	assert.False(t, notNull, "NULL разрешён после правки")

	n, _ = RecreatedColumns(cur, userProfile("uuid", false), columns, "integer")
	assert.Equal(t, 0, n, "int → uuid → int")

	n, notNull = RecreatedColumns(Schema{}, cur, columns, "uuid")
	assert.Equal(t, 0, n, "колонка добавлена этой же миграцией")
	assert.False(t, notNull)

	n, _ = RecreatedColumns(cur, Schema{}, columns, "uuid")
	assert.Equal(t, 0, n, "колонка удалена")
}
