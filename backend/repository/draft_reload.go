package repository

import (
	"github.com/google/uuid"
	"github.com/vologzhan/maker-common/strcase"
	"github.com/vologzhan/maker-gui/models"
)

// draftLink — ссылка черновика на узел (его id или id родителя) и отметка потери черновика.
type draftLink struct {
	id   *uuid.UUID
	lost *bool
}

// Перечитывание исходников меняет id прочитанных узлов. Перед ним ссылки черновиков на
// записанные узлы переводятся в пути имён (reloadLinks), при регистрации новых моделей —
// обратно в id; ссылки, не нашедшие узла, теряют черновик (FAQ 8). Ссылки на черновики
// не меняются: id черновиков перечитывание не трогает.

// beforeReload переводит ссылки черновиков в пути имён.
// Во время записи пути берутся из снимка до мутации (writeLinks): после неудачной записи
// дерево движка уже несёт новые имена, а с диска прочитаются старые.
func (r *Repositories) beforeReload() {
	links := r.writeLinks
	r.writeLinks = nil
	if links == nil {
		links = r.draftPaths()
	}
	for path, list := range links {
		r.reloadLinks[path] = append(r.reloadLinks[path], list...)
	}
}

// draftPaths — ссылки черновиков на прочитанные модели по путям имён.
func (r *Repositories) draftPaths() map[string][]draftLink {
	out := map[string][]draftLink{}
	add := func(l draftLink) {
		if path, ok := r.namePath(*l.id); ok {
			out[path] = append(out[path], l)
		}
	}
	for _, store := range r.draftStores() {
		store.links(add)
	}
	// потерянная связующая колонка не теряет черновик таблицы: её отсутствие — ошибка поля
	for _, d := range r.entityDrafts.items {
		for i := range d.Values.LinkColumns {
			add(draftLink{&d.Values.LinkColumns[i], new(bool)})
		}
	}
	// то же у ссылок на Dto: потерянная остаётся ошибкой поля
	for _, d := range r.fieldDrafts.items {
		add(draftLink{&d.Values.Type.Dto, new(bool)})
	}
	for _, d := range r.endpointDrafts.items {
		add(draftLink{&d.Values.Request, new(bool)})
		add(draftLink{&d.Values.Response, new(bool)})
	}
	return out
}

// adoptDraftLinks переводит ссылки с пути модели, зарегистрированной после перечитывания, на её id.
func (r *Repositories) adoptDraftLinks(id uuid.UUID) {
	if len(r.reloadLinks) == 0 {
		return
	}
	path, ok := r.namePath(id)
	if !ok {
		return
	}
	for _, l := range r.reloadLinks[path] {
		*l.id = id
	}
	delete(r.reloadLinks, path)
}

// loseUnresolvedLinks отмечает потерянными черновики, чьи ссылки не нашли узла после перечитывания.
func (r *Repositories) loseUnresolvedLinks() {
	for _, links := range r.reloadLinks {
		for _, l := range links {
			*l.lost = true
		}
	}
	clear(r.reloadLinks)
}

// namePath — путь узла: набор шаблонов и имена от сервиса с видами узлов.
func (r *Repositories) namePath(id uuid.UUID) (string, bool) {
	if s, ok := r.services[id]; ok {
		return servicePath(s), true
	}
	if e, ok := r.entities[id]; ok {
		return entityPath(e), true
	}
	if a, ok := r.attributes[id]; ok {
		return entityPath(a.Entity()) + step("attribute", a.NameDb()), true
	}
	if c, ok := r.controllers[id]; ok {
		return controllerPath(c), true
	}
	if c, ok := r.clients[id]; ok {
		return clientPath(c), true
	}
	if e, ok := r.endpoints[id]; ok {
		return endpointPath(e), true
	}
	if f, ok := r.files[id]; ok {
		return filePath(f), true
	}
	if d, ok := r.dtos[id]; ok {
		return dtoPath(d), true
	}
	if f, ok := r.fields[id]; ok {
		return dtoPath(f.Dto()) + step("field", f.Name()), true
	}

	return "", false
}

func step(kind, name string) string { return "/" + kind + ":" + strcase.ToKebab(name) }

func servicePath(s *models.Service) string {
	return s.Root().Name() + step("service", s.Name())
}

func entityPath(e *models.Entity) string {
	return servicePath(e.Service()) + step("entity", e.Name())
}

func controllerPath(c *models.Controller) string {
	return servicePath(c.Service()) + step("controller", c.Name())
}

func clientPath(c *models.Client) string {
	return servicePath(c.Service()) + step("client", c.Name())
}

func endpointPath(e *models.Endpoint) string {
	if e.Client() != nil {
		return clientPath(e.Client()) + step("endpoint", e.Name())
	}

	return controllerPath(e.Controller()) + step("endpoint", e.Name())
}

// areaPath — путь сервиса или клиента, которому принадлежит файл f.
func areaPath(f *models.DtoFile) string {
	if f.Client() != nil {
		return clientPath(f.Client())
	}

	return servicePath(f.Service())
}

func filePath(f *models.DtoFile) string {
	return areaPath(f) + step(string(f.Section()), f.Name())
}

// dtoPath — без файла: имя Dto одно на раздел области (№37), поэтому ссылки переживают и перенос вручную.
func dtoPath(d *models.Dto) string {
	return areaPath(d.File()) + step(string(d.Section())+"-dto", d.Name())
}
