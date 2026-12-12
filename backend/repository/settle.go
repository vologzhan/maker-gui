package repository

import (
	"errors"
	"slices"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/backend/models"
)

// Запись черновиков (FAQ 2, 6, 7): put сохраняет значения узла в черновик, settle в цикле
// до неподвижной точки пишет на диск каждый черновик, у которого родитель записан и нет
// ошибок, — так каскадом пишутся дети. Ошибки писателя остаются у черновика (WriteErrors);
// ошибка без поля останавливает settle: уже записанное остаётся, исходники перечитаны.

// Put — способ сохранения узла.
type Put int

const (
	// PutUpdate — изменение записанного узла или черновика; нет такого узла — 404
	PutUpdate Put = iota
	// PutDraft — создание строкой-черновиком из списка: ошибки остаются в черновике
	PutDraft
	// PutStrict — создание из модалки (FAQ 11, 25): при ошибках узла ничего не сохраняется
	PutStrict
)

// Creation — способ создания по флагу draft запроса (FAQ 17).
func Creation(draft bool) Put {
	if draft {
		return PutDraft
	}
	return PutStrict
}

// draftKind — вид узла для общей записи: хранилище черновиков, проверка в контексте,
// можно ли писать черновик (родитель записан) и писатель (вызывается только из settle).
// Писатель, оставляющий узел черновиком (выключение PK связки), заменяет черновик новым.
type draftKind[V models.DraftValues] struct {
	store    *drafts[V]
	errorsOf func(parentId, id uuid.UUID, v V) (models.FieldErrors, error)
	ready    func(d *Draft[V]) bool
	write    func(d *Draft[V]) error
}

// writeFailure — ошибка без поля при записи черновика id.
type writeFailure struct {
	id  uuid.UUID
	err error
}

type settler interface {
	settleStep(r *Repository) (bool, *writeFailure, error)
}

// settlers — виды узлов, родительские раньше дочерних.
func (r *Repository) settlers() []settler {
	return []settler{
		r.serviceKind(), r.entityKind(), r.attributeKind(),
		r.controllerKind(), r.endpointKind(), r.dtoKind(), r.fieldKind(),
	}
}

// settle пишет готовые черновики, пока запись что-то меняет.
func (r *Repository) settle() (*writeFailure, error) {
	for {
		progress := false
		for _, kind := range r.settlers() {
			wrote, fail, err := kind.settleStep(r)
			if fail != nil || err != nil {
				return fail, err
			}
			progress = progress || wrote
		}
		if !progress {
			return nil, nil
		}
	}
}

// settleStep пишет готовые черновики вида; true — хотя бы один записан.
func (k draftKind[V]) settleStep(r *Repository) (bool, *writeFailure, error) {
	wrote := false
	for _, d := range slices.Clone(k.store.items) {
		if !k.ready(d) {
			continue
		}
		errs, err := k.errorsOf(d.ParentId, d.Id, d.Values)
		if err != nil {
			return wrote, nil, err
		}
		if len(errs) > 0 {
			continue
		}
		var fieldErrs models.FieldErrors
		switch err := r.writeDraft(func() error { return k.write(d) }); {
		case err == nil:
			if k.store.find(d.Id) == d {
				k.store.remove(d.Id)
			}
			wrote = true
		case errors.As(err, &fieldErrs):
			d.WriteErrors = fieldErrs
		default:
			d.WriteErrors = models.FieldErrors{{Message: err.Error()}}
			return wrote, &writeFailure{d.Id, err}, nil
		}
	}
	return wrote, nil, nil
}

// writeDraft выполняет писатель. Пути ссылок черновиков снимаются до мутации: если запись
// упадёт посреди мутации, перечитывание переносит черновики по старым именам. Неожиданная
// ошибка (не ошибка полей) перечитывает исходники, если Flush этого ещё не сделал.
func (r *Repository) writeDraft(write func() error) error {
	r.writeLinks = r.draftPaths()
	defer func() { r.writeLinks = nil }()

	err := write()
	var fieldErrs models.FieldErrors
	var changed *models.ChangedOnDiskError
	if err == nil || errors.As(err, &fieldErrs) || errors.As(err, &changed) {
		return err
	}

	return errors.Join(err, r.Reload())
}

// put сохраняет значения узла id в черновик и записывает готовые черновики. Ответ — ошибки
// узла после записи (пусто — узел записан); ошибка без поля — одна ошибка с пустым name.
// PutStrict: ошибки узла возвращаются как error (400), черновик не остаётся.
func put[V models.DraftValues](r *Repository, k draftKind[V], parentId, id uuid.UUID, v V, how Put) (models.FieldErrors, error) {
	strict := how == PutStrict
	if strict {
		errs, err := k.errorsOf(parentId, id, v)
		if err != nil {
			return nil, err
		}
		if errs = errs.WithoutUnsaved(); len(errs) > 0 {
			return nil, errs
		}
	}

	k.store.save(id, parentId, v)
	fail, err := r.settle()
	if err != nil {
		return nil, err
	}

	errs, err := k.nodeErrors(id, fail)
	if err != nil || !strict || len(errs.WithoutUnsaved()) == 0 || fail != nil && fail.id != id {
		return errs, err
	}
	r.DeleteDraft(id)

	return nil, errs
}

// nodeErrors — ошибки узла id после settle. После ошибки без поля исходники перечитаны и
// модели забыты: ответ — только она.
func (k draftKind[V]) nodeErrors(id uuid.UUID, fail *writeFailure) (models.FieldErrors, error) {
	if fail != nil {
		return models.FieldErrors{{Message: fail.err.Error()}}, nil
	}
	d := k.store.find(id)
	if d == nil {
		return models.FieldErrors{}, nil
	}
	errs, err := k.errorsOf(d.ParentId, id, d.Values)
	if err != nil {
		return nil, err
	}

	return append(errs, d.WriteErrors...), nil
}

func (r *Repository) serviceKind() draftKind[models.ServiceValues] {
	return draftKind[models.ServiceValues]{
		store: &r.serviceDrafts,
		errorsOf: func(_, id uuid.UUID, v models.ServiceValues) (models.FieldErrors, error) {
			return r.ServiceErrors(id, v)
		},
		ready: func(*Draft[models.ServiceValues]) bool { return true },
		write: r.writeService,
	}
}

func (r *Repository) controllerKind() draftKind[models.ControllerValues] {
	return draftKind[models.ControllerValues]{
		store:    &r.controllerDrafts,
		errorsOf: r.ControllerErrors,
		ready:    func(d *Draft[models.ControllerValues]) bool { return r.isService(d.ParentId) },
		write:    r.writeController,
	}
}

func (r *Repository) isService(id uuid.UUID) bool {
	_, ok := r.services[id]
	return ok
}

// PutService сохраняет сервис id (FAQ 2): у нового набор — v.Template, у существующего — его набор.
// Сервис фиксированного набора не сохраняется даже в черновик (403).
func (r *Repository) PutService(id uuid.UUID, v models.ServiceValues, how Put) (models.FieldErrors, error) {
	root, err := r.serviceRoot(id, v.Template, how)
	if err != nil {
		return nil, err
	}
	if err := root.CheckNotFixed(); err != nil {
		return nil, err
	}
	// заглушка: смена шаблона записанного сервиса не реализована, запрос отклоняется целиком
	if _, written := r.services[id]; written && v.Template != "" && v.Template != root.Name() {
		return nil, models.FieldErr("template", "template editing not implemented")
	}
	v.Template = root.Name()

	return put(r, r.serviceKind(), uuid.Nil, id, v, how)
}

// serviceRoot — набор записанного сервиса или черновика id (у черновика — template, если задан); при создании — набор template.
func (r *Repository) serviceRoot(id uuid.UUID, template string, how Put) (*models.Root, error) {
	if s, ok := r.services[id]; ok {
		return s.Root(), nil
	}
	if d := r.serviceDrafts.find(id); d != nil {
		if template != "" {
			return r.Root(template)
		}
		return r.Root(d.Values.Template)
	}
	if how == PutUpdate {
		return nil, notFound("repository: service '%s' not found", id)
	}

	return r.Root(template)
}

// writeService создаёт сервис с id черновика или переименовывает записанный.
func (r *Repository) writeService(d *Draft[models.ServiceValues]) error {
	if s, ok := r.services[d.Id]; ok {
		if err := s.Rename(d.Values.Name); err != nil {
			return err
		}
		return s.Flush()
	}
	root, err := r.Root(d.Values.Template)
	if err != nil {
		return err
	}
	s, err := models.NewService(root, d.Id, d.Values.Name)
	if err != nil {
		return err
	}
	r.CreateService(s)

	return s.Flush()
}

// PutController сохраняет контроллер id; при создании родитель — сервис или черновик сервиса serviceId.
func (r *Repository) PutController(serviceId, id uuid.UUID, v models.ControllerValues, how Put) (models.FieldErrors, error) {
	serviceId, err := r.controllerParent(serviceId, id, how)
	if err != nil {
		return nil, err
	}

	return put(r, r.controllerKind(), serviceId, id, v, how)
}

// controllerParent — сервис записанного контроллера или черновика id; при создании — serviceId.
func (r *Repository) controllerParent(serviceId, id uuid.UUID, how Put) (uuid.UUID, error) {
	written := func(id uuid.UUID) (uuid.UUID, bool) {
		c, ok := r.controllers[id]
		if !ok {
			return uuid.Nil, false
		}
		return c.Service().Id(), true
	}
	return nodeParent(how, id, serviceId, written, &r.controllerDrafts, r.serviceExists, "controller")
}

func (r *Repository) serviceExists(id uuid.UUID) bool {
	return r.isService(id) || r.serviceDrafts.has(id)
}

// nodeParent — родитель записанного узла (written) или черновика id; при создании — parentId,
// если такой родитель (записанный или черновик) есть; иначе 404.
func nodeParent[V models.DraftValues](how Put, id, parentId uuid.UUID, written func(uuid.UUID) (uuid.UUID, bool), store *drafts[V], parentExists func(uuid.UUID) bool, kind string) (uuid.UUID, error) {
	if p, ok := written(id); ok {
		return p, nil
	}
	if d := store.find(id); d != nil {
		return d.ParentId, nil
	}
	if how == PutUpdate {
		return uuid.Nil, notFound("repository: %s '%s' not found", kind, id)
	}
	if !parentExists(parentId) {
		return uuid.Nil, notFound("repository: parent '%s' not found", parentId)
	}

	return parentId, nil
}

// writeController создаёт контроллер с id черновика или изменяет записанный.
func (r *Repository) writeController(d *Draft[models.ControllerValues]) error {
	if c, ok := r.controllers[d.Id]; ok {
		if err := c.Update(d.Values.Name, d.Values.Path); err != nil {
			return err
		}
		return c.Service().Flush()
	}
	s, err := r.Service(d.ParentId)
	if err != nil {
		return err
	}
	c, err := models.NewController(s, d.Id, d.Values.Name, d.Values.Path)
	if err != nil {
		return err
	}
	r.CreateController(c)

	return s.Flush()
}
