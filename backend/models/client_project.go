package models

import (
	"slices"

	"github.com/google/uuid"
)

// SelectItem — галочка endpoint или поля источника.
type SelectItem struct {
	Id       uuid.UUID
	Selected bool
}

// SelectClient включает и выключает endpoint и поля источника. Порядок items не важен. Новый Dto входит со
// всеми полями, вложенные — с полем, которое на них ссылается; Dto, на который перестали ссылаться,
// уходит (№37). Поле Dto, которого в клиенте нет, не выбирается.
func SelectClient(src SourceApi, st ClientState, items []SelectItem) (ClientState, error) {
	on, off, err := src.selection(items)
	if err != nil {
		return ClientState{}, err
	}

	p := newProjector(src, st)
	p.st.Methods = slices.DeleteFunc(p.st.Methods, func(m ClientMethod) bool { return off[m.Source] })
	for _, e := range src.Endpoints {
		if on[e.Id] && !off[e.Id] && findId(p.st.Methods, e.Id, methodSource) == nil {
			p.addMethod(e)
		}
	}
	// поле приводит вложенный Dto, чьи поля тоже могут быть в on: он входит целиком
	for _, d := range src.Dtos {
		p.addFields(d, func(f SourceField) bool { return on[f.Id] })
	}
	for i := range p.st.Dtos {
		d := &p.st.Dtos[i]
		d.Fields = slices.DeleteFunc(d.Fields, func(f ClientField) bool { return off[f.Source] })
	}
	p.prune(st.strays())

	return p.st, nil
}

// selection — включённые и выключенные узлы источника.
func (a SourceApi) selection(items []SelectItem) (on, off idSet, err error) {
	on, off = idSet{}, idSet{}
	for _, item := range items {
		if err := a.checkItem(item); err != nil {
			return nil, nil, err
		}
		if item.Selected {
			on[item.Id] = true
		} else {
			off[item.Id] = true
		}
	}

	return on, off, nil
}

// checkItem — узел есть в источнике, и поле path не выключают.
func (a SourceApi) checkItem(item SelectItem) error {
	if findId(a.Endpoints, item.Id, sourceEndpointId) != nil {
		return nil
	}
	for _, d := range a.Dtos {
		f := findId(d.Fields, item.Id, sourceFieldId)
		if f == nil {
			continue
		}
		if f.isPath() && !item.Selected {
			return FieldErr("items", "field '%s' is a part of the path and cannot be turned off", f.Name)
		}
		return nil
	}

	return FieldErr("items", "endpoint or field '%s' is not found in the source", item.Id)
}

// RefreshClient — состояние без расхождений с источником: пропавшее удалено, изменившееся переписано,
// недостающие поля path добавлены. Имена, настройки методов и выбор полей сохраняются.
func RefreshClient(src SourceApi, st ClientState) ClientState {
	// имена Dto, которые уходят, достаются новым
	kept := idSet{}
	for _, d := range refreshed(src, st).Dtos {
		kept[d.Id] = true
	}
	st.Dtos = slices.DeleteFunc(slices.Clone(st.Dtos), func(d ClientDto) bool { return !kept[d.Id] })

	return refreshed(src, st)
}

func refreshed(src SourceApi, st ClientState) ClientState {
	p := newProjector(src, st)
	p.st.Methods = slices.DeleteFunc(p.st.Methods, func(m ClientMethod) bool {
		return findId(src.Endpoints, m.Source, sourceEndpointId) == nil
	})
	for i := range p.st.Methods {
		p.syncMethod(i, nil, *findId(src.Endpoints, p.st.Methods[i].Source, sourceEndpointId))
	}
	for _, d := range src.Dtos {
		p.refreshDto(d)
	}
	p.prune(nil)

	return p.st
}

func (p *projector) refreshDto(src SourceDto) {
	d := findId(p.st.Dtos, src.Id, clientDtoSource)
	if d == nil {
		return
	}
	d.Fields = slices.DeleteFunc(d.Fields, func(f ClientField) bool {
		return findId(src.Fields, f.Source, sourceFieldId) == nil
	})
	for _, f := range src.Fields {
		p.syncField(src.Id, nil, f)
	}
	p.addFields(src, SourceField.isPath)
}

// FollowSource — состояние клиента после правки источника: меняется только то, чем after отличается от
// before; прежнее расхождение остаётся (№23). Состояние st связано с before. За источником следуют
// автоматические имена, кроме узлов клиента keep; ссылка, путь, HTTP-метод, типы и имена в запросе
// обновляются всегда (№24, №33).
func FollowSource(before, after SourceApi, st ClientState, keep []uuid.UUID) ClientState {
	out, _ := followSource(before, after, st, keep)

	return out
}

// followSource — FollowSource и новые имена, которые в клиенте уже заняты: узел получил имя с номером.
func followSource(before, after SourceApi, st ClientState, keep []uuid.UUID) (ClientState, map[uuid.UUID]string) {
	p := newProjector(after, st)
	for _, id := range keep {
		p.keep[id] = true
	}
	p.st.Methods = slices.DeleteFunc(p.st.Methods, func(m ClientMethod) bool {
		return findId(before.Endpoints, m.Source, sourceEndpointId) != nil && findId(after.Endpoints, m.Source, sourceEndpointId) == nil
	})

	// сначала имена: новые узлы занимают то, что освободилось
	for _, old := range before.Dtos {
		if now := findId(after.Dtos, old.Id, sourceDtoId); now != nil {
			p.renameDto(old, *now)
		}
	}
	for i := range p.st.Methods {
		p.followMethod(before, i)
	}
	for _, old := range before.Dtos {
		if now := findId(after.Dtos, old.Id, sourceDtoId); now != nil {
			p.followFields(old, *now)
		}
	}
	p.prune(st.strays())

	// удалённый Dto, на который ссылается прежнее расхождение, остаётся без Source
	return LinkClient(after, p.st), p.busy
}

func (p *projector) renameDto(old, now SourceDto) {
	d := findId(p.st.Dtos, old.Id, clientDtoSource)
	if d == nil {
		return
	}
	d.Ref = SnakeName(now.Name)
	p.rename(d.Id, &d.Name, old.Name, now.Name, p.freeDto(d.Section, d.Id))
}

func (p *projector) followMethod(before SourceApi, i int) {
	m := &p.st.Methods[i]
	old := findId(before.Endpoints, m.Source, sourceEndpointId)
	if old == nil {
		return
	}
	now := *findId(p.src.Endpoints, m.Source, sourceEndpointId)
	p.rename(m.Id, &m.Name, before.parts(*old).base(), p.src.parts(now).base(), p.freeMethod(m.Id))
	p.syncMethod(i, old, now)
}

func (p *projector) followFields(old, now SourceDto) {
	d := findId(p.st.Dtos, old.Id, clientDtoSource)
	if d == nil {
		return
	}
	d.Fields = slices.DeleteFunc(d.Fields, func(f ClientField) bool {
		return findId(old.Fields, f.Source, sourceFieldId) != nil && findId(now.Fields, f.Source, sourceFieldId) == nil
	})

	for _, f := range now.Fields {
		p.followField(now.Id, findId(old.Fields, f.Id, sourceFieldId), f)
	}
}

// followField — поле источника f после правки; old — до неё, nil — его не было. Невыбранное поле входит в
// клиент, только когда становится частью пути (№45).
func (p *projector) followField(dto uuid.UUID, old *SourceField, f SourceField) {
	d := findId(p.st.Dtos, dto, clientDtoSource)
	selected := findId(d.Fields, f.Id, clientFieldSource) != nil
	if !selected && (!f.isPath() || old != nil && old.isPath()) {
		return
	}
	if old == nil || old.Name != f.Name {
		d.dropRef(f.Name)
	}
	if !selected {
		p.addField(dto, f)
		return
	}

	field := findId(d.Fields, f.Id, clientFieldSource)
	p.rename(field.Id, &field.Name, old.Name, f.Name, freeField(*d, field.Id))
	p.syncField(dto, old, f)
}

// dropRef убирает поле без узла источника, чьё имя в запросе заняло другое поле источника: два поля с
// одним именем не попадут в JSON.
func (d *ClientDto) dropRef(name string) {
	d.Fields = slices.DeleteFunc(d.Fields, func(f ClientField) bool {
		return f.Source == uuid.Nil && SnakeName(f.Ref) == SnakeName(name)
	})
}

// projector приводит копию состояния клиента st к источнику src.
type projector struct {
	src  SourceApi
	st   ClientState
	keep idSet
	busy map[uuid.UUID]string
}

func newProjector(src SourceApi, st ClientState) *projector {
	return &projector{src: src, st: st.clone(), keep: idSet{}, busy: map[uuid.UUID]string{}}
}

// rename меняет имя узла клиента id, если оно автоматическое и его не просили оставить.
func (p *projector) rename(id uuid.UUID, name *string, from, to string, free func(string) string) {
	if p.keep[id] {
		return
	}
	wanted, ok := renamedAuto(SnakeName(*name), SnakeName(from), SnakeName(to), func(name string) string { return name })
	if !ok {
		return
	}
	*name, _ = renamedAuto(SnakeName(*name), SnakeName(from), SnakeName(to), free)
	if *name != wanted {
		p.busy[id] = wanted
	}
}

func (p *projector) addMethod(e SourceEndpoint) {
	name := p.freeMethod(uuid.Nil)(p.src.parts(e).base())
	m := ClientMethod{Id: uuid.New(), Source: e.Id, Name: name}
	var at int
	p.st.Methods, at = insertBySource(p.st.Methods, m, ids(p.src.Endpoints, sourceEndpointId), methodSource)
	p.syncMethod(at, nil, e)
}

// syncMethod переносит в метод i то, чем endpoint now отличается от old; nil — всё.
func (p *projector) syncMethod(i int, old *SourceEndpoint, now SourceEndpoint) {
	m := &p.st.Methods[i]
	m.Ref = p.src.endpointRef(now)
	if old == nil || old.Method != now.Method {
		m.Method = now.Method
	}
	if old == nil || old.Path != now.Path {
		m.Path = now.Path
	}
	if old == nil || old.Request != now.Request {
		m.Request = p.dto(now.Request)
	}
	if old == nil || old.Response != now.Response {
		m.Response = p.dto(now.Response)
	}
}

// dto — Dto клиента для Dto источника source; если его ещё нет, входит со всеми полями (№20). UnknownDto
// остаётся: такое состояние не пройдёт CheckState.
func (p *projector) dto(source uuid.UUID) uuid.UUID {
	if source == UnknownDto {
		return UnknownDto
	}
	src := findId(p.src.Dtos, source, sourceDtoId)
	if src == nil {
		return uuid.Nil
	}
	if d := findId(p.st.Dtos, source, clientDtoSource); d != nil {
		return d.Id
	}

	d := ClientDto{Id: uuid.New(), Source: source, Ref: SnakeName(src.Name), Section: src.Section}
	d.Name = p.freeDto(d.Section, d.Id)(SnakeName(src.Name))
	p.st.Dtos, _ = insertBySource(p.st.Dtos, d, ids(p.src.Dtos, sourceDtoId), clientDtoSource)
	p.addFields(*src, func(SourceField) bool { return true })

	return d.Id
}

// addFields добавляет в Dto клиента недостающие поля источника, которые выбирает want.
func (p *projector) addFields(src SourceDto, want func(SourceField) bool) {
	for _, f := range src.Fields {
		d := findId(p.st.Dtos, src.Id, clientDtoSource)
		if d != nil && want(f) && findId(d.Fields, f.Id, clientFieldSource) == nil {
			p.addField(src.Id, f)
		}
	}
}

func (p *projector) addField(dto uuid.UUID, f SourceField) {
	d := findId(p.st.Dtos, dto, clientDtoSource)
	field := ClientField{Id: uuid.New(), Source: f.Id, Name: freeField(*d, uuid.Nil)(SnakeName(f.Name))}
	order := ids(byId(p.src.Dtos, dto, sourceDtoId).Fields, sourceFieldId)
	d.Fields, _ = insertBySource(d.Fields, field, order, clientFieldSource)
	p.syncField(dto, nil, f)
}

// syncField переносит в поле клиента то, чем поле источника now отличается от old; nil — всё. Поле не
// выбрано — ничего не меняется.
func (p *projector) syncField(dto uuid.UUID, old *SourceField, now SourceField) {
	find := func() *ClientField {
		return findId(findId(p.st.Dtos, dto, clientDtoSource).Fields, now.Id, clientFieldSource)
	}
	if find() == nil {
		return
	}
	if old == nil || old.Type != now.Type {
		typ := now.Type
		typ.Dto = p.dto(now.Type.Dto) // может сдвинуть список Dto
		find().Type = typ
	}

	f := find()
	f.Ref = now.Name
	if old == nil || old.Header != now.Header || !slices.Equal(old.Sources, now.Sources) {
		f.Sources, f.Header = slices.Clone(now.Sources), now.Header
	}
}

// prune убирает Dto, до которых не дойти ни от методов, ни от strays.
func (p *projector) prune(strays idSet) {
	used := p.st.reachable(strays)
	p.st.Dtos = slices.DeleteFunc(p.st.Dtos, func(d ClientDto) bool { return !used[d.Id] })
}

// Свободные имена: self — узел, чьё прежнее имя не мешает.

func (p *projector) freeMethod(self uuid.UUID) func(string) string {
	return func(base string) string {
		var taken []Named
		for _, m := range p.st.Methods {
			if m.Id != self {
				taken = append(taken, Named{Name: m.Name})
			}
		}

		return SnakeName(FreeName(base, taken, SnakeName))
	}
}

func (p *projector) freeDto(section Section, self uuid.UUID) func(string) string {
	return func(base string) string {
		var taken []string
		for _, d := range p.st.Dtos {
			if d.Id != self && d.Section == section {
				taken = append(taken, d.Name)
			}
		}

		return freeDtoName(base, taken)
	}
}

func freeField(d ClientDto, self uuid.UUID) func(string) string {
	return func(base string) string {
		var taken []Named
		for _, f := range d.Fields {
			if f.Id != self {
				taken = append(taken, Named{Name: f.Name})
			}
		}

		return SnakeName(FreeName(base, taken, SnakeName))
	}
}

func ids[T any](items []T, idOf func(T) uuid.UUID) []uuid.UUID {
	out := make([]uuid.UUID, 0, len(items))
	for _, item := range items {
		out = append(out, idOf(item))
	}

	return out
}

// insertBySource вставляет item после тех узлов, что стоят раньше него в источнике, и возвращает место;
// остальные узлы порядок не меняют.
func insertBySource[T any](items []T, item T, order []uuid.UUID, sourceOf func(T) uuid.UUID) ([]T, int) {
	earlier := idSet{}
	for _, id := range order[:slices.Index(order, sourceOf(item))] {
		earlier[id] = true
	}
	at := 0
	for i, other := range items {
		if earlier[sourceOf(other)] {
			at = i + 1
		}
	}

	return slices.Insert(items, at, item), at
}
