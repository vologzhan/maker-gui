package models_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vologzhan/maker"
	"github.com/vologzhan/maker/template"
)

func newMakerTemplate(t *testing.T, dir string) *maker.Node {
	t.Helper()
	tpl, err := template.New(os.DirFS("../../templates"), "maker")
	require.NoError(t, err)
	root, err := maker.New(tpl, dir)
	require.NoError(t, err)
	return root
}

func create(t *testing.T, parent *maker.Node, nspace string, values map[string]string) *maker.Node {
	t.Helper()
	n, err := parent.CreateChild(nspace, uuid.New(), values)
	require.NoError(t, err)
	return n
}

func child(t *testing.T, parent *maker.Node, nspace, name string) *maker.Node {
	t.Helper()
	children, err := parent.Children(nspace)
	require.NoError(t, err)
	for _, ch := range children {
		if ch.ValueString("name") == name {
			return ch
		}
	}
	t.Fatalf("%s %q not found", nspace, name)
	return nil
}

// values — значения дочерних узлов в порядке кода, только перечисленные ключи.
func values(t *testing.T, parent *maker.Node, nspace string, keys ...string) []map[string]string {
	t.Helper()
	children, err := parent.Children(nspace)
	require.NoError(t, err)
	out := []map[string]string{}
	for _, ch := range children {
		v := map[string]string{}
		for _, k := range keys {
			v[k] = ch.ValueString(k)
		}
		out = append(out, v)
	}
	return out
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	require.NoError(t, err)
	return string(b)
}

func assertGoParses(t *testing.T, path string) {
	t.Helper()
	_, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.AllErrors)
	assert.NoError(t, err, path)
}

func TestMakerTemplateFields(t *testing.T) {
	dir := t.TempDir()
	root := newMakerTemplate(t, dir)

	service := create(t, root, "service", map[string]string{"name": "shop"})
	ctl := create(t, service, "controller", map[string]string{"name": "item", "path": "/api/item"})
	get := create(t, ctl, "endpoint", map[string]string{"name": "get_all", "method": "Put", "path": "/:id", "deps": "rep"})
	create(t, get, "input", map[string]string{"name": "id", "type_go": "uuid.UUID", "type_ts": "Uuid", "tag": "param"})
	create(t, get, "input", map[string]string{"name": "title", "type_go": "string", "type_ts": "string", "optional": "1", "tag": "json"})
	create(t, get, "input", map[string]string{"name": "tags", "type_go": "ItemTag", "type_ts": "ItemTag", "array": "1", "tag": "json"})
	create(t, get, "output", map[string]string{"name": "created_at", "type_go": "time.Time", "type_ts": "Time", "optional": "1"})
	dto := create(t, ctl, "dto", map[string]string{"name": "tag"})
	create(t, dto, "prop", map[string]string{"name": "label", "type_go": "string", "type_ts": "string", "array": "1", "optional": "1"})
	require.NoError(t, root.Flush())

	svc := filepath.Join(dir, "shop")
	reqGo := filepath.Join(svc, "backend/request/item.go")
	respGo := filepath.Join(svc, "backend/response/item.go")

	assert.Equal(t, "package request\n\n"+
		"import \"github.com/google/uuid\"\n\n"+
		"type ItemGetAll struct {\n"+
		"\tId    uuid.UUID `param:\"id\"`\n"+
		"\tTitle *string   `json:\"title\"`\n"+
		"\tTags  []ItemTag `json:\"tags\"`\n"+
		"}\n\n"+
		"// dto\n"+
		"type ItemTag struct {\n"+
		"\tLabel *[]string `json:\"label\"`\n"+
		"}\n", read(t, reqGo))
	assert.Equal(t, "package response\n\n"+
		"import \"time\"\n\n"+
		"type ItemGetAll struct {\n"+
		"\tCreatedAt *time.Time `json:\"created_at\"`\n"+
		"}\n\n"+
		"// dto\n"+
		"type ItemTag struct {\n"+
		"\tLabel *[]string `json:\"label\"`\n"+
		"}\n", read(t, respGo))
	assertGoParses(t, reqGo)
	assertGoParses(t, respGo)

	assert.Equal(t, "import type { Time, Uuid } from '../types'\n\n"+
		"export type ItemGetAll = {\n"+
		"  id: Uuid\n"+
		"  title?: string\n"+
		"  tags: ItemTag[]\n"+
		"}\n\n"+
		"// dto\n"+
		"export type ItemTag = {\n"+
		"  label: string[] | null\n"+
		"}\n\n", read(t, filepath.Join(svc, "frontend/src/api/request/item.ts")))
	assert.Equal(t, "import type { Time, Uuid } from '../types'\n\n"+
		"export type ItemGetAll = {\n"+
		"  created_at: Time | null\n"+
		"}\n\n"+
		"// dto\n"+
		"export type ItemTag = {\n"+
		"  label: string[] | null\n"+
		"}\n\n", read(t, filepath.Join(svc, "frontend/src/api/response/item.ts")))
	assert.Equal(t, "import { call } from '../http'\n"+
		"import type * as request from '../request/item'\n"+
		"import type * as response from '../response/item'\n\n"+
		"export const item = {\n"+
		"  getAll: (req: request.ItemGetAll) => call<response.ItemGetAll>('Put', '/api/item' + '/:id', req),\n"+
		"}\n", read(t, filepath.Join(svc, "frontend/src/api/controller/item.ts")))

	// перечитать — значения узлов те же
	reread := child(t, child(t, newMakerTemplate(t, dir), "service", "shop"), "controller", "item")
	ep := child(t, reread, "endpoint", "GetAll")
	assert.Equal(t, []map[string]string{
		{"name": "Id", "type_go": "uuid.UUID", "array": "", "optional": "", "tag": "param"},
		{"name": "Title", "type_go": "string", "array": "", "optional": "1", "tag": "json"},
		{"name": "Tags", "type_go": "ItemTag", "array": "1", "optional": "", "tag": "json"},
	}, values(t, ep, "input", "name", "type_go", "array", "optional", "tag"))
	assert.Equal(t, []map[string]string{
		{"name": "CreatedAt", "type_go": "time.Time", "optional": "1"},
	}, values(t, ep, "output", "name", "type_go", "optional"))
	assert.Equal(t, []map[string]string{{"name": "Tag"}}, values(t, reread, "dto", "name"))
	assert.Equal(t, []map[string]string{
		{"name": "Label", "type_go": "string", "array": "1", "optional": "1"},
	}, values(t, child(t, reread, "dto", "Tag"), "prop", "name", "type_go", "array", "optional"))
	assert.Equal(t, []map[string]string{{"name": "GetAll"}}, values(t, reread, "endpoint", "name"), "dto не читается как endpoint")
}

// DTO-тип, созданный раньше endpoint, остаётся после записей endpoint.
func TestMakerTemplateDtoBeforeEndpoint(t *testing.T) {
	dir := t.TempDir()
	root := newMakerTemplate(t, dir)

	service := create(t, root, "service", map[string]string{"name": "shop"})
	ctl := create(t, service, "controller", map[string]string{"name": "item", "path": "/api/item"})
	create(t, ctl, "dto", map[string]string{"name": "tag"})
	create(t, ctl, "endpoint", map[string]string{"name": "list", "method": "Get", "path": "", "deps": "rep"})
	require.NoError(t, root.Flush())

	assert.Equal(t, "package request\n\n"+
		"type ItemList struct {\n"+
		"}\n\n"+
		"// dto\n"+
		"type ItemTag struct {\n"+
		"}\n", read(t, filepath.Join(dir, "shop/backend/request/item.go")))
	assert.Equal(t, "import type { Time, Uuid } from '../types'\n\n"+
		"export type ItemList = {\n"+
		"}\n\n"+
		"// dto\n"+
		"export type ItemTag = {\n"+
		"}\n\n", read(t, filepath.Join(dir, "shop/frontend/src/api/request/item.ts")))

	reread := child(t, child(t, newMakerTemplate(t, dir), "service", "shop"), "controller", "item")
	assert.Equal(t, []map[string]string{{"name": "List"}}, values(t, reread, "endpoint", "name"))
	assert.Equal(t, []map[string]string{{"name": "Tag"}}, values(t, reread, "dto", "name"))
}
