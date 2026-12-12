package models

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

// linkTable — связка без id-колонки: колонки в порядке файла, id колонок — UUID v5 от имён.
func linkTable(name string, columns ...RelColumn) RelTable {
	for i := range columns {
		columns[i].Id = rid(name + "." + columns[i].Name)
	}
	return RelTable{Id: rid(name), Name: name, M2m: true, Columns: columns}
}

// pkFk — FK-колонка с ,pk (PK связки выключен).
func pkFk(name, target string) RelColumn {
	c := fk(name, target)
	c.Pk = true
	return c
}

// belongsTo — belongs-to связки с именем name по колонке column (запись файла).
func belongsTo(name, column string) fileRelation {
	return fileRelation{name: name, tag: "rel:" + RelBelongsTo, joinFrom: column, joinTo: "id"}
}

// m2mIn — m2m-связь в цели таблицы target через связку link с join from=to (запись файла).
func m2mIn(target, link, from, to string) map[string][]fileRelation {
	return map[string][]fileRelation{target: {{name: link, tag: "m2m:" + link, joinFrom: from, joinTo: to}}}
}

func withFiles(files map[string][]fileRelation, more map[string][]fileRelation) map[string][]fileRelation {
	for table, rels := range more {
		files[table] = append(files[table], rels...)
	}
	return files
}

func pairOfNames(t RelTable, a, b string) [2]uuid.UUID {
	return [2]uuid.UUID{rid(t.Name + "." + a), rid(t.Name + "." + b)}
}

func TestLinkPair(t *testing.T) {
	postTag := func(extra ...RelColumn) RelTable {
		cols := append([]RelColumn{fk("author_id", "author"), fk("post_id", "post"), fk("tag_id", "tag")}, extra...)
		return linkTable("post_tag", cols...)
	}
	postTagFiles := withFiles(m2mIn("post", "post_tag", "Tag", "Post"), map[string][]fileRelation{
		"post_tag": {belongsTo("Post", "post_id"), belongsTo("Tag", "tag_id")},
	})

	tests := []struct {
		name  string
		table RelTable
		files map[string][]fileRelation
		want  [2]uuid.UUID
		ok    bool
	}{
		{
			name:  "m2m-связь задаёт пару в порядке колонок файла",
			table: postTag(),
			files: postTagFiles,
			want:  pairOfNames(postTag(), "post_id", "tag_id"),
			ok:    true,
		},
		{
			name:  "без m2m-связи ровно две FK — они",
			table: linkTable("post_tag", fk("post_id", "post"), fk("tag_id", "tag")),
			want:  pairOfNames(linkTable("post_tag"), "post_id", "tag_id"),
			ok:    true,
		},
		{
			name:  "без m2m-связи три FK — пары нет",
			table: postTag(),
		},
		{
			name:  "PK выключен: две колонки с ,pk — пара, и при противоречащей m2m-связи",
			table: linkTable("post_tag", fk("author_id", "author"), pkFk("post_id", "post"), pkFk("tag_id", "tag")),
			files: m2mIn("post", "post_tag", "Author", "Post"),
			want:  pairOfNames(linkTable("post_tag"), "post_id", "tag_id"),
			ok:    true,
		},
		{
			name:  "PK выключен: у колонки с ,pk нет таблицы — пара та же (№6)",
			table: linkTable("post_tag", fk("author_id", "author"), RelColumn{Name: "post_id", Pk: true}, pkFk("tag_id", "tag")),
			want:  pairOfNames(linkTable("post_tag"), "post_id", "tag_id"),
			ok:    true,
		},
		{
			name:  "PK включён, записаны belongs-to без m2m, две FK — пару разорвали, не угадывается (Р7)",
			table: linkTable("post_tag", RelColumn{Name: "post_id"}, fk("tag_id", "tag"), fk("author_id", "author")),
			files: map[string][]fileRelation{
				"post_tag": {belongsTo("Tag", "tag_id"), belongsTo("Author", "author_id")},
			},
		},
		{
			name:  "join ссылается на несуществующую belongs-to — правило №9, три FK — пары нет",
			table: postTag(),
			files: m2mIn("post", "post_tag", "Missing", "Post"),
		},
		{
			name:  "join ссылается на несуществующую belongs-to — правило №9, две FK — они",
			table: linkTable("post_tag", fk("post_id", "post"), fk("tag_id", "tag")),
			files: m2mIn("post", "post_tag", "Missing", "Post"),
			want:  pairOfNames(linkTable("post_tag"), "post_id", "tag_id"),
			ok:    true,
		},
		{
			name:  "join на одну и ту же belongs-to — не пара, правило №9",
			table: postTag(),
			files: withFiles(m2mIn("post", "post_tag", "Post", "Post"), map[string][]fileRelation{
				"post_tag": {belongsTo("Post", "post_id")},
			}),
		},
		{
			name: "самоссылка: m2m-связь задаёт пару из трёх FK",
			table: linkTable("user_follow",
				fk("user_id", "user"), fk("user_id_2", "user"), fk("note_id", "note")),
			files: withFiles(m2mIn("user", "user_follow", "User", "User2"), map[string][]fileRelation{
				"user_follow": {belongsTo("User", "user_id"), belongsTo("User2", "user_id_2")},
			}),
			want: pairOfNames(linkTable("user_follow"), "user_id", "user_id_2"),
			ok:   true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := linkPair(tc.table, tc.files)
			assert.Equal(t, tc.ok, ok)
			if tc.ok {
				assert.Equal(t, tc.want, got)
			}
		})
	}
}
