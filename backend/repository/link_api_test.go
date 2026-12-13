package repository

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vologzhan/maker-gui/models"
	"github.com/vologzhan/maker-gui/util/typeconv"
)

func mustPutEndpoint(t *testing.T, rep *Repositories, ctl uuid.UUID, v models.EndpointValues) uuid.UUID {
	t.Helper()
	id := uuid.New()
	_, err := rep.PutEndpoint(ctl, id, v, PutStrict)
	require.NoError(t, err)
	return id
}

// linkTexts — строки списка: «текст → новое имя [действие по умолчанию]».
func linkTexts(list *models.LinkList) []string {
	out := []string{}
	for _, l := range list.Links {
		text := l.Text
		if l.NewName != "" {
			text += " → " + l.NewName
		}
		out = append(out, text+" ["+string(l.Default)+"]")
	}
	return out
}

func noteTexts(notes []models.LinkNote) []string {
	out := []string{}
	for _, n := range notes {
		out = append(out, n.Text)
	}
	return out
}

// accept — ответ окна: действия по умолчанию, кроме changed (по id строки).
func accept(list *models.LinkList, changed map[uuid.UUID]models.LinkAction) LinkRequest {
	req := LinkRequest{Version: list.Version()}
	for _, l := range list.Links {
		action := l.Default
		if a, ok := changed[l.Id]; ok {
			action = a
		}
		req.Choices = append(req.Choices, models.LinkChoice{Id: l.Id, Action: action})
	}
	return req
}

// snapshot — содержимое всех файлов папки.
func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	require.NoError(t, filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			out[path] = readText(t, path)
		}
		return err
	}))
	return out
}

func handlerPath(dir, name string) string {
	return filepath.Join(dir, apiDir, "controller", name+".go")
}
func requestPath(dir, name string) string { return filepath.Join(dir, apiDir, "request", name+".go") }

// replaceIn правит файл руками и перечитывает исходники.
func replaceIn(t *testing.T, rep *Repositories, path, from, to string) {
	t.Helper()
	text := readText(t, path)
	require.Contains(t, text, from)
	require.NoError(t, os.WriteFile(path, []byte(strings.ReplaceAll(text, from, to)), 0o644))
	require.NoError(t, rep.Reload())
	mustTree(t, rep)
}

// Dto нужен полю, записанному endpoint и endpoint-черновику: строка только у поля, endpoint — в
// предупреждении; после записи поле — string с пустым черновиком, выбор endpoint пуст (№20).
func TestDeleteUsedDto(t *testing.T) {
	dir, rep, _, ctl := makerShop(t)
	item := fileId(t, rep, models.SectionRequest, "item")
	tag, holder := mustPutDto(t, rep, item, "tag"), mustPutDto(t, rep, item, "holder")
	many := object(tag)
	many.Array = true
	field := mustPutField(t, rep, holder, "tags", many)
	ep := mustPutEndpoint(t, rep, ctl.Id(), models.EndpointValues{Name: "create", Method: "POST", Request: tag})
	draft := uuid.New()
	_, err := rep.PutEndpoint(ctl.Id(), draft, models.EndpointValues{Name: "update", Request: tag}, PutDraft)
	require.NoError(t, err)
	before := snapshot(t, dir)

	list, err := rep.DeleteDtoType(tag, LinkRequest{Preview: true})
	require.NoError(t, err)
	assert.Equal(t, []string{"request / holder / tags [unlink]"}, linkTexts(list))
	assert.Equal(t, []string{"item / create", "item / update"}, noteTexts(list.Endpoints))
	stale, err := rep.DeleteDtoType(tag, LinkRequest{Version: "old"})
	require.NoError(t, err)
	assert.Equal(t, list, stale)
	incomplete, err := rep.DeleteDtoType(tag, LinkRequest{Version: list.Version()})
	require.NoError(t, err)
	assert.NotNil(t, incomplete, "выбор не на все строки")
	assert.Equal(t, before, snapshot(t, dir), "без выбора ничего не записано")

	list, err = rep.DeleteDtoType(tag, accept(list, nil))
	require.NoError(t, err)
	assert.Nil(t, list)
	text := readText(t, requestPath(dir, "item"))
	assert.NotContains(t, text, "type Tag")
	assert.Regexp(t, `Tags +\[\]string`, text)
	assert.Contains(t, readText(t, handlerPath(dir, "item/create")), "http.Empty")

	node := fileNode(t, rep, models.SectionRequest, "item").Dtos[0].Fields[0]
	assert.Equal(t, field, node.Id)
	assert.Equal(t, []string{"type: required"}, errorTexts(node.Errors))
	assert.True(t, node.Values.Type.Array)
	eps := mustTree(t, rep).Services[0].Controllers[0].Endpoints
	assert.Equal(t, ep, eps[0].Id)
	assert.False(t, eps[0].Draft)
	assert.Empty(t, eps[0].Errors)
	assert.Equal(t, []string{"method: required"}, errorTexts(eps[1].Errors), "у черновика выбор снят без ошибки")
	assert.Equal(t, uuid.Nil, eps[1].Values.Request)
}

// Delete удаляет поле; черновик, уже выбравший другой тип, Unlink не трогает, а ссылающийся — очищает.
func TestDeleteDtoFieldChoices(t *testing.T) {
	dir, rep, _, _ := makerShop(t)
	item := fileId(t, rep, models.SectionRequest, "item")
	tag, holder := mustPutDto(t, rep, item, "tag"), mustPutDto(t, rep, item, "holder")
	gone := mustPutField(t, rep, holder, "gone", object(tag))
	changed := mustPutField(t, rep, holder, "changed", object(tag))
	scalar := typeconv.FieldType{Name: "int", Dto: tag}
	_, err := rep.PutField(uuid.Nil, changed, models.FieldValues{Type: scalar}, PutUpdate)
	require.NoError(t, err)
	// на диске скаляр, на Dto ссылается только черновик
	number := mustPutField(t, rep, holder, "number", scalarType("int"))
	for id, typ := range map[uuid.UUID]typeconv.FieldType{number: object(tag), gone: scalarType("int")} {
		_, err = rep.PutField(uuid.Nil, id, models.FieldValues{Type: typ}, PutUpdate)
		require.NoError(t, err)
	}
	fresh, other := uuid.New(), uuid.New()
	_, err = rep.PutField(holder, fresh, models.FieldValues{Type: object(tag)}, PutDraft)
	require.NoError(t, err)
	_, err = rep.PutField(holder, other, models.FieldValues{Type: scalar}, PutDraft)
	require.NoError(t, err)

	list, err := rep.DeleteDtoType(tag, LinkRequest{Preview: true})
	require.NoError(t, err)
	require.Len(t, list.Links, 4, "скаляр с прежним id — не ссылка")
	_, err = rep.DeleteDtoType(tag, accept(list, map[uuid.UUID]models.LinkAction{gone: models.ActionDelete}))
	require.NoError(t, err)
	text := readText(t, requestPath(dir, "item"))
	assert.NotContains(t, text, "Gone")
	assert.Regexp(t, `Changed +string`, text)
	assert.Regexp(t, `Number +int`, text)
	assert.Equal(t, "", rep.FieldDraft(number).Values.Type.Name)
	assert.Nil(t, rep.FieldDraft(gone))
	_, err = rep.Field(gone)
	assertHTTPStatus(t, err, 404)
	_, err = rep.Dto(tag)
	assertHTTPStatus(t, err, 404)
	assert.Equal(t, scalar, rep.FieldDraft(changed).Values.Type)
	assert.Equal(t, typeconv.FieldType{}, rep.FieldDraft(fresh).Values.Type)

	_, err = rep.DeleteDtoType(uuid.New(), LinkRequest{})
	assertHTTPStatus(t, err, 404)
}

// Черновик Dto удаляется вместе с полями, ссылки на него очищаются.
func TestDeleteDraftDto(t *testing.T) {
	dir, rep, svc, ctl := makerShop(t)
	empty := uuid.New()
	_, err := rep.PutDtoFile(svc.Id(), empty, models.DtoFileValues{Section: models.SectionRequest}, PutDraft)
	require.NoError(t, err)
	dto, field, ep := uuid.New(), uuid.New(), uuid.New()
	_, err = rep.PutDto(fileId(t, rep, models.SectionRequest, "item"), dto, models.DtoValues{}, PutDraft)
	require.NoError(t, err)
	_, err = rep.PutField(dto, field, models.FieldValues{Name: "x"}, PutDraft)
	require.NoError(t, err)
	_, err = rep.PutEndpoint(ctl.Id(), ep, models.EndpointValues{Name: "get", Method: "GET", Request: dto}, PutDraft)
	require.NoError(t, err)

	list, err := rep.DeleteDtoType(dto, LinkRequest{})
	require.NoError(t, err)
	require.NotNil(t, list)
	_, err = rep.DeleteDtoType(dto, accept(list, nil))
	require.NoError(t, err)
	assert.Nil(t, rep.DtoDraft(dto))
	assert.Nil(t, rep.FieldDraft(field))
	assert.NotNil(t, rep.DtoFileDraft(empty), "чужие черновики остаются")
	assert.Contains(t, readText(t, handlerPath(dir, "item/get")), "http.Empty", "endpoint больше ничего не ждёт")
}

// Файл удаляется с показанными в нём Dto; Dto, который уже переносят в другой файл, переезжает.
func TestDeleteFileWithDtos(t *testing.T) {
	dir, rep, svc, _ := makerShop(t)
	item, other := fileId(t, rep, models.SectionRequest, "item"), mustPutFile(t, rep, models.SectionRequest, "other")
	inside, leaving, coming := mustPutDto(t, rep, other, "inside"), mustPutDto(t, rep, other, "leaving"), mustPutDto(t, rep, item, "coming")
	holder := mustPutDto(t, rep, item, "holder")
	mustPutField(t, rep, holder, "one", object(inside))
	mustPutField(t, rep, inside, "two", object(coming))
	for dto, file := range map[uuid.UUID]uuid.UUID{leaving: item, coming: other} {
		_, err := rep.PutDto(file, dto, models.DtoValues{}, PutUpdate)
		require.NoError(t, err)
	}

	list, err := rep.DeleteFileWithDtos(other, LinkRequest{Preview: true})
	require.NoError(t, err)
	assert.Equal(t, []string{"request / holder / one [unlink]"}, linkTexts(list))
	_, err = rep.DeleteFileWithDtos(other, accept(list, nil))
	require.NoError(t, err)
	assert.NoFileExists(t, requestPath(dir, "other"))
	assert.NoFileExists(t, requestPath(dir, "other_factory"))
	text := readText(t, requestPath(dir, "item"))
	assert.Contains(t, text, "type Leaving struct")
	assert.NotContains(t, text, "type Coming struct")
	assert.Len(t, fileNode(t, rep, models.SectionRequest, "item").Dtos, 2)

	// другого файла на диске ещё нет — отказ до изменений
	target := uuid.New()
	_, err = rep.PutDtoFile(svc.Id(), target, models.DtoFileValues{Section: models.SectionRequest}, PutDraft)
	require.NoError(t, err)
	_, err = rep.PutDto(target, holder, models.DtoValues{Name: "holder"}, PutUpdate)
	require.NoError(t, err)
	before := snapshot(t, dir)
	list, err = rep.DeleteFileWithDtos(item, LinkRequest{Preview: true})
	require.NoError(t, err)
	_, err = rep.DeleteFileWithDtos(item, accept(list, nil))
	assertHTTPStatus(t, err, 400)
	assert.Equal(t, before, snapshot(t, dir))
	_, err = rep.DeleteFileWithDtos(uuid.New(), LinkRequest{})
	assertHTTPStatus(t, err, 404)
}

// Удаление контроллера: группа, нужная чужому endpoint, остаётся, вторая удаляется; между удалёнными
// группами и чужими полями — обычные строки полей.
func TestDeleteController(t *testing.T) {
	dir, rep, svc, ctl := makerShop(t)
	order := mustPutControllerNode(t, rep, svc.Id(), "order")
	req, resp := fileId(t, rep, models.SectionRequest, "item"), fileId(t, rep, models.SectionResponse, "item")
	shared, view := mustPutDto(t, rep, req, "shared"), mustPutDto(t, rep, resp, "view")
	mustPutEndpoint(t, rep, ctl.Id(), models.EndpointValues{Name: "get", Method: "GET", Request: shared, Response: view})
	mustPutEndpoint(t, rep, order, models.EndpointValues{Name: "get", Method: "GET", Request: shared})

	list, err := rep.DeleteControllerWithFiles(ctl.Id(), LinkRequest{Preview: true})
	require.NoError(t, err)
	assert.Equal(t, []string{"request / item [keep]", "response / item [delete]"}, linkTexts(list))
	assert.Equal(t, []string{"order / get"}, list.Links[0].UsedBy)
	_, err = rep.DeleteControllerWithFiles(ctl.Id(), accept(list, nil))
	require.NoError(t, err)
	assert.NoDirExists(t, filepath.Join(dir, apiDir, "controller/item"))
	assert.FileExists(t, requestPath(dir, "item"))
	assert.NoFileExists(t, filepath.Join(dir, apiDir, "response/item.go"))
	assert.Len(t, mustTree(t, rep).Services[0].Controllers, 1)

	_, err = rep.Controller(ctl.Id())
	assertHTTPStatus(t, err, 404)
	_, err = rep.DtoFile(resp)
	assertHTTPStatus(t, err, 404)

	// черновик файла удаляется вместе со своими Dto
	b := uuid.New()
	_, err = rep.PutDtoFile(svc.Id(), b, models.DtoFileValues{Section: models.SectionResponse}, PutDraft)
	require.NoError(t, err)
	_, err = rep.PutDto(b, uuid.New(), models.DtoValues{}, PutDraft)
	require.NoError(t, err)
	_, err = rep.DeleteFileWithDtos(b, LinkRequest{})
	require.NoError(t, err)
	assert.Empty(t, rep.fileDrafts.items)
	assert.Empty(t, rep.dtoDrafts.items)

	list, err = rep.DeleteControllerWithFiles(order, LinkRequest{Preview: true})
	require.NoError(t, err)
	assert.Equal(t, []string{"request / order [delete]", "response / order [delete]"}, linkTexts(list))
	_, err = rep.DeleteControllerWithFiles(uuid.New(), LinkRequest{})
	assertHTTPStatus(t, err, 404)
}

func mustPutControllerNode(t *testing.T, rep *Repositories, svc uuid.UUID, name string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	_, err := rep.PutController(svc, id, models.ControllerValues{Name: name}, PutStrict)
	require.NoError(t, err)
	return id
}

// Черновик контроллера с Dto (PLAN_REVIEW №11): Keep — файл записан под прежним именем с готовыми Dto,
// Delete — черновиков не осталось. Уже существующий одноимённый файл не предлагается.
func TestDeleteControllerDraftWithDtos(t *testing.T) {
	for _, action := range []models.LinkAction{models.ActionKeep, models.ActionDelete} {
		t.Run(string(action), func(t *testing.T) {
			dir, rep, svc, _ := makerShop(t)
			existing := filepath.Join(dir, apiDir, "response/order.go")
			mustPutFile(t, rep, models.SectionResponse, "order")
			ctl, dto, unready, ep := uuid.New(), uuid.New(), uuid.New(), uuid.New()
			_, err := rep.PutController(svc.Id(), ctl, models.ControllerValues{Name: "order", Path: "bad"}, PutDraft)
			require.NoError(t, err)
			file := fileId(t, rep, models.SectionRequest, "order")
			_, err = rep.PutDto(file, dto, models.DtoValues{Name: "tag"}, PutDraft)
			require.NoError(t, err)
			_, err = rep.PutDto(file, unready, models.DtoValues{}, PutDraft)
			require.NoError(t, err)
			_, err = rep.PutEndpoint(ctl, ep, models.EndpointValues{Name: "get", Request: dto}, PutDraft)
			require.NoError(t, err)

			list, err := rep.DeleteControllerWithFiles(ctl, LinkRequest{Preview: true})
			require.NoError(t, err)
			assert.Equal(t, []string{"request / order [delete]"}, linkTexts(list))
			list, err = rep.DeleteControllerWithFiles(ctl, accept(list, map[uuid.UUID]models.LinkAction{file: action}))
			require.NoError(t, err)
			require.Nil(t, list)

			assert.Nil(t, rep.ControllerDraft(ctl))
			assert.Nil(t, rep.EndpointDraft(ep))
			assert.Empty(t, rep.fileDrafts.items)
			assert.FileExists(t, existing)
			if action == models.ActionDelete {
				assert.Empty(t, rep.dtoDrafts.items)
				assert.NoFileExists(t, requestPath(dir, "order"))
				return
			}
			assert.Contains(t, readText(t, requestPath(dir, "order")), "type Tag struct")
			assert.Equal(t, file, rep.DtoDraft(unready).ParentId)
		})
	}
}

// Переименование контроллера: файлы и Dto с автоименем одной записью; Keep оставляет прежнее имя.
func TestRenameControllerWithLinks(t *testing.T) {
	dir, rep, _, ctl := makerShop(t)
	req, resp := fileId(t, rep, models.SectionRequest, "item"), fileId(t, rep, models.SectionResponse, "item")
	in, out := mustPutDto(t, rep, req, "item_create"), mustPutDto(t, rep, resp, "item_create")
	custom := mustPutDto(t, rep, resp, "custom")
	mustPutEndpoint(t, rep, ctl.Id(), models.EndpointValues{Name: "create", Method: "POST", Request: in, Response: out})
	mustPutEndpoint(t, rep, ctl.Id(), models.EndpointValues{Name: "load", Method: "GET", Response: custom})
	// черновик поверх файла с прежним именем следует за ним, поверх Dto с новым — остаётся
	rep.fileDrafts.save(req, rep.parentOf(ctl.Id()), models.DtoFileValues{Section: models.SectionRequest, Name: "item"})
	rep.dtoDrafts.save(in, req, models.DtoValues{Name: "1bad"})
	before := snapshot(t, dir)

	v := models.ControllerValues{Name: "cart", Path: "/api/item"}
	errs, list, err := rep.UpdateController(ctl.Id(), v, LinkRequest{})
	require.NoError(t, err)
	assert.Empty(t, errs)
	require.NotNil(t, list)
	assert.Equal(t, []string{
		"request / item → cart [rename]", "response / item → cart [rename]",
		"request / item_create → cart_create [rename]", "response / item_create → cart_create [rename]",
	}, linkTexts(list))
	assert.Equal(t, before, snapshot(t, dir))
	assert.Nil(t, rep.ControllerDraft(ctl.Id()), "без выбора нет и черновика")
	choice := accept(list, map[uuid.UUID]models.LinkAction{resp: models.ActionKeep, out: models.ActionKeep})
	choice.Preview = true
	_, list, err = rep.UpdateController(ctl.Id(), v, choice)
	require.NoError(t, err)
	require.NotNil(t, list)
	choice.Preview = false

	errs, list, err = rep.UpdateController(ctl.Id(), v, choice)
	require.NoError(t, err)
	assert.Empty(t, errs)
	assert.Nil(t, list)
	assert.Contains(t, readText(t, requestPath(dir, "cart")), "type CartCreate struct")
	assert.Contains(t, readText(t, filepath.Join(dir, apiDir, "response/item.go")), "type ItemCreate struct")
	handler := readText(t, handlerPath(dir, "cart/create"))
	assert.Contains(t, handler, "request.CartCreate")
	assert.Contains(t, handler, "response.ItemCreate")
	assert.Equal(t, "/api/cart", mustTree(t, rep).Services[0].Controllers[0].Values.Path)
	assert.Nil(t, rep.DtoFileDraft(req), "черновик с новым именем совпал с диском и снят")
	assert.Equal(t, "1bad", rep.DtoDraft(in).Values.Name)
}

// Переименование файла: контроллер и файл второго раздела (№27).
func TestRenameFileWithLinks(t *testing.T) {
	dir, rep, svc, ctl := makerShop(t)
	req := fileId(t, rep, models.SectionRequest, "item")
	// черновик поверх контроллера с прежним именем следует за новым
	rep.controllerDrafts.save(ctl.Id(), svc.Id(), models.ControllerValues{Name: "item", Path: "bad"})
	resp := fileId(t, rep, models.SectionResponse, "item")
	rep.fileDrafts.save(resp, svc.Id(), models.DtoFileValues{Section: models.SectionResponse, Name: "1bad"})
	_, list, err := rep.UpdateDtoFile(req, models.DtoFileValues{Name: "bigCart"}, LinkRequest{})
	require.NoError(t, err)
	require.NotNil(t, list)
	assert.Equal(t, []string{"item → big_cart [rename]", "response / item → big_cart [rename]"}, linkTexts(list))
	_, list, err = rep.UpdateDtoFile(req, models.DtoFileValues{Name: "bigCart"}, accept(list, nil))
	require.NoError(t, err)
	assert.Nil(t, list)
	for _, path := range []string{"request/bigCart.go", "response/bigCart.go", "response/bigCart_factory.go"} {
		assert.FileExists(t, filepath.Join(dir, apiDir, path))
	}
	assert.Equal(t, "1bad", rep.DtoFileDraft(resp).Values.Name, "имя, которое ввёл человек, остаётся")
	node := mustTree(t, rep).Services[0].Controllers[0]
	assert.Equal(t, models.ControllerValues{Name: "big_cart", Path: "bad"}, node.Values)
	assert.Equal(t, models.ControllerValues{Name: "big_cart", Path: "/api/big-cart"}, *node.Saved)

	_, _, err = rep.UpdateDtoFile(uuid.New(), models.DtoFileValues{}, LinkRequest{})
	assertHTTPStatus(t, err, 404)
}

// Переименование endpoint: список не зависит от Dto, выбранного этой же правкой.
func TestRenameEndpointWithLinks(t *testing.T) {
	dir, rep, _, ctl := makerShop(t)
	item := fileId(t, rep, models.SectionRequest, "item")
	old, next := mustPutDto(t, rep, item, "item_create"), mustPutDto(t, rep, item, "item_create2")
	ep := mustPutEndpoint(t, rep, ctl.Id(), models.EndpointValues{Name: "create", Method: "POST", Request: old})
	v := models.EndpointValues{Name: "add", Method: "POST", Request: next}

	// ошибка в значениях — черновик без списка; запись из settle без выбора просит подтверждения
	bad := v
	bad.Method = ""
	errs, list, err := rep.UpdateEndpoint(ep, bad, LinkRequest{})
	require.NoError(t, err)
	assert.Nil(t, list)
	assert.Equal(t, []string{"method"}, errorNames(errs))
	errs, err = rep.PutEndpoint(uuid.Nil, ep, v, PutUpdate)
	require.NoError(t, err)
	assert.Equal(t, []string{"name: " + confirmLinked}, errorTexts(errs))
	assert.NoFileExists(t, handlerPath(dir, "item/add"))

	_, list, err = rep.UpdateEndpoint(ep, v, LinkRequest{})
	require.NoError(t, err)
	require.NotNil(t, list)
	assert.Equal(t, []string{"request / item_create → item_add [rename]"}, linkTexts(list))
	errs, list, err = rep.UpdateEndpoint(ep, v, accept(list, nil))
	require.NoError(t, err)
	assert.Empty(t, errs)
	assert.Nil(t, list)
	assert.Contains(t, readText(t, handlerPath(dir, "item/add")), "request.ItemCreate2")
	assert.Contains(t, readText(t, requestPath(dir, "item")), "type ItemAdd struct")
	assert.Nil(t, rep.EndpointDraft(ep))

	_, _, err = rep.UpdateEndpoint(uuid.New(), v, LinkRequest{})
	assertHTTPStatus(t, err, 404)
}

// Узлы-черновики: записанный Dto черновика endpoint и Dto-черновики следуют за новым именем; файл,
// который ещё не связан с черновиком контроллера, не предлагается.
func TestRenameDraftsWithLinks(t *testing.T) {
	dir, rep, svc, _ := makerShop(t)
	mustPutFile(t, rep, models.SectionRequest, "order")
	ctl, ep, dto := uuid.New(), uuid.New(), uuid.New()
	_, err := rep.PutController(svc.Id(), ctl, models.ControllerValues{Name: "order", Path: "bad"}, PutDraft)
	require.NoError(t, err)
	written := mustPutDto(t, rep, fileId(t, rep, models.SectionRequest, "item"), "order_create")
	_, err = rep.PutDto(fileId(t, rep, models.SectionResponse, "order"), dto, models.DtoValues{Name: "order_create"}, PutDraft)
	require.NoError(t, err)
	_, err = rep.PutEndpoint(ctl, ep, models.EndpointValues{Name: "create", Request: written, Response: dto}, PutDraft)
	require.NoError(t, err)

	v := models.ControllerValues{Name: "cart", Path: "bad"}
	_, list, err := rep.UpdateController(ctl, v, LinkRequest{})
	require.NoError(t, err)
	require.NotNil(t, list)
	assert.Equal(t, []string{"request / order_create → cart_create [rename]", "response / order_create → cart_create [rename]"}, linkTexts(list))
	errs, list, err := rep.UpdateController(ctl, v, accept(list, nil))
	require.NoError(t, err)
	assert.Nil(t, list)
	assert.Equal(t, []string{"path"}, errorNames(errs))
	assert.Contains(t, readText(t, requestPath(dir, "item")), "type CartCreate struct")
	assert.Equal(t, "cart_create", rep.DtoDraft(dto).Values.Name)
	assert.Equal(t, "cart", rep.ControllerDraft(ctl).Values.Name)

	// файл записан, контроллер — нет: имя файла его не касается
	v.Name = "order"
	_, list, err = rep.UpdateController(ctl, v, LinkRequest{})
	require.NoError(t, err)
	_, list, err = rep.UpdateController(ctl, v, accept(list, nil))
	require.NoError(t, err)
	require.Nil(t, list)
	errs, list, err = rep.UpdateEndpoint(ep, models.EndpointValues{Name: "Bad", Request: written, Response: dto}, LinkRequest{})
	require.NoError(t, err)
	assert.Nil(t, list, "негодное имя — без списка")
	assert.Equal(t, []string{"name", "method", "response_id"}, errorNames(errs))
	for _, f := range sectionFiles(t, rep, models.SectionRequest) {
		if f.Values.Name == "order" && f.Values.Owner == uuid.Nil {
			_, list, err = rep.UpdateDtoFile(f.Id, models.DtoFileValues{Name: "other"}, LinkRequest{})
			require.NoError(t, err)
			assert.Nil(t, list)
		}
	}
}

// Черновик сервиса: связанные имена меняются без диска.
func TestRenameLinksUnderServiceDraft(t *testing.T) {
	rep := New(templateSet(t, "maker", t.TempDir()))
	svc, a, b := uuid.New(), uuid.New(), uuid.New()
	_, err := rep.PutService(svc, models.ServiceValues{}, PutDraft)
	require.NoError(t, err)
	for id, section := range map[uuid.UUID]models.Section{a: models.SectionRequest, b: models.SectionResponse} {
		_, err = rep.PutDtoFile(svc, id, models.DtoFileValues{Section: section, Name: "item"}, PutDraft)
		require.NoError(t, err)
	}
	_, list, err := rep.UpdateDtoFile(a, models.DtoFileValues{Name: "cart"}, LinkRequest{})
	require.NoError(t, err)
	require.NotNil(t, list)
	_, _, err = rep.UpdateDtoFile(a, models.DtoFileValues{Name: "cart"}, accept(list, nil))
	require.NoError(t, err)
	assert.Equal(t, "cart", rep.DtoFileDraft(b).Values.Name)
}

// Переименование Dto с ручным обработчиком и фабрикой — окно без строк, только с предупреждением.
func TestRenameDtoWarnsAboutManualCode(t *testing.T) {
	dir, rep, _, ctl := makerShop(t)
	item := fileId(t, rep, models.SectionRequest, "item")
	tag := mustPutDto(t, rep, item, "tag")
	mustPutEndpoint(t, rep, ctl.Id(), models.EndpointValues{Name: "get", Method: "GET", Request: tag})
	replaceIn(t, rep, handlerPath(dir, "item/get"), "return nil, nil", "return nil, ctx.Err()")
	factory := requestPath(dir, "item_factory")
	require.NoError(t, os.WriteFile(factory, []byte(readText(t, factory)+"\nfunc (t *Tag) Validate() error { return nil }\n"), 0o644))
	require.NoError(t, rep.Reload())
	tag = fileNode(t, rep, models.SectionRequest, "item").Dtos[0].Id

	_, list, err := rep.UpdateDto(uuid.Nil, tag, models.DtoValues{Name: "Label"}, LinkRequest{})
	require.NoError(t, err)
	require.NotNil(t, list)
	assert.Empty(t, list.Links)
	assert.Equal(t, []string{"request / tag", "item / get"}, noteTexts(list.Manual))
	other := mustPutFile(t, rep, models.SectionRequest, "other")
	_, list, err = rep.UpdateDto(other, tag, models.DtoValues{Name: "Label"}, accept(list, nil))
	require.NoError(t, err)
	assert.Nil(t, list)
	assert.Contains(t, readText(t, requestPath(dir, "other")), "type Label struct")

	_, _, err = rep.UpdateDto(uuid.Nil, uuid.New(), models.DtoValues{}, LinkRequest{})
	assertHTTPStatus(t, err, 404)
}

// Отказ при подтверждённой записи: ошибка, черновик — как до запроса, диск прежний.
func TestRenameFailureRestoresDraft(t *testing.T) {
	dir, rep, _, ctl := makerShop(t)
	dto := mustPutDto(t, rep, fileId(t, rep, models.SectionRequest, "item"), "item_get")
	mustPutEndpoint(t, rep, ctl.Id(), models.EndpointValues{Name: "get", Method: "GET", Request: dto})
	require.NoError(t, os.Mkdir(requestPath(dir, "cart"), 0o755))
	v := models.ControllerValues{Name: "cart"}
	_, list, err := rep.UpdateController(ctl.Id(), v, LinkRequest{})
	require.NoError(t, err)
	_, _, err = rep.UpdateController(ctl.Id(), v, accept(list, nil))
	require.Error(t, err)
	assert.Empty(t, rep.controllerDrafts.items)
	assert.Contains(t, readText(t, requestPath(dir, "item")), "type ItemGet struct")
}

// Dto для записанного endpoint: новый файл, Dto и выбор — одна операция; повтор ничего не добавляет.
func TestCreateEndpointDto(t *testing.T) {
	dir, rep, _, ctl := makerShop(t)
	ep := mustPutEndpoint(t, rep, ctl.Id(), models.EndpointValues{Name: "get", Method: "GET"})
	v := EndpointDto{Endpoint: ep, Section: models.SectionResponse, Dto: uuid.New(), Name: "ItemGet", File: uuid.New(), FileName: "itemViews"}
	var after map[string]string
	for range 2 {
		require.NoError(t, rep.CreateEndpointDto(v))
		if after == nil {
			after = snapshot(t, dir)
		}
	}
	assert.Equal(t, after, snapshot(t, dir))
	assert.Contains(t, readText(t, filepath.Join(dir, apiDir, "response/itemViews.go")), "type ItemGet struct")
	assert.Contains(t, readText(t, handlerPath(dir, "item/get")), "response.ItemGet")
	node := fileNode(t, rep, models.SectionResponse, "item_views")
	assert.Equal(t, v.File, node.Id)
	require.Len(t, node.Dtos, 1)
	assert.Equal(t, v.Dto, mustTree(t, rep).Services[0].Controllers[0].Endpoints[0].Values.Response)
	for _, store := range rep.draftStores() {
		assert.False(t, store.has(ep) || store.has(v.Dto) || store.has(v.File))
	}

	// второй раздел — в существующем файле, первый выбор остаётся
	second := EndpointDto{Endpoint: ep, Section: models.SectionRequest, Dto: uuid.New(), Name: "item_get", File: fileId(t, rep, models.SectionRequest, "item")}
	require.NoError(t, rep.CreateEndpointDto(second))
	handler := readText(t, handlerPath(dir, "item/get"))
	assert.Contains(t, handler, "request.ItemGet")
	assert.Contains(t, handler, "response.ItemGet")
}

// При ошибке не остаётся ни файла, ни Dto, ни черновиков.
func TestCreateEndpointDtoErrors(t *testing.T) {
	dir, rep, _, ctl := makerShop(t)
	item := fileId(t, rep, models.SectionRequest, "item")
	mustPutDto(t, rep, item, "tag")
	ep := mustPutEndpoint(t, rep, ctl.Id(), models.EndpointValues{Name: "get", Method: "GET"})
	before := snapshot(t, dir)
	base := EndpointDto{Endpoint: ep, Section: models.SectionRequest, Name: "x", File: item}
	for name, tc := range map[string]struct {
		change func(*EndpointDto)
		fields []string
	}{
		"имена":        {func(v *EndpointDto) { v.Name, v.File, v.FileName = "tag", uuid.New(), "item" }, []string{"name", "file_name"}},
		"нет файла":    {func(v *EndpointDto) { v.File = uuid.New() }, []string{"file_id"}},
		"чужой раздел": {func(v *EndpointDto) { v.Section = models.SectionResponse }, []string{"file_id"}},
		"раздел":       {func(v *EndpointDto) { v.Section = "x" }, []string{"section"}},
		"Dto не отсюда": {func(v *EndpointDto) {
			v.Section, v.Dto = models.SectionResponse, fileNode(t, rep, models.SectionRequest, "item").Dtos[0].Id
		}, []string{"dto_id"}},
	} {
		v := base
		v.Dto = uuid.New()
		tc.change(&v)
		err := rep.CreateEndpointDto(v)
		var errs models.FieldErrors
		require.ErrorAs(t, err, &errs, name)
		assert.Equal(t, tc.fields, errorNames(errs), name)
	}
	assertHTTPStatus(t, rep.CreateEndpointDto(EndpointDto{Endpoint: uuid.New()}), 404)

	// запись отклонена целиком: файл endpoint изменён вне maker-gui
	path := handlerPath(dir, "item/get")
	require.NoError(t, os.WriteFile(path, []byte(readText(t, path)+"\n// manual\n"), 0o644))
	before = snapshot(t, dir)
	v := base
	v.Dto, v.File, v.FileName = uuid.New(), uuid.New(), "goods"
	require.Error(t, rep.CreateEndpointDto(v))
	assert.Equal(t, before, snapshot(t, dir))
	assert.Equal(t, []string{"item"}, fileNames(sectionFiles(t, rep, models.SectionRequest)))
	for _, n := range []int{len(rep.fileDrafts.items), len(rep.dtoDrafts.items), len(rep.endpointDrafts.items)} {
		assert.Zero(t, n)
	}
}

// Незаписанные endpoint и файл: Dto ждёт файл черновиком; неизвестный тип второго раздела не стирается.
func TestCreateDtoForDraftEndpoint(t *testing.T) {
	dir, rep, svc, ctl := makerShop(t)
	draft := uuid.New()
	_, err := rep.PutEndpoint(ctl.Id(), draft, models.EndpointValues{Name: "list"}, PutDraft)
	require.NoError(t, err)
	v := EndpointDto{Endpoint: draft, Section: models.SectionRequest, Dto: uuid.New(), Name: "item_list", File: fileId(t, rep, models.SectionRequest, "item")}
	require.NoError(t, rep.CreateEndpointDto(v))
	assert.Contains(t, readText(t, requestPath(dir, "item")), "type ItemList struct")
	assert.Equal(t, v.Dto, rep.EndpointDraft(draft).Values.Request)

	owner := uuid.New()
	_, err = rep.PutController(svc.Id(), owner, models.ControllerValues{Name: "order", Path: "bad"}, PutDraft)
	require.NoError(t, err)
	v.Dto, v.Name, v.File = uuid.New(), "OrderList", fileId(t, rep, models.SectionRequest, "order")
	require.NoError(t, rep.CreateEndpointDto(v))
	assert.Equal(t, v.File, rep.DtoDraft(v.Dto).ParentId)
	assert.Equal(t, "order_list", rep.DtoDraft(v.Dto).Values.Name)
	assert.Equal(t, v.Dto, rep.EndpointDraft(draft).Values.Request)

	tag := mustPutDto(t, rep, fileId(t, rep, models.SectionRequest, "item"), "tag")
	ep := mustPutEndpoint(t, rep, ctl.Id(), models.EndpointValues{Name: "get", Method: "GET", Request: tag})
	_, err = rep.PutEndpoint(uuid.Nil, ep, models.EndpointValues{Name: "get", Request: tag}, PutUpdate)
	require.NoError(t, err)
	require.NoError(t, rep.CreateEndpointDto(EndpointDto{Endpoint: ep, Section: models.SectionRequest, Dto: uuid.New(), Name: "fresh", File: fileId(t, rep, models.SectionRequest, "item")}))
	assert.Contains(t, readText(t, handlerPath(dir, "item/get")), "request.Tag", "у endpoint есть черновик: выбор — в нём")
	rep.DeleteDraft(ep)
	replaceIn(t, rep, handlerPath(dir, "item/get"), "request.Tag", "request.Other")
	for _, e := range mustTree(t, rep).Services[0].Controllers[0].Endpoints {
		if e.Values.Name == "get" {
			ep = e.Id
		}
	}
	require.NoError(t, rep.CreateEndpointDto(EndpointDto{Endpoint: ep, Section: models.SectionResponse, Dto: uuid.New(), Name: "view", File: fileId(t, rep, models.SectionResponse, "item")}))
	assert.Contains(t, readText(t, handlerPath(dir, "item/get")), "request.Other")
	assert.Contains(t, readText(t, filepath.Join(dir, apiDir, "response/item.go")), "type View struct")
	assert.NotNil(t, rep.EndpointDraft(ep))
}
