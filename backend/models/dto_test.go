package models_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vologzhan/maker-gui/models"
)

func fileNames(t *testing.T, svc *models.Service, section models.Section) []string {
	t.Helper()
	files, err := svc.DtoFiles(section)
	require.NoError(t, err)
	out := []string{}
	for _, f := range files {
		out = append(out, f.Name())
	}
	return out
}

func dtoNames(t *testing.T, file *models.DtoFile) []string {
	t.Helper()
	dtos, err := file.Dtos()
	require.NoError(t, err)
	out := []string{}
	for _, d := range dtos {
		out = append(out, d.Name())
	}
	return out
}

// Перенос Dto с рукописной фабрикой: она переезжает без изменений, поле третьего Dto
// по-прежнему ссылается на него (№30).
func TestDtoMove(t *testing.T) {
	for _, l := range layouts {
		t.Run(l.template, func(t *testing.T) {
			dir, svc := newService(t, l.template)
			user := newFile(t, svc, models.SectionResponse, "user")
			newFile(t, svc, models.SectionResponse, "common")
			address := newDto(t, user, "address")
			newField(t, address, models.FieldValues{Name: "city", Type: scalar("string")})
			newField(t, newDto(t, user, "user_view"), models.FieldValues{Name: "home", Type: object(address)})
			require.NoError(t, svc.Flush())

			api := filepath.Join(dir, l.goRoot, "api/response")
			stub := "func NewAddress() *Address {\n\treturn &Address{}\n}"
			manual := "func NewAddress(city string) *Address {\n\t// вручную\n\treturn &Address{City: city}\n}"
			factory := read(t, filepath.Join(api, "user_factory.go"))
			require.Contains(t, factory, stub)
			require.NoError(t, os.WriteFile(filepath.Join(api, "user_factory.go"), []byte(strings.Replace(factory, stub, manual, 1)), 0o644))

			svc = readShop(t, l.template, dir)
			files, err := svc.DtoFiles(models.SectionResponse)
			require.NoError(t, err)
			byName := map[string]*models.DtoFile{}
			for _, f := range files {
				byName[f.Name()] = f
			}
			address = dtoNamed(t, svc, models.SectionResponse, "address")
			id := address.Id()
			assert.True(t, address.FactoryChanged())
			assert.False(t, dtoNamed(t, svc, models.SectionResponse, "user_view").FactoryChanged())
			require.NoError(t, address.Move(byName["common"]))

			assert.Equal(t, []string{"user_view"}, dtoNames(t, byName["user"]))
			assert.Equal(t, []string{"address"}, dtoNames(t, byName["common"]))
			assert.Same(t, byName["common"], address.File())
			require.NoError(t, svc.Flush())
			assertFiles(t, api, map[string]string{
				"common.go":         lines("package response", "", "type Address struct {", "\tCity string `json:\"city\"`", "}"),
				"common_factory.go": lines("package response", "", manual),
				"user.go":           lines("package response", "", "type UserView struct {", "\tHome Address `json:\"home\"`", "}"),
				"user_factory.go":   lines("package response", "", "func NewUserView() *UserView {", "\treturn &UserView{}", "}"),
			})
			assert.Equal(t, id, fieldsOf(t, dtoNamed(t, svc, models.SectionResponse, "user_view"))[0].Type.Dto)

			svc = readShop(t, l.template, dir)
			assert.Equal(t, dtoNamed(t, svc, models.SectionResponse, "address").Id(),
				fieldsOf(t, dtoNamed(t, svc, models.SectionResponse, "user_view"))[0].Type.Dto)

			// файл другого раздела — ошибка, Dto остаётся на месте
			address = dtoNamed(t, svc, models.SectionResponse, "address")
			assertFieldErr(t, address.Move(newFile(t, svc, models.SectionRequest, "common")), "file_id")
			other, err := models.NewService(svc.Root(), uuid.New(), "other")
			require.NoError(t, err)
			assertFieldErr(t, address.Move(newFile(t, other, models.SectionResponse, "common")), "file_id")
			assert.Equal(t, []string{"address"}, dtoNames(t, address.File()))
			require.NoError(t, address.Move(address.File()))
			assert.Equal(t, []string{"address"}, dtoNames(t, address.File()))
		})
	}
}

// Переименование меняет фабрику-заготовку и ссылки своего раздела; рукописное тело остаётся (№45).
func TestDtoRename(t *testing.T) {
	dir, svc := newService(t, "maker")
	for _, section := range []models.Section{models.SectionRequest, models.SectionResponse} {
		user, common := newFile(t, svc, section, "user"), newFile(t, svc, section, "common")
		address := newDto(t, common, "address")
		newDto(t, common, "manual")
		newField(t, newDto(t, user, "user_view"), models.FieldValues{Name: "homes", Type: array(object(address))})
	}
	require.NoError(t, svc.Flush())
	api := filepath.Join(dir, "shop/backend/api")
	factory := filepath.Join(api, "response/common_factory.go")
	require.NoError(t, os.WriteFile(factory, []byte(strings.Replace(read(t, factory), "\treturn &Manual{}", "\tm := Manual{}\n\treturn &m", 1)), 0o644))
	requests := read(t, filepath.Join(api, "request/user.go"))

	svc = readShop(t, "maker", dir)
	address := dtoNamed(t, svc, models.SectionResponse, "address")
	require.NoError(t, address.Rename("HomeAddress"))
	require.NoError(t, dtoNamed(t, svc, models.SectionResponse, "manual").Rename("guide"))
	assert.Equal(t, "home_address", address.Name())
	assert.False(t, address.FactoryChanged())
	assert.Equal(t, array(object(address)), fieldsOf(t, dtoNamed(t, svc, models.SectionResponse, "user_view"))[0].Type)
	require.NoError(t, svc.Flush())

	assertFiles(t, filepath.Join(dir, "shop"), map[string]string{
		"backend/api/response/user.go": lines("package response", "", "type UserView struct {", "\tHomes []HomeAddress `json:\"homes\"`", "}"),
		"backend/api/response/common_factory.go": lines("package response", "",
			"func NewHomeAddress() *HomeAddress {", "\treturn &HomeAddress{}", "}", "",
			"func NewGuide() *Guide {", "\tm := Manual{}", "\treturn &m", "}"),
		"backend/api/request/user.go": requests,
	})
	assert.Contains(t, read(t, filepath.Join(dir, "shop/frontend/src/api/response/user.ts")), "  homes: response.HomeAddress[]\n")
	assert.Contains(t, read(t, filepath.Join(dir, "shop/frontend/src/api/request/user.ts")), "  homes: request.Address[]\n")

	svc = readShop(t, "maker", dir)
	assert.Equal(t, array(object(dtoNamed(t, svc, models.SectionResponse, "home_address"))),
		fieldsOf(t, dtoNamed(t, svc, models.SectionResponse, "user_view"))[0].Type)
}

// Имя Dto уникально в разделе и не равно имени фабрики другого Dto (№37, Р7).
func TestDtoNames(t *testing.T) {
	_, svc := newService(t, "go")
	file := newFile(t, svc, models.SectionRequest, "user")
	other := newFile(t, svc, models.SectionRequest, "other")
	user := newDto(t, file, "UserProfile")
	assert.Equal(t, "user_profile", user.Name())
	newDto(t, other, "new_tag")

	for _, name := range []string{"user_profile", "userProfile", "new_user_profile", "tag", "", "1x"} {
		_, err := models.NewDto(other, uuid.New(), name)
		assertFieldErr(t, err, "name")
	}
	assertFieldErr(t, user.Rename("new_tag"), "name")
	assert.Equal(t, "user_profile", user.Name())
	require.NoError(t, user.Rename("userProfile"), "своё имя не занято")
	require.NoError(t, user.Rename("new_user_profile"), "своя прежняя фабрика переименуется вместе с Dto")
	newDto(t, newFile(t, svc, models.SectionResponse, "user"), "new_user_profile")

	// sources — импорт TS-файлов раздела Request (№50)
	_, err := models.NewDto(file, uuid.New(), "Sources")
	assertFieldErr(t, err, "name")
	assertFieldErr(t, user.Rename("sources"), "name")
	responses, err := svc.DtoFiles(models.SectionResponse)
	require.NoError(t, err)
	newDto(t, responses[0], "sources")

	// имена скаляров и типов времени свободны: тип Go у них свой
	uuidDto := newDto(t, file, "uuid")
	f := newField(t, user, models.FieldValues{Name: "ref", Type: object(uuidDto)})
	typ, err := f.Type()
	require.NoError(t, err)
	assert.Equal(t, object(uuidDto), typ)
}

// Имя с номером читается с диска таким же, как создано; чужое написание типа не переписывается.
func TestDtoNamesSurviveReread(t *testing.T) {
	dir, svc := newService(t, "go")
	file := newFile(t, svc, models.SectionResponse, "user_2")
	newDto(t, file, "user_create_2")
	created := []string{file.Name(), dtoNames(t, file)[0]}
	require.NoError(t, svc.Flush())
	path := filepath.Join(dir, "shop/api/response/extra.go")
	require.NoError(t, os.WriteFile(path, []byte("package response\n\ntype UserDTO struct {\n\tId int `json:\"id\"`\n}\n"), 0o644))

	svc = readShop(t, "go", dir)
	read2 := dtoNamed(t, svc, models.SectionResponse, "user_create2")
	assert.Equal(t, created, []string{read2.File().Name(), read2.Name()})

	foreign := dtoNamed(t, svc, models.SectionResponse, "user_dto")
	assert.False(t, foreign.FactoryChanged(), "фабрики нет — править нечего")
	newField(t, read2, models.FieldValues{Name: "user", Type: object(foreign)})
	require.NoError(t, svc.Flush())
	assert.Contains(t, read(t, filepath.Join(dir, "shop/api/response/user2.go")), "\tUser UserDTO `json:\"user\"`\n")
}

func TestDtoFile(t *testing.T) {
	for _, l := range layouts {
		t.Run(l.template, func(t *testing.T) {
			dir, svc := newService(t, l.template)
			user := newFile(t, svc, models.SectionRequest, "userProfile")
			assert.Equal(t, "user_profile", user.Name())
			newFile(t, svc, models.SectionRequest, "item")
			newFile(t, svc, models.SectionResponse, "item")
			newDto(t, user, "user_create")

			for _, name := range []string{"user_profile", "UserProfile", "index", "", "1x"} {
				_, err := models.NewDtoFile(svc, models.SectionRequest, uuid.New(), name)
				assertFieldErr(t, err, "name")
			}
			assertFieldErr(t, user.Rename("item"), "name")
			require.NoError(t, user.Rename("UserProfile"))
			require.NoError(t, svc.Flush())

			// рукописные файлы рядом — не файлы Dto (Р7)
			api := filepath.Join(dir, l.goRoot, "api/request")
			for _, name := range []string{"user_test.go", "index.go", "Extra.go"} {
				require.NoError(t, os.WriteFile(filepath.Join(api, name), []byte("package request\n"), 0o644))
			}
			svc = readShop(t, l.template, dir)
			assert.True(t, svc.HasApi())
			assert.ElementsMatch(t, []string{"item", "user_profile"}, fileNames(t, svc, models.SectionRequest))

			user = dtoNamed(t, svc, models.SectionRequest, "user_create").File()
			require.NoError(t, user.Rename("account"))
			require.NoError(t, svc.Flush())
			assert.Contains(t, read(t, filepath.Join(api, "account.go")), "type UserCreate struct")
			assert.Contains(t, read(t, filepath.Join(api, "account_factory.go")), "func NewUserCreate()")
			assert.NoFileExists(t, filepath.Join(api, "userProfile.go"))
			assert.NoFileExists(t, filepath.Join(api, "userProfile_factory.go"))

			require.NoError(t, user.Delete())
			assert.Equal(t, []string{"item"}, fileNames(t, svc, models.SectionRequest))
			require.NoError(t, svc.Flush())
			assert.NoFileExists(t, filepath.Join(api, "account.go"))
			assert.NoFileExists(t, filepath.Join(api, "account_factory.go"))
			if l.template == "maker" {
				ts := filepath.Join(dir, "shop/frontend/src/api/request")
				assert.Equal(t, lines("export * from './item'"), read(t, filepath.Join(ts, "index.ts")))
				assert.NoFileExists(t, filepath.Join(ts, "account.ts"))
			}
		})
	}
}

func TestDtoDelete(t *testing.T) {
	dir, svc := newService(t, "go")
	file := newFile(t, svc, models.SectionRequest, "item")
	node := newDto(t, file, "node")
	newField(t, node, models.FieldValues{Name: "children", Type: array(object(node)), Sources: []string{"body"}})
	require.NoError(t, svc.Flush())

	require.NoError(t, node.Delete())
	assert.Empty(t, dtoNames(t, file))
	require.NoError(t, svc.Flush())
	assertFiles(t, filepath.Join(dir, "shop/api/request"), map[string]string{
		"item.go": lines("package request"), "item_factory.go": lines("package request"),
	})
	newDto(t, file, "node")
}

// Модуль нового сервиса — по №9; при переименовании меняется, только если оканчивается именем сервиса (Р3).
func TestServiceModule(t *testing.T) {
	for _, l := range layouts {
		t.Run(l.template, func(t *testing.T) {
			dir, svc := newService(t, l.template)
			assert.True(t, svc.HasApi())
			_, err := models.NewController(svc, uuid.New(), "item", "")
			require.NoError(t, err)
			require.NoError(t, svc.Flush())
			mod, di := filepath.Join(l.goRoot, "go.mod"), filepath.Join(l.goRoot, "api/controller/di.go")
			assert.True(t, strings.HasPrefix(read(t, filepath.Join(dir, mod)), "module github.com/vologzhan/shop\n"))
			assert.Contains(t, read(t, filepath.Join(dir, di)), `"github.com/vologzhan/shop/api/controller/item"`)

			svc = readShop(t, l.template, dir)
			assert.True(t, svc.HasApi())
			require.NoError(t, svc.Rename("big-store"))
			require.NoError(t, svc.Flush())
			assert.True(t, svc.HasApi())
			for path, text := range snapshot(t, dir) {
				assert.NotContains(t, text, "vologzhan/shop", path)
			}
			newDi := filepath.Join(dir, strings.Replace(di, "shop", "big-store", 1))
			assert.Contains(t, read(t, newDi), `"github.com/vologzhan/big-store/api/controller/item"`)
		})
	}
}

func TestServiceRenameKeepsForeignModule(t *testing.T) {
	for module, want := range map[string]string{
		"example.com/team/shop": "example.com/team/store",
		"shop":                  "store",
		"example.com/backend":   "example.com/backend",
		"example.com/myshop":    "example.com/myshop",
	} {
		dir, svc := newService(t, "go")
		require.NoError(t, svc.Flush())
		mod := filepath.Join(dir, "shop/go.mod")
		require.NoError(t, os.WriteFile(mod, []byte(strings.Replace(read(t, mod), "github.com/vologzhan/shop", module, 1)), 0o644))

		svc = readShop(t, "go", dir)
		require.NoError(t, svc.Rename("store"))
		require.NoError(t, svc.Flush())
		assert.True(t, strings.HasPrefix(read(t, filepath.Join(dir, "store/go.mod")), "module "+want+"\n"), module)
	}
}

// Методы Dto в файлах фабрик — рукописные; после переноса Dto они остаются в прежнем файле (№51).
func TestFactoryMethods(t *testing.T) {
	for _, l := range layouts {
		dir, svc := newService(t, l.template)
		user := newFile(t, svc, models.SectionRequest, "user_profile")
		common := newFile(t, svc, models.SectionRequest, "common")
		newDto(t, user, "plain")
		create := newDto(t, user, "create")
		newDto(t, common, "filter")
		require.NoError(t, svc.Flush())
		path := filepath.Join(dir, l.goRoot, "api/request/userProfile_factory.go")
		require.NoError(t, os.WriteFile(path, []byte(read(t, path)+
			"\nfunc (r *Create) Validate() error { return nil }\n\nfunc (Filter) Ok() bool { return true }\n\nfunc help(p Plain) {}\n"), 0o644))

		svc = readShop(t, l.template, dir)
		got, err := svc.FactoryMethods(models.SectionRequest)
		require.NoError(t, err)
		create = dtoNamed(t, svc, models.SectionRequest, "create")
		filter := dtoNamed(t, svc, models.SectionRequest, "filter")
		assert.Equal(t, map[uuid.UUID][]string{create.Id(): {"user_profile"}, filter.Id(): {"user_profile"}}, got)
		got, err = svc.FactoryMethods(models.SectionResponse)
		require.NoError(t, err)
		assert.Empty(t, got)
	}
}
