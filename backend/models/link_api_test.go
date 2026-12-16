package models

import (
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// apiOf — снимок API из строк; id узлов — gid от их адреса.
type apiOf struct{ ApiGraph }

func (b *apiOf) controller(name string) *apiOf {
	b.Controllers = append(b.Controllers, ApiController{Id: gid(name), Name: name})
	return b
}

// endpoint — "user.create"; dtos — адреса вида "request/user_create".
func (b *apiOf) endpoint(path string, dtos ...string) *ApiEndpoint {
	controller, name, _ := strings.Cut(path, ".")
	b.Endpoints = append(b.Endpoints, ApiEndpoint{Id: gid(path), Controller: gid(controller), Name: name, Dtos: gids(dtos)})
	return &b.Endpoints[len(b.Endpoints)-1]
}

// file — "request/user" с Dto dtos; id Dto — "request/<имя>".
func (b *apiOf) file(path string, dtos ...string) *apiOf {
	section, name, _ := strings.Cut(path, "/")
	b.Files = append(b.Files, ApiFile{Id: gid("file:" + path), Section: Section(section), Name: name})
	for _, d := range dtos {
		b.Dtos = append(b.Dtos, ApiDto{Id: gid(section + "/" + d), File: gid("file:" + path), Name: d})
	}
	return b
}

// field — "request/user_create.address" с типом object.
func (b *apiOf) field(path string, dtos ...string) *apiOf {
	dto, name, _ := strings.Cut(path, ".")
	b.Fields = append(b.Fields, ApiField{Id: gid(path), Dto: gid(dto), Name: name, Dtos: gids(dtos)})
	return b
}

func (b *apiOf) dto(path string) *ApiDto {
	for i := range b.Dtos {
		if b.Dtos[i].Id == gid(path) {
			return &b.Dtos[i]
		}
	}
	panic(path)
}

func gids(names []string) []uuid.UUID {
	var out []uuid.UUID
	for _, n := range names {
		out = append(out, gid(n))
	}
	return out
}

// shopApi — контроллеры user и item со своими файлами; файл common ничей.
func shopApi() *apiOf {
	b := &apiOf{}
	b.Service = "shop"
	b.controller("user").controller("item")
	b.file("request/user", "user_create", "filter").file("request/common", "address")
	b.file("response/user", "user_create", "user_view").file("response/item", "item_list")
	b.field("request/user_create.home", "request/address")
	b.endpoint("user.create", "request/user_create", "response/user_create")
	b.endpoint("user.list", "request/filter")
	b.endpoint("item.list", "response/item_list")
	return b
}

// notesOf — пункты предупреждения, которые относятся к правке при выборе choices.
func notesOf(list LinkList, notes []LinkNote, choices map[string]LinkAction) []string {
	chosen := withDefaults(list, choices)
	visible := list.visible(chosen)
	out := []string{}
	for _, n := range notes {
		for _, cause := range n.Causes {
			if cause == list.Root || fires(visible[cause], chosen[cause]) {
				out = append(out, string(n.Kind)+" "+n.Text)
				break
			}
		}
	}
	return out
}

// Файл, чей Dto нужен чужому endpoint, по умолчанию остаётся, и видно, кому он нужен (№26).
func TestDeleteControllerLinks(t *testing.T) {
	b := shopApi()
	b.endpoint("item.create", "request/filter").HandlerChanged = true
	b.endpoint("user.manual", "request/filter").HandlerChanged = true
	b.file("request/other", "search").field("request/search.filter", "request/filter")
	list := DeleteControllerLinks(b.ApiGraph, gid("user"))

	require.Equal(t, []string{"request / user: keep", "response / user: delete", "request / search / filter: unlink"}, rowsOf(list))
	assert.Equal(t, []string{"item / create", "request / search / filter"}, list.Links[0].UsedBy)
	assert.Empty(t, list.Links[1].UsedBy, "свой endpoint удаляется вместе с контроллером")
	assert.Equal(t, KindFile, list.Links[0].Kind)
	assert.Equal(t, []LinkAction{ActionDelete, ActionKeep}, list.Links[0].Actions)
	assert.Equal(t, []uuid.UUID{gid("file:request/user")}, list.Links[2].Causes, "поле — потому что удаляется файл")

	// файл остаётся — его Dto никто не теряет
	assert.Equal(t, []string{"request / user", "response / user"}, visibleOf(list, nil))
	assert.Empty(t, notesOf(list, list.Endpoints, nil))
	assert.Empty(t, notesOf(list, list.Manual, nil))

	del := map[string]LinkAction{"request / user": ActionDelete, "response / user": ActionKeep}
	assert.Len(t, visibleOf(list, del), 3)
	assert.Equal(t, []string{"endpoint item / create"}, notesOf(list, list.Endpoints, del))
	assert.Equal(t, []string{"endpoint item / create"}, notesOf(list, list.Manual, del))
	ops, ok := Resolve(list, choicesOf(list, del))
	require.True(t, ok)
	assert.Equal(t, []LinkOp{{OpDeleteFile, gid("file:request/user"), ""}, {OpUnlinkField, gid("request/search.filter"), ""}}, ops)
}

// Файлы черновика контроллера: пустой удаляется молча, с Dto — строка.
func TestDeleteDraftControllerLinks(t *testing.T) {
	b := shopApi()
	b.Controllers = append(b.Controllers, ApiController{Id: gid("draft"), Draft: true})
	b.file("request/", "orphan").file("response/")
	for i := range b.Files {
		if b.Files[i].Name == "" {
			b.Files[i].Owner, b.Files[i].Draft = gid("draft"), true
		}
	}
	b.Files = append(b.Files, ApiFile{Id: gid("чужой"), Section: SectionRequest, Draft: true})
	list := DeleteControllerLinks(b.ApiGraph, gid("draft"))
	assert.Equal(t, []string{"request / : delete"}, rowsOf(list), "безымянный файл другого владельца не входит")
	assert.True(t, list.Links[0].Draft)
}

// Удаление Dto: строки — только поля, endpoint — в предупреждении (№20).
func TestDeleteDtoLinks(t *testing.T) {
	b := shopApi()
	b.field("request/filter.to", "request/address").field("request/address.parent", "request/address")
	find := b.endpoint("item.find", "request/address")
	find.HttpNameTaken, find.HandlerChanged = true, true
	b.dto("request/address").FactoryChanged = true // уходит вместе с Dto, хоть он и ссылается на себя
	list := DeleteDtoLinks(b.ApiGraph, gid("request/address"))

	assert.Equal(t, []string{"request / filter / to: unlink", "request / user_create / home: unlink"}, rowsOf(list), "своё поле не входит")
	assert.Equal(t, []LinkNote{{Service: "shop", Id: gid("item.find"), Kind: KindEndpoint, Text: "item / find", Causes: []uuid.UUID{gid("request/address")}}}, list.Endpoints)
	assert.Equal(t, list.Endpoints, list.Manual, "имя http занято (Р10)")

	ops, ok := Resolve(list, choicesOf(list, map[string]LinkAction{"request / filter / to": ActionDelete}))
	require.True(t, ok)
	assert.Equal(t, []LinkOp{{OpDeleteField, gid("request/filter.to"), ""}, {OpUnlinkField, gid("request/user_create.home"), ""}}, ops)

	assert.Empty(t, DeleteDtoLinks(b.ApiGraph, gid("response/item_list")).Links)
	assert.NotEmpty(t, DeleteDtoLinks(b.ApiGraph, gid("response/item_list")).Version(), "окно нужно и ради предупреждения")
	assert.Empty(t, DeleteDtoLinks(b.ApiGraph, gid("response/user_view")).Version(), "никем не используется")
}

func TestDeleteFileLinks(t *testing.T) {
	b := shopApi()
	b.file("response/common", "page").field("response/page.user", "response/user_view")
	b.field("response/user_view.created", "response/user_create")
	list := DeleteFileLinks(b.ApiGraph, gid("file:response/user"))

	assert.Equal(t, []string{"response / page / user: unlink"}, rowsOf(list), "поля самого файла не входят")
	assert.Equal(t, []string{"endpoint user / create"}, notesOf(list, list.Endpoints, nil))
	assert.Empty(t, list.Manual)
	assert.Empty(t, DeleteFileLinks(shopApi().ApiGraph, gid("file:response/nope")).Version())
}

// Методы удаляемого Dto остаются в чужом файле фабрик — предупреждение (№51).
func TestDeleteWithHandwrittenMethods(t *testing.T) {
	b := shopApi()
	b.dto("response/user_view").MethodFiles = []string{"user"}
	dto := []string{"dto response / user_view"}

	list := DeleteDtoLinks(b.ApiGraph, gid("response/user_view"))
	assert.Equal(t, dto, notesOf(list, list.Manual, nil))
	assert.Empty(t, DeleteFileLinks(b.ApiGraph, gid("file:response/user")).Manual, "методы удаляются вместе с файлом")

	b.dto("response/user_view").MethodFiles = []string{"user", "common"}
	list = DeleteFileLinks(b.ApiGraph, gid("file:response/user"))
	assert.Equal(t, dto, notesOf(list, list.Manual, nil))

	// рукописная фабрика уходит вместе с Dto
	b = shopApi()
	b.dto("response/user_view").FactoryChanged = true
	assert.Empty(t, DeleteDtoLinks(b.ApiGraph, gid("response/user_view")).Version())
}

// Переименование Dto с рукописным обработчиком: строк нет, окно — ради предупреждения (№45).
func TestRenameDtoLinks(t *testing.T) {
	b := shopApi()
	assert.Empty(t, RenameDtoLinks(b.ApiGraph, gid("request/address"), "place").Version())

	b.endpoint("user.manual", "request/user_create").HandlerChanged = true
	b.endpoint("item.manual", "response/item_list").HandlerChanged = true
	b.dto("request/user_create").MethodFiles = []string{"user"}
	b.dto("request/address").MethodFiles = []string{"common"}
	b.file("request/far", "far").field("request/far.create", "request/user_create")
	b.endpoint("user.far", "request/far").HandlerChanged = true
	b.dto("request/filter").FactoryChanged = true
	list := RenameDtoLinks(b.ApiGraph, gid("request/address"), "place")
	assert.Empty(t, list.Links)
	assert.Empty(t, list.Endpoints)
	assert.Equal(t, []string{"dto request / address", "dto request / user_create", "endpoint user / manual", "endpoint user / far"},
		notesOf(list, list.Manual, nil), "и те, кто содержит Dto через поля")
	assert.NotEmpty(t, list.Version())
	ops, ok := Resolve(list, nil)
	assert.True(t, ok)
	assert.Empty(t, ops)

	assert.Empty(t, RenameDtoLinks(b.ApiGraph, gid("request/address"), "Address").Version(), "имя прежнее")
}

func TestRenameControllerLinks(t *testing.T) {
	b := shopApi()
	b.endpoint("user.manual", "response/user_create").HandlerChanged = true
	b.file("response/account")
	list := RenameControllerLinks(b.ApiGraph, gid("user"), "account")

	assert.Equal(t, []string{"request / user → account", "response / user → account", "request / user_create → account_create", "response / user_create → account_create"}, renamesOf(list))
	// имя занято: файл остаётся, одноимённые файлы свяжутся сами (№46)
	assert.Equal(t, []LinkAction{ActionKeep}, list.Links[1].Actions)
	assert.Equal(t, ActionKeep, list.Links[1].Default)
	assert.Equal(t, []LinkAction{ActionRename, ActionKeep}, list.Links[0].Actions)
	assert.Equal(t, []string{"endpoint user / manual"}, notesOf(list, list.Manual, nil))
	assert.Empty(t, notesOf(list, list.Manual, map[string]LinkAction{"response / user_create": ActionKeep}))

	ops, ok := Resolve(list, choicesOf(list, map[string]LinkAction{"request / user_create": ActionKeep}))
	require.True(t, ok)
	assert.Equal(t, []LinkOp{{OpRenameFile, gid("file:request/user"), "account"}, {OpRenameDto, gid("response/user_create"), "account_create"}}, ops)

	assert.Empty(t, RenameControllerLinks(b.ApiGraph, gid("user"), "user").Version())
	b.Controllers[0].Name = ""
	assert.Empty(t, RenameControllerLinks(b.ApiGraph, gid("user"), "account").Version(), "у черновика имени не было")
}

// Файл черновика контроллера следует за именем сам.
func TestRenameDraftControllerLinks(t *testing.T) {
	b := shopApi()
	b.Files[0].Owner = gid("user")
	list := RenameControllerLinks(b.ApiGraph, gid("user"), "account")
	assert.Equal(t, []string{"response / user → account", "request / user_create → account_create", "response / user_create → account_create"}, renamesOf(list))
	assert.Equal(t, []string{"user → account", "request / user_create → account_create", "response / user_create → account_create"},
		renamesOf(RenameFileLinks(b.ApiGraph, gid("file:response/user"), "account")))
	assert.Empty(t, RenameFileLinks(b.ApiGraph, gid("file:request/user"), "account").Version())
}

// Имя выбирается с учётом занятых и уже выданных в том же разделе.
func TestRenameAutoDtosTaken(t *testing.T) {
	b := &apiOf{}
	b.controller("user").file("request/user", "user_create", "user_create2", "account_create3").file("response/user", "user_create")
	b.endpoint("user.create", "request/user_create", "request/user_create2", "response/user_create")
	b.endpoint("user.create2", "request/user_create2") // имя Dto подходит обоим endpoint
	b.file("request/account", "account_create")
	list := RenameControllerLinks(b.ApiGraph, gid("user"), "account")
	assert.Equal(t, []string{"request / user_create → account_create2", "request / user_create2 → account_create4", "response / user_create → account_create"}, renamesOf(list)[2:])
}

func TestRenameEndpointLinks(t *testing.T) {
	b := shopApi()
	b.endpoint("item.create", "response/user_create")
	list := RenameEndpointLinks(b.ApiGraph, gid("user.create"), "add")
	assert.Equal(t, []string{"request / user_create → user_add", "response / user_create → user_add"}, renamesOf(list))
	assert.Empty(t, RenameEndpointLinks(b.ApiGraph, gid("item.create"), "add").Version(), "имя Dto — от другого endpoint (№48)")
	assert.Empty(t, RenameEndpointLinks(b.ApiGraph, gid("user.list"), "all").Version(), "имя ручное")
	assert.Empty(t, RenameEndpointLinks(b.ApiGraph, gid("user.create"), "create").Version())
}

// Переименование файла: контроллер и файл второго раздела; Dto видны, когда переименуется контроллер (№27).
func TestRenameFileLinks(t *testing.T) {
	b := shopApi()
	list := RenameFileLinks(b.ApiGraph, gid("file:request/user"), "Account")
	assert.Equal(t, []string{"user → account", "response / user → account", "request / user_create → account_create", "response / user_create → account_create"}, renamesOf(list))
	assert.Equal(t, KindController, list.Links[0].Kind)
	assert.Equal(t, []string{"user", "response / user"}, visibleOf(list, map[string]LinkAction{"user": ActionKeep}))
	ops, ok := Resolve(list, choicesOf(list, map[string]LinkAction{"response / user": ActionKeep}))
	require.True(t, ok)
	assert.Equal(t, LinkOp{OpRenameController, gid("user"), "account"}, ops[0])
	assert.Len(t, ops, 3)

	for _, name := range []string{"item", "request"} {
		list = RenameFileLinks(b.ApiGraph, gid("file:request/user"), name)
		assert.Equal(t, []LinkAction{ActionKeep}, list.Links[0].Actions, "имя контроллера занято или запрещено: %s", name)
	}
	assert.Empty(t, RenameFileLinks(b.ApiGraph, gid("file:request/common"), "shared").Version())
	assert.Empty(t, RenameFileLinks(b.ApiGraph, gid("file:request/user"), "User").Version())
}

func TestApiListVersion(t *testing.T) {
	version := func(change func(*apiOf)) string {
		b := shopApi()
		b.endpoint("item.find", "request/filter")
		change(b)
		return DeleteControllerLinks(b.ApiGraph, gid("user")).Version()
	}
	same := version(func(*apiOf) {})
	assert.Equal(t, same, version(func(*apiOf) {}))
	assert.NotEqual(t, same, version(func(b *apiOf) { b.endpoint("item.more", "request/filter") }), "кем используется")
	assert.NotEqual(t, same, version(func(b *apiOf) { b.Endpoints[3].HandlerChanged = true }), "рукописный код")
}
