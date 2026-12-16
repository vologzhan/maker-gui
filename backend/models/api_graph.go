package models

import (
	"slices"

	"github.com/google/uuid"
)

// ApiGraph — снимок области API (раздел сервиса или ручной клиент) для списков окна: записанное и черновики вместе.
// Ссылки — id. Name — записанное имя, у незаписанного — из черновика; Draft — есть черновик.
// Порядок узлов задаёт порядок строк, поэтому от чтения к чтению он один и тот же.
type ApiGraph struct {
	Service     string
	Controllers []ApiController
	Endpoints   []ApiEndpoint
	Files       []ApiFile
	Dtos        []ApiDto
	Fields      []ApiField
}

// ApiController — контроллер снимка. Unsaved — ещё не записан: одноимённый файл станет его файлом только
// при записи (№38), до неё с контроллером связаны лишь файлы с его Owner. Client — это ручной клиент:
// методы лежат прямо в нём, автоимена Dto — по одному имени метода.
type ApiController struct {
	Id      uuid.UUID
	Name    string
	Draft   bool
	Unsaved bool
	Client  bool
}

// ApiEndpoint — endpoint снимка. Dtos — выбранные Dto обоих разделов, записанные и из черновика.
// HandlerChanged и HttpNameTaken — одноимённые методы Endpoint.
type ApiEndpoint struct {
	Id             uuid.UUID
	Controller     uuid.UUID
	Name           string
	Dtos           []uuid.UUID
	Draft          bool
	HandlerChanged bool
	HttpNameTaken  bool
}

// ApiFile — файл Dto. Owner — черновик контроллера, за именем которого следует файл; uuid.Nil — нет.
type ApiFile struct {
	Id      uuid.UUID
	Section Section
	Name    string
	Owner   uuid.UUID
	Draft   bool
}

// ApiDto — Dto снимка. FactoryChanged — метод Dto, MethodFiles — Service.FactoryMethods.
type ApiDto struct {
	Id             uuid.UUID
	File           uuid.UUID
	Name           string
	Draft          bool
	FactoryChanged bool
	MethodFiles    []string
}

// ApiField — поле Dto; Dtos — Dto его типа object, записанного и из черновика.
type ApiField struct {
	Id    uuid.UUID
	Dto   uuid.UUID
	Name  string
	Dtos  []uuid.UUID
	Draft bool
}

type idSet map[uuid.UUID]bool

func (s idSet) any(ids []uuid.UUID) bool {
	return slices.ContainsFunc(ids, func(id uuid.UUID) bool { return s[id] })
}

func (g ApiGraph) controller(id uuid.UUID) ApiController {
	return byId(g.Controllers, id, func(c ApiController) uuid.UUID { return c.Id })
}

func (g ApiGraph) endpoint(id uuid.UUID) ApiEndpoint {
	return byId(g.Endpoints, id, func(e ApiEndpoint) uuid.UUID { return e.Id })
}

func (g ApiGraph) file(id uuid.UUID) ApiFile {
	return byId(g.Files, id, func(f ApiFile) uuid.UUID { return f.Id })
}

func (g ApiGraph) dto(id uuid.UUID) ApiDto {
	return byId(g.Dtos, id, func(d ApiDto) uuid.UUID { return d.Id })
}

// byId — узел id; нулевой, если такого нет.
func byId[T any](items []T, id uuid.UUID, idOf func(T) uuid.UUID) T {
	for _, item := range items {
		if idOf(item) == id {
			return item
		}
	}
	var none T

	return none
}

// groups — файлы Dto контроллера: его имени (№22) или следующие за его черновиком.
func (g ApiGraph) groups(c ApiController) []ApiFile {
	var out []ApiFile
	for _, f := range g.Files {
		if f.Owner == c.Id || !c.Unsaved && c.Name != "" && f.Name == SnakeName(c.Name) {
			out = append(out, f)
		}
	}

	return out
}

// dtosOf — Dto файла.
func (g ApiGraph) dtosOf(file uuid.UUID) idSet {
	out := idSet{}
	for _, d := range g.Dtos {
		if d.File == file {
			out[d.Id] = true
		}
	}

	return out
}

// sectionNames — имена Dto раздела section, кроме self.
func (g ApiGraph) sectionNames(section Section, self uuid.UUID) []string {
	var out []string
	for _, d := range g.Dtos {
		if d.Id != self && g.file(d.File).Section == section {
			out = append(out, d.Name)
		}
	}

	return out
}

// holders — Dto, которые содержат ids прямо или через другие Dto; сами ids не входят.
func (g ApiGraph) holders(ids idSet) idSet {
	out := idSet{}
	for changed := true; changed; {
		changed = false
		for _, f := range g.Fields {
			if !ids[f.Dto] && !out[f.Dto] && (ids.any(f.Dtos) || out.any(f.Dtos)) {
				out[f.Dto], changed = true, true
			}
		}
	}

	return out
}

// Тексты строк: у Dto, файлов и полей — с разделом, имена в Request и Response могут совпадать.

func (g ApiGraph) endpointText(e ApiEndpoint) string {
	return g.controller(e.Controller).Name + " / " + e.Name
}

func (g ApiGraph) dtoText(d ApiDto) string {
	return string(g.file(d.File).Section) + " / " + d.Name
}

func (g ApiGraph) fieldText(f ApiField) string {
	return g.dtoText(g.dto(f.Dto)) + " / " + f.Name
}

func fileText(f ApiFile) string { return string(f.Section) + " / " + f.Name }
