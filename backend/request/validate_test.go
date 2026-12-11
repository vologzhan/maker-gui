package request

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Имя сервиса — kebab-case (FAQ 5, 37): service, service-1; пустое — ошибка (FAQ 19).
func TestServiceNameIsKebab(t *testing.T) {
	for name, ok := range map[string]bool{
		"service":    true,
		"service-1":  true,
		"shop-2-api": true,
		"service_1":  false,
		"Service":    false,
		"-service":   false,
		"service-":   false,
		"1service":   false,
		"":           false, // имени по умолчанию нет (FAQ 19)
	} {
		assert.Equal(t, ok, ServiceCreate{Name: name}.Validate() == nil, "create %q", name)
		assert.Equal(t, ok, ServiceUpdate{Name: name}.Validate() == nil, "update %q", name)
	}
}

// Поле DTO: имя snake_case, часть request/response/dto; тип и источник могут быть
// пустыми (черновик), иначе тип — snake_case, источник — path/query/body.
func TestFieldFormat(t *testing.T) {
	valid := FieldCreate{Part: "request", Name: "created_at", Type: "time", Source: "body"}
	for name, tc := range map[string]struct {
		edit func(*FieldCreate)
		ok   bool
	}{
		"полное поле":          {func(*FieldCreate) {}, true},
		"черновик":             {func(f *FieldCreate) { f.Type, f.Source = "", "" }, true},
		"ссылка на DTO":        {func(f *FieldCreate) { f.Type = "item_tag" }, true},
		"часть dto":            {func(f *FieldCreate) { f.Part, f.Source = "dto", "" }, true},
		"имя не snake":         {func(f *FieldCreate) { f.Name = "CreatedAt" }, false},
		"пустое имя":           {func(f *FieldCreate) { f.Name = "" }, true},
		"неизвестная часть":    {func(f *FieldCreate) { f.Part = "body" }, false},
		"тип не snake":         {func(f *FieldCreate) { f.Type = "time.Time" }, false},
		"неизвестный источник": {func(f *FieldCreate) { f.Source = "header" }, false},
	} {
		create := valid
		tc.edit(&create)
		assert.Equal(t, tc.ok, create.Validate() == nil, "create: %s", name)
		if create.Part == valid.Part {
			update := FieldUpdate{Name: create.Name, Type: create.Type, Source: create.Source}
			assert.Equal(t, tc.ok, update.Validate() == nil, "update: %s", name)
		}
	}
}

// Имя DTO-типа — snake_case.
func TestDtoNameIsSnake(t *testing.T) {
	for name, ok := range map[string]bool{"tag": true, "item_tag": true, "Tag": false, "": true} {
		assert.Equal(t, ok, DtoCreate{Name: name}.Validate() == nil, "create %q", name)
		assert.Equal(t, ok, DtoUpdate{Name: name}.Validate() == nil, "update %q", name)
	}
}

// Колонка и endpoint: обязательные type и method могут быть пустыми (черновик),
// заполненные — проверяются.
func TestDraftableFormat(t *testing.T) {
	assert.NoError(t, AttributeCreate{NameDb: "title"}.Validate())
	assert.NoError(t, AttributeUpdate{NameDb: "title", Type: "text"}.Validate())
	assert.Error(t, AttributeCreate{NameDb: "Title"}.Validate())
	assert.NoError(t, AttributeUpdate{NameDb: ""}.Validate())

	assert.NoError(t, EndpointCreate{Name: "archive"}.Validate())
	assert.NoError(t, EndpointUpdate{Name: "archive", Method: "POST", Path: "/:id"}.Validate())
	assert.Error(t, EndpointCreate{Name: "archive", Method: "FETCH"}.Validate())
	assert.Error(t, EndpointUpdate{Name: "archive", Path: "no-slash"}.Validate())
	assert.Error(t, EndpointCreate{Name: "Archive"}.Validate())

	assert.NoError(t, EntityCreate{Name: "product"}.Validate())
	assert.Error(t, EntityUpdate{Name: "Product"}.Validate())
	assert.NoError(t, ControllerCreate{Name: "item"}.Validate())
	assert.NoError(t, ControllerUpdate{Name: "item", Path: "/api/item"}.Validate())
	assert.Error(t, ControllerUpdate{Name: "item", Path: "api"}.Validate())
}

// Имя таблицы, контроллера и endpoint обязательно (FAQ 19); у DTO-типа, поля и
// колонки пустое — имя по умолчанию.
func TestNameRequired(t *testing.T) {
	assert.Error(t, EntityCreate{Name: "", LinkTables: []string{"user", "tag"}}.Validate())
	assert.Error(t, EntityUpdate{}.Validate())
	assert.Error(t, ControllerCreate{Path: "/api/item"}.Validate())
	assert.Error(t, ControllerUpdate{Path: "/api/item"}.Validate())
	assert.Error(t, EndpointCreate{Method: "GET", Path: "/"}.Validate())
	assert.Error(t, EndpointUpdate{Method: "GET", Path: "/"}.Validate())

	assert.NoError(t, DtoCreate{}.Validate())
	assert.NoError(t, FieldUpdate{}.Validate())
	assert.NoError(t, AttributeCreate{}.Validate())
}

// Имя связи — экспортируемый идентификатор Go (FAQ 45); пустое — автоимя.
func TestRelationNameIsGoExported(t *testing.T) {
	for name, ok := range map[string]bool{
		"Children": true,
		"Up2":      true,
		"":         true,
		"children": false,
		"Parent_1": false,
		"2Parent":  false,
		"Par ent":  false,
	} {
		assert.Equal(t, ok, RelationUpdate{Name: name}.Validate() == nil, "name %q", name)
	}
}
