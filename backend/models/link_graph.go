package models

import (
	"slices"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/util/typeconv"
)

// LinkGraph — снимок таблиц и колонок сервиса Service для списка связанных сущностей: записанное
// и черновики вместе, и таблицы других сервисов, чьи колонки EK ссылаются на него. Ссылка — id цели,
// а не имя: таблицу могут переименовать. У EK на таблицу, которой в сервисе нет, цель — сам сервис ServiceId.
type LinkGraph struct {
	Service   string
	ServiceId uuid.UUID
	Tables    []GraphTable
	Columns   []GraphColumn
}

// GraphTable — таблица снимка. Name — записанное имя, у незаписанной — из черновика. Reserved —
// имена, занятые для колонок помимо самих колонок: ручные имена связей bun (TakenColumnNames).
// External — таблица другого сервиса с именем Service.
type GraphTable struct {
	Id       uuid.UUID
	Name     string
	PkName   string
	PkType   string
	M2m      bool
	Draft    bool
	Reserved []string
	External bool
	Service  string
}

// GraphColumn — колонка снимка. Layers — её слои, хотя бы один: записанная колонка, затем черновик.
// Имена и цели слоёв могут различаться, ссылкой считается любой слой.
type GraphColumn struct {
	Id     uuid.UUID
	Table  uuid.UUID
	Layers []GraphLayer
	Link   bool
	PkRow  bool
}

// GraphLayer — имя колонки и id таблицы-цели (uuid.Nil — цели нет) в записанном или черновике (Draft).
type GraphLayer struct {
	Name   string
	Target uuid.UUID
	Draft  bool
}

// table — таблица снимка с id и её позиция; -1 — такой нет.
func (g LinkGraph) table(id uuid.UUID) (GraphTable, int) {
	for i, t := range g.Tables {
		if t.Id == id {
			return t, i
		}
	}

	return GraphTable{}, -1
}

// serviceOf — имя сервиса таблицы t снимка.
func (g LinkGraph) serviceOf(t GraphTable) string {
	if t.External {
		return t.Service
	}

	return g.Service
}

// Ref — на какую таблицу сервиса снимка указывает колонка таблицы t со значениями v: у своих таблиц
// ссылка — FK, у таблиц других сервисов — EK на этот сервис; пусто — ни на какую.
func (g LinkGraph) Ref(t GraphTable, v AttributeValues) string {
	switch {
	case !t.External && v.Type.Name == typeconv.ColumnFk:
		return v.FkTable
	case t.External && v.Type.Name == typeconv.ColumnEk && v.Ek.Service == g.Service:
		return v.Ek.Table
	}

	return ""
}

// ExternalRefs — записанные колонки EK других сервисов, которые ссылаются на таблицу target.
func (g LinkGraph) ExternalRefs(target uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for _, c := range g.Columns {
		if t, _ := g.table(c.Table); t.External && c.writtenRef(target) {
			out = append(out, c.Id)
		}
	}

	return out
}

// writtenRef — записанная колонка ссылается на таблицу target.
func (c GraphColumn) writtenRef(target uuid.UUID) bool {
	return slices.ContainsFunc(c.Layers, func(l GraphLayer) bool { return !l.Draft && l.Target == target })
}

// refersTo — колонка ссылается на таблицу target хотя бы одним слоем.
func (c GraphColumn) refersTo(target uuid.UUID) bool {
	return slices.ContainsFunc(c.Layers, func(l GraphLayer) bool { return l.Target == target })
}

// name — имя колонки: записанное, у незаписанной — из черновика.
func (c GraphColumn) name() string { return c.Layers[0].Name }

// draft — у колонки есть черновик.
func (c GraphColumn) draft() bool { return c.Layers[len(c.Layers)-1].Draft }
