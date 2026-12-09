package template

import (
	"context"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
	"github.com/vologzhan/maker/template"
)

func TestTree(t *testing.T) {
	fsys := fstest.MapFS{
		"tpl/{!service-name}/{!}shared/x.go.t": {Data: []byte("package x\n")},
		"tpl/{!service-name}/main.go.t": {Data: []byte(
			"package main\n\n" +
				"type ▶EntityName◀ struct {\n" +
				"⏩\t▶⬇Attribute➡PrimaryKey↔,pk◀\n⏪\n" +
				"}\n",
		)},
	}

	tpl, err := template.New(fsys, "tpl")
	require.NoError(t, err)

	rep := repository.New(models.TemplateSet{Name: "go", Template: tpl})
	res, err := (&Tree{rep}).Handle(context.Background(), request.TemplateTree{})
	require.NoError(t, err)

	require.Len(t, res.Items, 1)
	dir := res.Items[0]
	assert.True(t, dir.IsDir)
	assert.Equal(t, []response.TemplateNode{
		{Type: response.NodeInsert, Namespace: "service", InsertName: "name", IsKey: true, Case: "kebab", Items: []response.TemplateNode{}},
	}, dir.Name)

	require.Len(t, dir.Children, 2)
	file := dir.Children[0]
	shared := dir.Children[1]
	assert.False(t, dir.KeyPath)
	assert.False(t, file.KeyPath)
	assert.True(t, shared.KeyPath)
	assert.Equal(t, []response.TemplateNode{{Type: response.NodeText, Value: "shared"}}, shared.Name)

	assert.False(t, file.IsDir)
	assert.Equal(t, []response.TemplateNode{
		{Type: response.NodeText, Value: "main.go"},
	}, file.Name)

	var inserts, entries []response.TemplateNode
	var walk func(nodes []response.TemplateNode)
	walk = func(nodes []response.TemplateNode) {
		for _, n := range nodes {
			switch n.Type {
			case response.NodeInsert:
				inserts = append(inserts, n)
			case response.NodeTemplate:
				if n.Entry {
					entries = append(entries, n)
				}
			}
			walk(n.Items)
		}
	}
	walk(file.Content)

	require.Len(t, entries, 1)
	require.Len(t, inserts, 2)
	assert.Equal(t, "entity", inserts[0].Namespace)
	assert.Equal(t, "name", inserts[0].InsertName)
	assert.Equal(t, "pascal", inserts[0].Case)

	assert.Equal(t, "attribute", inserts[1].Namespace)
	assert.Equal(t, "primary_key", inserts[1].InsertName)
	assert.True(t, inserts[1].IsKey)
	assert.Empty(t, inserts[1].Case)
	assert.Equal(t, []response.TemplateNode{{Type: response.NodeText, Value: ",pk"}}, inserts[1].Items)
}
