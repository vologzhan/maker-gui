package sql

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

var (
	tableId = uuid.MustParse("00000000-0000-0000-0000-000000000001")
	otherId = uuid.MustParse("00000000-0000-0000-0000-000000000002")
	idColId = uuid.MustParse("00000000-0000-0000-0000-000000000011")
	colId   = uuid.MustParse("00000000-0000-0000-0000-000000000012")
	fkColId = uuid.MustParse("00000000-0000-0000-0000-000000000013")
	otherPk = uuid.MustParse("00000000-0000-0000-0000-000000000021")
)

func idColumn() Column {
	return Column{Id: idColId, Name: "id", Type: "serial", Pk: true}
}

func table(name string, columns ...Column) Table {
	return Table{Id: tableId, Name: name, Columns: columns}
}

func schema(tables ...Table) Schema { return Schema{Tables: tables} }

func assertDiff(t *testing.T, base, cur Schema, up, down string) {
	t.Helper()
	gotUp, gotDown := Diff(base, cur)
	assert.Equal(t, up, gotUp, "up")
	assert.Equal(t, down, gotDown, "down")
}

func TestDiffSame(t *testing.T) {
	s := schema(table("product", idColumn(), Column{Id: colId, Name: "title", Type: "text"}))
	assertDiff(t, s, s, "", "")
	assertDiff(t, Schema{}, Schema{}, "", "")
}

func TestDiffCreateTable(t *testing.T) {
	assertDiff(t, Schema{}, schema(table("my_table", idColumn())),
		"CREATE TABLE my_table (id serial CONSTRAINT my_table_pkey PRIMARY KEY);",
		"DROP TABLE my_table;")
}

func TestDiffEmptyTable(t *testing.T) {
	assertDiff(t, Schema{}, schema(table("my_table")), "CREATE TABLE my_table ();", "DROP TABLE my_table;")
}

func TestDiffEscaping(t *testing.T) {
	assertDiff(t, Schema{}, schema(table("order", Column{Id: colId, Name: "user", Type: "text"})),
		`CREATE TABLE "order" ("user" text NOT NULL);`, `DROP TABLE "order";`)
}

// Таблица без ключа: переименовывается только она сама.
func TestDiffRenameTableWithoutPk(t *testing.T) {
	assertDiff(t, schema(table("my_table")), schema(table("my_table_2")),
		"ALTER TABLE my_table RENAME TO my_table_2;",
		"ALTER TABLE my_table_2 RENAME TO my_table;")
}

func TestDiffRenameTable(t *testing.T) {
	assertDiff(t, schema(table("my_table", idColumn())), schema(table("my_table_2", idColumn())),
		"ALTER TABLE my_table RENAME TO my_table_2;\nALTER TABLE my_table_2 RENAME CONSTRAINT my_table_pkey TO my_table_2_pkey;",
		"ALTER TABLE my_table_2 RENAME TO my_table;\nALTER TABLE my_table RENAME CONSTRAINT my_table_2_pkey TO my_table_pkey;")
}

func TestDiffAddColumnUuidPk(t *testing.T) {
	assertDiff(t, schema(table("my_table")),
		schema(table("my_table", Column{Id: colId, Name: "uuid", Type: "uuid", Default: "gen_random_uuid()", Pk: true})),
		"ALTER TABLE my_table ADD COLUMN uuid uuid DEFAULT gen_random_uuid() CONSTRAINT my_table_pkey PRIMARY KEY;",
		"ALTER TABLE my_table DROP COLUMN uuid;")
}

func TestDiffAddColumnFk(t *testing.T) {
	assertDiff(t, schema(table("my_table")),
		schema(table("my_table", Column{Id: colId, Name: "other_id", Type: "integer", FkTable: "other", FkColumn: "id"})),
		"ALTER TABLE my_table ADD COLUMN other_id integer NOT NULL CONSTRAINT my_table_other_id_fkey REFERENCES other (id);",
		"ALTER TABLE my_table DROP COLUMN other_id;")
}

func TestDiffAddConstraintFk(t *testing.T) {
	col := Column{Id: colId, Name: "other_id", Type: "integer"}
	fk := col
	fk.FkTable, fk.FkColumn = "other", "id"
	assertDiff(t, schema(table("my_table", col)), schema(table("my_table", fk)),
		"ALTER TABLE my_table ADD CONSTRAINT my_table_other_id_fkey FOREIGN KEY (other_id) REFERENCES other (id);",
		"ALTER TABLE my_table DROP CONSTRAINT my_table_other_id_fkey;")
}

func TestDiffRenameColumn(t *testing.T) {
	col := Column{Id: colId, Name: "my_column", Type: "text"}
	renamed := col
	renamed.Name = "my_column_2"
	assertDiff(t, schema(table("my_table", col)), schema(table("my_table", renamed)),
		"ALTER TABLE my_table RENAME COLUMN my_column TO my_column_2;",
		"ALTER TABLE my_table RENAME COLUMN my_column_2 TO my_column;")
}

func TestDiffDropColumn(t *testing.T) {
	col := Column{Id: colId, Name: "my_column", Type: "varchar(255)"}
	assertDiff(t, schema(table("my_table", col)), schema(table("my_table")),
		"ALTER TABLE my_table DROP COLUMN my_column;",
		"ALTER TABLE my_table ADD COLUMN my_column varchar(255) NOT NULL;")
}

func TestDiffNullable(t *testing.T) {
	col := Column{Id: colId, Name: "my_column", Type: "text"}
	null := col
	null.Nullable = true
	assertDiff(t, schema(table("my_table", col)), schema(table("my_table", null)),
		"ALTER TABLE my_table ALTER COLUMN my_column DROP NOT NULL;",
		"ALTER TABLE my_table ALTER COLUMN my_column SET NOT NULL;")
}

func TestDiffType(t *testing.T) {
	col := Column{Id: colId, Name: "my_column", Type: "uuid"}
	str := col
	str.Type = "varchar(255)"
	assertDiff(t, schema(table("my_table", col)), schema(table("my_table", str)),
		"ALTER TABLE my_table ALTER COLUMN my_column TYPE varchar(255) USING my_column::varchar(255);",
		"ALTER TABLE my_table ALTER COLUMN my_column TYPE uuid USING my_column::uuid;")
}

func TestDiffDefault(t *testing.T) {
	col := Column{Id: colId, Name: "my_column", Type: "jsonb"}
	def := col
	def.Default = "'{}'"
	assertDiff(t, schema(table("my_table", col)), schema(table("my_table", def)),
		"ALTER TABLE my_table ALTER COLUMN my_column SET DEFAULT '{}';",
		"ALTER TABLE my_table ALTER COLUMN my_column DROP DEFAULT;")
}

// int-колонка, ставшая первичным ключом (serial): тип integer не меняется, добавляются
// последовательность с default nextval, продолжающая значения, и ограничение. Обратно —
// уход с serial: default и последовательность снимаются, свой default возвращается.
func TestDiffIntBecomesPk(t *testing.T) {
	col := Column{Id: colId, Name: "num", Type: "integer", Default: "0"}
	pk := col
	pk.Type, pk.Pk = "serial", true
	assertDiff(t, schema(table("my_table", col)), schema(table("my_table", pk)),
		"CREATE SEQUENCE my_table_num_seq OWNED BY my_table.num;\n"+
			"ALTER TABLE my_table ALTER COLUMN num SET DEFAULT nextval('my_table_num_seq');\n"+
			"SELECT setval('my_table_num_seq', COALESCE(MAX(num), 0) + 1, false) FROM my_table;\n"+
			"ALTER TABLE my_table ADD CONSTRAINT my_table_pkey PRIMARY KEY (num);",
		"ALTER TABLE my_table DROP CONSTRAINT my_table_pkey;\n"+
			"ALTER TABLE my_table ALTER COLUMN num DROP DEFAULT;\n"+
			"DROP SEQUENCE IF EXISTS my_table_num_seq;\n"+
			"ALTER TABLE my_table ALTER COLUMN num SET DEFAULT 0;")
}

// serial-ключ перестал быть ключом: nextval и последовательность (по имени до переименования) снимаются.
func TestDiffSerialLeavesPk(t *testing.T) {
	plain := Column{Id: idColId, Name: "num", Type: "integer"}
	assertDiff(t, schema(table("my_table", idColumn())), schema(Table{Id: tableId, Name: "items", Columns: []Column{plain}}),
		"ALTER TABLE my_table RENAME TO items;\n"+
			"ALTER TABLE items RENAME CONSTRAINT my_table_pkey TO items_pkey;\n"+
			"ALTER TABLE items DROP CONSTRAINT items_pkey;\n"+
			"ALTER TABLE items RENAME COLUMN id TO num;\n"+
			"ALTER TABLE items ALTER COLUMN num DROP DEFAULT;\n"+
			"DROP SEQUENCE IF EXISTS my_table_id_seq;",
		"ALTER TABLE items RENAME TO my_table;\n"+
			"ALTER TABLE my_table RENAME COLUMN num TO id;\n"+
			"CREATE SEQUENCE my_table_id_seq OWNED BY my_table.id;\n"+
			"ALTER TABLE my_table ALTER COLUMN id SET DEFAULT nextval('my_table_id_seq');\n"+
			"SELECT setval('my_table_id_seq', COALESCE(MAX(id), 0) + 1, false) FROM my_table;\n"+
			"ALTER TABLE my_table ADD CONSTRAINT my_table_pkey PRIMARY KEY (id);")
}

// uuid-ключ ↔ int (FAQ 7): приведения integer ↔ uuid в Postgres нет — колонка
// пересоздаётся, значения дают serial и gen_random_uuid(); ключ — в определении.
func TestDiffUuidPkToInt(t *testing.T) {
	uuidPk := Column{Id: idColId, Name: "id", Type: "uuid", Default: "gen_random_uuid()", Pk: true}
	assertDiff(t, schema(table("my_table", uuidPk)), schema(table("my_table", idColumn())),
		"ALTER TABLE my_table DROP COLUMN id;\nALTER TABLE my_table ADD COLUMN id serial CONSTRAINT my_table_pkey PRIMARY KEY;",
		"ALTER TABLE my_table DROP COLUMN id;\nALTER TABLE my_table ADD COLUMN id uuid DEFAULT gen_random_uuid() CONSTRAINT my_table_pkey PRIMARY KEY;")
}

// Пересоздаваемая колонка, ставшая ключом: ограничение только в определении, без отдельного ADD CONSTRAINT.
func TestDiffRecreatedColumnBecomesPk(t *testing.T) {
	ref := Column{Id: colId, Name: "ref", Type: "integer"}
	pk := Column{Id: colId, Name: "ref", Type: "uuid", Default: "gen_random_uuid()", Pk: true}
	assertDiff(t, schema(table("my_table", ref)), schema(table("my_table", pk)),
		"ALTER TABLE my_table DROP COLUMN ref;\nALTER TABLE my_table ADD COLUMN ref uuid DEFAULT gen_random_uuid() CONSTRAINT my_table_pkey PRIMARY KEY;",
		"ALTER TABLE my_table DROP COLUMN ref;\nALTER TABLE my_table ADD COLUMN ref integer NOT NULL;")
}

// Переименование таблицы, на которую ссылается FK, и таблицы с FK: ссылка
// сопоставляется по id и не пересоздаётся, ограничение FK переименовывается.
func TestDiffRenameTablesWithFk(t *testing.T) {
	other := Table{Id: otherId, Name: "category", Columns: []Column{{Id: otherPk, Name: "id", Type: "serial", Pk: true}}}
	fk := Column{Id: fkColId, Name: "category_id", Type: "integer", FkTable: "category", FkColumn: "id"}
	base := schema(other, table("product", idColumn(), fk))

	renamedOther := other
	renamedOther.Name = "group"
	renamedFk := fk
	renamedFk.FkTable = "group"
	cur := schema(renamedOther, table("item", idColumn(), renamedFk))

	assertDiff(t, base, cur,
		"ALTER TABLE category RENAME TO \"group\";\n"+
			"ALTER TABLE \"group\" RENAME CONSTRAINT category_pkey TO group_pkey;\n"+
			"ALTER TABLE product RENAME TO item;\n"+
			"ALTER TABLE item RENAME CONSTRAINT product_pkey TO item_pkey;\n"+
			"ALTER TABLE item RENAME CONSTRAINT product_category_id_fkey TO item_category_id_fkey;",
		"ALTER TABLE item RENAME TO product;\n"+
			"ALTER TABLE product RENAME CONSTRAINT item_pkey TO product_pkey;\n"+
			"ALTER TABLE product RENAME CONSTRAINT item_category_id_fkey TO product_category_id_fkey;\n"+
			"ALTER TABLE \"group\" RENAME TO category;\n"+
			"ALTER TABLE category RENAME CONSTRAINT group_pkey TO category_pkey;")
}

// Ссылка на другую таблицу (FK сменился) — старое ограничение удаляется по текущему имени.
func TestDiffChangeFk(t *testing.T) {
	other := Table{Id: otherId, Name: "category", Columns: []Column{{Id: otherPk, Name: "id", Type: "serial", Pk: true}}}
	fk := Column{Id: fkColId, Name: "ref", Type: "integer", FkTable: "category", FkColumn: "id"}
	noFk := fk
	noFk.FkTable, noFk.FkColumn = "", ""
	renamed := noFk
	renamed.Name = "ref_2"
	assertDiff(t, schema(other, table("product", fk)), schema(other, table("product", renamed)),
		"ALTER TABLE product RENAME COLUMN ref TO ref_2;\nALTER TABLE product DROP CONSTRAINT product_ref_fkey;",
		"ALTER TABLE product RENAME COLUMN ref_2 TO ref;\nALTER TABLE product ADD CONSTRAINT product_ref_fkey FOREIGN KEY (ref) REFERENCES category (id);")
}

func TestDiffDropTable(t *testing.T) {
	assertDiff(t, schema(table("my_table", idColumn())), Schema{},
		"DROP TABLE my_table;",
		"CREATE TABLE my_table (id serial CONSTRAINT my_table_pkey PRIMARY KEY);")
}

// Смена default без смены типа — только SET DEFAULT; вместе со сменой типа —
// DROP до TYPE и SET после.
func TestDiffReplaceDefault(t *testing.T) {
	col := Column{Id: colId, Name: "c", Type: "text", Default: "'a'"}
	same := col
	same.Default = "'b'"
	assertDiff(t, schema(table("my_table", col)), schema(table("my_table", same)),
		"ALTER TABLE my_table ALTER COLUMN c SET DEFAULT 'b';",
		"ALTER TABLE my_table ALTER COLUMN c SET DEFAULT 'a';")

	retyped := same
	retyped.Type = "varchar(10)"
	assertDiff(t, schema(table("my_table", col)), schema(table("my_table", retyped)),
		"ALTER TABLE my_table ALTER COLUMN c DROP DEFAULT;\nALTER TABLE my_table ALTER COLUMN c TYPE varchar(10) USING c::varchar(10);\nALTER TABLE my_table ALTER COLUMN c SET DEFAULT 'b';",
		"ALTER TABLE my_table ALTER COLUMN c DROP DEFAULT;\nALTER TABLE my_table ALTER COLUMN c TYPE text USING c::text;\nALTER TABLE my_table ALTER COLUMN c SET DEFAULT 'a';")
}

// Ключ переходит к другой колонке: старое ограничение снимается до, новое ставится после.
func TestDiffPkMovesToOtherColumn(t *testing.T) {
	a := Column{Id: idColId, Name: "a", Type: "integer", Pk: true}
	b := Column{Id: colId, Name: "b", Type: "integer"}
	a2, b2 := a, b
	a2.Pk, b2.Pk = false, true
	assertDiff(t, schema(table("t", a, b)), schema(table("t", a2, b2)),
		"ALTER TABLE t DROP CONSTRAINT t_pkey;\nALTER TABLE t ADD CONSTRAINT t_pkey PRIMARY KEY (b);",
		"ALTER TABLE t DROP CONSTRAINT t_pkey;\nALTER TABLE t ADD CONSTRAINT t_pkey PRIMARY KEY (a);")
}

// Ключ, на который ссылаются FK, меняет тип integer → uuid (пересоздание): FK снимаются
// до всех правок и ставятся после — в том числе у ссылающейся колонки, пересоздаваемой
// раньше цели (порядок таблиц cur).
func TestDiffRecreateReferencedPk(t *testing.T) {
	other := Table{Id: otherId, Name: "category", Columns: []Column{{Id: otherPk, Name: "id", Type: "serial", Pk: true}}}
	fk := Column{Id: fkColId, Name: "category_id", Type: "integer", FkTable: "category", FkColumn: "id"}
	base := schema(table("product", idColumn(), fk), other)

	uuidOther := Table{Id: otherId, Name: "category", Columns: []Column{{Id: otherPk, Name: "id", Type: "uuid", Default: "gen_random_uuid()", Pk: true}}}
	uuidFk := fk
	uuidFk.Type = "uuid"
	cur := schema(table("product", idColumn(), uuidFk), uuidOther)

	assertDiff(t, base, cur,
		"ALTER TABLE product DROP CONSTRAINT product_category_id_fkey;\n"+
			"ALTER TABLE product DROP COLUMN category_id;\n"+
			"ALTER TABLE product ADD COLUMN category_id uuid NOT NULL;\n"+
			"ALTER TABLE category DROP COLUMN id;\n"+
			"ALTER TABLE category ADD COLUMN id uuid DEFAULT gen_random_uuid() CONSTRAINT category_pkey PRIMARY KEY;\n"+
			"ALTER TABLE product ADD CONSTRAINT product_category_id_fkey FOREIGN KEY (category_id) REFERENCES category (id);",
		"ALTER TABLE product DROP CONSTRAINT product_category_id_fkey;\n"+
			"ALTER TABLE category DROP COLUMN id;\n"+
			"ALTER TABLE category ADD COLUMN id serial CONSTRAINT category_pkey PRIMARY KEY;\n"+
			"ALTER TABLE product DROP COLUMN category_id;\n"+
			"ALTER TABLE product ADD COLUMN category_id integer NOT NULL;\n"+
			"ALTER TABLE product ADD CONSTRAINT product_category_id_fkey FOREIGN KEY (category_id) REFERENCES category (id);")
}

// Ссылающаяся колонка не меняется, ключ-цель пересоздаётся: FK снимается и возвращается.
func TestDiffRecreateReferencedPkKeepsFk(t *testing.T) {
	other := Table{Id: otherId, Name: "category", Columns: []Column{{Id: otherPk, Name: "id", Type: "serial", Pk: true}}}
	fk := Column{Id: fkColId, Name: "category_id", Type: "uuid", Nullable: true, FkTable: "category", FkColumn: "id"}
	uuidOther := Table{Id: otherId, Name: "category", Columns: []Column{{Id: otherPk, Name: "id", Type: "uuid", Default: "gen_random_uuid()", Pk: true}}}
	up, _ := Diff(schema(other, table("product", idColumn(), fk)), schema(uuidOther, table("product", idColumn(), fk)))
	assert.Equal(t,
		"ALTER TABLE product DROP CONSTRAINT product_category_id_fkey;\n"+
			"ALTER TABLE category DROP COLUMN id;\n"+
			"ALTER TABLE category ADD COLUMN id uuid DEFAULT gen_random_uuid() CONSTRAINT category_pkey PRIMARY KEY;\n"+
			"ALTER TABLE product ADD CONSTRAINT product_category_id_fkey FOREIGN KEY (category_id) REFERENCES category (id);", up)
}

// Unique (FAQ 34): ограничение с именем Postgres по умолчанию; снятие и ставка при смене флага.
func TestDiffAddUnique(t *testing.T) {
	base := schema(table("t", idColumn(), Column{Id: colId, Name: "c", Type: "text", Nullable: true}))
	cur := schema(table("t", idColumn(), Column{Id: colId, Name: "c", Type: "text", Nullable: true, Unique: true}))
	assertDiff(t, base, cur,
		"ALTER TABLE t ADD CONSTRAINT t_c_key UNIQUE (c);",
		"ALTER TABLE t DROP CONSTRAINT t_c_key;")
}

// Переименование колонки с UNIQUE переименовывает ограничение по умолчанию.
func TestDiffRenameUnique(t *testing.T) {
	base := schema(table("t", idColumn(), Column{Id: colId, Name: "c", Type: "text", Nullable: true, Unique: true}))
	cur := schema(table("t", idColumn(), Column{Id: colId, Name: "d", Type: "text", Nullable: true, Unique: true}))
	assertDiff(t, base, cur,
		"ALTER TABLE t RENAME COLUMN c TO d;\nALTER TABLE t RENAME CONSTRAINT t_c_key TO t_d_key;",
		"ALTER TABLE t RENAME COLUMN d TO c;\nALTER TABLE t RENAME CONSTRAINT t_d_key TO t_c_key;")
}

// Составной ключ (FAQ 29): при создании таблицы — табличное ограничение.
func TestDiffCreateTableCompositePk(t *testing.T) {
	a := Column{Id: colId, Name: "a", Type: "integer", Pk: true}
	b := Column{Id: fkColId, Name: "b", Type: "integer", Pk: true}
	assertDiff(t, Schema{}, schema(table("t", a, b)),
		"CREATE TABLE t (a integer NOT NULL,b integer NOT NULL,CONSTRAINT t_pkey PRIMARY KEY (a,b));",
		"DROP TABLE t;")
}

// Одиночный ключ id ↔ составной (a, b): ключ id уходит с колонкой, составной ставится после правок;
// обратно — составной снимается до правок, id получает ключ в определении.
func TestDiffSingleToCompositePk(t *testing.T) {
	a := Column{Id: colId, Name: "a", Type: "integer"}
	b := Column{Id: fkColId, Name: "b", Type: "integer"}
	a2, b2 := a, b
	a2.Pk, b2.Pk = true, true
	assertDiff(t, schema(table("t", idColumn(), a, b)), schema(table("t", a2, b2)),
		"ALTER TABLE t DROP COLUMN id;\nALTER TABLE t ADD CONSTRAINT t_pkey PRIMARY KEY (a,b);",
		"ALTER TABLE t DROP CONSTRAINT t_pkey;\nALTER TABLE t ADD COLUMN id serial CONSTRAINT t_pkey PRIMARY KEY;")
}

// Колонка составного ключа пересоздаётся (integer → uuid): ограничение уходит с ней и ставится заново после правок.
func TestDiffCompositePkColumnRecreated(t *testing.T) {
	a := Column{Id: colId, Name: "a", Type: "integer", Pk: true}
	b := Column{Id: fkColId, Name: "b", Type: "integer", Pk: true}
	b2 := b
	b2.Type = "uuid"
	assertDiff(t, schema(table("t", a, b)), schema(table("t", a, b2)),
		"ALTER TABLE t DROP COLUMN b;\nALTER TABLE t ADD COLUMN b uuid NOT NULL;\nALTER TABLE t ADD CONSTRAINT t_pkey PRIMARY KEY (a,b);",
		"ALTER TABLE t DROP COLUMN b;\nALTER TABLE t ADD COLUMN b integer NOT NULL;\nALTER TABLE t ADD CONSTRAINT t_pkey PRIMARY KEY (a,b);")
}

// Колонку удалили и добавили заново с тем же именем (новый id) — DROP, затем ADD.
func TestDiffColumnDeletedAndAddedBack(t *testing.T) {
	col := Column{Id: colId, Name: "deleted_at", Type: "timestamp(0)", Default: "NULL", Nullable: true}
	back := col
	back.Id = uuid.MustParse("00000000-0000-0000-0000-000000000099")
	sql := "ALTER TABLE \"user\" DROP COLUMN deleted_at;\nALTER TABLE \"user\" ADD COLUMN deleted_at timestamp(0) DEFAULT NULL;"
	assertDiff(t, schema(table("user", idColumn(), col)), schema(table("user", idColumn(), back)), sql, sql)
}

// Добавлена заново с другим типом — тоже DROP и ADD, откат возвращает прежний тип.
func TestDiffColumnAddedBackWithOtherType(t *testing.T) {
	col := Column{Id: colId, Name: "title", Type: "text"}
	back := Column{Id: uuid.MustParse("00000000-0000-0000-0000-000000000099"), Name: "title", Type: "varchar(50)"}
	assertDiff(t, schema(table("my_table", col)), schema(table("my_table", back)),
		"ALTER TABLE my_table DROP COLUMN title;\nALTER TABLE my_table ADD COLUMN title varchar(50) NOT NULL;",
		"ALTER TABLE my_table DROP COLUMN title;\nALTER TABLE my_table ADD COLUMN title text NOT NULL;")
}

// Ключ, на который ссылаются, удалили и добавили заново: FK снимается до DROP и ставится после ADD.
func TestDiffReferencedKeyDeletedAndAddedBack(t *testing.T) {
	a := author()
	a.Columns[0].Id = authorBack
	sql := "ALTER TABLE product DROP CONSTRAINT product_author_id_fkey;\n" +
		"ALTER TABLE author DROP COLUMN id;\n" +
		"ALTER TABLE author ADD COLUMN id serial CONSTRAINT author_pkey PRIMARY KEY;\n" +
		"ALTER TABLE product ADD CONSTRAINT product_author_id_fkey FOREIGN KEY (author_id) REFERENCES author (id);"
	assertDiff(t, schema(author(), product()), schema(a, product()), sql, sql)
}

// Таблицу удалили и создали заново с тем же именем (новый id) — DROP, затем CREATE.
func TestDiffTableDeletedAndCreatedBack(t *testing.T) {
	back := author()
	back.Id, back.Columns[0].Id = otherId, otherPk
	sql := "DROP TABLE author;\n" + createAuthor + ";"
	assertDiff(t, schema(author()), schema(back), sql, sql)
}

// На пересозданную таблицу ссылается оставшаяся: FK снимается до DROP и ставится после CREATE.
func TestDiffReferencedTableDeletedAndCreatedBack(t *testing.T) {
	back := author()
	back.Id, back.Columns[0].Id = otherId, otherPk
	sql := "ALTER TABLE product DROP CONSTRAINT product_author_id_fkey;\n" +
		"DROP TABLE author;\n" + createAuthor + ";\n" +
		"ALTER TABLE product ADD CONSTRAINT product_author_id_fkey FOREIGN KEY (author_id) REFERENCES author (id);"
	assertDiff(t, schema(author(), product()), schema(product(), back), sql, sql)
}

// Пересозданы обе связанные таблицы: сначала оба DROP, потом оба CREATE.
func TestDiffLinkedTablesDeletedAndCreatedBack(t *testing.T) {
	sql := "DROP TABLE product;\nDROP TABLE author;\n" + createAuthor + ";\n" + createProduct + ";"
	assertDiff(t, schema(author(), product()), schema(recreatedTables(author(), product())...), sql, sql)
}

// Пересозданы таблицы с циклом ссылок: имена освобождаются до CREATE.
func TestDiffCycleDeletedAndCreatedBack(t *testing.T) {
	a := author()
	a.Columns = append(a.Columns, Column{Id: authorBack, Name: "product_id", Type: "integer", Nullable: true, FkTable: "product", FkColumn: "id"})
	up, down := Diff(schema(a, product()), schema(recreatedTables(a, product())...))
	for _, sql := range []string{up, down} {
		lastDrop := max(strings.Index(sql, "DROP TABLE author"), strings.Index(sql, "DROP TABLE product"))
		assert.Less(t, lastDrop, strings.Index(sql, "CREATE TABLE"), sql)
		assert.Equal(t, 2, strings.Count(sql, "DROP TABLE"), sql)
		assert.Equal(t, 2, strings.Count(sql, "CREATE TABLE"), sql)
	}
}

// Имя удалённой таблицы получила другая: DROP, затем RENAME; откат — RENAME, затем CREATE.
func TestDiffRenameTableIntoDroppedName(t *testing.T) {
	other := Table{Id: otherId, Name: "writer", Columns: []Column{{Id: otherPk, Name: "id", Type: "serial", Pk: true}}}
	renamed := other
	renamed.Name = "author"
	assertDiff(t, schema(other, author()), schema(renamed),
		"DROP TABLE author;\nALTER TABLE writer RENAME TO author;\nALTER TABLE author RENAME CONSTRAINT writer_pkey TO author_pkey;",
		"ALTER TABLE author RENAME TO writer;\nALTER TABLE writer RENAME CONSTRAINT author_pkey TO writer_pkey;\n"+createAuthor+";")
}

// recreatedTables — те же таблицы с новыми id таблиц и колонок.
func recreatedTables(tables ...Table) []Table {
	for i := range tables {
		tables[i].Id = uuid.New()
		tables[i].Columns = slices.Clone(tables[i].Columns)
		for j := range tables[i].Columns {
			tables[i].Columns[j].Id = uuid.New()
		}
	}
	return tables
}

// Колонку переименовали, а её прежнее имя заняла новая: сначала RENAME, потом ADD.
func TestDiffNewColumnTakesRenamedName(t *testing.T) {
	col := Column{Id: colId, Name: "name", Type: "text"}
	renamed := col
	renamed.Name = "title"
	added := Column{Id: fkColId, Name: "name", Type: "text"}
	assertDiff(t, schema(table("my_table", col)), schema(table("my_table", added, renamed)),
		"ALTER TABLE my_table RENAME COLUMN name TO title;\nALTER TABLE my_table ADD COLUMN name text NOT NULL;",
		"ALTER TABLE my_table DROP COLUMN name;\nALTER TABLE my_table RENAME COLUMN title TO name;")
}

// Колонку удалили, а её имя получила другая (переименованием): сначала DROP, потом RENAME.
func TestDiffRenameIntoDroppedName(t *testing.T) {
	old := Column{Id: colId, Name: "name", Type: "text"}
	other := Column{Id: fkColId, Name: "title", Type: "text"}
	renamed := other
	renamed.Name = "name"
	assertDiff(t, schema(table("my_table", old, other)), schema(table("my_table", renamed)),
		"ALTER TABLE my_table DROP COLUMN name;\nALTER TABLE my_table RENAME COLUMN title TO name;",
		"ALTER TABLE my_table RENAME COLUMN name TO title;\nALTER TABLE my_table ADD COLUMN name text NOT NULL;")
}

var (
	authorId   = uuid.MustParse("00000000-0000-0000-0000-000000000031")
	authorPk   = uuid.MustParse("00000000-0000-0000-0000-000000000032")
	productId  = uuid.MustParse("00000000-0000-0000-0000-000000000033")
	productPk  = uuid.MustParse("00000000-0000-0000-0000-000000000034")
	productFk  = uuid.MustParse("00000000-0000-0000-0000-000000000035")
	authorBack = uuid.MustParse("00000000-0000-0000-0000-000000000036")
)

func author() Table {
	return Table{Id: authorId, Name: "author", Columns: []Column{{Id: authorPk, Name: "id", Type: "serial", Pk: true}}}
}

func product() Table {
	return Table{Id: productId, Name: "product", Columns: []Column{
		{Id: productPk, Name: "id", Type: "serial", Pk: true},
		{Id: productFk, Name: "author_id", Type: "integer", FkTable: "author", FkColumn: "id"},
	}}
}

const (
	createAuthor  = "CREATE TABLE author (id serial CONSTRAINT author_pkey PRIMARY KEY)"
	createProduct = "CREATE TABLE product (id serial CONSTRAINT product_pkey PRIMARY KEY," +
		"author_id integer NOT NULL CONSTRAINT product_author_id_fkey REFERENCES author (id))"
)

// Новая таблица со ссылкой на новую таблицу, которая в дереве ниже: сначала создаётся цель,
// откат удаляет сначала ссылающуюся.
func TestDiffCreateTablesInDependencyOrder(t *testing.T) {
	assertDiff(t, Schema{}, schema(product(), author()),
		createAuthor+";\n"+createProduct+";",
		"DROP TABLE product;\nDROP TABLE author;")
}

// Удаление двух связанных таблиц: сначала ссылающаяся, откат создаёт сначала цель.
func TestDiffDropTablesInDependencyOrder(t *testing.T) {
	assertDiff(t, schema(author(), product()), Schema{},
		"DROP TABLE product;\nDROP TABLE author;",
		createAuthor+";\n"+createProduct+";")
}

// Колонка-ссылка в существующей таблице на новую таблицу ниже в дереве: сначала CREATE.
func TestDiffAddFkColumnToNewTable(t *testing.T) {
	p := product()
	base := p
	base.Columns = p.Columns[:1]
	assertDiff(t, schema(base), schema(p, author()),
		createAuthor+";\nALTER TABLE product ADD COLUMN author_id integer NOT NULL CONSTRAINT product_author_id_fkey REFERENCES author (id);",
		"ALTER TABLE product DROP COLUMN author_id;\nDROP TABLE author;")
}

// Цикл ссылок: таблицы создаются без ссылок по циклу, ограничения добавляются после.
func TestDiffCreateTablesWithCycle(t *testing.T) {
	a := author()
	a.Columns = append(a.Columns, Column{Id: authorBack, Name: "product_id", Type: "integer", Nullable: true, FkTable: "product", FkColumn: "id"})
	assertDiff(t, Schema{}, schema(a, product()),
		"CREATE TABLE author (id serial CONSTRAINT author_pkey PRIMARY KEY,product_id integer);\n"+
			createProduct+";\n"+
			"ALTER TABLE author ADD CONSTRAINT author_product_id_fkey FOREIGN KEY (product_id) REFERENCES product (id);",
		"ALTER TABLE author DROP CONSTRAINT author_product_id_fkey;\nDROP TABLE product;\nDROP TABLE author;")
}

// Самоссылка не мешает созданию таблицы.
func TestDiffCreateSelfReference(t *testing.T) {
	tag := Table{Id: tableId, Name: "tag", Columns: []Column{idColumn(),
		{Id: colId, Name: "parent_id", Type: "integer", Nullable: true, FkTable: "tag", FkColumn: "id"}}}
	assertDiff(t, Schema{}, schema(tag),
		"CREATE TABLE tag (id serial CONSTRAINT tag_pkey PRIMARY KEY,parent_id integer CONSTRAINT tag_parent_id_fkey REFERENCES tag (id));",
		"DROP TABLE tag;")
}
