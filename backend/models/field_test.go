package models_test

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vologzhan/maker"
	"github.com/vologzhan/maker-gui/models"
	"github.com/vologzhan/maker-gui/util/typeconv"
)

func newRoot(t *testing.T, name, dir string) *models.Root {
	t.Helper()
	tpl := loadTemplate(t, name)
	node, err := maker.New(tpl, dir)
	require.NoError(t, err)
	return models.NewRoot(models.TemplateSet{Name: name, Template: tpl, Node: node, SrcDir: dir})
}

// readShop — сервис, прочитанный с диска заново.
func readShop(t *testing.T, template, dir string) *models.Service {
	t.Helper()
	services, err := newRoot(t, template, dir).Services()
	require.NoError(t, err)
	require.Len(t, services, 1)
	return services[0]
}

// newShop — новый сервис maker во временной папке с контроллером item.
func newShop(t *testing.T) (dir string, svc *models.Service, ctl *models.Controller) {
	t.Helper()
	dir, svc = newService(t, "maker")
	ctl, err := models.NewController(svc, uuid.New(), "item", "")
	require.NoError(t, err)
	return dir, svc, ctl
}

func newService(t *testing.T, template string) (dir string, svc *models.Service) {
	t.Helper()
	dir = t.TempDir()
	svc, err := models.NewService(newRoot(t, template, dir), uuid.New(), "shop")
	require.NoError(t, err)
	return dir, svc
}

func newFile(t *testing.T, svc *models.Service, section models.Section, name string) *models.DtoFile {
	t.Helper()
	f, err := models.NewDtoFile(svc, section, uuid.New(), name)
	require.NoError(t, err)
	return f
}

func newDto(t *testing.T, file *models.DtoFile, name string) *models.Dto {
	t.Helper()
	d, err := models.NewDto(file, uuid.New(), name)
	require.NoError(t, err)
	return d
}

func newField(t *testing.T, d *models.Dto, v models.FieldValues) *models.Field {
	t.Helper()
	f, err := models.NewField(d, uuid.New(), v)
	require.NoError(t, err)
	return f
}

func scalar(name string) typeconv.FieldType { return typeconv.FieldType{Name: name} }

func object(d *models.Dto) typeconv.FieldType {
	return typeconv.FieldType{Name: typeconv.Object, Dto: d.Id()}
}

func array(t typeconv.FieldType) typeconv.FieldType { t.Array = true; return t }

func dtoNamed(t *testing.T, svc *models.Service, section models.Section, name string) *models.Dto {
	t.Helper()
	dtos, err := svc.Dtos(section)
	require.NoError(t, err)
	for _, d := range dtos {
		if d.Name() == name {
			return d
		}
	}
	t.Fatalf("Dto %q not found in %s", name, section)
	return nil
}

func fieldsOf(t *testing.T, d *models.Dto) []models.FieldValues {
	t.Helper()
	fields, err := d.Fields()
	require.NoError(t, err)
	out := []models.FieldValues{}
	for _, f := range fields {
		v, err := f.Values()
		require.NoError(t, err)
		out = append(out, v)
	}
	return out
}

func assertStatus(t *testing.T, err error, status int) {
	t.Helper()
	var coded interface{ StatusCode() int }
	require.True(t, errors.As(err, &coded), "error with status expected, got %v", err)
	assert.Equal(t, status, coded.StatusCode(), err.Error())
}

// assertFieldErr — ошибка 400 у поля name.
func assertFieldErr(t *testing.T, err error, name string) {
	t.Helper()
	var errs models.FieldErrors
	require.True(t, errors.As(err, &errs), "field error expected, got %v", err)
	assert.Equal(t, name, errs[0].Name, err.Error())
}

// snapshot — все файлы папки: путь → содержимое.
func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	require.NoError(t, filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		out[path] = read(t, path)
		return nil
	}))
	return out
}

// Типы и источники полей: код Go и TS целиком, после перечитывания значения те же.
func TestFieldTypesAndSources(t *testing.T) {
	dir, svc := newService(t, "maker")
	file := newFile(t, svc, models.SectionRequest, "user")
	address := newDto(t, file, "address")
	user := newDto(t, file, "user_create")
	want := []models.FieldValues{
		{Section: models.SectionRequest, Name: "id", Type: scalar("uuid"), Sources: []string{"path"}},
		{Section: models.SectionRequest, Name: "trace_id", Type: scalar("string"), Sources: []string{"header", "body"}, Header: "Trace-Id"},
		{Section: models.SectionRequest, Name: "lang", Type: scalar("string"), Sources: []string{"header"}, Header: "Accept-Language"},
		{Section: models.SectionRequest, Name: "page", Type: typeconv.FieldType{Name: "int", Optional: true}, Sources: []string{"query"}},
		{Section: models.SectionRequest, Name: "addresses", Type: array(object(address)), Sources: []string{"body"}},
		{Section: models.SectionRequest, Name: "at", Type: scalar("datetime")},
	}
	for _, v := range want {
		if v.Name == "trace_id" {
			v.Header = "" // берётся из имени поля (№39)
		}
		newField(t, user, v)
	}
	assert.Equal(t, want, fieldsOf(t, user))
	require.NoError(t, svc.Flush())

	assert.Contains(t, read(t, filepath.Join(dir, "shop/backend/api/request/user.go")), lines(
		"type UserCreate struct {",
		"\tId        uuid.UUID `path:\"id\" json:\"-\"`",
		"\tTraceId   string    `header:\"Trace-Id\" json:\"trace_id\"`",
		"\tLang      string    `header:\"Accept-Language\" json:\"-\"`",
		"\tPage      *int      `query:\"page\" json:\"-\"`",
		"\tAddresses []Address `json:\"addresses\"`",
		"\tAt        time.Time `json:\"-\"`",
		"}"))
	assert.Contains(t, read(t, filepath.Join(dir, "shop/frontend/src/api/request/user.ts")), lines(
		"export type UserCreate = {",
		"  id: types.Uuid", "  trace_id: string", "  lang: string", "  page?: number", "  addresses: request.Address[]", "  at: types.Time",
		"}", "",
		"export const UserCreate: Sources<UserCreate> = {",
		"  id: 'path',", "  trace_id: 'header:Trace-Id',", "  lang: 'header:Accept-Language',", "  page: 'query',", "  addresses: 'body',", "  at: 'none',",
		"}"))

	svc = readShop(t, "maker", dir)
	want[4].Type.Dto = dtoNamed(t, svc, models.SectionRequest, "address").Id()
	user = dtoNamed(t, svc, models.SectionRequest, "user_create")
	assert.Equal(t, want, fieldsOf(t, user))

	// правка прочитанного поля меняет и Go, и TS
	fields, err := user.Fields()
	require.NoError(t, err)
	require.NoError(t, fields[0].Update(models.FieldValues{Name: "user_id", Type: scalar("int"), Sources: []string{"query"}}))
	require.NoError(t, fields[5].Delete())
	require.NoError(t, svc.Flush())
	assert.Contains(t, read(t, filepath.Join(dir, "shop/backend/api/request/user.go")), "\tUserId    int       `query:\"user_id\" json:\"-\"`\n")
	ts := read(t, filepath.Join(dir, "shop/frontend/src/api/request/user.ts"))
	assert.Contains(t, ts, "  user_id: number\n")
	assert.Contains(t, ts, "  user_id: 'query',\n")
	assert.NotContains(t, ts, "  at: ")
	assert.Len(t, fieldsOf(t, user), 5)
}

// Ошибки поля: имя занято, тип и Dto, рекурсия. Ни одна не меняет поля Dto.
func TestFieldErrors(t *testing.T) {
	_, svc := newService(t, "go")
	file := newFile(t, svc, models.SectionResponse, "user")
	foreign := newDto(t, newFile(t, svc, models.SectionRequest, "user"), "filter")
	user, address := newDto(t, file, "user"), newDto(t, file, "address")
	title := newField(t, user, models.FieldValues{Name: "title", Type: scalar("string")})
	newField(t, user, models.FieldValues{Name: "address", Type: object(address)})
	owner := newField(t, address, models.FieldValues{Name: "owner", Type: array(object(user))})

	for name, v := range map[string]models.FieldValues{
		"name":    {Name: "title", Type: scalar("int")},
		"type":    {Name: "x", Type: scalar("int64")},
		"dto_id":  {Name: "x", Type: typeconv.FieldType{Name: typeconv.Object}},
		"sources": {Name: "x", Type: scalar("int"), Sources: []string{"query"}},
	} {
		_, err := models.NewField(user, uuid.New(), v)
		assertFieldErr(t, err, name)
	}
	_, err := models.NewField(user, uuid.New(), models.FieldValues{Name: "x", Type: object(foreign)})
	assertFieldErr(t, err, "dto_id")
	_, err = models.NewField(user, uuid.New(), models.FieldValues{Name: "x", Type: object(user)})
	assertFieldErr(t, err, "dto_id")
	require.Len(t, fieldsOf(t, user), 2)

	// круг через два Dto: без array — ошибка, само поле в прежнем виде её не мешает исправить
	assertFieldErr(t, owner.Update(models.FieldValues{Name: "owner", Type: object(user)}), "dto_id")
	assert.Equal(t, array(object(user)), fieldsOf(t, address)[0].Type)
	require.NoError(t, owner.Update(models.FieldValues{Name: "owner", Type: typeconv.FieldType{Name: typeconv.Object, Dto: user.Id(), Optional: true}}))

	assertFieldErr(t, title.Update(models.FieldValues{Name: "address", Type: scalar("string")}), "name")
	require.NoError(t, title.Update(models.FieldValues{Name: "title", Type: scalar("int")}), "своё имя не занято")
}

func TestFieldUnlink(t *testing.T) {
	dir, svc := newService(t, "go")
	file := newFile(t, svc, models.SectionRequest, "user")
	address := newDto(t, file, "address")
	f := newField(t, newDto(t, file, "user"), models.FieldValues{Name: "homes", Type: array(object(address)), Sources: []string{"body"}})

	require.NoError(t, address.Delete())
	got, err := f.Unlink()
	require.NoError(t, err)
	assert.Equal(t, models.FieldValues{Section: models.SectionRequest, Name: "homes", Type: typeconv.FieldType{Array: true}, Sources: []string{"body"}}, got)
	require.NoError(t, svc.Flush())
	assert.Equal(t, lines("package request", "", "type User struct {", "\tHomes []string `json:\"homes\"`", "}"),
		read(t, filepath.Join(dir, "shop/api/request/user.go")))
}

func TestFieldUnknownTypeOnRead(t *testing.T) {
	dir, svc := newService(t, "go")
	newField(t, newDto(t, newFile(t, svc, models.SectionResponse, "item"), "item_list"), models.FieldValues{Name: "items", Type: array(scalar("string"))})
	require.NoError(t, svc.Flush())
	path := filepath.Join(dir, "shop/api/response/item.go")
	require.NoError(t, os.WriteFile(path, []byte("package response\n\ntype ItemList struct {\n\tItems []Controller `json:\"items\"`\n}\n"), 0o644))

	fields, err := dtoNamed(t, readShop(t, "go", dir), models.SectionResponse, "item_list").Fields()
	require.NoError(t, err)
	require.Len(t, fields, 1)
	_, err = fields[0].Type()
	assert.EqualError(t, err, "field 'items': unknown type 'Controller'")
}

// Сервис без api/controller/di.go: API нет, создание — ошибка, диск и дерево прежние (№47).
func TestServiceWithoutApi(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "shop/repository"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "shop/controller/item"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "shop/go.mod"), []byte("module shop\n\ngo 1.26\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "shop/controller/di.go"), []byte("package controller\n"), 0o644))
	// обрывки api без di.go — не раздел API
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "shop/api/request"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "shop/api/controller/user"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "shop/api/request/user.go"), []byte("package request\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "shop/api/controller/user/di.go"), []byte("package user\n"), 0o644))
	before := snapshot(t, dir)

	root := newRoot(t, "go", dir)
	services, err := root.Services()
	require.NoError(t, err)
	svc := services[0]
	assert.False(t, svc.HasApi())
	assert.True(t, root.ServiceCaps().Api, "новый сервис набора получит API")

	_, err = models.NewController(svc, uuid.New(), "item", "")
	assertStatus(t, err, http.StatusBadRequest)
	assert.EqualError(t, err, "service 'shop' has no API section: file 'api/controller/di.go' is missing")
	for _, section := range []models.Section{models.SectionRequest, models.SectionResponse} {
		_, err = models.NewDtoFile(svc, section, uuid.New(), "item")
		assertStatus(t, err, http.StatusBadRequest)
		files, err := svc.DtoFiles(section)
		require.NoError(t, err)
		assert.Empty(t, files)
	}
	ctls, err := svc.Controllers()
	require.NoError(t, err)
	assert.Empty(t, ctls)

	require.NoError(t, svc.Flush())
	assert.Equal(t, before, snapshot(t, dir))
}
