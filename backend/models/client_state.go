package models

import (
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/util/typeconv"
)

// SourceApi — снимок записанного API сервиса-источника. Порядок узлов задаёт место новых методов, Dto
// и полей в клиенте.
type SourceApi struct {
	Controllers []SourceController
	Endpoints   []SourceEndpoint
	Dtos        []SourceDto
}

type SourceController struct {
	Id   uuid.UUID
	Name string
}

// SourceEndpoint — endpoint источника. Path — полный путь; Request и Response — id Dto источника,
// uuid.Nil — нет.
type SourceEndpoint struct {
	Id         uuid.UUID
	Controller uuid.UUID
	Name       string
	Method     string
	Path       string
	Request    uuid.UUID
	Response   uuid.UUID
}

type SourceDto struct {
	Id      uuid.UUID
	Section Section
	Name    string
	Fields  []SourceField
}

// SourceField — поле источника. Name — имя в JSON и параметрах запроса; Type.Dto — id Dto источника.
type SourceField struct {
	Id      uuid.UUID
	Name    string
	Type    typeconv.FieldType
	Sources []string
	Header  string
}

// ClientState — содержимое клиента к сервису maker-gui. У каждого узла Ref — ссылка на источник, как она
// записана в коде, Source — id узла источника, на который она указывает (LinkClient); uuid.Nil — такого
// узла нет.
type ClientState struct {
	Methods []ClientMethod
	Dtos    []ClientDto
}

// ClientMethod — метод клиента. Ref — `<контроллер>/<endpoint>`; Request и Response — id Dto клиента.
type ClientMethod struct {
	Id        uuid.UUID
	Source    uuid.UUID
	Ref       string
	Name      string
	Method    string
	Path      string
	Request   uuid.UUID
	Response  uuid.UUID
	TimeoutMs *int
	Retries   *int
}

type ClientDto struct {
	Id      uuid.UUID
	Source  uuid.UUID
	Ref     string
	Section Section
	Name    string
	Fields  []ClientField
}

// ClientField — поле Dto клиента. Ref — имя поля в источнике и в запросе; Type.Dto — id Dto клиента.
type ClientField struct {
	Id      uuid.UUID
	Source  uuid.UUID
	Ref     string
	Name    string
	Type    typeconv.FieldType
	Sources []string
	Header  string
}

func sourceEndpointId(e SourceEndpoint) uuid.UUID { return e.Id }
func sourceDtoId(d SourceDto) uuid.UUID           { return d.Id }
func sourceFieldId(f SourceField) uuid.UUID       { return f.Id }
func methodSource(m ClientMethod) uuid.UUID       { return m.Source }
func clientDtoId(d ClientDto) uuid.UUID           { return d.Id }
func clientDtoSource(d ClientDto) uuid.UUID       { return d.Source }
func clientFieldSource(f ClientField) uuid.UUID   { return f.Source }

// findId — узел id; nil — такого нет.
func findId[T any](items []T, id uuid.UUID, idOf func(T) uuid.UUID) *T {
	i := slices.IndexFunc(items, func(item T) bool { return idOf(item) == id })
	if i < 0 {
		return nil
	}

	return &items[i]
}

// parts — имена, из которых составлено автоимя метода: <контроллер>_<endpoint>.
func (a SourceApi) parts(e SourceEndpoint) DtoParts {
	c := byId(a.Controllers, e.Controller, func(c SourceController) uuid.UUID { return c.Id })

	return DtoParts{Controller: c.Name, Endpoint: e.Name}
}

func (a SourceApi) endpointRef(e SourceEndpoint) string {
	p := a.parts(e)

	return SnakeName(p.Controller) + "/" + SnakeName(p.Endpoint)
}

// isPath — без поля не собрать адрес вызова: оно есть в клиенте всегда (№21).
func (f SourceField) isPath() bool { return slices.Contains(f.Sources, typeconv.SourcePath) }

func (s ClientState) clone() ClientState {
	out := ClientState{Methods: slices.Clone(s.Methods), Dtos: slices.Clone(s.Dtos)}
	for i := range out.Dtos {
		out.Dtos[i].Fields = slices.Clone(out.Dtos[i].Fields)
	}

	return out
}

// reachable — Dto, до которых можно дойти от методов и от самих roots.
func (s ClientState) reachable(roots idSet) idSet {
	out := idSet{}
	var visit func(id uuid.UUID)
	visit = func(id uuid.UUID) {
		d := findId(s.Dtos, id, clientDtoId)
		if d == nil || out[id] {
			return
		}
		out[id] = true
		for _, f := range d.Fields {
			visit(f.Type.Dto)
		}
	}
	for _, m := range s.Methods {
		visit(m.Request)
		visit(m.Response)
	}
	for id := range roots {
		visit(id)
	}

	return out
}

// strays — Dto, на которые не ссылаются ни методы, ни достижимые от них поля.
func (s ClientState) strays() idSet {
	used, out := s.reachable(nil), idSet{}
	for _, d := range s.Dtos {
		if !used[d.Id] {
			out[d.Id] = true
		}
	}

	return out
}

// LinkClient находит узлы источника по ссылкам Ref. На один узел источника ссылается один узел клиента:
// у второго такого же Source пуст.
func LinkClient(src SourceApi, st ClientState) ClientState {
	st = st.clone()

	endpoints := map[string]uuid.UUID{}
	for _, e := range src.Endpoints {
		endpoints[src.endpointRef(e)] = e.Id
	}
	for i := range st.Methods {
		st.Methods[i].Source = takeRef(endpoints, st.Methods[i].Ref)
	}

	dtos := map[string]uuid.UUID{}
	for _, d := range src.Dtos {
		dtos[dtoRef(d.Section, d.Name)] = d.Id
	}
	for i := range st.Dtos {
		d := &st.Dtos[i]
		d.Source = takeRef(dtos, dtoRef(d.Section, d.Ref))

		fields := map[string]uuid.UUID{}
		for _, f := range byId(src.Dtos, d.Source, sourceDtoId).Fields {
			fields[SnakeName(f.Name)] = f.Id
		}
		for j := range d.Fields {
			d.Fields[j].Source = takeRef(fields, SnakeName(d.Fields[j].Ref))
		}
	}

	return st
}

// takeRef — id по ссылке ref; вторая такая же ссылка его уже не получит.
func takeRef(ids map[string]uuid.UUID, ref string) uuid.UUID {
	id := ids[ref]
	delete(ids, ref)

	return id
}

func dtoRef(section Section, name string) string { return string(section) + "/" + SnakeName(name) }

// Тексты узлов — как в окне связанных изменений; имена — источника, у узла без ссылки — своё.

func (m ClientMethod) text() string {
	if m.Ref == "" {
		return m.Name
	}

	return strings.ReplaceAll(m.Ref, "/", " / ")
}

func (d ClientDto) text() string {
	name := d.Ref
	if name == "" {
		name = d.Name
	}

	return string(d.Section) + " / " + name
}
