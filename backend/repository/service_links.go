package repository

import (
	"slices"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/models"
)

// Переименование и удаление сервиса вместе с колонками EK на него и клиентами к нему в других сервисах
// («Устройство» п. 3–5).

// UpdateService — PUT сервиса id. Не nil-список — ничего не записано: нужен (новый) выбор.
func (r *Repositories) UpdateService(id uuid.UUID, v models.ServiceValues, req LinkRequest) (models.FieldErrors, *models.LinkList, error) {
	put := func() (models.FieldErrors, error) { return r.PutService(id, v, PutUpdate) }
	s, written := r.services[id]
	if !written || s.Root().Fixed() || v.Template != "" && v.Template != s.Root().Name() {
		errs, err := put() // списка нет, или запрос будет отклонён
		return errs, nil, err
	}
	v.Template = s.Root().Name()

	return updateWritten(r, r.serviceKind(), id, uuid.Nil, v, req, func() (models.LinkList, error) {
		e, err := r.serviceRename(s, v.Name)
		return e.list, err
	}, put)
}

// serviceEdit — связи сервиса с другими сервисами и список окна для его правки.
type serviceEdit struct {
	graph   models.LinkGraph
	clients []*models.Client
	list    models.LinkList
}

// newServiceEdit — связи сервиса s; его клиент к самому себе — не связь.
func (r *Repositories) newServiceEdit(s *models.Service) (serviceEdit, error) {
	var e serviceEdit
	var err error
	if e.graph, err = r.linkGraph(s.Id()); err != nil {
		return e, err
	}
	e.clients, err = clientsOf(s)
	e.clients = slices.DeleteFunc(e.clients, func(c *models.Client) bool { return c.Service() == s })

	return e, err
}

// serviceRename — переименование сервиса s в name; имя прежнее — список пуст.
func (r *Repositories) serviceRename(s *models.Service, name string) (serviceEdit, error) {
	if name == s.Name() {
		return serviceEdit{}, nil
	}
	e, err := r.newServiceEdit(s)
	if err == nil {
		e.list, err = models.RenameServiceLinks(e.graph, s, name, e.clients)
	}

	return e, err
}

// renameService переименовывает записанный сервис s и ссылки на него в других сервисах по выбору из put;
// выбора нет — ошибка поля name, ничего не изменено. Сам сервис записывается последним: после сбоя
// переименование можно повторить.
func (r *Repositories) renameService(s *models.Service, name string) error {
	e, err := r.serviceRename(s, name)
	if err != nil {
		return err
	}
	ops, ok := r.confirmedOps(s.Id(), e.list)
	if !ok {
		return models.ConfirmErr("name", confirmClients)
	}
	from := s.Name()
	if err := s.Rename(name); err != nil {
		return err
	}
	changed, err := r.followEkService(e.graph, from, name)
	if err != nil {
		return err
	}
	renamed := map[uuid.UUID]string{}
	for _, c := range e.clients {
		clientName, key := c.RenamedBy(ops)
		renamed[c.Id()] = c.Name()
		if err := c.FollowSourceName(name, clientName, key); err != nil {
			return midWrite(err)
		}
		changed = withService(changed, c.Service())
	}
	if err := flushServices(append(changed, s)...); err != nil {
		return err
	}
	r.followServiceName(s.Root(), from, name, renamed)

	return nil
}

// followEkService переводит записанные EK снимка g на новое имя to сервиса from; ответ — изменённые сервисы.
func (r *Repositories) followEkService(g models.LinkGraph, from, to string) ([]*models.Service, error) {
	var changed []*models.Service
	for _, other := range r.externalServices(g) {
		ok, err := other.FollowServiceName(from, to)
		if err != nil {
			return nil, err
		}
		if ok {
			changed = append(changed, other)
		}
	}

	return changed, nil
}

// withService — services вместе с s, каждый один раз.
func withService(services []*models.Service, s *models.Service) []*models.Service {
	if slices.Contains(services, s) {
		return services
	}

	return append(services, s)
}

// followServiceName — черновики EK и клиентов набора root следуют за именем сервиса. Черновик записанного
// клиента получает и его новое имя, если его не меняли; renamed — прежние имена по id.
func (r *Repositories) followServiceName(root *models.Root, from, to string, renamed map[uuid.UUID]string) {
	sameSet := func(serviceId uuid.UUID) bool {
		own, err := r.setOfService(serviceId)
		return err == nil && own == root
	}
	for _, d := range r.attrDrafts.items {
		if d.Values.Ek.Service == from && sameSet(r.parentOf(d.ParentId)) {
			d.Values.Ek.Service = to
		}
	}
	for _, d := range r.clientDrafts.items {
		if d.Values.Source == from && sameSet(d.ParentId) {
			d.Values.Source = to
		}
		if was, ok := renamed[d.Id]; ok && d.Values.Name == was {
			d.Values.Name = r.clients[d.Id].Name()
		}
	}
}

// DeleteServiceNode удаляет сервис id — записанный или черновик. Не nil-список — ничего не записано: нужен
// (новый) выбор.
func (r *Repositories) DeleteServiceNode(id uuid.UUID, req LinkRequest) (*models.LinkList, error) {
	s, written := r.services[id]
	if !written {
		return r.deleteServiceDraft(id, req)
	}
	if err := s.Root().CheckNotFixed(); err != nil {
		return nil, err
	}
	e, err := r.newServiceEdit(s)
	if err != nil {
		return nil, err
	}
	list := models.DeleteServiceLinks(e.graph, id, e.clients)
	ops, ok := req.accept(list)
	if !ok {
		return &list, nil
	}
	plan, err := r.deletePlan(id, id, e.graph, ops)
	if err != nil {
		return nil, err
	}
	if err := r.writeDraft(func() error { return r.deleteService(s, e, plan) }); err != nil {
		return nil, err
	}
	r.DeleteService(s)
	for _, c := range e.clients {
		r.forgetClient(c)
		r.DeleteDraft(c.Id())
	}
	r.afterDelete(plan)
	_, err = r.settle()

	return nil, err
}

// deleteServiceDraft удаляет незаписанный сервис: других сервисов он не касается.
func (r *Repositories) deleteServiceDraft(id uuid.UUID, req LinkRequest) (*models.LinkList, error) {
	if !r.serviceDrafts.has(id) {
		return nil, notFound("repository: service '%s' not found", id)
	}
	if req.Preview {
		return &models.LinkList{}, nil
	}
	r.DeleteDraft(id)

	return nil, nil
}

// deleteService — колонки EK по плану p и клиенты других сервисов, затем сам сервис. Его папка удаляется
// последней: после сбоя удаление можно повторить.
func (r *Repositories) deleteService(s *models.Service, e serviceEdit, p *deleteOps) error {
	changed, err := r.deleteEks(p)
	if err != nil {
		return err
	}
	for _, c := range e.clients {
		if err := c.Delete(); err != nil {
			return err
		}
		changed = withService(changed, c.Service())
	}
	if err := s.Delete(); err != nil {
		return err
	}

	return flushServices(append(changed, s)...)
}

// deleteEks разрывает и удаляет колонки EK по плану p; ответ — их сервисы, у каждого своя миграция.
func (r *Repositories) deleteEks(p *deleteOps) ([]*models.Service, error) {
	var changed []*models.Service
	for _, a := range slices.Concat(p.unlinked, p.deleted) {
		changed = withService(changed, a.Entity().Service())
	}
	tables := make([]*tableEdit, len(changed))
	for i, other := range changed {
		var err error
		if tables[i], err = r.newTableEdit(other); err != nil {
			return nil, err
		}
	}
	if err := r.deleteWritten(p); err != nil {
		return nil, err
	}
	for _, t := range tables {
		if err := t.sync(r, nil); err != nil {
			return nil, err
		}
	}

	return changed, nil
}
