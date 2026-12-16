package repository

import (
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/vologzhan/maker-gui/models"
)

// DeleteDtoType удаляет Dto id — записанный или черновик — по выбору req (№19.4, №20). Не nil-список —
// ничего не записано: нужен (новый) выбор.
func (r *Repositories) DeleteDtoType(id uuid.UUID, req LinkRequest) (*models.LinkList, error) {
	areaId, _, ok := r.filePlace(r.dtoFile(id))
	if !ok {
		return nil, r.missing("dto", id)
	}

	return r.deleteLinked(areaId, id, req, models.DeleteDtoLinks, models.DeleteFromSource(id), &apiDelete{dtos: map[uuid.UUID]bool{id: true}})
}

// onlyClients — удаление узла, от которого в своём разделе ничего не зависит: в списке только клиенты.
func onlyClients(_ models.ApiGraph, root uuid.UUID) models.LinkList {
	return models.LinkList{Root: root}
}

// DeleteEndpointNode удаляет endpoint id — записанный или черновик. Не nil-список — ничего не записано.
func (r *Repositories) DeleteEndpointNode(id uuid.UUID, req LinkRequest) (*models.LinkList, error) {
	ownerId, _, err := r.endpointPlace(id)
	if err != nil {
		return nil, err
	}

	return r.deleteLinked(r.areaOf(ownerId), id, req, onlyClients, models.DeleteFromSource(id), &apiDelete{endpoint: id})
}

// DeleteFieldNode удаляет поле id — записанное или черновик. Не nil-список — ничего не записано.
func (r *Repositories) DeleteFieldNode(id uuid.UUID, req LinkRequest) (*models.LinkList, error) {
	dtoId, _, err := r.fieldPlace(uuid.Nil, id, PutUpdate)
	if err != nil {
		return nil, err
	}
	areaId, _, _ := r.filePlace(r.dtoFile(dtoId))

	return r.deleteLinked(areaId, id, req, onlyClients, models.DeleteFromSource(id), &apiDelete{fields: []uuid.UUID{id}})
}

// DeleteFileWithDtos удаляет файл id вместе с Dto, которые в нём показаны.
func (r *Repositories) DeleteFileWithDtos(id uuid.UUID, req LinkRequest) (*models.LinkList, error) {
	areaId, _, ok := r.filePlace(id)
	if !ok {
		return nil, r.missing("file", id)
	}
	if err := r.checkFilesEditable(areaId); err != nil {
		return nil, err
	}

	var dtos []uuid.UUID
	for dto := range r.dtos {
		if r.dtoFile(dto) == id {
			dtos = append(dtos, dto)
		}
	}

	return r.deleteLinked(areaId, id, req, models.DeleteFileLinks, models.DeleteFromSource(dtos...), &apiDelete{dtos: map[uuid.UUID]bool{}, files: []uuid.UUID{id}})
}

// DeleteControllerWithFiles удаляет контроллер id с endpoint и, по выбору, файлы его имени (№26). У
// черновика контроллера это его файлы: пустые удаляются молча, с Keep файл остаётся под своим именем.
func (r *Repositories) DeleteControllerWithFiles(id uuid.UUID, req LinkRequest) (*models.LinkList, error) {
	if !r.controllerExists(id) {
		return nil, notFound("repository: controller '%s' not found", id)
	}

	return r.deleteLinked(r.parentOf(id), id, req, models.DeleteControllerLinks, models.DeleteFromSource(id), &apiDelete{dtos: map[uuid.UUID]bool{}, controller: id})
}

// apiDelete — удаление узлов API: контроллер и endpoint (uuid.Nil — нет), файлы, все удаляемые Dto и действия над
// полями, которые на них ссылаются.
type apiDelete struct {
	controller uuid.UUID
	endpoint   uuid.UUID
	files      []uuid.UUID
	dtos       map[uuid.UUID]bool
	unlink     []uuid.UUID
	fields     []uuid.UUID
	// moves — Dto удаляемых файлов, у которых ждёт записи перенос в другой файл
	moves []dtoMove
	// unlinked — значения полей, разорванных на диске
	unlinked map[uuid.UUID]models.FieldValues
}

type dtoMove struct {
	dto  *models.Dto
	file *models.DtoFile
}

// deleteLinked удаляет узел id области areaId со связанными по выбору req; source — то же удаление в снимке
// источника.
func (r *Repositories) deleteLinked(areaId, id uuid.UUID, req LinkRequest, links func(models.ApiGraph, uuid.UUID) models.LinkList, source models.SourceEdit, p *apiDelete) (*models.LinkList, error) {
	g, err := r.apiGraph(areaId, uuid.Nil)
	if err != nil {
		return nil, err
	}
	list, err := r.withClients(areaId, g, links(g, id), source)
	if err != nil {
		return nil, err
	}
	ops, ok := req.accept(list)
	if !ok {
		return &list, nil
	}
	if err := r.planDelete(p, g, ops); err != nil {
		return nil, err
	}
	if area := r.area(areaId); area != nil {
		err := r.writeDraft(func() error {
			return r.changeApi(area.Service(), ops, func() error { return r.deleteApi(area, p) })
		})
		if err != nil {
			return nil, err
		}
	}
	r.afterApiDelete(p)
	_, err = r.settle()

	return nil, err
}

// planDelete раскладывает выбор ops; ошибки — до любых изменений.
func (r *Repositories) planDelete(p *apiDelete, g models.ApiGraph, ops []models.LinkOp) error {
	for _, op := range ops {
		switch op.Kind {
		case models.OpDeleteFile:
			p.files = append(p.files, op.Id)
		case models.OpUnlinkField:
			p.unlink = append(p.unlink, op.Id)
		case models.OpDeleteField:
			p.fields = append(p.fields, op.Id)
		}
	}
	for _, file := range p.files {
		for _, d := range g.Dtos {
			if d.File == file {
				p.dtos[d.Id] = true
			}
		}
	}
	for _, file := range p.files {
		if err := r.planMoves(p, file); err != nil {
			return err
		}
	}

	return nil
}

// planMoves — Dto, записанные в файле fileId, но уже показанные в другом, не удаляются, а переезжают. Если
// другого файла на диске ещё нет, удалять рано.
func (r *Repositories) planMoves(p *apiDelete, fileId uuid.UUID) error {
	f, ok := r.files[fileId]
	if !ok {
		return nil
	}
	dtos, err := f.Dtos()
	if err != nil {
		return err
	}
	for _, d := range dtos {
		if p.dtos[d.Id()] {
			continue
		}
		target, ok := r.files[r.dtoFile(d.Id())]
		if !ok {
			return echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("Dto '%s' is not moved out of file '%s' yet: save its new file first", d.Name(), f.Name()))
		}
		p.moves = append(p.moves, dtoMove{d, target})
	}

	return nil
}

// deleteApi — удаление записанного в памяти: ссылки убираются, пока Dto на месте, затем удаляются сами узлы.
func (r *Repositories) deleteApi(area models.ApiArea, p *apiDelete) error {
	for _, m := range p.moves {
		if err := m.dto.Move(m.file); err != nil {
			return midWrite(err)
		}
	}
	if err := r.unlinkDtos(area, p); err != nil {
		return midWrite(err)
	}
	if err := r.deleteDtoNodes(p); err != nil {
		return err
	}

	return r.deleteOwners(p)
}

func (r *Repositories) deleteDtoNodes(p *apiDelete) error {
	for id := range p.dtos {
		if d, ok := r.dtos[id]; ok {
			if err := d.Delete(); err != nil {
				return err
			}
			r.DeleteDto(d)
		}
	}
	for _, id := range p.files {
		if f, ok := r.files[id]; ok {
			if err := f.Delete(); err != nil {
				return err
			}
			r.DeleteDtoFile(f)
		}
	}

	return nil
}

// deleteOwners — контроллер и endpoint.
func (r *Repositories) deleteOwners(p *apiDelete) error {
	if c, ok := r.controllers[p.controller]; ok {
		if err := c.Delete(); err != nil {
			return err
		}
		r.DeleteController(c)
	}
	if e, ok := r.endpoints[p.endpoint]; ok {
		if err := e.Delete(); err != nil {
			return err
		}
		r.DeleteEndpoint(e)
	}

	return nil
}

// unlinkDtos убирает записанные ссылки на удаляемые Dto: поля — по выбору, endpoint — всегда (№20).
func (r *Repositories) unlinkDtos(area models.ApiArea, p *apiDelete) error {
	for _, id := range p.fields {
		if f, ok := r.fields[id]; ok {
			if err := f.Delete(); err != nil {
				return err
			}
			r.DeleteField(f)
		}
	}
	p.unlinked = map[uuid.UUID]models.FieldValues{}
	for _, id := range p.unlink {
		if f, ok := r.fields[id]; ok && p.dtos[writtenRef(f)] {
			v, err := f.Unlink()
			if err != nil {
				return err
			}
			p.unlinked[id] = v
		}
	}
	for id := range p.dtos {
		d, ok := r.dtos[id]
		if !ok {
			continue
		}
		endpoints, err := area.DtoEndpoints(d)
		if err != nil {
			return err
		}
		for _, e := range endpoints {
			if err := e.DropDto(d.Section()); err != nil {
				return err
			}
		}
	}

	return nil
}

// afterApiDelete — черновики после записи: ссылки на удалённые Dto у полей становятся пустым типом, у
// endpoint — пустым выбором; у удалённого черновиков нет.
func (r *Repositories) afterApiDelete(p *apiDelete) {
	for _, id := range p.unlink {
		d := r.fieldDrafts.find(id)
		if f, ok := r.fields[id]; ok && d == nil {
			r.fieldDrafts.save(id, f.Dto().Id(), p.unlinked[id])
		} else if d != nil && p.dtos[objectDto(d.Values.Type)] {
			d.Values.Type.Name, d.Values.Type.Dto = "", uuid.Nil
			d.WriteErrors = nil
		}
	}
	for _, d := range r.endpointDrafts.items {
		for _, ref := range []*uuid.UUID{&d.Values.Request, &d.Values.Response} {
			if p.dtos[*ref] {
				*ref, d.WriteErrors = uuid.Nil, nil
			}
		}
	}
	for _, id := range p.fields {
		r.DeleteDraft(id)
	}
	for id := range p.dtos {
		r.DeleteDraft(id)
	}
	for _, id := range p.files {
		r.DeleteDraft(id)
	}
	for _, id := range []uuid.UUID{p.controller, p.endpoint} {
		if id != uuid.Nil {
			r.DeleteDraft(id)
		}
	}
}
