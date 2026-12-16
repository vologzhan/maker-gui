package models

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/util/typeconv"
)

// UnknownDto — Dto метода, чей тип в коде maker не разобрал: такой метод расходится с любым источником.
var UnknownDto = uuid.Max

// State — содержимое клиента по его коду; узлы источника ещё не найдены (LinkClient).
func (c *Client) State() (ClientState, error) {
	var st ClientState
	endpoints, err := c.Endpoints()
	if err != nil {
		return st, err
	}
	for _, e := range endpoints {
		v, err := e.codeValues()
		if err != nil {
			return st, err
		}
		st.Methods = append(st.Methods, ClientMethod{
			Id: e.Id(), Ref: e.Source(), Name: SnakeName(v.Name), Method: v.Method, Path: e.FullPath(),
			Request: v.Request, Response: v.Response, TimeoutMs: v.TimeoutMs, Retries: v.Retries,
		})
	}
	for _, section := range Sections {
		dtos, err := c.Dtos(section)
		if err != nil {
			return st, err
		}
		for _, d := range dtos {
			dto, err := d.clientState()
			if err != nil {
				return st, err
			}
			st.Dtos = append(st.Dtos, dto)
		}
	}

	return st, nil
}

func (d *Dto) clientState() (ClientDto, error) {
	out := ClientDto{Id: d.Id(), Ref: d.Source(), Section: d.Section(), Name: d.Name()}
	fields, err := d.Fields()
	if err != nil {
		return out, err
	}
	for _, f := range fields {
		v, _ := f.Values() // неизвестный тип остаётся пустым
		out.Fields = append(out.Fields, ClientField{
			Id: f.Id(), Ref: f.Source(), Name: SnakeName(v.Name), Type: v.Type, Sources: v.Sources, Header: v.Header,
		})
	}

	return out, nil
}

// codeValues — значения endpoint по коду; вместо типов, которых maker не разобрал, — UnknownDto.
func (e *Endpoint) codeValues() (EndpointValues, error) {
	v, err := e.Values()
	var unknown FieldErrors
	if err != nil && !errors.As(err, &unknown) {
		return v, err
	}
	for section, field := range endpointRefs {
		if slices.ContainsFunc(unknown, func(e FieldError) bool { return e.Name == field }) {
			*v.dto(section) = UnknownDto
		}
	}

	return v, nil
}

// SourceEndpoint — снимок endpoint контроллера для клиентов других сервисов.
func (e *Endpoint) SourceEndpoint() (SourceEndpoint, error) {
	v, err := e.codeValues()

	return SourceEndpoint{
		Id: e.Id(), Controller: e.controller.Id(), Name: v.Name, Method: v.Method, Path: e.FullPath(),
		Request: v.Request, Response: v.Response,
	}, err
}

// SourceField — снимок поля для клиентов других сервисов; неизвестный тип пуст.
func (f *Field) SourceField() SourceField {
	v, _ := f.Values()
	if v.Header == "" && slices.Contains(v.Sources, typeconv.SourceHeader) {
		v.Header = typeconv.HeaderName(v.Name) // как читает util/http
	}

	return newSourceField(f.Id(), v, f.node.ValueString(fieldTags), f.node.ValueString(fieldName))
}

// newSourceField — снимок поля с тегами tags и именем в коде goName.
func newSourceField(id uuid.UUID, v FieldValues, tags, goName string) SourceField {
	return SourceField{Id: id, Name: typeconv.WireName(tags, goName, v.Name), Type: v.Type, Sources: v.Sources, Header: v.Header}
}

// sameCode — методы записаны в коде одинаково; таймаут и повторы ядро не меняет.
func (m ClientMethod) sameCode(to ClientMethod) bool {
	return m.sameCall(to) && m.Ref == to.Ref && m.Name == to.Name
}

func (f ClientField) sameCode(to ClientField) bool { return f.sameWire(to) && f.Name == to.Name }

func (m ClientMethod) values() EndpointValues {
	return EndpointValues{
		Name: m.Name, Method: m.Method, Path: m.Path, Request: m.Request, Response: m.Response,
		TimeoutMs: m.TimeoutMs, Retries: m.Retries,
	}
}

func (f ClientField) values(section Section) FieldValues {
	return FieldValues{Section: section, Name: f.Name, Type: f.Type, Sources: f.Sources, Header: f.Header}
}

// SameCode — состояния записаны в коде одинаково.
func (s ClientState) SameCode(to ClientState) bool {
	return slices.EqualFunc(s.Methods, to.Methods, func(a, b ClientMethod) bool { return a.Id == b.Id && a.sameCode(b) }) &&
		slices.EqualFunc(s.Dtos, to.Dtos, ClientDto.sameCode)
}

func (d ClientDto) sameCode(to ClientDto) bool {
	return d.Id == to.Id && d.Ref == to.Ref && d.Name == to.Name &&
		slices.EqualFunc(d.Fields, to.Fields, func(a, b ClientField) bool { return a.Id == b.Id && a.sameCode(b) })
}

func methodId(m ClientMethod) uuid.UUID     { return m.Id }
func clientFieldId(f ClientField) uuid.UUID { return f.Id }

// CheckState — состояние st можно записать: новое и изменившееся в нём допустимо. Ошибка — поле items.
func (c *Client) CheckState(st ClientState) error {
	old, err := c.State()
	if err != nil {
		return err
	}
	for _, m := range st.Methods {
		if was := findId(old.Methods, m.Id, methodId); was == nil || !was.sameCode(m) {
			if err := m.check(); err != nil {
				return err
			}
		}
	}
	for _, d := range st.Dtos {
		if err := d.check(byId(old.Dtos, d.Id, clientDtoId)); err != nil {
			return err
		}
	}

	return nil
}

// check — ошибки полей, которых нет в old или которые там другие.
func (d ClientDto) check(old ClientDto) error {
	for _, f := range d.Fields {
		if was := findId(old.Fields, f.Id, clientFieldId); was == nil || !was.sameCode(f) {
			if err := f.check(d); err != nil {
				return err
			}
		}
	}

	return nil
}

func (m ClientMethod) check() error {
	if m.Request == UnknownDto || m.Response == UnknownDto {
		return FieldErr("items", "endpoint '%s': unknown type of request or response", m.text())
	}
	if errs := m.values().Validate(); len(errs) > 0 {
		return FieldErr("items", "endpoint '%s': %s", m.text(), errs.Error())
	}

	return nil
}

// check — ошибка поля Dto d.
func (f ClientField) check(d ClientDto) error {
	text := d.text() + " / " + f.Ref
	if f.Type.Name == "" {
		return FieldErr("items", "field '%s': unknown type", text)
	}
	if errs := f.values(d.Section).Validate(); len(errs) > 0 {
		return FieldErr("items", "field '%s': %s", text, errs.Error())
	}

	return nil
}

// SetState приводит файлы клиента к состоянию st: меняется только то, чем оно отличается от кода. Узлы,
// которых в коде нет, получают id из st и встают на своё место в нём. После ошибки посреди правки
// исходники нужно перечитать.
func (c *Client) SetState(st ClientState) error {
	old, err := c.State()
	if err != nil {
		return err
	}
	w := clientWriter{c, old, st}
	for _, step := range []func() error{w.deleteGone, w.releaseFields, w.writeDtos, w.writeFields, w.writeMethods} {
		if err := step(); err != nil {
			return err
		}
	}

	return nil
}

type clientWriter struct {
	client   *Client
	old, now ClientState
}

// dtos — Dto клиента обоих разделов.
func (w clientWriter) dtos() ([]*Dto, error) {
	var out []*Dto
	for _, section := range Sections {
		dtos, err := w.client.Dtos(section)
		if err != nil {
			return nil, err
		}
		out = append(out, dtos...)
	}

	return out, nil
}

// deleteGone удаляет методы, Dto и поля, которых нет в состоянии.
func (w clientWriter) deleteGone() error {
	kept := idSet{}
	for _, m := range w.now.Methods {
		kept[m.Id] = true
	}
	for _, d := range w.now.Dtos {
		kept[d.Id] = true
		for _, f := range d.Fields {
			kept[f.Id] = true
		}
	}

	if err := deleteExcept(w.client.endpoints, kept); err != nil {
		return err
	}
	dtos, err := w.dtos()
	if err != nil {
		return err
	}
	for _, d := range dtos {
		if err := deleteExcept(d.fields, kept); err != nil {
			return err
		}
	}

	return deleteExcept(dtos, kept)
}

func deleteExcept[T interface {
	Id() uuid.UUID
	Delete() error
}](nodes []T, kept idSet) error {
	for _, node := range slices.Clone(nodes) {
		if !kept[node.Id()] {
			if err := node.Delete(); err != nil {
				return err
			}
		}
	}

	return nil
}

// releaseFields снимает прежние имена и типы меняющихся полей: иначе в промежуточном состоянии новое имя
// бывает занято, а новый тип замыкает круг Dto, которого в итоге нет.
func (w clientWriter) releaseFields() error {
	dtos, err := w.dtos()
	if err != nil {
		return err
	}
	for _, d := range dtos {
		old, now := byId(w.old.Dtos, d.Id(), clientDtoId), byId(w.now.Dtos, d.Id(), clientDtoId)
		for _, f := range d.fields {
			was, will := byId(old.Fields, f.Id(), clientFieldId), byId(now.Fields, f.Id(), clientFieldId)
			values := map[string]string{fieldName: will.Name}
			if was.Type != will.Type {
				maps.Copy(values, scalarTypeValues("string"))
			} else if was.Name == will.Name {
				continue
			}
			if err := f.node.SetValues(values); err != nil {
				return err
			}
		}
	}

	return nil
}

// writeDtos переименовывает Dto, создаёт недостающие и задаёт им ссылки на источник.
func (w clientWriter) writeDtos() error {
	for _, section := range Sections {
		dtos, err := w.client.Dtos(section)
		if err != nil {
			return err
		}
		if err := renameDtos(dtos, func(d *Dto) string { return byId(w.now.Dtos, d.Id(), clientDtoId).Name }); err != nil {
			return err
		}
	}

	at := map[Section]int{}
	for _, now := range w.now.Dtos {
		if err := w.writeDto(now, at[now.Section]); err != nil {
			return err
		}
		at[now.Section]++
	}

	return nil
}

// writeDto создаёт Dto на месте index раздела, если его нет, и задаёт ссылку на источник.
func (w clientWriter) writeDto(now ClientDto, index int) error {
	d, err := w.client.FindDto(now.Section, now.Id)
	if err != nil {
		return err
	}
	if d == nil {
		if d, err = newDtoAt(w.client.files[now.Section], now.Id, now.Name, index); err != nil {
			return err
		}
	}
	if d.Source() == SnakeName(now.Ref) {
		return nil
	}

	return d.SetSource(now.Ref)
}

func (w clientWriter) writeFields() error {
	for _, now := range w.now.Dtos {
		d, err := w.client.FindDto(now.Section, now.Id)
		if err != nil {
			return err
		}
		old := byId(w.old.Dtos, d.Id(), clientDtoId)
		for i, field := range now.Fields {
			was := findId(old.Fields, field.Id, clientFieldId)
			if was == nil {
				if _, err := newFieldAt(d, field.Id, field.values(now.Section), field.Ref, i); err != nil {
					return err
				}
				continue
			}
			if was.sameCode(field) {
				continue
			}
			if err := (*findNode(d.fields, field.Id)).update(field.values(now.Section), field.Ref); err != nil {
				return err
			}
		}
	}

	return nil
}

func (w clientWriter) writeMethods() error {
	for i, now := range w.now.Methods {
		was := findId(w.old.Methods, now.Id, methodId)
		if was != nil && was.sameCode(now) {
			continue
		}
		var e *Endpoint
		var err error
		if was == nil {
			e, err = newClientEndpointAt(w.client, now.Id, now.values(), i)
		} else {
			e = *findNode(w.client.endpoints, now.Id)
			err = e.Update(now.values())
		}
		if err != nil {
			return err
		}
		if err := e.SetSource(now.Ref); err != nil {
			return err
		}
	}

	return nil
}

func findNode[T interface{ Id() uuid.UUID }](items []T, id uuid.UUID) *T {
	return findId(items, id, T.Id)
}

// renameDtos даёт Dto раздела имена nameOf. Имя, занятое Dto, который сам ждёт нового имени, сначала
// освобождается временным: так имена меняются и местами.
func renameDtos(dtos []*Dto, nameOf func(*Dto) string) error {
	for i, d := range dtos {
		if d.Name() == nameOf(d) {
			continue
		}
		for _, other := range dtos[i+1:] {
			if other.Name() == nameOf(d) {
				if err := other.Rename(fmt.Sprintf("maker_renamed%d", i)); err != nil {
					return err
				}
			}
		}
		if err := d.Rename(nameOf(d)); err != nil {
			return err
		}
	}

	return nil
}
