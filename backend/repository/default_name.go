package repository

import (
	"github.com/google/uuid"
	"github.com/vologzhan/maker-common/strcase"
	"github.com/vologzhan/maker-gui/backend/models"
)

// defaultNames — узлы с именем по умолчанию (FAQ 4, 6): живут в памяти до
// перезапуска. Ключ — id узла, поэтому переименование предков отметку не ломает.
// Перечитывание исходников меняет id: перед ним отметки переводятся в пути имён
// (pending), а при регистрации новых моделей пути переводятся обратно в id.
type defaultNames struct {
	ids     map[uuid.UUID]bool
	pending map[string]bool
}

// SetDefaultName отмечает узел как узел с именем по умолчанию или снимает отметку.
func (r *Repository) SetDefaultName(id uuid.UUID, isDefault bool) {
	if isDefault {
		r.defaults.ids[id] = true
		return
	}
	delete(r.defaults.ids, id)
}

// DefaultName — у узла имя по умолчанию.
func (r *Repository) DefaultName(id uuid.UUID) bool {
	return r.defaults.ids[id]
}

// rememberDefaultPaths переводит отметки прочитанных моделей в пути имён;
// отметки черновиков (их id не меняются) остаются как есть.
func (r *Repository) rememberDefaultPaths() {
	for id := range r.defaults.ids {
		if path, ok := r.namePath(id); ok {
			r.defaults.pending[path] = true
			delete(r.defaults.ids, id)
		}
	}
}

// adoptDefault переносит отметку на модель, зарегистрированную после перечитывания.
func (r *Repository) adoptDefault(id uuid.UUID) {
	if len(r.defaults.pending) == 0 {
		return
	}
	if path, ok := r.namePath(id); ok && r.defaults.pending[path] {
		delete(r.defaults.pending, path)
		r.defaults.ids[id] = true
	}
}

// forgetDefaultPaths забывает пути, которые не нашлись после перечитывания.
func (r *Repository) forgetDefaultPaths() {
	clear(r.defaults.pending)
}

// namePath — путь узла: набор шаблонов и имена от сервиса с видами узлов.
func (r *Repository) namePath(id uuid.UUID) (string, bool) {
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
	if e, ok := r.endpoints[id]; ok {
		return endpointPath(e), true
	}
	if d, ok := r.dtos[id]; ok {
		return dtoPath(d), true
	}
	if f, ok := r.fields[id]; ok {
		parent := ""
		if f.Dto() != nil {
			parent = dtoPath(f.Dto())
		} else {
			parent = endpointPath(f.Endpoint())
		}
		return parent + step(string(f.Part()), f.Name()), true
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

func endpointPath(e *models.Endpoint) string {
	return controllerPath(e.Controller()) + step("endpoint", e.Name())
}

func dtoPath(d *models.Dto) string {
	return controllerPath(d.Controller()) + step("dto", d.Name())
}
