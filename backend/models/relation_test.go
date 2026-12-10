package models

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// relSchema — схема для тестов связей: id таблиц и колонок — UUID v5 от имён.
type relSchema struct{ s RelSchema }

func rid(name string) uuid.UUID { return uuid.NewSHA1(uuid.NameSpaceOID, []byte(name)) }

func (r *relSchema) table(name string, m2m bool, columns ...RelColumn) {
	for i := range columns {
		columns[i].Id = rid(name + "." + columns[i].Name)
	}
	pk := RelColumn{Id: rid(name + ".id"), Name: "id", Pk: true}
	r.s.Tables = append(r.s.Tables, RelTable{Id: rid(name), Name: name, M2m: m2m, Columns: append([]RelColumn{pk}, columns...)})
}

func fk(name, target string) RelColumn { return RelColumn{Name: name, FkTable: target, FkColumn: "id"} }

func link(name, target string) RelColumn {
	c := fk(name, target)
	c.Link = true
	return c
}

// relationsOf — связи таблицы как «Имя Тип `тег`» (пустое имя — «?»).
func relationsOf(rels []Relation, table string) []string {
	var out []string
	for _, r := range rels {
		if r.Table == table {
			name := r.Name
			if name == "" {
				name = "?"
			}
			out = append(out, fmt.Sprintf("%s %s %s `%s,join:%s=%s`", name, r.Kind, r.GoType, r.Tag, r.JoinFrom, r.JoinTo))
		}
	}
	return out
}

// Примеры из FAQ 32, 33, 35, 38.
func TestRelationsExamples(t *testing.T) {
	var r relSchema
	r.table("user", false)
	r.table("post", false, fk("author_id", "user"), fk("editor_id", "user"))
	r.table("comment", false, fk("user_id", "user"))
	r.table("category", false, fk("parent_id", "category"))
	profile := fk("user_id", "user")
	profile.Unique = true
	r.table("profile", false, profile)
	r.table("tag", false)
	r.table("post_tag", true, link("post_id", "post"), link("tag_id", "tag"))
	r.table("post_tag_extra", true, link("post_id", "post"), link("tag_id", "tag"))
	r.table("user_friend", true, link("user_id", "user"), link("friend_id", "user"))
	r.table("car", false, fk("owner", "user"))
	r.table("follow", true, link("follower", "car"), link("followee", "car"))

	rels := Relations(r.s, nil)

	assert.Equal(t, []string{
		"Author belongs-to *User `rel:belongs-to,join:author_id=id`",
		"Editor belongs-to *User `rel:belongs-to,join:editor_id=id`",
		"TagsByPostTag m2m []Tag `m2m:post_tag,join:Post=Tag`",
		"TagsByPostTagExtra m2m []Tag `m2m:post_tag_extra,join:Post=Tag`",
	}, relationsOf(rels, "post"))
	assert.Equal(t, []string{
		"Posts1 has-many []Post `rel:has-many,join:id=author_id`",
		"Posts2 has-many []Post `rel:has-many,join:id=editor_id`",
		"Comments has-many []Comment `rel:has-many,join:id=user_id`",
		"Profile has-one *Profile `rel:has-one,join:id=user_id`",
		"Cars has-many []Car `rel:has-many,join:id=owner`",
		"Friends m2m []User `m2m:user_friend,join:User=Friend`",
		"Users m2m []User `m2m:user_friend,join:Friend=User`",
	}, relationsOf(rels, "user"))
	assert.Equal(t, []string{
		"Parent belongs-to *Category `rel:belongs-to,join:parent_id=id`",
		"Categories has-many []Category `rel:has-many,join:id=parent_id`",
	}, relationsOf(rels, "category"))
	assert.Equal(t, []string{
		"Post belongs-to *Post `rel:belongs-to,join:post_id=id`",
		"Tag belongs-to *Tag `rel:belongs-to,join:tag_id=id`",
	}, relationsOf(rels, "post_tag"))
	assert.Equal(t, []string{
		"PostsByPostTag m2m []Post `m2m:post_tag,join:Tag=Post`",
		"PostsByPostTagExtra m2m []Post `m2m:post_tag_extra,join:Tag=Post`",
	}, relationsOf(rels, "tag"))
	assert.Equal(t, []string{
		"OwnerRel belongs-to *User `rel:belongs-to,join:owner=id`",
		"Followees m2m []Car `m2m:follow,join:FollowerRel=FolloweeRel`",
		"Followers m2m []Car `m2m:follow,join:FolloweeRel=FollowerRel`",
	}, relationsOf(rels, "car"))
}

// Одна связка и одна FK: Tags/Posts, Posts в user.
func TestRelationsSingle(t *testing.T) {
	var r relSchema
	r.table("user", false)
	r.table("post", false, fk("user_id", "user"))
	r.table("tag", false)
	r.table("post_tag", true, link("post_id", "post"), link("tag_id", "tag"))

	rels := Relations(r.s, nil)
	assert.Equal(t, []string{"Posts has-many []Post `rel:has-many,join:id=user_id`"}, relationsOf(rels, "user"))
	assert.Equal(t, []string{
		"User belongs-to *User `rel:belongs-to,join:user_id=id`",
		"Tags m2m []Tag `m2m:post_tag,join:Post=Tag`",
	}, relationsOf(rels, "post"))
	assert.Equal(t, []string{"Posts m2m []Post `m2m:post_tag,join:Tag=Post`"}, relationsOf(rels, "tag"))
}

// Коллизии автоимён (FAQ 46): имя с номером, поле колонки остаётся (Author1), совпавшие автоимена —
// номера по порядку (Posts1, Posts2); у всех — WarnCollision.
func TestRelationsCollisions(t *testing.T) {
	var r relSchema
	r.table("user", false)
	r.table("post", false, RelColumn{Name: "author"}, fk("author_id", "user"), fk("user_id", "user"))
	r.table("user_post", true, link("user_id", "user"), link("post_id", "post"))

	rels := Relations(r.s, nil)
	assert.Equal(t, []string{
		"Author1 belongs-to *User `rel:belongs-to,join:author_id=id`",
		"User belongs-to *User `rel:belongs-to,join:user_id=id`",
		"Users m2m []User `m2m:user_post,join:Post=User`",
	}, relationsOf(rels, "post"))
	// две FK post → user: обратные с номером (Posts1, Posts2); m2m Posts — одна
	assert.Equal(t, []string{
		"Posts1 has-many []Post `rel:has-many,join:id=author_id`",
		"Posts2 has-many []Post `rel:has-many,join:id=user_id`",
		"Posts m2m []Post `m2m:user_post,join:User=Post`",
	}, relationsOf(rels, "user"))

	assert.Equal(t, WarnCollision, findRelation(rels, RelationKey{rid("post.author_id"), SideOwner}).Warn)

	// has-many Posts и m2m Posts в user — Posts1 и Posts2
	var r2 relSchema
	r2.table("user", false)
	r2.table("post", false, fk("user_id", "user"))
	r2.table("user_post", true, link("user_id", "user"), link("post_id", "post"))
	writer := fk("writer_id", "user")
	writer.Unique = true
	r2.table("review", false, writer, fk("reader_id", "user"))
	// несколько FK на одну таблицу — обратные с номером FK, свои у has-one и has-many (Review1, Reviews2)
	assert.Equal(t, []string{
		"Posts1 has-many []Post `rel:has-many,join:id=user_id`",
		"Review1 has-one *Review `rel:has-one,join:id=writer_id`",
		"Reviews2 has-many []Review `rel:has-many,join:id=reader_id`",
		"Posts2 m2m []Post `m2m:user_post,join:User=Post`",
	}, relationsOf(Relations(r2.s, nil), "user"))
}

// Заданные имена (по идентичности) заменяют автоимена; join m2m — итоговые имена belongs-to связки;
// «авто ли имя» — пусто или равно автоимени прежней схемы (FAQ 39).
func TestRelationsNames(t *testing.T) {
	var r relSchema
	r.table("post", false)
	r.table("tag", false)
	r.table("post_tag", true, RelColumn{Name: "post"}, link("post_id", "post"), link("tag_id", "tag"))

	rels := Relations(r.s, nil)
	require.Equal(t, []string{"Post1 belongs-to *Post `rel:belongs-to,join:post_id=id`", "Tag belongs-to *Tag `rel:belongs-to,join:tag_id=id`"}, relationsOf(rels, "post_tag"))
	assert.Equal(t, []string{"Posts m2m []Post `m2m:post_tag,join:Tag=Post1`"}, relationsOf(rels, "tag"))

	key := RelationKey{Source: rid("post_tag.post_id"), Side: SideOwner}
	rels = Relations(r.s, map[RelationKey]string{key: "Article"})
	assert.Equal(t, []string{"Posts m2m []Post `m2m:post_tag,join:Tag=Article`"}, relationsOf(rels, "tag"))
	assert.Equal(t, "Post1", findRelation(rels, key).AutoName)

	tagKey := RelationKey{Source: rid("post_tag.tag_id"), Side: SideOwner}
	assert.True(t, IsAutoName(rels, tagKey, ""))
	assert.True(t, IsAutoName(rels, tagKey, "Tag"))
	assert.False(t, IsAutoName(rels, tagKey, "Label"))
	assert.False(t, IsAutoName(rels, key, "Article"))
	assert.True(t, IsAutoName(rels, key, "Post1"))
}

func findRelation(rels []Relation, key RelationKey) Relation {
	for _, r := range rels {
		if r.Key == key {
			return r
		}
	}
	return Relation{}
}

func TestPlural(t *testing.T) {
	for in, want := range map[string]string{"Post": "Posts", "Category": "Categories", "Day": "Days", "Box": "Boxes", "Bus": "Buses", "Match": "Matches", "Wish": "Wishes", "Quiz": "Quizes"} {
		assert.Equal(t, want, plural(in), in)
	}
}

// Обратная связь самоссылки — автоимя по таблице (Categories); нескольких FK одной таблицы на одну
// цель — по таблице с номером FK по порядку (Articles1, Articles2; has-one — Group1). Такие имена в UI
// серые с предупреждением (Warn).
func TestRelationsMutedNames(t *testing.T) {
	var r relSchema
	r.table("user", false)
	r.table("category", false, fk("parent_id", "category"))
	r.table("article", false, fk("author_id", "user"), RelColumn{Name: "title"}, fk("editor_id", "user"))
	head, deputy := fk("head_id", "group"), fk("deputy_id", "group")
	head.Unique, deputy.Unique = true, true
	r.table("group", false, head, deputy)
	r.table("post", false, fk("user_id", "user"))
	rels := Relations(r.s, nil)

	reverse := func(table string) []string {
		var out []string
		for _, rel := range rels {
			if rel.Table == table && rel.Kind != RelBelongsTo {
				out = append(out, fmt.Sprintf("%s warn=%s", rel.Name, rel.Warn))
			}
		}
		return out
	}
	assert.Equal(t, []string{"Categories warn=self"}, reverse("category"))
	assert.Equal(t, []string{
		"Articles1 warn=numbered", "Articles2 warn=numbered", "Posts warn=",
	}, reverse("user"))
	assert.Equal(t, []string{"Group1 warn=numbered", "Group2 warn=numbered"}, reverse("group"))
	assert.Contains(t, relationsOf(rels, "user"), "Articles2 has-many []Article `rel:has-many,join:id=editor_id`")
}

// Ручное имя занимает имя: автоимя другой связи, совпавшее с ним, получает номер (иначе два поля
// с одним именем); связь со своим именем, равным такому автоимени, остаётся автоматической.
func TestRelationsManualNameTaken(t *testing.T) {
	var r relSchema
	r.table("user", false)
	r.table("post", false, fk("user_id", "user"))
	r.table("comment", false, fk("user_id", "user"))
	comments := RelationKey{rid("comment.user_id"), SideReverse}
	posts := RelationKey{rid("post.user_id"), SideReverse}

	rels := Relations(r.s, map[RelationKey]string{comments: "Posts"})
	assert.Equal(t, []string{
		"Posts1 has-many []Post `rel:has-many,join:id=user_id`",
		"Posts has-many []Comment `rel:has-many,join:id=user_id`",
	}, relationsOf(rels, "user"))
	assert.Equal(t, WarnCollision, findRelation(rels, posts).Warn)

	// имена из файлов: Posts1 — автоимя, Posts — ручное
	rels = Relations(r.s, map[RelationKey]string{comments: "Posts", posts: "Posts1"})
	assert.True(t, IsAutoName(rels, posts, "Posts1"))
	assert.False(t, IsAutoName(rels, comments, "Posts"))
}

// Связка-самоссылка maker (user_id, user_id_2): belongs-to User и User2, m2m Users2 и Users —
// с предупреждением (WarnSuffix).
func TestRelationsNumberedSelfLink(t *testing.T) {
	var r relSchema
	r.table("user", false)
	r.table("friends", true, link("user_id", "user"), link("user_id_2", "user"))
	rels := Relations(r.s, nil)

	assert.Equal(t, []string{
		"User belongs-to *User `rel:belongs-to,join:user_id=id`",
		"User2 belongs-to *User `rel:belongs-to,join:user_id_2=id`",
	}, relationsOf(rels, "friends"))
	assert.Equal(t, []string{
		"Users2 m2m []User `m2m:friends,join:User=User2`",
		"Users m2m []User `m2m:friends,join:User2=User`",
	}, relationsOf(rels, "user"))
	for _, rel := range rels {
		want := ""
		if rel.Kind == RelM2m {
			want = WarnSuffix
		}
		assert.Equal(t, want, rel.Warn, rel.Name)
	}
}
