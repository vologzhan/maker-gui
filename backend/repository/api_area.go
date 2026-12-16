package repository

import (
	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/models"
)

// Область API — владелец методов и Dto: сервис или ручной клиент («Устройство» п. 7), записанный или
// черновик. У клиента вместо контроллера — он сам, файлов Dto — ровно по одному на раздел.

// area — записанная область id; nil — не записана или это клиент к сервису: его содержимое задаёт источник.
func (r *Repositories) area(id uuid.UUID) models.ApiArea {
	if s, ok := r.services[id]; ok {
		return s
	}
	if c, ok := r.clients[id]; ok && c.Manual() {
		return c
	}

	return nil
}

// isManual — id ручного клиента, записанного или черновика.
func (r *Repositories) isManual(id uuid.UUID) bool {
	if c, ok := r.clients[id]; ok {
		return c.Manual()
	}
	d := r.clientDrafts.find(id)

	return d != nil && d.Values.Source == ""
}

// isSourced — id записанного клиента к сервису.
func (r *Repositories) isSourced(id uuid.UUID) bool {
	c, ok := r.clients[id]

	return ok && !c.Manual()
}

// areaOf — область API владельца endpoint id: сервис контроллера или сам ручной клиент.
func (r *Repositories) areaOf(id uuid.UUID) uuid.UUID {
	if r.isManual(id) {
		return id
	}

	return r.parentOf(id)
}

// areaReady — в область id можно писать Dto и endpoint.
func (r *Repositories) areaReady(id uuid.UUID) bool {
	return r.isManual(id) && r.clients[id] != nil || r.apiReady(id)
}

// areaServiceName — имя записанного сервиса области id; пусто — сервис ещё черновик.
func (r *Repositories) areaServiceName(id uuid.UUID) string {
	if a := r.area(id); a != nil {
		return a.Service().Name()
	}
	if d := r.clientDrafts.find(id); d != nil {
		id = d.ParentId
	}
	if s, ok := r.services[id]; ok {
		return s.Name()
	}

	return ""
}

// endpointOwnerExists — у endpoint может быть родитель id: контроллер или ручной клиент.
func (r *Repositories) endpointOwnerExists(id uuid.UUID) bool {
	return r.controllerExists(id) || r.isManual(id)
}

// checkDtoNameFree — правило занятых имён Dto области id: у клиента нет фабрик.
func (r *Repositories) checkDtoNameFree(id uuid.UUID, section models.Section, name string, others []string) error {
	if r.isManual(id) {
		return models.CheckClientDtoNameFree(section, name, others)
	}

	return models.CheckDtoNameFree(section, name, others)
}

// checkFilesEditable — файлы области areaId можно переименовать и удалить: у клиента их ровно два.
func (r *Repositories) checkFilesEditable(areaId uuid.UUID) error {
	if r.isManual(areaId) {
		return badRequest("files of a client can not be renamed or deleted")
	}

	return nil
}

// checkDtoFiles — файлы области areaId можно создать и изменить: есть раздел API, и это не клиент.
func (r *Repositories) checkDtoFiles(areaId uuid.UUID) error {
	if err := r.checkFilesEditable(areaId); err != nil {
		return err
	}

	return r.checkApi(areaId)
}

// addClientFiles — черновики файлов обоих разделов черновика ручного клиента id: в них ждут записи его Dto.
func (r *Repositories) addClientFiles(id, _ uuid.UUID) {
	if r.clients[id] != nil || !r.isManual(id) {
		return
	}
	for _, section := range models.Sections {
		r.fileDrafts.save(uuid.New(), id, models.DtoFileValues{Section: section, Name: string(section)})
	}
}

// writeClientFiles — файлы записанного клиента c вместо черновиков: id прежние, ссылки Dto не меняются.
func (r *Repositories) writeClientFiles(c *models.Client) {
	for _, d := range r.fileDrafts.children(c.Id()) {
		c.SetDtoFileId(d.Values.Section, d.Id)
		r.fileDrafts.remove(d.Id)
	}
}

// registerManual регистрирует методы, файлы, Dto и поля ручного клиента c — те же узлы, что у API сервиса.
func (r *Repositories) registerManual(c *models.Client, alive map[uuid.UUID]bool) error {
	endpoints, err := c.Endpoints()
	if err != nil {
		return err
	}
	for _, e := range endpoints {
		r.CreateEndpoint(e)
	}

	return r.registerDtos(c, alive)
}
