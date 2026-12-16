package models

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vologzhan/maker-gui/util/typeconv"
)

// sourceOf — источник из строк: "user/get GET /user/:id user_get user" (Dto, "-" — нет) и
// "response user: id int; profile @profile; friends []@user". У полей request после типа — источники
// "path,body". id узлов — gid от их первоначального адреса: "user/get", "response/user", "response/user.id".
func sourceOf(lines ...string) SourceApi {
	var a SourceApi
	dto := func(section, name string) uuid.UUID {
		if name == "-" {
			return uuid.Nil
		}
		return gid(section + "/" + name)
	}
	for _, line := range lines {
		head, body, isDto := strings.Cut(line, ": ")
		if !isDto {
			w := strings.Fields(line)
			controller, name, _ := strings.Cut(w[0], "/")
			if findId(a.Controllers, gid(controller), func(c SourceController) uuid.UUID { return c.Id }) == nil {
				a.Controllers = append(a.Controllers, SourceController{gid(controller), controller})
			}
			a.Endpoints = append(a.Endpoints, SourceEndpoint{
				Id: gid(w[0]), Controller: gid(controller), Name: name, Method: w[1], Path: w[2],
				Request: dto("request", w[3]), Response: dto("response", w[4]),
			})
			continue
		}
		section, name, _ := strings.Cut(head, " ")
		d := SourceDto{Id: dto(section, name), Section: Section(section), Name: name}
		for _, f := range strings.Split(body, "; ") {
			w := strings.Fields(f)
			field := SourceField{Id: gid(section + "/" + name + "." + w[0]), Name: w[0], Type: sourceType(section, w[1])}
			if len(w) > 2 {
				field.Sources = strings.Split(w[2], ",")
			}
			d.Fields = append(d.Fields, field)
		}
		a.Dtos = append(a.Dtos, d)
	}
	return a
}

func sourceType(section, text string) typeconv.FieldType {
	text, array := strings.CutPrefix(text, "[]")
	if dto, ok := strings.CutPrefix(text, "@"); ok {
		return typeconv.FieldType{Name: typeconv.Object, Dto: gid(section + "/" + dto), Array: array}
	}
	return typeconv.FieldType{Name: text, Array: array}
}

// edited — копия источника после правки edit; id узлов прежние.
func edited(a SourceApi, edit func(*SourceApi)) SourceApi {
	a = SourceApi{slices.Clone(a.Controllers), slices.Clone(a.Endpoints), slices.Clone(a.Dtos)}
	for i := range a.Dtos {
		a.Dtos[i].Fields = slices.Clone(a.Dtos[i].Fields)
	}
	edit(&a)
	return a
}

func (a *SourceApi) endpoint(name string) *SourceEndpoint {
	return findId(a.Endpoints, gid(name), sourceEndpointId)
}

func (a *SourceApi) dto(name string) *SourceDto { return findId(a.Dtos, gid(name), sourceDtoId) }

// field — "response/user.id".
func (a *SourceApi) field(name string) *SourceField {
	dto, _, _ := strings.Cut(name, ".")
	return findId(a.dto(dto).Fields, gid(name), sourceFieldId)
}

func (a *SourceApi) dropDto(name string) {
	a.Dtos = slices.DeleteFunc(a.Dtos, func(d SourceDto) bool { return d.Id == gid(name) })
}

func (a *SourceApi) dropField(name string) {
	dto, _, _ := strings.Cut(name, ".")
	d := a.dto(dto)
	d.Fields = slices.DeleteFunc(d.Fields, func(f SourceField) bool { return f.Id == gid(name) })
}

func (a *SourceApi) dropEndpoint(name string) {
	a.Endpoints = slices.DeleteFunc(a.Endpoints, func(e SourceEndpoint) bool { return e.Id == gid(name) })
}

// show — состояние клиента строками, близкими к коду: имена типов вместо id, в скобках — ссылка.
func show(st ClientState) []string {
	name := func(id uuid.UUID) string {
		if id == uuid.Nil {
			return "-"
		}
		if d := findId(st.Dtos, id, clientDtoId); d != nil {
			return d.Name
		}
		return "?"
	}
	out := []string{}
	for _, m := range st.Methods {
		out = append(out, strings.Join([]string{m.Name, "(" + m.Ref + ")", m.Method, m.Path, name(m.Request), name(m.Response)}, " "))
	}
	for _, d := range st.Dtos {
		var fields []string
		for _, f := range d.Fields {
			text := f.Name
			if f.Ref != f.Name {
				text += "(" + f.Ref + ")"
			}
			text += " "
			if f.Type.Array {
				text += "[]"
			}
			if f.Type.Name == typeconv.Object {
				text += "@" + name(f.Type.Dto)
			} else {
				text += f.Type.Name
			}
			if len(f.Sources) > 0 {
				text += " " + strings.Join(f.Sources, ",")
			}
			fields = append(fields, text)
		}
		out = append(out, string(d.Section)+" "+d.Name+"("+d.Ref+"): "+strings.Join(fields, "; "))
	}
	return out
}

func selected(t *testing.T, src SourceApi, st ClientState, items ...string) ClientState {
	t.Helper()
	out, err := SelectClient(src, st, selection(items...))
	require.NoError(t, err)
	// повтор того же выбора ничего не меняет
	again, err := SelectClient(src, out, selection(items...))
	require.NoError(t, err)
	assert.Equal(t, out, again)
	return out
}

// selection — адреса узлов; "-" в начале — галочка снята.
func selection(items ...string) []SelectItem {
	var out []SelectItem
	for _, item := range items {
		name, off := strings.CutPrefix(item, "-")
		out = append(out, SelectItem{gid(name), !off})
	}
	return out
}

func shopSource() SourceApi {
	return sourceOf(
		"user/get GET /user/:id user_get user",
		"user/list GET /user user_list user_list",
		"order/ping POST /order/ping - -",
		"request user_get: id int path; verbose bool query",
		"request user_list: page int query",
		"response user: id int; full_name string; profile @profile",
		"response profile: age int; photo @photo",
		"response photo: url string",
		"response user_list: items []@user; total int",
	)
}

var userGetClient = []string{
	"user_get (user/get) GET /user/:id user_get user",
	"request user_get(user_get): id int path; verbose bool query",
	"response user(user): id int; full_name string; profile @profile",
	"response profile(profile): age int; photo @photo",
	"response photo(photo): url string",
}

// Выбор одного endpoint приводит все нужные Dto, снятие поля со ссылкой убирает вложенные (№37).
func TestSelectClient_endpointAndNestedDto(t *testing.T) {
	src := shopSource()

	st := selected(t, src, ClientState{}, "user/get")
	assert.Equal(t, userGetClient, show(st))

	st = selected(t, src, st, "-response/user.profile")
	assert.Equal(t, []string{
		"user_get (user/get) GET /user/:id user_get user",
		"request user_get(user_get): id int path; verbose bool query",
		"response user(user): id int; full_name string",
	}, show(st))

	// вернули — вложенные снова целиком и на своих местах
	assert.Equal(t, userGetClient, show(selected(t, src, st, "response/user.profile")))
}

func TestSelectClient(t *testing.T) {
	list := []string{"user_list (user/list) GET /user user_list user_list", "request user_list(user_list): page int query"}
	tests := []struct {
		name  string
		first []string
		then  []string
		want  []string
	}{
		{"endpoint без Dto", nil, []string{"order/ping"}, []string{"order_ping (order/ping) POST /order/ping - -"}},
		{"методы и Dto — в порядке источника, Dto общие", []string{"order/ping", "user/list"}, []string{"user/get"}, []string{
			userGetClient[0], list[0], "order_ping (order/ping) POST /order/ping - -",
			userGetClient[1], list[1], userGetClient[2], userGetClient[3], userGetClient[4],
			"response user_list(user_list): items []@user; total int",
		}},
		{"снят endpoint: его Dto ушли, общие остались", []string{"user/get", "user/list", "-response/user.profile"}, []string{"-user/list"}, []string{
			userGetClient[0], userGetClient[1], "response user(user): id int; full_name string",
		}},
		{"снято всё", []string{"user/get"}, []string{"-user/get"}, []string{}},
		{"поле вложенного Dto снимается вместе с выбором, порядок галочек не важен", nil,
			[]string{"-response/profile.photo", "-response/user.id", "user/get"}, []string{
				userGetClient[0], userGetClient[1], "response user(user): full_name string; profile @profile", "response profile(profile): age int",
			}},
		{"поле Dto, которого в клиенте нет, не выбирается", nil, []string{"order/ping", "response/user.id", "-response/photo.url"}, []string{
			"order_ping (order/ping) POST /order/ping - -",
		}},
		{"поле возвращается на своё место", []string{"user/get", "-response/user.full_name", "-response/user.profile"}, []string{"response/user.full_name"}, []string{
			userGetClient[0], userGetClient[1], "response user(user): id int; full_name string",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := shopSource()
			st := selected(t, src, ClientState{}, tt.first...)
			before := show(st)
			got := selected(t, src, st, tt.then...)
			assert.Equal(t, tt.want, show(got))
			assert.Equal(t, before, show(st), "исходное состояние не меняется")
			assert.Empty(t, ClientStale(src, got))
		})
	}
}

func TestSelectClient_recursion(t *testing.T) {
	src := sourceOf(
		"tree/get GET /tree - node",
		"response node: id int; children []@node; owner @owner",
		"response owner: nodes []@node",
	)
	st := selected(t, src, ClientState{}, "tree/get")
	assert.Equal(t, []string{
		"tree_get (tree/get) GET /tree - node",
		"response node(node): id int; children []@node; owner @owner",
		"response owner(owner): nodes []@node",
	}, show(st))

	assert.Empty(t, show(selected(t, src, st, "-tree/get")))
}

func TestSelectClient_errors(t *testing.T) {
	src := shopSource()
	st := selected(t, src, ClientState{}, "user/get")

	_, err := SelectClient(src, st, selection("-request/user_get.id"))
	assert.EqualError(t, err, "field 'id' is a part of the path and cannot be turned off")
	var errs FieldErrors
	assert.ErrorAs(t, err, &errs)

	_, err = SelectClient(src, st, selection("user/get", "alien"))
	assert.EqualError(t, err, "endpoint or field '"+gid("alien").String()+"' is not found in the source")

	assert.Equal(t, st, selected(t, src, st, "request/user_get.id"))
}

// Занятое в клиенте имя получает номер; Request и Response друг другу не мешают.
func TestSelectClient_takenNames(t *testing.T) {
	src := sourceOf(
		"user/get GET /user - user",
		"user_get/all GET /all - -",
		"user/get_all GET /user/all user -",
		"response user: id int; name string",
		"request user: id int query",
	)
	st := selected(t, src, ClientState{}, "user/get", "user_get/all", "-response/user.id")
	st.Dtos[0].Fields[0].Name = "id"
	st = selected(t, src, st, "user/get_all", "response/user.id")
	assert.Equal(t, []string{
		"user_get (user/get) GET /user - user",
		"user_get_all (user_get/all) GET /all - -",
		"user_get_all2 (user/get_all) GET /user/all user -",
		"response user(user): id2(id) int; id(name) string",
		"request user(user): id int query",
	}, show(st))
}

func stale(kind LinkKind, change StaleChange, text string) Stale { return Stale{kind, change, text} }

// Источник изменён мимо maker-gui: у клиента видно разошедшееся, обновление чинит ровно это (№23).
func TestStaleAndRefresh(t *testing.T) {
	tests := []struct {
		name  string
		edit  func(*SourceApi)
		stale []Stale
		want  []string
	}{
		{"без изменений", func(a *SourceApi) {}, []Stale{}, userGetClient},
		{"новое поле — не расхождение (№20)", func(a *SourceApi) {
			d := a.dto("response/user")
			d.Fields = append(d.Fields, SourceField{Id: gid("new"), Name: "email", Type: sourceType("", "string")})
		}, []Stale{}, userGetClient},
		{"новое поле path (№45)", func(a *SourceApi) {
			a.endpoint("user/get").Path = "/shop/:shop_id/user/:id"
			d := a.dto("request/user_get")
			d.Fields = slices.Insert(d.Fields, 0, SourceField{Id: gid("new"), Name: "shop_id", Type: sourceType("", "int"), Sources: []string{"path"}})
		}, []Stale{stale(KindEndpoint, StaleChanged, "user / get"), stale(KindDto, StaleChanged, "request / user_get")}, []string{
			"user_get (user/get) GET /shop/:shop_id/user/:id user_get user",
			"request user_get(user_get): shop_id int path; id int path; verbose bool query",
			userGetClient[2], userGetClient[3], userGetClient[4],
		}},
		{"endpoint удалён: ушедшие следом Dto не перечисляются", func(a *SourceApi) { a.dropEndpoint("user/get") },
			[]Stale{stale(KindEndpoint, StaleRemoved, "user / get")}, []string{}},
		{"HTTP-метод", func(a *SourceApi) { a.endpoint("user/get").Method = "POST" },
			[]Stale{stale(KindEndpoint, StaleChanged, "user / get")},
			append([]string{"user_get (user/get) POST /user/:id user_get user"}, userGetClient[1:]...)},
		{"Request убран", func(a *SourceApi) { a.endpoint("user/get").Request = uuid.Nil },
			[]Stale{stale(KindEndpoint, StaleChanged, "user / get")},
			append([]string{"user_get (user/get) GET /user/:id - user"}, userGetClient[2:]...)},
		{"Request убран, Response другой", func(a *SourceApi) {
			a.endpoint("user/get").Request, a.endpoint("user/get").Response = uuid.Nil, gid("response/photo")
		}, []Stale{stale(KindEndpoint, StaleChanged, "user / get")}, []string{"user_get (user/get) GET /user/:id - photo", userGetClient[4]}},
		{"Dto удалён вместе с полем", func(a *SourceApi) { a.dropDto("response/photo"); a.dropField("response/profile.photo") },
			[]Stale{stale(KindField, StaleRemoved, "response / profile / photo"), stale(KindDto, StaleRemoved, "response / photo")},
			[]string{userGetClient[0], userGetClient[1], userGetClient[2], "response profile(profile): age int"}},
		{"тип поля — другой Dto, входит целиком", func(a *SourceApi) {
			a.Dtos = append(a.Dtos, sourceOf("response avatar: url string; size int").Dtos...)
			a.field("response/profile.photo").Type = sourceType("response", "@avatar")
		}, []Stale{stale(KindField, StaleChanged, "response / profile / photo")}, []string{
			userGetClient[0], userGetClient[1], userGetClient[2], "response profile(profile): age int; photo @avatar", "response avatar(avatar): url string; size int",
		}},
		{"источники поля", func(a *SourceApi) { a.field("request/user_get.verbose").Sources = []string{"header"} },
			[]Stale{stale(KindField, StaleChanged, "request / user_get / verbose")}, []string{
				userGetClient[0], "request user_get(user_get): id int path; verbose bool header", userGetClient[2], userGetClient[3], userGetClient[4],
			}},
		{"поле переименовано: прежнее пропало, новое без галочки", func(a *SourceApi) {
			*a.field("response/photo.url") = SourceField{Id: gid("new"), Name: "link", Type: sourceType("", "string")}
		}, []Stale{stale(KindField, StaleRemoved, "response / photo / url")}, append(slices.Clone(userGetClient[:4]), "response photo(photo): ")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st := selected(t, shopSource(), ClientState{}, "user/get")
			src := edited(shopSource(), tt.edit)
			st = LinkClient(src, st)
			assert.Equal(t, tt.stale, ClientStale(src, st))

			got := RefreshClient(src, st)
			assert.Equal(t, tt.want, show(got))
			assert.Empty(t, ClientStale(src, got))
			assert.Equal(t, got, RefreshClient(src, got))
		})
	}
}

// Заголовок и имя в запросе — тоже расхождение: вызов уйдёт не туда.
func TestStale_headerAndWireName(t *testing.T) {
	src := sourceOf("user/get GET /user user_get -", "request user_get: account_2 int header")
	src.field("request/user_get.account_2").Header = "X-Account"
	st := selected(t, src, ClientState{}, "user/get")
	want := []Stale{stale(KindField, StaleChanged, "request / user_get / account_2")}

	header := edited(src, func(a *SourceApi) { a.field("request/user_get.account_2").Header = "X-Id" })
	assert.Equal(t, want, ClientStale(header, LinkClient(header, st)))
	assert.Equal(t, "X-Id", RefreshClient(header, st).Dtos[0].Fields[0].Header)

	wire := edited(src, func(a *SourceApi) { a.field("request/user_get.account_2").Name = "account2" })
	assert.Equal(t, want, ClientStale(wire, LinkClient(wire, st)))
	assert.Equal(t, "account2", RefreshClient(wire, st).Dtos[0].Fields[0].Ref)
}

// Обновление сохраняет имена, настройки методов и снятые галочки.
func TestRefreshClient_keepsNamesAndSettings(t *testing.T) {
	src := shopSource()
	st := selected(t, src, ClientState{}, "user/get", "-response/user.id", "-response/profile.photo")
	timeout, retries := 500, 2
	st.Methods[0].Name, st.Methods[0].TimeoutMs, st.Methods[0].Retries = "load", &timeout, &retries
	st.Dtos[1].Name, st.Dtos[1].Fields[0].Name = "person", "title"

	now := edited(src, func(a *SourceApi) {
		a.endpoint("user/get").Path = "/v2/user/:id"
		a.field("response/user.full_name").Type = sourceType("", "[]string")
	})
	got := RefreshClient(now, st)
	assert.Equal(t, []string{
		"load (user/get) GET /v2/user/:id user_get person",
		userGetClient[1],
		"response person(user): title(full_name) []string; profile @profile",
		"response profile(profile): age int",
	}, show(got))
	assert.Equal(t, &timeout, got.Methods[0].TimeoutMs)
	assert.Equal(t, &retries, got.Methods[0].Retries)
}

// Имена уходящих Dto свободны для новых: потерявшего ссылку и связанного с Dto, который вызову больше не нужен.
func TestRefreshClient_reusesNamesOfRemovedDtos(t *testing.T) {
	src := shopSource()
	st := selected(t, src, ClientState{}, "user/get")
	lost := edited(src, func(*SourceApi) {})
	st.Dtos[1].Ref = ""
	assert.Equal(t, userGetClient, show(RefreshClient(lost, LinkClient(lost, st))))

	st = selected(t, src, ClientState{}, "user/get")
	st.Dtos[1].Name = "photo"
	now := edited(src, func(a *SourceApi) { a.endpoint("user/get").Response = gid("response/photo") })
	assert.Equal(t, "user_get (user/get) GET /user/:id user_get photo", show(RefreshClient(now, st))[0])
}

// Вписанное в файлы клиента руками — тоже расхождение: узел без ссылки, повтор ссылки, ничей Dto.
func TestStale_handWritten(t *testing.T) {
	src := shopSource()
	st := selected(t, src, ClientState{}, "user/get")
	want := show(st)
	st.Methods = append(st.Methods, ClientMethod{Id: gid("1"), Name: "mine"}, ClientMethod{Id: gid("2"), Ref: "user/get", Name: "copy"})
	st.Dtos = append(st.Dtos,
		ClientDto{Id: gid("3"), Section: SectionResponse, Name: "mine"},
		ClientDto{Id: gid("4"), Section: SectionResponse, Name: "user_list", Ref: "user_list"},
	)
	linked := LinkClient(src, st)
	assert.Equal(t, uuid.Nil, st.Dtos[len(st.Dtos)-1].Source, "исходное состояние не меняется")
	st = linked
	assert.Equal(t, []Stale{
		stale(KindEndpoint, StaleRemoved, "mine"), stale(KindEndpoint, StaleRemoved, "user / get"),
		stale(KindDto, StaleRemoved, "response / mine"), stale(KindDto, StaleChanged, "response / user_list"),
	}, ClientStale(src, st))
	assert.Equal(t, want, show(RefreshClient(src, st)))

	// выбор чужого не трогает
	assert.Len(t, selected(t, src, st, "order/ping").Dtos, len(st.Dtos))
	assert.Equal(t, show(st), show(FollowSource(src, src, st, nil)))
}

// Правка источника через maker-gui: клиент меняется вместе с ним, расхождений не остаётся.
func TestFollowSource(t *testing.T) {
	tests := []struct {
		name string
		edit func(*SourceApi)
		want []string
	}{
		{"контроллер: имя и путь", func(a *SourceApi) {
			a.Controllers[0].Name = "person"
			a.endpoint("user/get").Path = "/person/:id"
		}, append([]string{"person_get (person/get) GET /person/:id user_get user"}, userGetClient[1:]...)},
		{"endpoint: имя, метод, Response", func(a *SourceApi) {
			e := a.endpoint("user/get")
			e.Name, e.Method, e.Response = "load", "POST", gid("response/photo")
		}, []string{"user_load (user/load) POST /user/:id user_get photo", userGetClient[1], userGetClient[4]}},
		{"Request другой: новый Dto целиком", func(a *SourceApi) { a.endpoint("user/get").Request = gid("request/user_list") },
			append([]string{"user_get (user/get) GET /user/:id user_list user", "request user_list(user_list): page int query"}, userGetClient[2:]...)},
		{"endpoint удалён", func(a *SourceApi) { a.dropEndpoint("user/get") }, []string{}},
		{"Dto: имя", func(a *SourceApi) { a.dto("response/photo").Name = "image" }, []string{
			userGetClient[0], userGetClient[1], userGetClient[2], "response profile(profile): age int; photo @image", "response image(image): url string",
		}},
		{"Dto удалён: поля стали строкой", func(a *SourceApi) {
			a.dropDto("response/profile")
			a.field("response/user.profile").Type = sourceType("", "string")
		}, []string{userGetClient[0], userGetClient[1], "response user(user): id int; full_name string; profile string"}},
		{"поле: имя, тип, источники", func(a *SourceApi) {
			f := a.field("request/user_get.verbose")
			f.Name, f.Type, f.Sources = "depth", sourceType("", "int"), []string{"body"}
		}, append([]string{userGetClient[0], "request user_get(user_get): id int path; depth int body"}, userGetClient[2:]...)},
		{"поле удалено вместе с вложенными Dto", func(a *SourceApi) { a.dropField("response/user.profile") },
			[]string{userGetClient[0], userGetClient[1], "response user(user): id int; full_name string"}},
		{"новое поле не добавляется (№20)", func(a *SourceApi) {
			d := a.dto("response/user")
			d.Fields = append(d.Fields, SourceField{Id: gid("new"), Name: "email", Type: sourceType("", "string")})
		}, userGetClient},
		{"новое поле path добавляется (№45)", func(a *SourceApi) {
			d := a.dto("request/user_get")
			d.Fields = append(d.Fields, SourceField{Id: gid("new"), Name: "shop_id", Type: sourceType("", "int"), Sources: []string{"path"}})
		}, append([]string{userGetClient[0], "request user_get(user_get): id int path; verbose bool query; shop_id int path"}, userGetClient[2:]...)},
		{"два поля Dto: новый вложенный Dto встаёт раньше", func(a *SourceApi) {
			a.Dtos = append(sourceOf("response avatar: url string").Dtos, a.Dtos...)
			a.field("response/user.id").Type = sourceType("response", "@avatar")
			a.field("response/user.full_name").Name = "title"
		}, append([]string{userGetClient[0], "response avatar(avatar): url string", userGetClient[1],
			"response user(user): id @avatar; title string; profile @profile"}, userGetClient[3:]...)},
		{"чужое для клиента", func(a *SourceApi) {
			a.endpoint("user/list").Name = "all"
			a.dto("response/user_list").Name = "page"
			a.dropField("response/user_list.total")
		}, userGetClient},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := shopSource()
			st := selected(t, before, ClientState{}, "user/get")
			after := edited(before, tt.edit)

			got := FollowSource(before, after, st, nil)
			assert.Equal(t, tt.want, show(got))
			assert.Empty(t, ClientStale(after, got))
			assert.Equal(t, got, RefreshClient(after, got))
			assert.Equal(t, userGetClient, show(st), "исходное состояние не меняется")
		})
	}
}

// Снятое поле, ставшее частью пути, входит в клиент.
func TestFollowSource_unselectedFieldBecomesPath(t *testing.T) {
	before := shopSource()
	st := selected(t, before, ClientState{}, "user/get", "-request/user_get.verbose")
	after := edited(before, func(a *SourceApi) { a.field("request/user_get.verbose").Sources = []string{"path"} })
	assert.Equal(t, "request user_get(user_get): id int path; verbose bool path", show(FollowSource(before, after, st, nil))[1])
}

// renameAll переименовывает в источнике endpoint, Dto и поле и меняет путь.
func renameAll(a *SourceApi) {
	a.endpoint("user/get").Name, a.endpoint("user/get").Path = "load", "/load/:id"
	a.dto("response/user").Name = "person"
	a.field("response/user.full_name").Name = "title"
}

// Оставленные имена прежние, ссылки, путь и ключ JSON — новые (№24, №33); дальше такие имена — ручные.
func TestFollowSource_keep(t *testing.T) {
	before := shopSource()
	st := selected(t, before, ClientState{}, "user/get")
	after := edited(before, renameAll)
	kept := append([]string{
		"user_get (user/load) GET /load/:id user_get user", userGetClient[1],
		"response user(person): id int; full_name(title) string; profile @profile",
	}, userGetClient[3:]...)

	got := FollowSource(before, after, st, []uuid.UUID{st.Methods[0].Id, st.Dtos[1].Id, st.Dtos[1].Fields[1].Id})
	assert.Equal(t, kept, show(got))
	assert.Empty(t, ClientStale(after, got))

	again := edited(after, func(a *SourceApi) {
		a.endpoint("user/get").Name = "fetch"
		a.dto("response/user").Name = "human"
		a.field("response/user.full_name").Name = "label"
	})
	assert.Equal(t, append([]string{
		"user_get (user/fetch) GET /load/:id user_get user", userGetClient[1],
		"response user(human): id int; full_name(label) string; profile @profile",
	}, userGetClient[3:]...), show(FollowSource(after, again, got, nil)))
}

// Имя с номером — автоматическое; новое занятое имя тоже получает номер.
func TestFollowSource_numberedNames(t *testing.T) {
	before := shopSource()
	st := selected(t, before, ClientState{}, "user/get", "order/ping")
	st.Methods[0].Name, st.Dtos[1].Name = "user_get2", "user3"
	st.Methods[1].Name, st.Dtos[2].Name, st.Dtos[1].Fields[0].Name = "user_load2", "person3", "title"

	got := show(FollowSource(before, edited(before, renameAll), st, nil))
	assert.Equal(t, []string{
		"user_load (user/load) GET /load/:id user_get person",
		"user_load2 (order/ping) POST /order/ping - -",
		userGetClient[1],
		"response person(person): title(id) int; title2(title) string; profile @person3",
		"response person3(profile): age int; photo @photo", userGetClient[4],
	}, got)
}

// Правка одного поля не трогает прежнее расхождение в другом (№23).
func TestFollowSource_keepsOldStale(t *testing.T) {
	original := shopSource()
	st := selected(t, original, ClientState{}, "user/get")
	// мимо maker-gui: другой путь и метод, другой тип, удалены поле и Dto
	before := edited(original, func(a *SourceApi) {
		a.endpoint("user/get").Path = "/v2/user/:id"
		a.field("response/user.id").Type = sourceType("", "uuid")
		a.field("request/user_get.verbose").Sources = []string{"body"}
		a.dropField("response/profile.photo")
		a.dropField("response/user.full_name")
	})
	st = LinkClient(before, st)
	old := ClientStale(before, st)
	require.Len(t, old, 5)

	after := edited(before, func(a *SourceApi) {
		a.endpoint("user/get").Method = "POST"
		a.field("response/profile.age").Type = sourceType("", "string")
		a.field("request/user_get.verbose").Type = sourceType("", "string")
		a.dropDto("response/photo")
	})
	got := FollowSource(before, after, st, nil)
	assert.Equal(t, []string{
		"user_get (user/get) POST /user/:id user_get user",
		"request user_get(user_get): id int path; verbose string query",
		userGetClient[2],
		"response profile(profile): age string; photo @photo",
		userGetClient[4],
	}, show(got))
	assert.Equal(t, append(old, stale(KindDto, StaleRemoved, "response / photo")), ClientStale(after, got))
	assert.Equal(t, uuid.Nil, got.Dtos[3].Source)
}

// Имя пропавшего раньше поля занято другим: два поля с одним именем не попали бы в JSON.
func TestFollowSource_takesNameOfStaleField(t *testing.T) {
	original := shopSource()
	st := selected(t, original, ClientState{}, "user/get")
	before := edited(original, func(a *SourceApi) {
		a.dropField("response/user.full_name")
		a.dropField("response/user.profile")
	})
	after := edited(before, func(a *SourceApi) { a.field("response/user.id").Name = "full_name" })

	got := FollowSource(before, after, LinkClient(before, st), nil)
	assert.Equal(t, "response user(user): full_name int; profile @profile", show(got)[2])
	assert.Equal(t, []Stale{stale(KindField, StaleRemoved, "response / user / profile")}, ClientStale(after, got))
}
