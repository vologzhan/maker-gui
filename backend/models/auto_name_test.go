package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAutoFkName(t *testing.T) {
	tests := []struct {
		name, table, pk string
		link, want      bool
	}{
		{"post_id", "post", "id", false, true},
		{"post_id_2", "post", "id", false, true},
		{"post_id_12", "post", "id", false, true},
		{"post_id_1", "post", "id", false, false},
		{"post_id_02", "post", "id", false, false},
		{"post_id_x", "post", "id", false, false},
		{"post_id_", "post", "id", false, false},
		{"author_id", "post", "id", false, false},
		{"post_uuid", "post", "uuid", false, true},
		{"post_id", "post", "uuid", false, false},
		{"post_id", "post", "uuid", true, true},
		{"post_id_2", "post", "uuid", true, true},
		{"author_id", "post", "uuid", true, false},
	}
	for _, tc := range tests {
		assert.Equal(t, tc.want, AutoFkName(tc.name, tc.table, tc.pk, tc.link), "%s (%s_%s, link %v)", tc.name, tc.table, tc.pk, tc.link)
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
