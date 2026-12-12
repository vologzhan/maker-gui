package repository

import (
	"slices"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-common/strcase"
	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/util/typeconv"
)

// Draft — черновик узла любого из 7 видов: живёт только в памяти (FAQ 2, 8), хранит id узла,
// id родителя и последние значения. Черновик с id записанного узла — его незаписанные значения.
type Draft[V models.DraftValues] struct {
	Id       uuid.UUID
	ParentId uuid.UUID
	Values   V
	// WriteErrors — ошибки последней попытки записи этих значений (проверки писателя,
	// ошибка без поля — с пустым Name); новые значения их сбрасывают
	WriteErrors models.FieldErrors
	// lost — после перечитывания не нашёлся узел, на который ссылается Id или ParentId
	lost bool
}

// drafts — черновики одного вида в порядке создания.
type drafts[V models.DraftValues] struct {
	items []*Draft[V]
}

// draftStore — черновики одного вида без учёта типа значений.
type draftStore interface {
	has(id uuid.UUID) bool
	parent(id uuid.UUID) (uuid.UUID, bool)
	links(add func(draftLink))
	keepAlive(alive map[uuid.UUID]bool)
	removeUnder(gone map[uuid.UUID]bool)
}

func (d *drafts[V]) find(id uuid.UUID) *Draft[V] {
	for _, item := range d.items {
		if item.Id == id {
			return item
		}
	}
	return nil
}

func (d *drafts[V]) has(id uuid.UUID) bool { return d.find(id) != nil }

func (d *drafts[V]) parent(id uuid.UUID) (uuid.UUID, bool) {
	if item := d.find(id); item != nil {
		return item.ParentId, true
	}
	return uuid.Nil, false
}

func (d *drafts[V]) save(id, parentId uuid.UUID, values V) {
	if item := d.find(id); item != nil {
		item.Values, item.WriteErrors = values, nil
		return
	}
	d.items = append(d.items, &Draft[V]{Id: id, ParentId: parentId, Values: values})
}

func (d *drafts[V]) remove(id uuid.UUID) bool {
	n := len(d.items)
	d.items = slices.DeleteFunc(d.items, func(item *Draft[V]) bool { return item.Id == id })
	return len(d.items) != n
}

// children — черновики родителя в порядке создания.
func (d *drafts[V]) children(parentId uuid.UUID) []*Draft[V] {
	var out []*Draft[V]
	for _, item := range d.items {
		if item.ParentId == parentId {
			out = append(out, item)
		}
	}
	return out
}

// links — ссылки черновиков на узлы: собственный id и id родителя.
func (d *drafts[V]) links(add func(draftLink)) {
	for _, item := range d.items {
		add(draftLink{&item.Id, &item.lost})
		add(draftLink{&item.ParentId, &item.lost})
	}
}

// keepAlive отбрасывает потерянные черновики и черновики, чей родитель не жив;
// оставшиеся становятся живыми родителями для черновиков следующих видов.
func (d *drafts[V]) keepAlive(alive map[uuid.UUID]bool) {
	d.items = slices.DeleteFunc(d.items, func(item *Draft[V]) bool { return item.lost || !alive[item.ParentId] })
	for _, item := range d.items {
		alive[item.Id] = true
	}
}

// removeUnder удаляет черновики с id из gone и их детей; id удалённых добавляются в gone.
func (d *drafts[V]) removeUnder(gone map[uuid.UUID]bool) {
	d.items = slices.DeleteFunc(d.items, func(item *Draft[V]) bool {
		if gone[item.Id] || gone[item.ParentId] {
			gone[item.Id] = true
			return true
		}
		return false
	})
}

// draftStores — черновики всех видов: родительские виды раньше дочерних.
func (r *Repository) draftStores() []draftStore {
	return []draftStore{
		&r.serviceDrafts, &r.entityDrafts, &r.controllerDrafts,
		&r.attrDrafts, &r.endpointDrafts, &r.dtoDrafts, &r.fieldDrafts,
	}
}

// keepLiveDrafts отбрасывает потерянные черновики и черновики без живого родителя
// (alive — id записанных узлов); черновики сервисов живут под набором шаблонов.
func (r *Repository) keepLiveDrafts(alive map[uuid.UUID]bool) {
	alive[uuid.Nil] = true
	for _, store := range r.draftStores() {
		store.keepAlive(alive)
	}
}

func (r *Repository) ServiceDraft(id uuid.UUID) *Draft[models.ServiceValues] {
	return r.serviceDrafts.find(id)
}

func (r *Repository) EntityDraft(id uuid.UUID) *Draft[models.EntityValues] {
	return r.entityDrafts.find(id)
}

func (r *Repository) AttributeDraft(id uuid.UUID) *Draft[models.AttributeValues] {
	return r.attrDrafts.find(id)
}

func (r *Repository) ControllerDraft(id uuid.UUID) *Draft[models.ControllerValues] {
	return r.controllerDrafts.find(id)
}

func (r *Repository) EndpointDraft(id uuid.UUID) *Draft[models.EndpointValues] {
	return r.endpointDrafts.find(id)
}

func (r *Repository) DtoDraft(id uuid.UUID) *Draft[models.DtoValues] {
	return r.dtoDrafts.find(id)
}

func (r *Repository) FieldDraft(id uuid.UUID) *Draft[models.FieldValues] {
	return r.fieldDrafts.find(id)
}

// DeleteDraft удаляет черновик узла id любого вида вместе с черновиками-потомками
// (у записанного узла — черновики его детей); false — черновика с таким id нет.
func (r *Repository) DeleteDraft(id uuid.UUID) bool {
	found := false
	gone := map[uuid.UUID]bool{id: true}
	for _, store := range r.draftStores() {
		found = found || store.has(id)
		store.removeUnder(gone)
	}

	return found
}

// fieldNames — имена, занятые в части родителя, кроме поля self: поля, черновики,
// параметры path черновика endpoint.
func (r *Repository) fieldNames(parentId, self uuid.UUID, part models.Part) (map[string]bool, error) {
	taken := map[string]bool{}

	fields, err := r.partFields(parentId, part)
	if err != nil {
		return nil, err
	}
	for _, f := range fields {
		if f.Id() != self {
			taken[f.Name()] = true
		}
	}

	for _, d := range r.fieldDrafts.children(parentId) {
		if d.Id != self && d.Values.Part == part {
			taken[strcase.ToSnake(d.Values.Name)] = true
		}
	}

	if e := r.endpointDrafts.find(parentId); e != nil && part == models.PartRequest {
		for _, p := range typeconv.PathParams(e.Values.Path) {
			taken[p] = true
		}
	}

	return taken, nil
}

// partFields — поля части прочитанного родителя; у черновика endpoint полей нет.
func (r *Repository) partFields(parentId uuid.UUID, part models.Part) ([]*models.Field, error) {
	if d, ok := r.dtos[parentId]; ok {
		return d.Fields()
	}

	e, ok := r.endpoints[parentId]
	switch {
	case !ok:
		return nil, nil
	case part == models.PartResponse:
		return e.Response()
	}

	return e.Request()
}

// fieldCreator — функция создания поля у родителя; ошибка, если родителя нет
// или часть ему не подходит.
func (r *Repository) fieldCreator(parentId uuid.UUID, part models.Part) (func(uuid.UUID, models.FieldValues) (*models.Field, error), error) {
	if part == models.PartDto {
		dto, err := r.Dto(parentId)
		if err != nil {
			return nil, err
		}
		return func(id uuid.UUID, v models.FieldValues) (*models.Field, error) {
			return models.NewDtoField(dto, id, v.Name, v.Type)
		}, nil
	}

	e, err := r.Endpoint(parentId)
	if err != nil {
		return nil, err
	}
	return func(id uuid.UUID, v models.FieldValues) (*models.Field, error) {
		return models.NewEndpointField(e, v.Part, id, v.Name, v.Type, v.Source)
	}, nil
}

// resyncFields заново регистрирует поля endpoint: синхронизация с path
// создаёт и удаляет path-поля.
func (r *Repository) resyncFields(e *models.Endpoint) error {
	for id, f := range r.fields {
		if f.Endpoint() == e {
			delete(r.fields, id)
		}
	}

	for _, list := range []func() ([]*models.Field, error){e.Request, e.Response} {
		fields, err := list()
		if err != nil {
			return err
		}
		for _, f := range fields {
			r.CreateField(f)
		}
	}

	return nil
}
