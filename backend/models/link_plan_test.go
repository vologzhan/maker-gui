package models

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// graphOf — снимок из таблиц: id таблиц и колонок — UUID v5 от имён (gid).
type graphOf struct{ g LinkGraph }

func gid(name string) uuid.UUID { return uuid.NewSHA1(uuid.NameSpaceURL, []byte(name)) }

func (b *graphOf) table(name string, m2m bool, columns ...GraphColumn) *graphOf {
	b.g.Tables = append(b.g.Tables, GraphTable{Id: gid(name), Name: name, PkName: "id", PkType: "int", M2m: m2m})
	for _, c := range columns {
		c.Id, c.Table = gid(name+"."+c.name()), gid(name)
		b.g.Columns = append(b.g.Columns, c)
	}
	return b
}

// ref — колонка name; каждая цель — свой слой: записанная колонка, затем черновик.
func ref(name string, targets ...string) GraphColumn {
	c := GraphColumn{}
	for i, t := range targets {
		c.Layers = append(c.Layers, GraphLayer{Name: name, Target: gid(t), Draft: i > 0})
	}
	return c
}

// draftLayer — черновик name → target поверх колонки c.
func draftLayer(c GraphColumn, name, target string) GraphColumn {
	c.Layers = append(c.Layers, GraphLayer{Name: name, Target: gid(target), Draft: true})
	return c
}

func linkRef(name, target string) GraphColumn {
	c := ref(name, target)
	c.Link = true
	return c
}

// rowsOf — строки списка в виде «текст: действие по умолчанию».
func rowsOf(list LinkList) []string {
	var out []string
	for _, l := range list.Links {
		out = append(out, l.Text+": "+string(l.Default))
	}
	return out
}

// visibleOf — тексты видимых строк при выборе choices (остальные — по умолчанию).
func visibleOf(list LinkList, choices map[string]LinkAction) []string {
	var out []string
	for _, l := range list.Links {
		if list.visible(withDefaults(list, choices))[l.Id] {
			out = append(out, l.Text)
		}
	}
	return out
}

func withDefaults(list LinkList, choices map[string]LinkAction) map[uuid.UUID]LinkAction {
	out := map[uuid.UUID]LinkAction{}
	for _, l := range list.Links {
		out[l.Id] = l.Default
		if a, ok := choices[l.Text]; ok {
			out[l.Id] = a
		}
	}
	return out
}

// choicesOf — выбор для видимых строк: choices по тексту, остальные — по умолчанию.
func choicesOf(list LinkList, choices map[string]LinkAction) []LinkChoice {
	all := withDefaults(list, choices)
	visible := list.visible(all)
	var out []LinkChoice
	for _, l := range list.Links {
		if visible[l.Id] {
			out = append(out, LinkChoice{Id: l.Id, Action: all[l.Id]})
		}
	}
	return out
}

func blogGraph() LinkGraph {
	b := &graphOf{}
	b.table("comment", false, ref("post_id", "post"))
	b.table("log", false, ref("post_tag_id", "post_tag"))
	b.table("post", false)
	b.table("post_tag", true, linkRef("post_id", "post"), linkRef("tag_id", "tag"))
	b.table("tag", false)
	return b.g
}

func TestDeleteTableLinks(t *testing.T) {
	list := DeleteTableLinks(blogGraph(), gid("post"))

	assert.Equal(t, []string{"comment.post_id: unlink", "log.post_tag_id: unlink", "post_tag: delete"}, rowsOf(list))
	assert.Equal(t, []string{"comment.post_id", "log.post_tag_id", "post_tag"}, visibleOf(list, nil))
	assert.Equal(t, []string{"comment.post_id", "post_tag"}, visibleOf(list, map[string]LinkAction{"post_tag": ActionUnlink}))
	tag := list.Links[2]
	assert.Equal(t, KindTable, tag.Kind)
	assert.True(t, tag.M2m)
	assert.Equal(t, []LinkAction{ActionUnlink, ActionDelete}, tag.Actions)
	assert.Equal(t, []uuid.UUID{gid("post")}, tag.Causes)
	assert.Equal(t, []uuid.UUID{gid("post_tag")}, list.Links[1].Causes)
}

// №23: обычная FK связки на удаляемую таблицу видна, только когда связку не удаляют.
func TestDeleteTableLinksOwner(t *testing.T) {
	b := &graphOf{}
	b.table("post", false)
	b.table("post_tag", true, linkRef("post_id", "post"), linkRef("tag_id", "tag"), ref("source_post_id", "post"))
	b.table("tag", false)
	list := DeleteTableLinks(b.g, gid("post"))

	assert.Equal(t, []string{"post_tag: delete", "post_tag.source_post_id: unlink"}, rowsOf(list))
	assert.Equal(t, gid("post_tag"), list.Links[1].Owner)
	assert.Equal(t, []string{"post_tag"}, visibleOf(list, nil))
	assert.Equal(t, []string{"post_tag", "post_tag.source_post_id"}, visibleOf(list, map[string]LinkAction{"post_tag": ActionUnlink}))
}

// Связки, ссылающиеся друг на друга, раскрываются по разу; строка видна, пока сработала хоть одна причина.
func TestDeleteTableLinksNested(t *testing.T) {
	b := &graphOf{}
	b.table("a_link", true, linkRef("post_id", "post"), linkRef("b_link_id", "b_link"))
	b.table("b_link", true, linkRef("post_id", "post"), linkRef("a_link_id", "a_link"))
	b.table("post", false)
	list := DeleteTableLinks(b.g, gid("post"))
	assert.Equal(t, []string{"a_link: delete", "b_link: delete"}, rowsOf(list))
	assert.ElementsMatch(t, []uuid.UUID{gid("post"), gid("b_link")}, list.Links[0].Causes)

	b = &graphOf{}
	b.table("cat", false)
	b.table("note", true, linkRef("post_tag_id", "post_tag"), linkRef("post_cat_id", "post_cat"))
	b.table("post", false)
	b.table("post_cat", true, linkRef("post_id", "post"), linkRef("cat_id", "cat"))
	b.table("post_tag", true, linkRef("post_id", "post"), linkRef("tag_id", "tag"))
	b.table("tag", false)
	list = DeleteTableLinks(b.g, gid("post"))
	assert.Equal(t, []string{"note: delete", "post_cat: delete", "post_tag: delete"}, rowsOf(list))
	assert.Equal(t, []string{"note", "post_cat", "post_tag"}, visibleOf(list, map[string]LinkAction{"post_tag": ActionUnlink}))
	assert.Equal(t, []string{"post_cat", "post_tag"}, visibleOf(list, map[string]LinkAction{"post_tag": ActionUnlink, "post_cat": ActionUnlink}))
}

// Связка на одну таблицу дважды — одна строка; Unlink разрывает обе связующие колонки.
func TestDeleteTableLinksSelfLink(t *testing.T) {
	b := &graphOf{}
	b.table("user", false, ref("parent_id", "user"))
	b.table("user_user", true, linkRef("user_id", "user"), linkRef("user_id_2", "user"))
	list := DeleteTableLinks(b.g, gid("user"))
	assert.Equal(t, []string{"user_user: delete"}, rowsOf(list), "ссылка удаляемой таблицы на себя не входит")

	ops, ok := Resolve(list, choicesOf(list, map[string]LinkAction{"user_user": ActionUnlink}))
	require.True(t, ok)
	assert.Equal(t, []LinkOp{{OpUnlinkColumn, gid("user_user.user_id"), ""}, {OpUnlinkColumn, gid("user_user.user_id_2"), ""}}, ops)
}

func TestResolve(t *testing.T) {
	list := DeleteTableLinks(blogGraph(), gid("post"))

	ops, ok := Resolve(list, choicesOf(list, nil))
	require.True(t, ok)
	assert.Equal(t, []LinkOp{{OpUnlinkColumn, gid("comment.post_id"), ""}, {OpUnlinkColumn, gid("log.post_tag_id"), ""}, {OpDeleteTable, gid("post_tag"), ""}}, ops)

	ops, ok = Resolve(list, choicesOf(list, map[string]LinkAction{"post_tag": ActionUnlink, "comment.post_id": ActionDelete}))
	require.True(t, ok)
	assert.Equal(t, []LinkOp{{OpDeleteColumn, gid("comment.post_id"), ""}, {OpUnlinkColumn, gid("post_tag.post_id"), ""}}, ops)

	all := choicesOf(list, nil)
	_, ok = Resolve(list, all[:2])
	assert.False(t, ok, "неполный выбор")
	_, ok = Resolve(list, choicesOf(list, map[string]LinkAction{"post_tag": ActionUnlink, "log.post_tag_id": ActionUnlink}))
	assert.True(t, ok)
	extra := append(choicesOf(list, map[string]LinkAction{"post_tag": ActionUnlink}), LinkChoice{Id: gid("log.post_tag_id"), Action: ActionUnlink})
	_, ok = Resolve(list, extra)
	assert.False(t, ok, "лишний выбор: строка скрыта")
	_, ok = Resolve(list, append(all[:2:2], LinkChoice{Id: all[2].Id, Action: ActionRename}))
	assert.False(t, ok, "действие недоступно")
	_, ok = Resolve(list, append(all, all[0]))
	assert.False(t, ok, "повтор")
	_, ok = Resolve(list, append(all[:2:2], LinkChoice{Id: uuid.New(), Action: ActionUnlink}))
	assert.False(t, ok, "чужая строка")
}

// Р3: отключение PK связки — та же функция, по умолчанию Unlink, ссылка на себя входит.
func TestDisablePkLinks(t *testing.T) {
	b := &graphOf{}
	b.table("log", false, ref("post_tag_id", "post_tag"))
	b.table("post_tag", true, linkRef("post_id", "post"), linkRef("tag_id", "tag"), ref("parent_id", "post_tag"))
	b.table("pt_note", true, linkRef("post_tag_id", "post_tag"), linkRef("note_id", "note"))
	list := DisablePkLinks(b.g, gid("post_tag"))
	assert.Equal(t, []string{"log.post_tag_id: unlink", "post_tag.parent_id: unlink", "pt_note: unlink"}, rowsOf(list))
	assert.Equal(t, uuid.Nil, list.Links[1].Owner)
}

// Р5: строка PK, которая сама FK, — только Unlink.
func TestDeleteTableLinksPkRow(t *testing.T) {
	b := &graphOf{}
	pk := ref("user_id", "user")
	pk.PkRow = true
	b.table("profile", false, pk)
	b.table("user", false)
	list := DeleteTableLinks(b.g, gid("user"))
	require.Len(t, list.Links, 1)
	assert.Equal(t, []LinkAction{ActionUnlink}, list.Links[0].Actions)
}

func TestLinkListVersion(t *testing.T) {
	assert.Equal(t, "", DeleteTableLinks(blogGraph(), gid("comment")).Version(), "пустой список")

	v := DeleteTableLinks(blogGraph(), gid("post")).Version()
	assert.NotEmpty(t, v)
	assert.Equal(t, v, DeleteTableLinks(blogGraph(), gid("post")).Version())

	renamed := blogGraph()
	renamed.Columns[0].Layers[0].Name = "post_ref"
	assert.NotEqual(t, v, DeleteTableLinks(renamed, gid("post")).Version())
	fewer := blogGraph()
	fewer.Columns = fewer.Columns[1:]
	assert.NotEqual(t, v, DeleteTableLinks(fewer, gid("post")).Version())
}
