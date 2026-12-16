package models

import (
	"slices"

	"github.com/google/uuid"
)

// StaleChange — чем узел клиента разошёлся с источником.
type StaleChange string

const (
	StaleRemoved StaleChange = "removed"
	StaleChanged StaleChange = "changed"
)

// Stale — узел клиента, который разошёлся с источником: KindEndpoint, KindDto или KindField.
type Stale struct {
	Kind   LinkKind
	Change StaleChange
	Text   string
}

// ClientStale — что изменит RefreshClient: пусто — клиент совпадает с источником. Новое поле источника —
// не расхождение (№20), кроме поля path: без него изменён Dto (№45).
func ClientStale(src SourceApi, st ClientState) []Stale {
	fresh := RefreshClient(src, st)
	out := []Stale{}
	for _, m := range st.Methods {
		now := findId(fresh.Methods, m.Id, func(m ClientMethod) uuid.UUID { return m.Id })
		if now == nil {
			out = append(out, Stale{KindEndpoint, StaleRemoved, m.text()})
		} else if !m.sameCall(*now) {
			out = append(out, Stale{KindEndpoint, StaleChanged, m.text()})
		}
	}

	strays := st.strays()
	for _, d := range st.Dtos {
		now := findId(fresh.Dtos, d.Id, clientDtoId)
		switch {
		case now != nil:
			out = append(out, d.staleFields(*now)...)
		case findId(src.Dtos, d.Source, sourceDtoId) == nil:
			out = append(out, Stale{KindDto, StaleRemoved, d.text()})
		case strays[d.Id]:
			out = append(out, Stale{KindDto, StaleChanged, d.text()})
			// иначе Dto уходит вместе с методом или полем, которое уже в списке
		}
	}

	return out
}

// sameCall — методы обращаются к источнику одинаково.
func (m ClientMethod) sameCall(to ClientMethod) bool {
	return m.Method == to.Method && m.Path == to.Path && m.Request == to.Request && m.Response == to.Response
}

// sameWire — поля одинаково уходят в запрос и читаются из ответа.
func (f ClientField) sameWire(to ClientField) bool {
	return f.Ref == to.Ref && f.Type == to.Type && f.Header == to.Header && slices.Equal(f.Sources, to.Sources)
}

// staleFields — расхождения Dto и его полей с обновлённым now.
func (d ClientDto) staleFields(now ClientDto) []Stale {
	id := func(f ClientField) uuid.UUID { return f.Id }
	var out []Stale
	if slices.ContainsFunc(now.Fields, func(f ClientField) bool { return findId(d.Fields, f.Id, id) == nil }) {
		out = append(out, Stale{KindDto, StaleChanged, d.text()})
	}
	for _, f := range d.Fields {
		fresh := findId(now.Fields, f.Id, id)
		text := d.text() + " / " + f.Ref
		switch {
		case fresh == nil:
			out = append(out, Stale{KindField, StaleRemoved, text})
		case !f.sameWire(*fresh):
			out = append(out, Stale{KindField, StaleChanged, text})
		}
	}

	return out
}
