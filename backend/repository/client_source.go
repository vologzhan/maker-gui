package repository

import (
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/vologzhan/maker-gui/models"
)

// ClientSourceName — имя записанного сервиса id, выбранного источником клиента.
func (r *Repositories) ClientSourceName(id uuid.UUID) (string, error) {
	if s, ok := r.services[id]; ok {
		return s.Name(), nil
	}
	if r.serviceDrafts.has(id) {
		return "", models.FieldErr("source_id", "service is not saved")
	}

	return "", models.FieldErr("source_id", "service is not found")
}

// newClientSource — источник нового клиента сервиса serviceId: другой записанный сервис того же набора с
// API (№35).
func (r *Repositories) newClientSource(serviceId uuid.UUID, name string) (*models.Service, error) {
	root, err := r.setOfService(serviceId)
	if err != nil {
		return nil, err
	}
	source, err := root.ServiceNamed(name)
	switch {
	case err != nil:
		return nil, err
	case source == nil:
		return nil, models.FieldErr("source_id", "service '%s' not found", name)
	case source.Id() == serviceId:
		return nil, models.FieldErr("source_id", "service '%s' can not be a client of itself", name)
	case !source.HasApi():
		return nil, models.FieldErr("source_id", "service '%s' has no API section", name)
	}

	return source, nil
}

// clientSource — источник записанного клиента c; nil — клиент ручной или такого сервиса нет.
func clientSource(c *models.Client) (*models.Service, error) {
	if c.Manual() {
		return nil, nil
	}

	return c.Service().Root().ServiceNamed(c.Source())
}

// sourceApi — снимок записанного API сервиса s в порядке дерева; черновиков в нём нет (№39).
func sourceApi(s *models.Service) (models.SourceApi, error) {
	var out models.SourceApi
	controllers, err := s.Controllers()
	if err != nil {
		return out, err
	}
	for _, c := range sortedByName(controllers, (*models.Controller).Name) {
		out.Controllers = append(out.Controllers, models.SourceController{Id: c.Id(), Name: c.Name()})
		endpoints, err := sourceEndpoints(c)
		if err != nil {
			return out, err
		}
		out.Endpoints = append(out.Endpoints, endpoints...)
	}
	for _, section := range models.Sections {
		files, err := s.DtoFiles(section)
		if err != nil {
			return out, err
		}
		for _, f := range sortedByName(files, (*models.DtoFile).Name) {
			dtos, err := sourceDtos(f)
			if err != nil {
				return out, err
			}
			out.Dtos = append(out.Dtos, dtos...)
		}
	}

	return out, nil
}

func sourceEndpoints(c *models.Controller) ([]models.SourceEndpoint, error) {
	endpoints, err := c.Endpoints()
	if err != nil {
		return nil, err
	}
	out := make([]models.SourceEndpoint, 0, len(endpoints))
	for _, e := range endpoints {
		endpoint, err := e.SourceEndpoint()
		if err != nil {
			return nil, err
		}
		out = append(out, endpoint)
	}

	return out, nil
}

func sourceDtos(f *models.DtoFile) ([]models.SourceDto, error) {
	dtos, err := f.Dtos()
	if err != nil {
		return nil, err
	}
	out := make([]models.SourceDto, 0, len(dtos))
	for _, d := range sortedByName(dtos, (*models.Dto).Name) {
		fields, err := d.Fields()
		if err != nil {
			return nil, err
		}
		dto := models.SourceDto{Id: d.Id(), Section: f.Section(), Name: d.Name()}
		for _, field := range fields {
			dto.Fields = append(dto.Fields, field.SourceField())
		}
		out = append(out, dto)
	}

	return out, nil
}

// linkedClient — содержимое клиента c, связанное с источником source, и снимок источника.
func linkedClient(c *models.Client, source *models.Service) (models.SourceApi, models.ClientState, error) {
	src, err := sourceApi(source)
	if err != nil {
		return src, models.ClientState{}, err
	}
	st, err := c.State()

	return src, models.LinkClient(src, st), err
}

// SelectClient отмечает и снимает endpoint и поля источника у клиента id (№17).
func (r *Repositories) SelectClient(id uuid.UUID, items []models.SelectItem) error {
	return r.changeClient(id, func(src models.SourceApi, st models.ClientState) (models.ClientState, error) {
		return models.SelectClient(src, st, items)
	})
}

// RefreshClient убирает расхождения клиента id с источником (№23).
func (r *Repositories) RefreshClient(id uuid.UUID) error {
	return r.changeClient(id, func(src models.SourceApi, st models.ClientState) (models.ClientState, error) {
		return models.RefreshClient(src, st), nil
	})
}

// changeClient записывает клиента id в состоянии, которое даёт change. Ошибки значений — до любых изменений.
func (r *Repositories) changeClient(id uuid.UUID, change func(models.SourceApi, models.ClientState) (models.ClientState, error)) error {
	c, source, err := r.sourcedClient(id)
	if err != nil {
		return err
	}
	src, st, err := linkedClient(c, source)
	if err != nil {
		return err
	}
	if st, err = change(src, st); err != nil {
		return err
	}
	if err := c.CheckState(st); err != nil {
		return err
	}

	err = r.writeDraft(func() error {
		if err := c.SetState(st); err != nil {
			return midWrite(err)
		}
		return c.Service().Flush()
	})
	if err != nil {
		return err
	}

	return r.renewClient(c)
}

// sourcedClient — записанный клиент id и его источник; ошибка — клиент не записан или источника нет.
func (r *Repositories) sourcedClient(id uuid.UUID) (*models.Client, *models.Service, error) {
	c, ok := r.clients[id]
	if !ok {
		if r.clientDrafts.has(id) {
			return nil, nil, badRequest("client is not saved")
		}
		return nil, nil, notFound("repository: client '%s' not found", id)
	}
	source, err := clientSource(c)
	if err == nil && source == nil {
		err = badRequest("source of client '%s' is not found", c.Name())
	}

	return c, source, err
}

// renewClient регистрирует узлы клиента c после записи состояния; черновики удалённых методов удаляются.
func (r *Repositories) renewClient(c *models.Client) error {
	before := r.clientMethods(c)
	r.forgetClient(c)
	if err := r.registerClient(c, map[uuid.UUID]bool{}); err != nil {
		return err
	}
	for _, id := range before {
		if _, ok := r.endpoints[id]; !ok {
			r.endpointDrafts.remove(id)
		}
	}

	return nil
}

func badRequest(format string, args ...any) error {
	return echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf(format, args...))
}
