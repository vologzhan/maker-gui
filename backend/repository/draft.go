package repository

import (
	"slices"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/models"
)

// Draft — черновик узла любого из 9 видов: живёт только в памяти (FAQ 2, 8), хранит id узла,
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

func (d *drafts[V]) save(id, parentId uuid.UUID, values V) {
	if item := d.find(id); item != nil {
		item.ParentId, item.Values, item.WriteErrors = parentId, values, nil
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
func (r *Repositories) draftStores() []draftStore {
	return []draftStore{
		&r.serviceDrafts, &r.entityDrafts, &r.controllerDrafts, &r.clientDrafts,
		&r.attrDrafts, &r.endpointDrafts, &r.fileDrafts, &r.dtoDrafts, &r.fieldDrafts,
	}
}

// keepLiveDrafts отбрасывает потерянные черновики и черновики без живого родителя
// (alive — id записанных узлов); черновики сервисов живут под набором шаблонов.
func (r *Repositories) keepLiveDrafts(alive map[uuid.UUID]bool) {
	alive[uuid.Nil] = true
	for _, store := range r.draftStores() {
		store.keepAlive(alive)
	}
}

func (r *Repositories) ServiceDraft(id uuid.UUID) *Draft[models.ServiceValues] {
	return r.serviceDrafts.find(id)
}

func (r *Repositories) EntityDraft(id uuid.UUID) *Draft[models.EntityValues] {
	return r.entityDrafts.find(id)
}

func (r *Repositories) AttributeDraft(id uuid.UUID) *Draft[models.AttributeValues] {
	return r.attrDrafts.find(id)
}

func (r *Repositories) ControllerDraft(id uuid.UUID) *Draft[models.ControllerValues] {
	return r.controllerDrafts.find(id)
}

func (r *Repositories) EndpointDraft(id uuid.UUID) *Draft[models.EndpointValues] {
	return r.endpointDrafts.find(id)
}

func (r *Repositories) DtoFileDraft(id uuid.UUID) *Draft[models.DtoFileValues] {
	return r.fileDrafts.find(id)
}

func (r *Repositories) DtoDraft(id uuid.UUID) *Draft[models.DtoValues] {
	return r.dtoDrafts.find(id)
}

func (r *Repositories) FieldDraft(id uuid.UUID) *Draft[models.FieldValues] {
	return r.fieldDrafts.find(id)
}

// DeleteDraft удаляет черновик узла id любого вида вместе с черновиками-потомками
// (у записанного узла — черновики его детей); false — черновика с таким id нет. Файлы черновика
// контроллера: пустые удаляются вместе с ним, файлы с Dto остаются черновиками.
func (r *Repositories) DeleteDraft(id uuid.UUID) bool {
	r.leaveOwner(id)
	found := false
	gone := map[uuid.UUID]bool{id: true}
	for _, store := range r.draftStores() {
		found = found || store.has(id)
		store.removeUnder(gone)
	}

	return found
}
