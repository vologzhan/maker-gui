package repository

import (
	"slices"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-common/strcase"
	"github.com/vologzhan/maker-gui/models"
)

// registerClients регистрирует клиентов сервиса s; их id добавляются в alive.
func (r *Repositories) registerClients(s *models.Service, alive map[uuid.UUID]bool) error {
	clients, err := s.Clients()
	if err != nil {
		return err
	}
	for _, c := range clients {
		alive[c.Id()] = true
		if err := r.registerClient(c, alive); err != nil {
			return err
		}
	}

	return nil
}

// registerClient регистрирует записанного клиента c и его методы; у клиента к сервису — принадлежность
// файлов, Dto и полей, у ручного — сами узлы.
func (r *Repositories) registerClient(c *models.Client, alive map[uuid.UUID]bool) error {
	if _, ok := r.clients[c.Id()]; !ok {
		r.clients[c.Id()] = c
		r.adoptDraftLinks(c.Id())
	}
	if c.Manual() {
		return r.registerManual(c, alive)
	}
	endpoints, err := c.Endpoints()
	if err != nil {
		return err
	}
	for _, e := range endpoints {
		r.CreateEndpoint(e)
	}
	for _, section := range models.Sections {
		if err := r.registerClientParts(c, section); err != nil {
			return err
		}
	}

	return nil
}

func (r *Repositories) registerClientParts(c *models.Client, section models.Section) error {
	files, err := c.DtoFiles(section)
	if err != nil {
		return err
	}
	for _, f := range files {
		r.clientParts[f.Id()] = c
	}
	dtos, err := c.Dtos(section)
	if err != nil {
		return err
	}
	for _, d := range dtos {
		r.clientParts[d.Id()] = c
		fields, err := d.Fields()
		if err != nil {
			return err
		}
		for _, f := range fields {
			r.clientParts[f.Id()] = c
		}
	}

	return nil
}

// clientMethods — id зарегистрированных методов клиента c.
func (r *Repositories) clientMethods(c *models.Client) []uuid.UUID {
	var out []uuid.UUID
	for id, e := range r.endpoints {
		if e.Client() == c {
			out = append(out, id)
		}
	}

	return out
}

// forgetClient забывает клиента c и всё прочитанное в нём.
func (r *Repositories) forgetClient(c *models.Client) {
	for _, id := range r.clientMethods(c) {
		delete(r.endpoints, id)
	}
	for id, owner := range r.clientParts {
		if owner == c {
			delete(r.clientParts, id)
		}
	}
	for _, f := range r.files {
		if f.Client() == c {
			r.DeleteDtoFile(f)
		}
	}
	delete(r.clients, c.Id())
}

// CheckNotClientPart — ни один из узлов ids не клиент к сервису и не лежит в нём: содержимое клиента к сервису задаёт
// источник, а не маршруты endpoint, файлов, Dto и полей.
func (r *Repositories) CheckNotClientPart(ids ...uuid.UUID) error {
	for _, id := range ids {
		c := r.clientParts[id]
		if c == nil {
			c = r.clients[id]
		}
		if e, ok := r.endpoints[id]; ok && c == nil {
			c = e.Client()
		}
		if c != nil && !c.Manual() {
			return badRequest("client '%s' can not be edited here: its methods and fields are selected from the source", c.Name())
		}
	}

	return nil
}

// missing — узла вида kind с таким id нет, или он лежит в клиенте.
func (r *Repositories) missing(kind string, id uuid.UUID) error {
	if err := r.CheckNotClientPart(id); err != nil {
		return err
	}

	return notFound("repository: %s '%s' not found", kind, id)
}

func (r *Repositories) clientKind() draftKind[models.ClientValues] {
	return draftKind[models.ClientValues]{
		store:    &r.clientDrafts,
		errorsOf: r.ClientErrors,
		ready: func(d *Draft[models.ClientValues]) bool {
			s, ok := r.services[d.ParentId]
			return ok && s.HasClients()
		},
		write:   r.writeClient,
		created: r.addClientFiles,
	}
}

// PutClient сохраняет клиента id; при создании родитель — сервис или черновик сервиса serviceId. Источник
// потом не меняется. Пустой адрес нового клиента выводится из источника при записи.
func (r *Repositories) PutClient(serviceId, id uuid.UUID, v models.ClientValues, how Put) (models.FieldErrors, error) {
	written := func(id uuid.UUID) (uuid.UUID, bool) {
		c, ok := r.clients[id]
		if !ok {
			return uuid.Nil, false
		}
		return c.Service().Id(), true
	}
	serviceId, err := nodeParent(how, id, serviceId, written, &r.clientDrafts, r.serviceExists, "client")
	if err != nil {
		return nil, err
	}
	if err := r.checkClients(serviceId); err != nil {
		return nil, err
	}
	if c, ok := r.clients[id]; ok {
		v.Source, v.EnvKey = c.Source(), c.EnvKey()
	} else if d := r.clientDrafts.find(id); d != nil && how == PutUpdate {
		v.Source = d.Values.Source
	}

	return put(r, r.clientKind(), serviceId, id, v, how)
}

// UpdateClient — PUT клиента id: новое имя записанного — со списком (№44). Не nil-список — ничего не
// записано: нужен (новый) выбор.
func (r *Repositories) UpdateClient(id uuid.UUID, v models.ClientValues, req LinkRequest) (models.FieldErrors, *models.LinkList, error) {
	put := func() (models.FieldErrors, error) { return r.PutClient(uuid.Nil, id, v, PutUpdate) }
	c, ok := r.clients[id]
	if !ok {
		errs, err := put()
		return errs, nil, err
	}
	v.EnvKey = c.EnvKey()

	return updateWritten(r, r.clientKind(), id, c.Service().Id(), v, req, func() (models.LinkList, error) {
		return clientRenameList(c, v.Name)
	}, put)
}

// clientRenameList — список при переименовании клиента c в name; имя прежнее — пуст.
func clientRenameList(c *models.Client, name string) (models.LinkList, error) {
	if name == c.Name() {
		return models.LinkList{}, nil
	}

	return models.RenameClientLinks(c, name)
}

// checkClients — у сервиса id, записанного или черновика, есть раздел клиентов (№18).
func (r *Repositories) checkClients(serviceId uuid.UUID) error {
	if s, ok := r.services[serviceId]; ok {
		return s.CheckClients()
	}
	root, err := r.setOfService(serviceId)
	if err != nil {
		return err
	}
	if !root.ServiceCaps().Clients {
		return badRequest("template set '%s' has no clients section", root.Name())
	}

	return nil
}

// ClientErrors — ошибки клиента id сервиса parentId. У записанного проверяются настройки и новое имя.
func (r *Repositories) ClientErrors(parentId, id uuid.UUID, v models.ClientValues) (models.FieldErrors, error) {
	if c, ok := r.clients[id]; ok {
		return r.writtenClientErrors(c, v)
	}

	v, sourceErrs, err := r.withSource(parentId, id, v)
	if err != nil {
		return nil, err
	}
	v.EnvKey = models.EnvKeyOf(v.Name)
	// про адрес, который не вывести, уже сказано
	errs := slices.DeleteFunc(v.Validate(), func(e models.FieldError) bool {
		return e.Name == "url" && v.Url == "" && len(sourceErrs) > 0
	})
	if !hasError(errs, "name") {
		nameErrs, err := r.clientNameErrors(parentId, id, v.Name)
		if err != nil {
			return nil, err
		}
		errs = append(errs, nameErrs...)
	}

	return append(errs, sourceErrs...), nil
}

// writtenClientErrors — ошибки настроек и нового имени записанного клиента c. Ключ .env для него выбирают в
// окне: занятый — не ошибка.
func (r *Repositories) writtenClientErrors(c *models.Client, v models.ClientValues) (models.FieldErrors, error) {
	errs, err := fieldErrorsOf(c.CheckSettings(v.ClientSettings))
	if err != nil || v.Name == c.Name() {
		return errs, err
	}
	nameErrs := models.CheckClientName(v.Name)
	if len(nameErrs) == 0 {
		nameErrs, err = r.takenClientName(c.Service().Id(), c.Id(), v.Name)
	}

	return append(nameErrs, errs...), err
}

// clientNameErrors — имя нового клиента занято другим или его ключ .env — посторонней строкой.
func (r *Repositories) clientNameErrors(serviceId, id uuid.UUID, name string) (models.FieldErrors, error) {
	errs, err := r.takenClientName(serviceId, id, name)
	s, written := r.services[serviceId]
	if err != nil || len(errs) > 0 || !written {
		return errs, err
	}

	return fieldErrorsOf(s.CheckNewEnvKey(name))
}

// takenClientName — имя клиента id занято другим клиентом сервиса, записанным или черновиком, или папкой на диске.
func (r *Repositories) takenClientName(serviceId, id uuid.UUID, name string) (models.FieldErrors, error) {
	siblings := draftNames(r.clientDrafts.children(serviceId), func(v models.ClientValues) string { return v.Name })
	s, written := r.services[serviceId]
	if written {
		clients, err := s.Clients()
		if err != nil {
			return nil, err
		}
		for _, c := range clients {
			siblings = append(siblings, models.Named{Id: c.Id(), Name: c.Name()})
		}
	}

	errs := models.TakenName("name", name, id, siblings, strcase.ToPascal, "client '%s' already exists")
	if len(errs) > 0 || !written {
		return errs, nil
	}

	return fieldErrorsOf(s.CheckClientFolder(name))
}

// withSource — значения нового клиента id с адресом источника, если он не задан; ошибки — полей source_id
// и url. На сервис-источник — один клиент (№25).
func (r *Repositories) withSource(serviceId, id uuid.UUID, v models.ClientValues) (models.ClientValues, models.FieldErrors, error) {
	if v.Source == "" {
		return v, nil, nil
	}
	err := r.checkSourceFree(serviceId, id, v.Source)
	if err == nil {
		var source *models.Service
		if source, err = r.newClientSource(serviceId, v.Source); err == nil && v.Url == "" {
			v.Url, err = source.LocalUrl()
		}
	}
	errs, err := fieldErrorsOf(err)

	return v, errs, err
}

func (r *Repositories) checkSourceFree(serviceId, id uuid.UUID, source string) error {
	taken := func(client string) error {
		return models.FieldErr("source_id", "service '%s' already has client '%s'", source, client)
	}
	for _, d := range r.clientDrafts.children(serviceId) {
		if d.Id != id && d.Values.Source == source {
			return taken(d.Values.Name)
		}
	}
	s, ok := r.services[serviceId]
	if !ok {
		return nil
	}
	clients, err := s.Clients()
	if err != nil {
		return err
	}
	for _, c := range clients {
		if c.Id() != id && c.Source() == source {
			return taken(c.Name())
		}
	}

	return nil
}

// updateClient меняет настройки и имя записанного клиента c; ключ .env — по выбору из put.
func (r *Repositories) updateClient(c *models.Client, v models.ClientValues) error {
	list, err := clientRenameList(c, v.Name)
	if err != nil {
		return err
	}
	ops, ok := r.confirmedOps(c.Id(), list)
	if !ok {
		return models.ConfirmErr("name", confirmLinked)
	}
	_, v.EnvKey = c.RenamedBy(ops)
	if err := c.Update(v.ClientSettings); err != nil {
		return err
	}
	if err := c.Rename(v.Name); err != nil {
		return midWrite(err)
	}

	return c.Service().Flush()
}

// writeClient создаёт клиента с id черновика или меняет записанного.
func (r *Repositories) writeClient(d *Draft[models.ClientValues]) error {
	if c, ok := r.clients[d.Id]; ok {
		return r.updateClient(c, d.Values)
	}
	s, err := r.Service(d.ParentId)
	if err != nil {
		return err
	}
	v, errs, err := r.withSource(d.ParentId, d.Id, d.Values)
	if err != nil {
		return err
	}
	if len(errs) > 0 {
		return errs
	}
	c, err := models.NewClient(s, d.Id, v)
	if err != nil {
		return err
	}
	if err := s.Flush(); err != nil {
		return err
	}

	r.writeClientFiles(c)

	return r.registerClient(c, map[uuid.UUID]bool{})
}

// DeleteClient удаляет клиента id — записанного, с папкой и строками .env, или черновик.
func (r *Repositories) DeleteClient(id uuid.UUID) error {
	c, ok := r.clients[id]
	if !ok {
		if r.clientDrafts.has(id) {
			r.DeleteDraft(id)
			return nil
		}
		return notFound("repository: client '%s' not found", id)
	}
	err := r.writeDraft(func() error {
		if err := c.Delete(); err != nil {
			return err
		}
		return c.Service().Flush()
	})
	if err != nil {
		return err
	}
	r.forgetClient(c)
	r.DeleteDraft(id)

	return nil
}

// putMethod сохраняет таймаут и повторы метода e клиента к сервису; остальные значения задаёт источник.
func (r *Repositories) putMethod(e *models.Endpoint, v models.EndpointValues) (models.FieldErrors, error) {
	disk, err := e.Values()
	if _, err := fieldErrors(err); err != nil {
		return nil, err
	}
	timeoutMs, retries := v.TimeoutMs, v.Retries
	disk.TimeoutMs, disk.Retries, v.TimeoutMs, v.Retries = nil, nil, nil, nil
	if v != disk {
		return nil, badRequest("method '%s' of client '%s': only timeout and retries can be changed, the rest comes from the source", e.Name(), e.Client().Name())
	}
	v.TimeoutMs, v.Retries = timeoutMs, retries

	return put(r, r.endpointKind(), e.Client().Id(), e.Id(), v, PutUpdate)
}
