package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRenamedFkName(t *testing.T) {
	pk := func(from, to string) [2]FkParts { return [2]FkParts{{"user", from}, {"user", to}} }
	table := func(pk string) [2]FkParts { return [2]FkParts{{"user", pk}, {"people", pk}} }
	tests := []struct {
		name  string
		parts [2]FkParts
		link  bool
		want  string
	}{
		{"user_id", pk("id", "uuid"), false, "user_uuid"},
		{"inviter_id", pk("id", "uuid"), false, "inviter_uuid"},
		{"inviter_id_2", pk("id", "uuid"), false, "inviter_uuid_2"},
		{"inviter_id_1", pk("id", "uuid"), false, ""},
		{"user_fk", pk("id", "uuid"), false, ""},
		{"paid", pk("id", "uuid"), false, ""},
		{"id", pk("id", "uuid"), false, ""},
		{"inviter_id_2", pk("id", "id"), false, ""},
		{"user_id", pk("uuid", "key"), false, ""},
		{"user_id", pk("uuid", "key"), true, "user_key"},
		{"user_id_2", pk("uuid", "id"), true, ""},
		{"author_id", pk("uuid", "key"), true, ""},
		{"user_id", table("id"), false, "people_id"},
		{"user_id_2", table("id"), false, "people_id_2"},
		{"user_fk", table("id"), false, "people_fk"},
		{"user", table("id"), false, "people"},
		{"user_id", table("uuid"), false, "people_id"},
		{"user_id", table("uuid"), true, "people_id"},
		{"inviter_user_id", table("id"), false, "inviter_people_id"},
		{"user_user_id", table("user_id"), false, "people_user_id"},
		{"inviter_id", table("id"), false, ""},
		{"users_id", table("id"), false, ""},
		{"superuser_id", table("id"), false, ""},
	}
	for _, tc := range tests {
		base, suffix, ok := RenamedFkName(tc.name, tc.parts[0], tc.parts[1], tc.link)
		assert.Equal(t, tc.want, base+suffix, "%s %v link %v", tc.name, tc.parts, tc.link)
		assert.Equal(t, tc.want != "", ok, tc.name)
	}
}

func TestFkName(t *testing.T) {
	assert.Equal(t, "post_uuid", FkName("post", "uuid", nil))
	taken := []Named{{Name: "post_id"}, {Name: "post_id_2"}}
	assert.Equal(t, "post_id_3", FkName("post", "id", taken))
}

func TestLinkTableName(t *testing.T) {
	postTag := [LinkSlots]string{"post", "tag"}
	tests := []struct {
		name    string
		targets [LinkSlots]string
		from    string
		want    string
		ok      bool
	}{
		{"post_tag", postTag, "post", "article_tag", true},
		{"tag_post", postTag, "post", "tag_article", true},
		{"post_tag_2", postTag, "post", "article_tag_2", true},
		{"post_tag", postTag, "tag", "post_article", true},
		{"user_user", [LinkSlots]string{"user", "user"}, "user", "article_article", true},
		{"post_tag_1", postTag, "post", "", false},
		{"tagging", postTag, "post", "", false},
		{"post_tags", postTag, "post", "", false},
	}
	for _, tc := range tests {
		assert.Equal(t, tc.ok, AutoLinkTableName(tc.name, tc.targets), tc.name)
		got, ok := RenamedLinkTableName(tc.name, tc.targets, tc.from, "article")
		assert.Equal(t, tc.ok, ok, tc.name)
		assert.Equal(t, tc.want, got, tc.name)
	}
}
