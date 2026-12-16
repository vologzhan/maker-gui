package models

import (
	"cmp"
	"slices"

	"github.com/google/uuid"
)

// DeleteDtoLinks — список при удалении Dto root: поля object других Dto (№19.4) и endpoint, у
// которых он выбран (№20).
func DeleteDtoLinks(g ApiGraph, root uuid.UUID) LinkList {
	p := apiPlan{g: g, list: LinkList{Root: root}}
	p.deleteDtos(idSet{root: true}, root, uuid.Nil)
	p.strayMethods(root, "", root)

	return p.list
}

// DeleteFileLinks — список при удалении файла root: то же для всех его Dto; поля и Dto самого файла
// удаляются вместе с ним и не входят.
func DeleteFileLinks(g ApiGraph, root uuid.UUID) LinkList {
	p := apiPlan{g: g, list: LinkList{Root: root}}
	p.deleteFile(g.file(root), root, uuid.Nil)

	return p.list
}

// DeleteControllerLinks — список при удалении контроллера root: файлы Dto его имени (№22, №26). По
// умолчанию Delete, а если их Dto использует кто-то ещё — Keep. Ссылки на Dto файла видны, когда
// выбрано его удаление. Пустой файл черновика контроллера удаляется без вопроса.
func DeleteControllerLinks(g ApiGraph, root uuid.UUID) LinkList {
	p := apiPlan{g: g, list: LinkList{Root: root}}
	groups := g.groups(g.controller(root))
	for _, f := range groups {
		dtos := g.dtosOf(f.Id)
		if f.Owner == root && len(dtos) == 0 {
			continue
		}
		row := Link{
			Service: g.Service, Id: f.Id, Text: fileText(f), Draft: f.Draft, Kind: KindFile, Causes: []uuid.UUID{root},
			Actions: []LinkAction{ActionDelete, ActionKeep}, Default: ActionDelete, UsedBy: g.usedBy(dtos, root),
		}
		if len(row.UsedBy) > 0 {
			row.Default = ActionKeep
		}
		p.list.Links = append(p.list.Links, row)
	}
	for _, f := range groups {
		p.deleteFile(f, f.Id, root)
	}

	return p.list
}

// RenameControllerLinks — список при переименовании контроллера root: файлы его имени (№27) и Dto с
// автоименем, выбранные у его endpoint (№29, №48).
func RenameControllerLinks(g ApiGraph, root uuid.UUID, newName string) LinkList {
	p := apiPlan{g: g, list: LinkList{Root: root}}
	c := g.controller(root)
	if !p.renamed(c.Name, newName) {
		return p.list
	}
	for _, f := range g.groups(c) {
		if f.Owner != root { // файл черновика следует за именем сам
			p.renameFile(f, newName)
		}
	}
	p.renameController(c, newName, root)

	return p.list
}

// RenameEndpointLinks — список при переименовании endpoint root: выбранные у него Dto с автоименем.
func RenameEndpointLinks(g ApiGraph, root uuid.UUID, newName string) LinkList {
	p := apiPlan{g: g, list: LinkList{Root: root}}
	e := g.endpoint(root)
	if p.renamed(e.Name, newName) {
		p.renameAutoDtos(e, renamedEndpointDto(g.controller(e.Controller), e.Name, newName), root)
	}

	return p.list
}

// RenameFileLinks — список при переименовании файла root: контроллер его имени и такой же файл
// второго раздела (№27); Dto с автоименем зависят от строки контроллера. Файл черновика контроллера
// получает ручное имя и ни с чем не связан.
func RenameFileLinks(g ApiGraph, root uuid.UUID, newName string) LinkList {
	p := apiPlan{g: g, list: LinkList{Root: root}}
	newName = SnakeName(newName)
	file := g.file(root)
	if !p.renamed(file.Name, newName) || file.Owner != uuid.Nil {
		return p.list
	}
	var controllers []ApiController
	for _, c := range g.Controllers {
		if c.Unsaved || SnakeName(c.Name) != file.Name {
			continue
		}
		controllers = append(controllers, c)
		free := len(notReserved(newName, controllerReserved)) == 0 &&
			!slices.ContainsFunc(g.Controllers, func(other ApiController) bool { return other.Id != c.Id && SnakeName(other.Name) == newName })
		p.renameRow(c.Id, KindController, c.Name, newName, c.Draft, free)
	}
	for _, f := range g.Files {
		if f.Id != root && f.Name == file.Name && f.Owner == uuid.Nil {
			p.renameFile(f, newName)
		}
	}
	for _, c := range controllers {
		p.renameController(c, newName, c.Id)
	}

	return p.list
}

// RenameDtoLinks — список при переименовании Dto root: ссылки на него меняются сами, остаётся
// предупреждение о рукописном коде (№45).
func RenameDtoLinks(g ApiGraph, root uuid.UUID, newName string) LinkList {
	p := apiPlan{g: g, list: LinkList{Root: root}}
	if p.renamed(g.dto(root).Name, SnakeName(newName)) {
		p.renameDto(root, root)
	}

	return p.list
}

// apiPlan — сборка списка окна по снимку g.
type apiPlan struct {
	g    ApiGraph
	list LinkList
}

// renamed — имя меняется; у черновика без имени связей по имени нет.
func (p *apiPlan) renamed(from, to string) bool { return from != "" && from != to }

// renameRow — строка-переименование, зависящая от корня; занятое или недопустимое новое имя (free == false) —
// доступен только Keep (№46).
func (p *apiPlan) renameRow(id uuid.UUID, kind LinkKind, text, newName string, draft, free bool) {
	row := Link{
		Service: p.g.Service, Id: id, Text: text, NewName: newName, Draft: draft, Kind: kind, Causes: []uuid.UUID{p.list.Root},
		Actions: []LinkAction{ActionRename, ActionKeep}, Default: ActionRename,
	}
	if !free {
		row.Actions, row.Default = []LinkAction{ActionKeep}, ActionKeep
	}
	p.list.Links = append(p.list.Links, row)
}

func (p *apiPlan) renameFile(f ApiFile, newName string) {
	newName = SnakeName(newName)
	free := !slices.ContainsFunc(p.g.Files, func(other ApiFile) bool {
		return other.Id != f.Id && other.Section == f.Section && other.Name == newName
	})
	p.renameRow(f.Id, KindFile, fileText(f), newName, f.Draft, free)
}

// renameController — строки Dto с автоименем у endpoint контроллера c; cause — его строка или корень.
func (p *apiPlan) renameController(c ApiController, newName string, cause uuid.UUID) {
	for _, e := range p.g.Endpoints {
		if e.Controller == c.Id {
			from, to := DtoParts{c.Name, e.Name}, DtoParts{newName, e.Name}
			p.renameAutoDtos(e, func(name string, taken []string) (string, bool) { return RenamedDtoName(name, from, to, taken) }, cause)
		}
	}
}

// dtoRename — новое имя Dto name; taken — остальные имена раздела. false — имя ручное или не меняется.
type dtoRename func(name string, taken []string) (string, bool)

// renamedEndpointDto — правило для Dto endpoint контроллера или ручного клиента c после смены его имени.
func renamedEndpointDto(c ApiController, from, to string) dtoRename {
	return func(name string, taken []string) (string, bool) {
		if c.Client {
			return RenamedMethodDtoName(name, from, to, taken)
		}

		return RenamedDtoName(name, DtoParts{c.Name, from}, DtoParts{c.Name, to}, taken)
	}
}

// renameAutoDtos — строки Dto, которые выбраны у e и получают имя от rename (№48). Занятыми считаются и
// прежние имена остальных Dto, и имена, уже выданные строкам: у любой могут выбрать Keep.
func (p *apiPlan) renameAutoDtos(e ApiEndpoint, rename dtoRename, cause uuid.UUID) {
	for _, d := range p.g.Dtos {
		if !slices.Contains(e.Dtos, d.Id) || slices.ContainsFunc(p.list.Links, func(l Link) bool { return l.Id == d.Id }) {
			continue
		}
		section := p.g.file(d.File).Section
		taken := p.g.sectionNames(section, d.Id)
		for _, l := range p.list.Links {
			if l.Kind == KindDto && p.g.file(p.g.dto(l.Id).File).Section == section {
				taken = append(taken, l.NewName)
			}
		}
		name, ok := rename(d.Name, taken)
		if !ok {
			continue
		}
		p.list.Links = append(p.list.Links, Link{
			Service: p.g.Service, Id: d.Id, Text: p.g.dtoText(d), NewName: name, Draft: d.Draft, Kind: KindDto, Causes: []uuid.UUID{cause},
			Actions: []LinkAction{ActionRename, ActionKeep}, Default: ActionRename,
		})
		p.renameDto(d.Id, d.Id)
	}
}

// renameDto — рукописный код, который называет Dto id: его фабрика и методы, фабрики и методы Dto,
// которые его содержат, и обработчики endpoint.
func (p *apiPlan) renameDto(id, cause uuid.UUID) {
	if d := p.g.dto(id); d.FactoryChanged || len(d.MethodFiles) > 0 {
		p.manualDto(d, cause)
	}
	p.manualUsers(idSet{id: true}, cause, uuid.Nil)
}

// deleteFile — последствия удаления файла f: ссылки на его Dto и методы этих Dto в чужих файлах.
func (p *apiPlan) deleteFile(f ApiFile, cause, controller uuid.UUID) {
	dtos := p.g.dtosOf(f.Id)
	p.deleteDtos(dtos, cause, controller)
	for _, d := range p.g.Dtos {
		if dtos[d.Id] {
			p.strayMethods(d.Id, f.Name, cause)
		}
	}
}

// deleteDtos — последствия удаления gone: строки полей остальных Dto, по тексту, и предупреждения.
// Endpoint контроллера controller удаляются вместе с ним и не входят.
func (p *apiPlan) deleteDtos(gone idSet, cause, controller uuid.UUID) {
	var rows []Link
	for _, f := range p.g.Fields {
		if !gone[f.Dto] && gone.any(f.Dtos) {
			rows = append(rows, Link{
				Service: p.g.Service, Id: f.Id, Text: p.g.fieldText(f), Draft: f.Draft, Kind: KindField, Causes: []uuid.UUID{cause},
				Actions: []LinkAction{ActionUnlink, ActionDelete}, Default: ActionUnlink,
			})
		}
	}
	slices.SortStableFunc(rows, func(a, b Link) int { return cmp.Compare(a.Text, b.Text) })
	p.list.Links = append(p.list.Links, rows...)

	for _, e := range p.g.Endpoints {
		if e.Controller == controller || !gone.any(e.Dtos) {
			continue
		}
		p.list.Endpoints = addNote(p.list.Endpoints, p.endpointNote(e), cause)
		if e.HttpNameTaken { // http.Empty в таком файле не соберётся (Р10)
			p.list.Manual = addNote(p.list.Manual, p.endpointNote(e), cause)
		}
	}
	p.manualUsers(gone, cause, controller)
}

// strayMethods — рукописные методы удаляемого Dto id, которые останутся в файлах фабрик, кроме file (№51).
func (p *apiPlan) strayMethods(id uuid.UUID, file string, cause uuid.UUID) {
	d := p.g.dto(id)
	if slices.ContainsFunc(d.MethodFiles, func(name string) bool { return name != file }) {
		p.manualDto(d, cause)
	}
}

// manualUsers — рукописный код, который может называть Dto ids: обработчики endpoint, чей Dto — один
// из ids или содержит его, и фабрики и методы содержащих Dto. Endpoint контроллера controller не входят.
func (p *apiPlan) manualUsers(ids idSet, cause, controller uuid.UUID) {
	holders := p.g.holders(ids)
	for _, d := range p.g.Dtos {
		if holders[d.Id] && (d.FactoryChanged || len(d.MethodFiles) > 0) {
			p.manualDto(d, cause)
		}
	}
	for _, e := range p.g.Endpoints {
		if e.Controller != controller && e.HandlerChanged && (ids.any(e.Dtos) || holders.any(e.Dtos)) {
			p.list.Manual = addNote(p.list.Manual, p.endpointNote(e), cause)
		}
	}
}

func (p *apiPlan) manualDto(d ApiDto, cause uuid.UUID) {
	p.list.Manual = addNote(p.list.Manual, LinkNote{Service: p.g.Service, Id: d.Id, Kind: KindDto, Text: p.g.dtoText(d)}, cause)
}

func (p *apiPlan) endpointNote(e ApiEndpoint) LinkNote {
	return LinkNote{Service: p.g.Service, Id: e.Id, Kind: KindEndpoint, Text: p.g.endpointText(e)}
}

// addNote добавляет причину cause к пункту note, а если пункта ещё нет — и сам пункт.
func addNote(notes []LinkNote, note LinkNote, cause uuid.UUID) []LinkNote {
	i := slices.IndexFunc(notes, func(n LinkNote) bool { return n.Id == note.Id })
	if i < 0 {
		i, notes = len(notes), append(notes, note)
	}
	if !slices.Contains(notes[i].Causes, cause) {
		notes[i].Causes = append(notes[i].Causes, cause)
	}

	return notes
}

// usedBy — кто использует dtos, кроме них самих и endpoint контроллера controller: endpoint, затем
// поля других Dto.
func (g ApiGraph) usedBy(dtos idSet, controller uuid.UUID) []string {
	var out []string
	for _, e := range g.Endpoints {
		if e.Controller != controller && dtos.any(e.Dtos) {
			out = append(out, g.endpointText(e))
		}
	}
	for _, f := range g.Fields {
		if !dtos[f.Dto] && dtos.any(f.Dtos) {
			out = append(out, g.fieldText(f))
		}
	}

	return out
}
