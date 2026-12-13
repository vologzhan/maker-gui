package repository

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vologzhan/maker"
	"github.com/vologzhan/maker-gui/models"
	"github.com/vologzhan/maker-gui/util/typeconv"
	"github.com/vologzhan/maker/template"
)

func sectionFiles(t *testing.T, rep *Repositories, section models.Section) []*DtoFileNode {
	t.Helper()
	s := mustTree(t, rep).Services[0]
	if section == models.SectionRequest {
		return s.Requests
	}
	return s.Responses
}

func fileNode(t *testing.T, rep *Repositories, section models.Section, name string) *DtoFileNode {
	t.Helper()
	for _, f := range sectionFiles(t, rep, section) {
		if f.Values.Name == name {
			return f
		}
	}
	t.Fatalf("file %s/%s not found", section, name)
	return nil
}

func fileNames(nodes []*DtoFileNode) []string {
	out := []string{}
	for _, n := range nodes {
		out = append(out, n.Values.Name)
	}
	return out
}

func mustPutFile(t *testing.T, rep *Repositories, section models.Section, name string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	_, err := rep.PutDtoFile(serviceIdOf(t, mustTree(t, rep)), id, models.DtoFileValues{Section: section, Name: name}, PutStrict)
	require.NoError(t, err)
	return id
}

func mustPutDto(t *testing.T, rep *Repositories, file uuid.UUID, name string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	_, err := rep.PutDto(file, id, models.DtoValues{Name: name}, PutStrict)
	require.NoError(t, err)
	return id
}

func mustPutField(t *testing.T, rep *Repositories, dto uuid.UUID, name string, typ typeconv.FieldType) uuid.UUID {
	t.Helper()
	id := uuid.New()
	_, err := rep.PutField(dto, id, models.FieldValues{Name: name, Type: typ}, PutStrict)
	require.NoError(t, err)
	return id
}

func object(dto uuid.UUID) typeconv.FieldType {
	return typeconv.FieldType{Name: typeconv.Object, Dto: dto}
}

const apiDir = "shop/backend/api"

// Endpoint-черновик ссылается на Dto-черновик без имени; имя задано — на диск пишутся оба.
func TestEndpointWaitsForDto(t *testing.T) {
	dir, rep, _, ctl := makerShop(t)
	file := fileId(t, rep, models.SectionRequest, "item")
	dto, ep := uuid.New(), uuid.New()
	errs, err := rep.PutDto(file, dto, models.DtoValues{}, PutDraft)
	require.NoError(t, err)
	assert.Equal(t, []string{"name: required"}, errorTexts(errs))

	errs, err = rep.PutEndpoint(ctl.Id(), ep, models.EndpointValues{Name: "create", Method: "POST", Request: dto}, PutStrict)
	require.NoError(t, err, "незаписанный Dto — не повод отказать в создании")
	assert.Equal(t, []string{"request_id: Dto is not saved"}, errorTexts(errs))
	epPath := filepath.Join(dir, apiDir, "controller/item/create.go")
	assert.NoFileExists(t, epPath)

	errs, err = rep.PutDto(uuid.Nil, dto, models.DtoValues{Name: "itemCreate"}, PutUpdate)
	require.NoError(t, err)
	assert.Empty(t, errs)
	assert.Contains(t, readText(t, filepath.Join(dir, apiDir, "request/item.go")), "type ItemCreate struct")
	assert.Contains(t, readText(t, epPath), "request.ItemCreate")

	node := mustTree(t, rep).Services[0].Controllers[0].Endpoints[0]
	assert.Equal(t, ep, node.Id)
	assert.False(t, node.Draft)
	assert.Equal(t, dto, node.Values.Request, "дерево отдаёт id")
	assert.Equal(t, uuid.Nil, node.Values.Response)
	assert.Equal(t, "item_create", fileNode(t, rep, models.SectionRequest, "item").Dtos[0].Values.Name)
}

// Перечитывание меняет id: ссылки черновиков поля и endpoint переходят на новые, а потерянная
// ссылка черновик не теряет.
func TestDtoLinksSurviveReload(t *testing.T) {
	dir, rep, _, ctl := makerShop(t)
	req, resp := fileId(t, rep, models.SectionRequest, "item"), fileId(t, rep, models.SectionResponse, "item")
	tag, tagOut := mustPutDto(t, rep, req, "tag"), mustPutDto(t, rep, resp, "tag")
	lost := mustPutDto(t, rep, mustPutFile(t, rep, models.SectionResponse, "other"), "lost")
	owner := mustPutDto(t, rep, req, "owner")
	ep, lostEp, field, lostField := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	for id, v := range map[uuid.UUID]models.EndpointValues{ep: {Request: tag, Response: tagOut}, lostEp: {Response: lost}} {
		_, err := rep.PutEndpoint(ctl.Id(), id, v, PutDraft)
		require.NoError(t, err)
	}
	_, err := rep.PutField(owner, field, models.FieldValues{Type: object(tag)}, PutDraft)
	require.NoError(t, err)
	_, err = rep.PutField(tagOut, lostField, models.FieldValues{Type: object(lost)}, PutDraft)
	require.NoError(t, err)

	for _, name := range []string{"other.go", "other_factory.go"} {
		require.NoError(t, os.Remove(filepath.Join(dir, apiDir, "response", name)))
	}
	require.NoError(t, rep.Reload())
	reqDtos := fileNode(t, rep, models.SectionRequest, "item").Dtos
	respDtos := fileNode(t, rep, models.SectionResponse, "item").Dtos
	require.Len(t, reqDtos, 2)
	require.Len(t, respDtos, 1)
	require.NotEqual(t, tag, reqDtos[1].Id, "перечитывание меняет id")

	assert.Equal(t, reqDtos[1].Id, rep.EndpointDraft(ep).Values.Request)
	assert.Equal(t, respDtos[0].Id, rep.EndpointDraft(ep).Values.Response, "одно имя в двух разделах не путается")
	assert.Equal(t, reqDtos[0].Id, rep.FieldDraft(field).ParentId)
	assert.Equal(t, reqDtos[1].Id, rep.FieldDraft(field).Values.Type.Dto)
	require.Len(t, respDtos[0].Fields, 1)
	assert.Equal(t, []string{"name: required", "dto_id: Dto is not found in response"}, errorTexts(respDtos[0].Fields[0].Errors))
	require.NotNil(t, rep.EndpointDraft(lostEp))
	errs, err := rep.PutEndpoint(uuid.Nil, lostEp, models.EndpointValues{Name: "get", Method: "GET", Response: lost}, PutUpdate)
	require.NoError(t, err)
	assert.Equal(t, []string{"response_id: Dto is not found in response"}, errorTexts(errs))
}

// Черновик контроллера → Dto в его файле → новое имя контроллера → запись: файлы и Dto с прежними id.
func TestControllerDraftOwnsFiles(t *testing.T) {
	dir, rep, svc, _ := makerShop(t)
	ctl := uuid.New()
	_, err := rep.PutController(svc.Id(), ctl, models.ControllerValues{Name: "order", Path: "bad"}, PutDraft)
	require.NoError(t, err)
	req := fileNode(t, rep, models.SectionRequest, "order")
	assert.True(t, req.Draft)
	assert.Equal(t, ctl, req.Values.Owner)
	assert.Empty(t, req.Errors)
	dto := uuid.New()
	errs, err := rep.PutDto(req.Id, dto, models.DtoValues{Name: "order_create"}, PutDraft)
	require.NoError(t, err)
	assert.Empty(t, errs)

	_, err = rep.PutController(uuid.Nil, ctl, models.ControllerValues{Name: "big_cart", Path: "bad"}, PutUpdate)
	require.NoError(t, err)
	assert.Equal(t, []string{"item", "big_cart"}, fileNames(sectionFiles(t, rep, models.SectionRequest)), "имя следует за контроллером")
	assert.NoFileExists(t, filepath.Join(dir, apiDir, "request/bigCart.go"))

	errs, err = rep.PutController(uuid.Nil, ctl, models.ControllerValues{Name: "big_cart"}, PutUpdate)
	require.NoError(t, err)
	assert.Empty(t, errs)
	assert.Contains(t, readText(t, filepath.Join(dir, apiDir, "request/bigCart.go")), "type OrderCreate struct")
	assert.FileExists(t, filepath.Join(dir, apiDir, "response/bigCart.go"))
	written := fileNode(t, rep, models.SectionRequest, "big_cart")
	assert.False(t, written.Draft)
	assert.Equal(t, req.Id, written.Id, "страница файла остаётся на месте")
	require.Len(t, written.Dtos, 1)
	assert.Equal(t, dto, written.Dtos[0].Id)
	assert.False(t, written.Dtos[0].Draft)
}

// Файл с именем нового контроллера уже есть (№38): Dto-черновики переходят в него.
func TestControllerDraftJoinsExistingFile(t *testing.T) {
	dir, rep, svc, _ := makerShop(t)
	existing := mustPutFile(t, rep, models.SectionRequest, "order")
	mustPutDto(t, rep, existing, "old")
	// неудачное переименование другого файла в то же имя остаётся его черновиком
	renamed := mustPutFile(t, rep, models.SectionRequest, "other")
	_, err := rep.PutDtoFile(uuid.Nil, renamed, models.DtoFileValues{Name: "order"}, PutUpdate)
	require.NoError(t, err)
	ctl := uuid.New()
	_, err = rep.PutController(svc.Id(), ctl, models.ControllerValues{Name: "order", Path: "bad"}, PutDraft)
	require.NoError(t, err)
	var owned *DtoFileNode
	for _, f := range sectionFiles(t, rep, models.SectionRequest) {
		if f.Values.Owner == ctl {
			owned = f
		}
	}
	require.NotNil(t, owned)
	assert.Equal(t, "order", owned.Values.Name)
	assert.Empty(t, owned.Errors, "до записи совпадение имени — не ошибка")
	ready, unready := uuid.New(), uuid.New()
	_, err = rep.PutDto(owned.Id, ready, models.DtoValues{Name: "new_one"}, PutDraft)
	require.NoError(t, err)
	_, err = rep.PutDto(owned.Id, unready, models.DtoValues{}, PutDraft)
	require.NoError(t, err)

	errs, err := rep.PutController(uuid.Nil, ctl, models.ControllerValues{Name: "order"}, PutUpdate)
	require.NoError(t, err)
	assert.Empty(t, errs)
	assert.NotNil(t, rep.DtoFileDraft(renamed))
	assert.Len(t, sectionFiles(t, rep, models.SectionRequest), 3)
	assert.Equal(t, []string{"item", "order"}, fileNames(sectionFiles(t, rep, models.SectionResponse)))
	assert.Nil(t, rep.DtoFileDraft(owned.Id))
	assert.Equal(t, existing, rep.DtoDraft(unready).ParentId)
	text := readText(t, filepath.Join(dir, apiDir, "request/order.go"))
	assert.Contains(t, text, "type Old struct")
	assert.Contains(t, text, "type NewOne struct")
}

// Всё создано под черновиком сервиса; одноимённый файл, созданный вручную, сливается с файлом
// контроллера.
func TestServiceDraftWritesWholeApi(t *testing.T) {
	dir := t.TempDir()
	rep := New(templateSet(t, "maker", dir))
	svc, ctl, manual, dto, field, ep := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	_, err := rep.PutService(svc, models.ServiceValues{}, PutDraft)
	require.NoError(t, err)
	_, err = rep.PutDtoFile(svc, manual, models.DtoFileValues{Section: models.SectionResponse, Name: "order"}, PutDraft)
	require.NoError(t, err)
	_, err = rep.PutController(svc, ctl, models.ControllerValues{Name: "order"}, PutDraft)
	require.NoError(t, err)
	_, err = rep.PutEndpoint(ctl, ep, models.EndpointValues{Name: "get", Method: "GET", Response: dto}, PutDraft)
	require.NoError(t, err)
	_, err = rep.PutDto(manual, dto, models.DtoValues{Name: "order"}, PutDraft)
	require.NoError(t, err)
	_, err = rep.PutField(dto, field, models.FieldValues{Name: "children", Type: typeconv.FieldType{Name: typeconv.Object, Dto: dto, Array: true}}, PutDraft)
	require.NoError(t, err)

	errs, err := rep.PutService(svc, models.ServiceValues{Name: "shop"}, PutUpdate)
	require.NoError(t, err)
	assert.Empty(t, errs)
	assert.Regexp(t, "Children +\\[\\]Order", readText(t, filepath.Join(dir, apiDir, "response/order.go")))
	assert.Contains(t, readText(t, filepath.Join(dir, apiDir, "controller/order/get.go")), "response.Order")
	assert.Equal(t, []string{"order"}, fileNames(sectionFiles(t, rep, models.SectionRequest)))
	node := fileNode(t, rep, models.SectionResponse, "order")
	assert.False(t, node.Draft)
	assert.Equal(t, object(dto).Dto, node.Dtos[0].Fields[0].Values.Type.Dto)
	for _, store := range rep.draftStores() {
		for _, id := range []uuid.UUID{svc, ctl, manual, dto, field, ep} {
			assert.False(t, store.has(id))
		}
	}
}

// Ручное имя файла снимает владельца: файл пишется сразу, контроллер остаётся черновиком.
func TestManualFileNameLeavesController(t *testing.T) {
	dir, rep, svc, _ := makerShop(t)
	ctl := uuid.New()
	_, err := rep.PutController(svc.Id(), ctl, models.ControllerValues{Name: "order", Path: "bad"}, PutDraft)
	require.NoError(t, err)
	file := fileId(t, rep, models.SectionRequest, "order")

	_, err = rep.PutDtoFile(uuid.Nil, file, models.DtoFileValues{Name: "order"}, PutUpdate)
	require.NoError(t, err)
	assert.Equal(t, ctl, rep.DtoFileDraft(file).Values.Owner, "то же имя — владелец остаётся")

	errs, err := rep.PutDtoFile(uuid.Nil, file, models.DtoFileValues{Name: "userProfile"}, PutUpdate)
	require.NoError(t, err)
	assert.Empty(t, errs)
	assert.FileExists(t, filepath.Join(dir, apiDir, "request/userProfile.go"))
	assert.FileExists(t, filepath.Join(dir, apiDir, "request/userProfile_factory.go"), "файл без Dto пишется сразу")
	assert.Equal(t, file, fileId(t, rep, models.SectionRequest, "user_profile"))
	assert.NotNil(t, rep.ControllerDraft(ctl))
}

// Удаление черновика контроллера: пустой файл исчезает, файл с Dto остаётся под своим именем.
func TestDeleteControllerDraft(t *testing.T) {
	_, rep, svc, written := makerShop(t)
	ctl, ep, dto, other := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	_, err := rep.PutController(svc.Id(), ctl, models.ControllerValues{Name: "order", Path: "bad"}, PutDraft)
	require.NoError(t, err)
	_, err = rep.PutEndpoint(ctl, ep, models.EndpointValues{Name: "get"}, PutDraft)
	require.NoError(t, err)
	_, err = rep.PutEndpoint(written.Id(), other, models.EndpointValues{Name: "list"}, PutDraft)
	require.NoError(t, err)
	file := fileId(t, rep, models.SectionRequest, "order")
	_, err = rep.PutDto(file, dto, models.DtoValues{Name: "tag"}, PutDraft)
	require.NoError(t, err)

	assert.True(t, rep.DeleteDraft(ctl))
	assert.False(t, rep.DeleteDraft(ctl))
	assert.Nil(t, rep.EndpointDraft(ep))
	assert.NotNil(t, rep.EndpointDraft(other), "чужие черновики остаются")
	assert.Equal(t, []string{"item"}, fileNames(sectionFiles(t, rep, models.SectionResponse)))
	kept := fileNode(t, rep, models.SectionRequest, "order")
	assert.Equal(t, uuid.Nil, kept.Values.Owner)
	require.Len(t, kept.Dtos, 1)

	assert.True(t, rep.DeleteDraft(file))
	assert.Nil(t, rep.DtoDraft(dto), "Dto удалённого файла удалены")
}

// Отказ в строгом создании контроллера не оставляет его файлов.
func TestStrictControllerLeavesNoFiles(t *testing.T) {
	dir, rep, svc, _ := makerShop(t)
	_, err := rep.PutController(svc.Id(), uuid.New(), models.ControllerValues{Name: "request"}, PutStrict)
	assertHTTPStatus(t, err, 400)
	assert.Equal(t, []string{"item"}, fileNames(sectionFiles(t, rep, models.SectionRequest)))

	// ошибка записи: на месте файла — папка
	require.NoError(t, os.Mkdir(filepath.Join(dir, apiDir, "request/goods.go"), 0o755))
	_, err = rep.PutController(svc.Id(), uuid.New(), models.ControllerValues{Name: "goods"}, PutStrict)
	require.Error(t, err)
	assert.Equal(t, []string{"item"}, fileNames(sectionFiles(t, rep, models.SectionRequest)))
}

// Другой файл у Dto — перенос: id, поля и фабрика те же; ошибка переноса видна под полем.
func TestDtoMovesToFile(t *testing.T) {
	dir, rep, _, _ := makerShop(t)
	from, to := fileId(t, rep, models.SectionRequest, "item"), mustPutFile(t, rep, models.SectionRequest, "other")
	dto := mustPutDto(t, rep, from, "tag")
	field := mustPutField(t, rep, dto, "label", scalarType("string"))

	// вместе с неготовым именем перенос ждёт, но виден в дереве
	_, err := rep.PutDto(to, dto, models.DtoValues{}, PutUpdate)
	require.NoError(t, err)
	assert.Empty(t, fileNode(t, rep, models.SectionRequest, "item").Dtos)
	assert.Equal(t, dto, fileNode(t, rep, models.SectionRequest, "other").Dtos[0].Id)

	require.NoError(t, os.Rename(filepath.Join(dir, apiDir, "request/other_factory.go"), filepath.Join(dir, "x")))
	require.NoError(t, rep.Reload())
	node := fileNode(t, rep, models.SectionRequest, "other")
	require.Len(t, node.Dtos, 1, "перенос пережил перечитывание")
	errs, err := rep.PutDto(uuid.Nil, node.Dtos[0].Id, models.DtoValues{Name: "label"}, PutUpdate)
	require.NoError(t, err)
	assert.Equal(t, []string{"file_id"}, errorNames(errs))
	assert.Contains(t, readText(t, filepath.Join(dir, apiDir, "request/item.go")), "type Tag struct")

	require.NoError(t, os.Rename(filepath.Join(dir, "x"), filepath.Join(dir, apiDir, "request/other_factory.go")))
	require.NoError(t, rep.Reload())
	node = fileNode(t, rep, models.SectionRequest, "other")
	errs, err = rep.PutDto(node.Id, node.Dtos[0].Id, models.DtoValues{Name: "label"}, PutUpdate)
	require.NoError(t, err)
	assert.Empty(t, errs)
	assert.NotContains(t, readText(t, filepath.Join(dir, apiDir, "request/item.go")), "struct")
	assert.Contains(t, readText(t, filepath.Join(dir, apiDir, "request/other.go")), "type Label struct")
	assert.Contains(t, readText(t, filepath.Join(dir, apiDir, "request/other_factory.go")), "func NewLabel()")
	moved := fileNode(t, rep, models.SectionRequest, "other").Dtos
	require.Len(t, moved, 1)
	assert.Equal(t, node.Dtos[0].Id, moved[0].Id)
	require.Len(t, moved[0].Fields, 1)
	assert.NotEqual(t, field, uuid.Nil)

	_, err = rep.PutDto(fileId(t, rep, models.SectionResponse, "item"), moved[0].Id, models.DtoValues{Name: "label"}, PutUpdate)
	assertHTTPStatus(t, err, 400)
	assert.Nil(t, rep.DtoDraft(moved[0].Id), "файл другого раздела отклонён до черновика")
}

// Уникальность имён учитывает записанное и черновики во всём разделе; разделы независимы.
func TestApiNamesInContext(t *testing.T) {
	_, rep, svc, ctl := makerShop(t)
	req, resp := fileId(t, rep, models.SectionRequest, "item"), fileId(t, rep, models.SectionResponse, "item")
	other := mustPutFile(t, rep, models.SectionRequest, "other")
	tag := mustPutDto(t, rep, req, "tag")
	// переименование ждёт: заняты и прежнее, и новое имя
	rep.dtoDrafts.save(tag, req, models.DtoValues{Name: "label"})
	rep.fileDrafts.save(uuid.New(), svc.Id(), models.DtoFileValues{Section: models.SectionRequest, Name: "draft"})
	rep.endpointDrafts.save(uuid.New(), ctl.Id(), models.EndpointValues{Name: "get"})

	rep.dtoDrafts.save(uuid.New(), resp, models.DtoValues{Name: "answer"})
	dtoErrs := func(file, id uuid.UUID, name string) []string {
		errs, err := rep.DtoErrors(file, id, models.DtoValues{Name: name})
		require.NoError(t, err)
		return errorTexts(errs)
	}
	assert.Equal(t, []string{"name: Dto 'tag' already exists in request"}, dtoErrs(other, uuid.New(), "tag"))
	assert.Equal(t, []string{"name: Dto 'label' already exists in request"}, dtoErrs(other, uuid.New(), "label"))
	assert.Equal(t, []string{"name: name 'new_label' conflicts with the factory of Dto 'label'"}, dtoErrs(other, uuid.New(), "new_label"))
	assert.Empty(t, dtoErrs(resp, uuid.New(), "tag"))
	assert.Empty(t, dtoErrs(req, uuid.New(), "answer"))
	assert.Empty(t, dtoErrs(req, tag, "label"), "своё имя не занято")

	fileErrs := func(section models.Section, name string) []string {
		errs, err := rep.DtoFileErrors(svc.Id(), uuid.New(), models.DtoFileValues{Section: section, Name: name})
		require.NoError(t, err)
		return errorTexts(errs)
	}
	assert.Equal(t, []string{"name: file 'other' already exists in request"}, fileErrs(models.SectionRequest, "other"))
	assert.Equal(t, []string{"name: file 'draft' already exists in request"}, fileErrs(models.SectionRequest, "draft"))
	assert.Empty(t, fileErrs(models.SectionResponse, "other"))
	assert.Empty(t, fileErrs(models.SectionResponse, "draft"))

	errs, err := rep.EndpointErrors(ctl.Id(), uuid.New(), models.EndpointValues{Name: "get", Method: "GET"})
	require.NoError(t, err)
	assert.Equal(t, []string{"name: endpoint 'get' already exists"}, errorTexts(errs))

	mustPutField(t, rep, tag, "id", scalarType("int"))
	rep.fieldDrafts.save(uuid.New(), tag, models.FieldValues{Name: "title"})
	for _, name := range []string{"id", "title"} {
		errs, err := rep.FieldErrorsOf(tag, uuid.New(), models.FieldValues{Name: name, Type: scalarType("int")})
		require.NoError(t, err)
		assert.Equal(t, []string{"name: field '" + name + "' already exists"}, errorTexts(errs))
	}
}

// Круг, который замыкают черновики: ошибка у поля-черновика, записанное поле чистое.
func TestRecursionInContext(t *testing.T) {
	_, rep, _, _ := makerShop(t)
	file := fileId(t, rep, models.SectionResponse, "item")
	a, b, c := mustPutDto(t, rep, file, "a"), mustPutDto(t, rep, file, "b"), mustPutDto(t, rep, file, "c")
	ab := mustPutField(t, rep, a, "b", object(b))
	bc, ca := uuid.New(), uuid.New()
	_, err := rep.PutField(b, bc, models.FieldValues{Type: object(c)}, PutDraft)
	require.NoError(t, err)

	errs, err := rep.PutField(c, ca, models.FieldValues{Name: "a", Type: object(a)}, PutDraft)
	require.NoError(t, err)
	const text = "dto_id: Dto 'c' contains itself: make the field array or optional"
	assert.Equal(t, []string{text}, errorTexts(errs))
	written, err := rep.Field(ab)
	require.NoError(t, err)
	v, err := written.Values()
	require.NoError(t, err)
	errs, err = rep.FieldErrorsOf(a, ab, v)
	require.NoError(t, err)
	assert.Empty(t, errs)

	// правка записанного поля снимает ошибку черновика: круг через optional допустим
	loose := object(b)
	loose.Optional = true
	errs, err = rep.PutField(uuid.Nil, ab, models.FieldValues{Type: loose}, PutUpdate)
	require.NoError(t, err)
	assert.Equal(t, []string{"name: required"}, errorTexts(errs))
	_, err = rep.PutField(uuid.Nil, ab, models.FieldValues{Name: "b", Type: object(b)}, PutUpdate)
	require.NoError(t, err)

	errs, err = rep.PutField(uuid.Nil, ca, models.FieldValues{Name: "a", Type: typeconv.FieldType{Name: typeconv.Object, Dto: a, Optional: true}}, PutUpdate)
	require.NoError(t, err)
	assert.Empty(t, errs)
	errs, err = rep.PutField(uuid.Nil, bc, models.FieldValues{Name: "c", Type: object(c)}, PutUpdate)
	require.NoError(t, err)
	assert.Empty(t, errs)

	self := uuid.New()
	_, err = rep.PutField(a, self, models.FieldValues{Name: "self", Type: object(a)}, PutStrict)
	assertHTTPStatus(t, err, 400)
	errs, err = rep.PutField(c, uuid.New(), models.FieldValues{Name: "b", Type: object(b)}, PutDraft)
	require.NoError(t, err)
	assert.Equal(t, []string{text}, errorTexts(errs), "круг только из записанных полей")
}

// Сервис без API (№47): операции отклоняются до черновика, папка не меняется.
func TestServiceWithoutApi(t *testing.T) {
	dir, rep, _, _ := makerShop(t)
	draft := uuid.New()
	_, err := rep.PutController(serviceIdOf(t, mustTree(t, rep)), draft, models.ControllerValues{Name: "order", Path: "bad"}, PutDraft)
	require.NoError(t, err)
	require.NoError(t, os.Remove(filepath.Join(dir, apiDir, "controller/di.go")))
	require.NoError(t, rep.Reload())
	node := mustTree(t, rep).Services[0]
	assert.False(t, node.Caps.Api)

	ctl, file := uuid.New(), uuid.New()
	_, err = rep.PutController(node.Id, ctl, models.ControllerValues{Name: "goods"}, PutDraft)
	assertHTTPStatus(t, err, 400)
	assert.Nil(t, rep.ControllerDraft(ctl))
	_, err = rep.PutDtoFile(node.Id, file, models.DtoFileValues{Section: models.SectionRequest, Name: "goods"}, PutDraft)
	assertHTTPStatus(t, err, 400)
	assert.Nil(t, rep.DtoFileDraft(file))

	// черновики, сделанные до пропажи API, другим записям не мешают
	rep.ControllerDraft(draft).Values.Path = ""
	errs, err := rep.PutService(node.Id, models.ServiceValues{Name: "store"}, PutUpdate)
	require.NoError(t, err)
	assert.Empty(t, errs)
}

// Типы из кода, которых нет в разделе, — ошибки полей; правка имени не заменяет их молча.
func TestUnknownTypes(t *testing.T) {
	dir, rep, _, ctl := makerShop(t)
	dto := mustPutDto(t, rep, fileId(t, rep, models.SectionRequest, "item"), "tag")
	label := mustPutDto(t, rep, fileId(t, rep, models.SectionRequest, "item"), "label")
	mustPutField(t, rep, dto, "label", object(label))
	_, err := rep.PutEndpoint(ctl.Id(), uuid.New(), models.EndpointValues{Name: "get", Method: "GET", Request: dto}, PutStrict)
	require.NoError(t, err)
	epPath, reqPath := filepath.Join(dir, apiDir, "controller/item/get.go"), filepath.Join(dir, apiDir, "request/item.go")
	for path, types := range map[string][2]string{epPath: {"request.Tag", "request.Other"}, reqPath: {"Label Label", "Label Other"}} {
		text := readText(t, path)
		require.Contains(t, text, types[0])
		require.NoError(t, os.WriteFile(path, []byte(strings.ReplaceAll(text, types[0], types[1])), 0o644))
	}
	require.NoError(t, rep.Reload())

	ep := mustTree(t, rep).Services[0].Controllers[0].Endpoints[0]
	assert.Equal(t, []string{"request_id: unknown type 'request.Other'"}, errorTexts(ep.Errors))
	field := fileNode(t, rep, models.SectionRequest, "item").Dtos[1].Fields[0]
	assert.Equal(t, []string{"type: field 'label': unknown type 'Other'"}, errorTexts(field.Errors))

	errs, err := rep.PutEndpoint(uuid.Nil, ep.Id, models.EndpointValues{Name: "load", Method: "GET"}, PutUpdate)
	require.NoError(t, err)
	assert.Equal(t, []string{"request_id"}, errorNames(errs))
	assert.Contains(t, readText(t, epPath), "request.Other")
	newDto := fileNode(t, rep, models.SectionRequest, "item").Dtos[1].Id
	errs, err = rep.PutEndpoint(uuid.Nil, ep.Id, models.EndpointValues{Name: "get", Method: "GET", Request: newDto}, PutUpdate)
	require.NoError(t, err)
	assert.Empty(t, errs)
	assert.Contains(t, readText(t, epPath), "request.Tag")
}

// Поле записанного Dto меняется; очищенный тип — черновик поверх записи, файл прежний.
func TestFieldUpdate(t *testing.T) {
	dir, rep, _, _ := makerShop(t)
	dto := mustPutDto(t, rep, fileId(t, rep, models.SectionRequest, "item"), "tag")
	field := mustPutField(t, rep, dto, "title", scalarType("string"))
	path := filepath.Join(dir, apiDir, "request/item.go")

	errs, err := rep.PutField(uuid.Nil, field, models.FieldValues{Name: "title", Type: scalarType("int"), Sources: []string{"header"}}, PutUpdate)
	require.NoError(t, err)
	assert.Empty(t, errs)
	assert.Regexp(t, "Title +int +`header:\"Title\"", readText(t, path))
	errs, err = rep.PutField(uuid.Nil, field, models.FieldValues{Name: "title"}, PutUpdate)
	require.NoError(t, err)
	assert.Equal(t, []string{"type: required"}, errorTexts(errs))
	node := fileNode(t, rep, models.SectionRequest, "item").Dtos[0].Fields[0]
	assert.True(t, node.Draft)
	assert.Equal(t, models.SectionRequest, node.Values.Section)
	assert.Equal(t, "int", node.Saved.Type.Name)
	assert.Regexp(t, "Title +int", readText(t, path))

	_, err = rep.PutField(uuid.Nil, uuid.New(), models.FieldValues{}, PutUpdate)
	assertHTTPStatus(t, err, 404)
	_, err = rep.PutField(uuid.New(), uuid.New(), models.FieldValues{}, PutDraft)
	assertHTTPStatus(t, err, 404)
}

// Файл переименовывается вместе с файлом фабрик; раздел не меняется.
func TestDtoFileRename(t *testing.T) {
	dir, rep, svc, _ := makerShop(t)
	file := mustPutFile(t, rep, models.SectionRequest, "other")
	errs, err := rep.PutDtoFile(uuid.Nil, file, models.DtoFileValues{Name: "common"}, PutUpdate)
	require.NoError(t, err)
	assert.Empty(t, errs)
	assert.FileExists(t, filepath.Join(dir, apiDir, "request/common_factory.go"))
	assert.NoFileExists(t, filepath.Join(dir, apiDir, "request/other.go"))
	assert.Equal(t, []string{"common", "item"}, fileNames(sectionFiles(t, rep, models.SectionRequest)), "по имени")
	_, err = rep.PutDtoFile(uuid.Nil, file, models.DtoFileValues{}, PutUpdate)
	require.NoError(t, err)
	assert.Equal(t, models.SectionRequest, rep.DtoFileDraft(file).Values.Section)
	assert.Equal(t, "common", fileSaved(t, rep, file))
	assert.Len(t, sectionFiles(t, rep, models.SectionRequest), 2)
	_, err = rep.PutDtoFile(svc.Id(), uuid.New(), models.DtoFileValues{Section: "dto", Name: "x"}, PutDraft)
	assertHTTPStatus(t, err, 400)
}

func fileSaved(t *testing.T, rep *Repositories, id uuid.UUID) string {
	t.Helper()
	for _, f := range sectionFiles(t, rep, models.SectionRequest) {
		if f.Id == id {
			return f.Saved.Name
		}
	}
	return ""
}

// Черновик Dto можно перенести, пока он не записан.
func TestDraftDtoChangesFile(t *testing.T) {
	_, rep, _, _ := makerShop(t)
	from, to := fileId(t, rep, models.SectionRequest, "item"), mustPutFile(t, rep, models.SectionRequest, "other")
	dto := uuid.New()
	_, err := rep.PutDto(from, dto, models.DtoValues{}, PutDraft)
	require.NoError(t, err)
	_, err = rep.PutDto(to, dto, models.DtoValues{Name: "tag"}, PutUpdate)
	require.NoError(t, err)
	assert.Empty(t, fileNode(t, rep, models.SectionRequest, "item").Dtos)
	require.Len(t, fileNode(t, rep, models.SectionRequest, "other").Dtos, 1)
}

// Запись файла приводит имя типа к виду maker (UserDTO → UserDto); при переносе ссылки из других
// файлов следуют за ним.
func TestMoveKeepsReferences(t *testing.T) {
	dir, rep, _, _ := makerShop(t)
	item := fileId(t, rep, models.SectionRequest, "item")
	holder := mustPutDto(t, rep, mustPutFile(t, rep, models.SectionRequest, "holder"), "holder")
	mustPutFile(t, rep, models.SectionRequest, "other")
	mustPutField(t, rep, holder, "user", object(mustPutDto(t, rep, item, "user_dto")))
	path := func(name string) string { return filepath.Join(dir, apiDir, "request", name) }
	for _, name := range []string{"item.go", "item_factory.go", "holder.go"} {
		require.NoError(t, os.WriteFile(path(name), []byte(strings.ReplaceAll(readText(t, path(name)), "UserDto", "UserDTO")), 0o644))
	}
	require.NoError(t, rep.Reload())
	dto := fileNode(t, rep, models.SectionRequest, "item").Dtos[0]
	errs, err := rep.PutDto(fileId(t, rep, models.SectionRequest, "other"), dto.Id, dto.Values, PutUpdate)
	require.NoError(t, err)
	assert.Empty(t, errs)
	assert.Contains(t, readText(t, path("other.go")), "type UserDto struct")
	assert.Regexp(t, "User +UserDto ", readText(t, path("holder.go")))
}

// Черновик поверх записанного контроллера файлов не создаёт.
func TestControllerEditAddsNoFiles(t *testing.T) {
	_, rep, _, ctl := makerShop(t)
	_, err := rep.PutController(uuid.Nil, ctl.Id(), models.ControllerValues{Name: "goods", Path: "bad"}, PutUpdate)
	require.NoError(t, err)
	assert.Equal(t, []string{"item"}, fileNames(sectionFiles(t, rep, models.SectionRequest)))
}

// Путь черновика endpoint, выведенный из имени, следует за именем.
func TestEndpointDraftPathFollowsName(t *testing.T) {
	_, rep, _, ctl := makerShop(t)
	ep := uuid.New()
	for _, name := range []string{"get", "load"} {
		_, err := rep.PutEndpoint(ctl.Id(), ep, models.EndpointValues{Name: name, Path: "/get"}, PutDraft)
		require.NoError(t, err)
	}
	assert.Equal(t, "/load", rep.EndpointDraft(ep).Values.Path)
}

// Черновик сервиса в наборе без API — тот же отказ.
func TestServiceDraftWithoutApi(t *testing.T) {
	tpl, err := template.New(fstest.MapFS{"plain/{!service-name}/main.go.t": {Data: []byte("package main\n")}}, "plain")
	require.NoError(t, err)
	dir := t.TempDir()
	node, err := maker.New(tpl, dir)
	require.NoError(t, err)
	rep := New(models.TemplateSet{Name: "plain", Template: tpl, Node: node, SrcDir: dir})
	svc, file := uuid.New(), uuid.New()
	_, err = rep.PutService(svc, models.ServiceValues{}, PutDraft)
	require.NoError(t, err)
	_, err = rep.PutDtoFile(svc, file, models.DtoFileValues{Section: models.SectionRequest, Name: "x"}, PutDraft)
	assertHTTPStatus(t, err, 400)
	assert.Nil(t, rep.DtoFileDraft(file))
}

// Разделы второго сервиса не видны: те же имена свободны, чужой Dto и чужой файл не выбрать.
func TestServicesAreIsolated(t *testing.T) {
	_, rep, _, _ := makerShop(t)
	file := fileId(t, rep, models.SectionRequest, "item")
	tag := mustPutDto(t, rep, file, "tag")
	svc, other, dto := uuid.New(), uuid.New(), uuid.New()
	_, err := rep.PutService(svc, models.ServiceValues{}, PutDraft)
	require.NoError(t, err)
	_, err = rep.PutDtoFile(svc, other, models.DtoFileValues{Section: models.SectionRequest, Name: "item"}, PutDraft)
	require.NoError(t, err)
	errs, err := rep.PutDto(other, dto, models.DtoValues{Name: "tag"}, PutDraft)
	require.NoError(t, err)
	assert.Empty(t, errs)
	errs, err = rep.DtoErrors(file, tag, models.DtoValues{Name: "tag"})
	require.NoError(t, err)
	assert.Empty(t, errs)

	errs, err = rep.PutField(dto, uuid.New(), models.FieldValues{Name: "x", Type: object(tag)}, PutDraft)
	require.NoError(t, err)
	assert.Equal(t, []string{"dto_id: Dto is not found in request"}, errorTexts(errs))
	_, err = rep.PutDto(file, dto, models.DtoValues{Name: "tag"}, PutUpdate)
	assertHTTPStatus(t, err, 400)
}

// Круг, написанный в коде руками, исправляется правкой самого поля.
func TestFixWrittenRecursion(t *testing.T) {
	dir, rep, _, _ := makerShop(t)
	dto := mustPutDto(t, rep, fileId(t, rep, models.SectionRequest, "item"), "tree")
	loose := object(dto)
	loose.Optional = true
	mustPutField(t, rep, dto, "parent", loose)
	path := filepath.Join(dir, apiDir, "request/item.go")
	require.NoError(t, os.WriteFile(path, []byte(strings.ReplaceAll(readText(t, path), "*Tree", "Tree")), 0o644))
	require.NoError(t, rep.Reload())
	node := fileNode(t, rep, models.SectionRequest, "item").Dtos[0]
	assert.Equal(t, []string{"dto_id"}, errorNames(node.Fields[0].Errors))

	loose.Dto = node.Id
	errs, err := rep.PutField(uuid.Nil, node.Fields[0].Id, models.FieldValues{Name: "parent", Type: loose}, PutUpdate)
	require.NoError(t, err)
	assert.Empty(t, errs)
	assert.Contains(t, readText(t, path), "*Tree")
}
