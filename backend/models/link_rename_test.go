package models

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vologzhan/maker-gui/backend/util/typeconv"
)

// renamesOf — строки списка в виде «текст → новое имя».
func renamesOf(list LinkList) []string {
	var out []string
	for _, l := range list.Links {
		out = append(out, l.Text+" → "+l.NewName)
	}
	return out
}

func articleGraph() *graphOf {
	b := &graphOf{}
	b.table("comment", false, ref("post_id", "post"))
	b.table("log", false, ref("post_tag_id", "post_tag"))
	b.table("post", false, ref("author_id", "post"))
	b.table("post_tag", true, linkRef("post_id", "post"), linkRef("tag_id", "tag"))
	b.table("tag", false)
	return b
}

// UX §3: post → article; ручное post.author_id в список не входит (№19).
func TestRenameTableLinks(t *testing.T) {
	list := RenameTableLinks(articleGraph().g, gid("post"), "article")

	assert.Equal(t, []string{
		"comment.post_id → article_id",
		"log.post_tag_id → article_tag_id",
		"post_tag → article_tag",
		"post_tag.post_id → article_id",
	}, renamesOf(list))
	for _, l := range list.Links {
		assert.Equal(t, ActionRename, l.Default, l.Text)
		assert.Equal(t, []LinkAction{ActionRename, ActionKeep}, l.Actions, l.Text)
	}
	assert.Equal(t, KindTable, list.Links[2].Kind)
	assert.Equal(t, []string{"comment.post_id", "post_tag", "post_tag.post_id"}, visibleOf(list, map[string]LinkAction{"post_tag": ActionKeep}))

	ops, ok := Resolve(list, choicesOf(list, map[string]LinkAction{"comment.post_id": ActionKeep}))
	require.True(t, ok)
	assert.Equal(t, []LinkOp{
		{OpRenameColumn, gid("log.post_tag_id"), "article_tag_id"},
		{OpRenameTable, gid("post_tag"), "article_tag"},
		{OpRenameColumn, gid("post_tag.post_id"), "article_id"},
	}, ops)
}

// №14: занятое имя — следующий свободный номер; имена, выданные строкам списка, и новое имя
// таблицы тоже заняты.
func TestRenameTableLinksTaken(t *testing.T) {
	b := articleGraph()
	b.table("article_tag", false)
	b.table("profile", false, ref("article_id", "tag"), ref("post_id", "post"), ref("post_id_2", "post"))
	b.table("user", false)
	b.table("user_user", true, linkRef("user_id", "user"), linkRef("user_id_2", "user"))
	list := RenameTableLinks(b.g, gid("post"), "article")
	assert.Contains(t, renamesOf(list), "post_tag → article_tag_2")
	assert.Contains(t, renamesOf(list), "log.post_tag_id → article_tag_2_id")
	assert.Contains(t, renamesOf(list), "profile.post_id → article_id_2")
	assert.Contains(t, renamesOf(list), "profile.post_id_2 → article_id_3")

	list = RenameTableLinks(b.g, gid("user"), "account")
	assert.Equal(t, []string{
		"user_user → account_account",
		"user_user.user_id → account_id",
		"user_user.user_id_2 → account_id_2",
	}, renamesOf(list))

	assert.Empty(t, RenameTableLinks(b.g, gid("post"), "post").Links, "новое имя равно старому — строки нет")
}

// Имя слоя — автоимя по цели этого же слоя: у колонки user_id с черновиком tag_id → tag
// переименование tag меняет только черновик, переименование user — только записанное.
func TestRenameTableLinksLayers(t *testing.T) {
	b := &graphOf{}
	b.table("profile", false, draftLayer(ref("user_id", "user"), "tag_id", "tag"))
	b.table("post", false, draftLayer(ref("user_id", "user"), "user_id", "user"))
	b.table("user", false)
	b.table("tag", false)

	ops := func(root, name string) []LinkOp {
		list := RenameTableLinks(b.g, gid(root), name)
		out, ok := Resolve(list, choicesOf(list, nil))
		require.True(t, ok)
		return out
	}
	assert.Equal(t, []string{"profile.tag_id → label_id"}, renamesOf(RenameTableLinks(b.g, gid("tag"), "label")))
	assert.Equal(t, []LinkOp{{OpRenameDraft, gid("profile.user_id"), "label_id"}}, ops("tag", "label"))
	assert.Equal(t, []LinkOp{
		{OpRenameColumn, gid("profile.user_id"), "account_id"},
		{OpRenameColumn, gid("post.user_id"), "account_id"},
		{OpRenameDraft, gid("post.user_id"), "account_id"},
	}, ops("user", "account"))
}

// Записанная связка не следует за таблицей, на которую ссылается только её черновик; вложенного
// под ней тоже нет.
func TestRenameTableLinksDraftTarget(t *testing.T) {
	b := &graphOf{}
	b.table("log", false, ref("post_tag_id", "post_tag"))
	b.table("post_tag", true, linkRef("post_id", "post"), draftLayer(linkRef("tag_id", "tag"), "tag_id", "draft"))
	b.table("post", false)
	b.table("tag", false)
	b.g.Tables = append(b.g.Tables, GraphTable{Id: gid("draft"), Name: "tag", PkName: "id", Draft: true})

	assert.Equal(t, []string{"post_tag.tag_id → label_id"}, renamesOf(RenameTableLinks(b.g, gid("draft"), "label")))
}

// Прежнее имя корня занято: связка переименовывается раньше него.
func TestRenameTableLinksRootNameTaken(t *testing.T) {
	b := &graphOf{}
	b.table("user_role", false)
	b.table("role", false)
	b.table("user_role_role", true, linkRef("user_role_id", "user_role"), linkRef("role_id", "role"))

	assert.Contains(t, renamesOf(RenameTableLinks(b.g, gid("user_role"), "user")), "user_role_role → user_role_2")
}

// Части имени независимы: PK меняет окончание, таблица — своё имя; слои с разными именами
// переименовываются каждый в своё.
func TestRenameIndependentParts(t *testing.T) {
	b := &graphOf{}
	b.table("invite", false, ref("inviter_id", "user"), ref("user_fk", "user"), draftLayer(ref("owner_id", "user"), "payer_id", "user"))
	b.table("user", false)

	list := PkEditLinks(b.g, gid("user"), PkRename{From: "uuid", To: "uuid"}, PkWarning{})
	assert.Equal(t, []string{"invite.inviter_id → inviter_uuid", "invite.owner_id → owner_uuid"}, renamesOf(list))
	ops, ok := Resolve(list, choicesOf(list, nil))
	require.True(t, ok)
	assert.Equal(t, []LinkOp{
		{OpRenameColumn, gid("invite.inviter_id"), "inviter_uuid"},
		{OpRenameColumn, gid("invite.owner_id"), "owner_uuid"},
		{OpRenameDraft, gid("invite.owner_id"), "payer_uuid"},
	}, ops)

	assert.Equal(t, []string{"invite.user_fk → people_fk"}, renamesOf(RenameTableLinks(b.g, gid("user"), "people")))
}

// Номер сохраняется, даже если имя без номера свободно.
func TestRenameKeepsNumber(t *testing.T) {
	b := &graphOf{}
	b.table("profile", false, ref("user_id_2", "user"))
	b.table("taken", false, ref("user_id_2", "user"), ref("user_pk_2", "profile"))
	b.table("user", false)

	assert.Equal(t, []string{"profile.user_id_2 → user_pk_2", "taken.user_id_2 → user_pk"}, renamesOf(PkEditLinks(b.g, gid("user"), PkRename{From: "pk", To: "pk"}, PkWarning{})))
	assert.Contains(t, renamesOf(RenameTableLinks(b.g, gid("user"), "people")), "profile.user_id_2 → people_id_2")
}

// Правка PK: имена по новому имени PK, предупреждение (№15, №24) — часть списка.
func TestPkEditLinks(t *testing.T) {
	b := &graphOf{}
	b.table("order", false, ref("user_id", "user"), ref("buyer", "user"))
	b.table("profile", false, ref("user_id", "user"))
	b.table("user", false)
	list := PkEditLinks(b.g, gid("user"), PkRename{From: "uuid", To: "uuid"}, PkWarning{Recreated: 3, NotNull: true})
	assert.Equal(t, []string{"order.user_id → user_uuid", "profile.user_id → user_uuid"}, renamesOf(list))
	assert.Equal(t, PkWarning{Recreated: 3, NotNull: true}, list.Warning)

	manual := &graphOf{}
	manual.table("order", false, ref("buyer", "user"))
	manual.table("user", false)
	list = PkEditLinks(manual.g, gid("user"), PkRename{From: "uuid", To: "uuid"}, PkWarning{Recreated: 1})
	assert.Empty(t, list.Links)
	assert.NotEmpty(t, list.Version(), "одно предупреждение — список непустой")
	assert.Empty(t, PkEditLinks(manual.g, gid("user"), PkRename{From: "uuid", To: "uuid"}, PkWarning{}).Version())
	assert.NotEqual(t, list.Version(), PkEditLinks(manual.g, gid("user"), PkRename{From: "uuid", To: "uuid"}, PkWarning{Recreated: 1, NotNull: true}).Version())
}

// Имя PK меняется вслед за типом: первая строка — сам PK, Keep у него убирает строки ссылок;
// ссылок нет — остаётся его строка.
func TestPkEditOwnRow(t *testing.T) {
	b := &graphOf{}
	b.table("order", false, ref("user_id", "user"))
	b.table("user", false)
	pk := PkRename{Id: gid("user.id"), From: "id", To: "uuid"}
	list := PkEditLinks(b.g, gid("user"), pk, PkWarning{})
	assert.Equal(t, []string{"user.id → uuid", "order.user_id → user_uuid"}, renamesOf(list))

	ops, ok := Resolve(list, choicesOf(list, nil))
	require.True(t, ok)
	assert.Equal(t, []LinkOp{{OpRenamePk, pk.Id, "uuid"}, {OpRenameColumn, gid("order.user_id"), "user_uuid"}}, ops)
	assert.Equal(t, "uuid", pk.NameBy(ops))

	ops, ok = Resolve(list, []LinkChoice{{pk.Id, ActionKeep}})
	require.True(t, ok)
	assert.Empty(t, ops)
	assert.Equal(t, "id", pk.NameBy(ops))

	alone := &graphOf{}
	alone.table("user", false)
	assert.Equal(t, []string{"user.id → uuid"}, renamesOf(PkEditLinks(alone.g, gid("user"), pk, PkWarning{})))
}

func TestPkNameAfter(t *testing.T) {
	free := func(string) bool { return true }
	intT, uuidT := typeconv.ColumnType{Name: "int"}, typeconv.ColumnType{Name: "uuid"}
	assert.Equal(t, "uuid", PkNameAfter("id", intT, uuidT, "id", free))
	assert.Equal(t, "id", PkNameAfter("uuid", uuidT, intT, "uuid", free))
	assert.Equal(t, "key", PkNameAfter("id", intT, uuidT, "key", free), "имя меняется в этой правке")
	assert.Equal(t, "code", PkNameAfter("code", intT, uuidT, "code", free), "ручное имя")
	assert.Equal(t, "id", PkNameAfter("id", intT, uuidT, "id", func(string) bool { return false }), "занято")
}

// Автоимя не длиннее предела Postgres: у новой колонки обрезается имя таблицы, номер остаётся;
// слишком длинное новое имя при переименовании не предлагается.
func TestAutoNamesFitPostgres(t *testing.T) {
	long := strings.Repeat("a", 61) + "_b"
	name := FkName(long, "id", nil)
	assert.Equal(t, strings.Repeat("a", 60)+"_id", name)
	second := FkName(long, "id", []Named{{Name: name}})
	assert.Equal(t, strings.Repeat("a", 58)+"_id", second[:61], "обрезка под номер")
	assert.LessOrEqual(t, len(second), 63)

	b := &graphOf{}
	b.table("order", false, ref("user_id", "user"))
	b.table("user", false)
	assert.Empty(t, renamesOf(RenameTableLinks(b.g, gid("user"), long)))
}
