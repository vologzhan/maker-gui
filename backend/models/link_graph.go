package models

import (
	"slices"

	"github.com/google/uuid"
)

// LinkGraph — снимок таблиц и колонок одного сервиса для списка связанных сущностей: записанное
// и черновики вместе. Ссылка — id цели, а не имя: таблицу могут переименовать.
type LinkGraph struct {
	Tables  []GraphTable
	Columns []GraphColumn
}

// GraphTable — таблица снимка. Name — записанное имя, у незаписанной — из черновика. Reserved —
// имена, занятые для колонок помимо самих колонок: ручные имена связей bun (TakenColumnNames).
type GraphTable struct {
	Id       uuid.UUID
	Name     string
	PkName   string
	PkType   string
	M2m      bool
	Draft    bool
	Reserved []string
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

// refersTo — колонка ссылается на таблицу target хотя бы одним слоем.
func (c GraphColumn) refersTo(target uuid.UUID) bool {
	return slices.ContainsFunc(c.Layers, func(l GraphLayer) bool { return l.Target == target })
}

// name — имя колонки: записанное, у незаписанной — из черновика.
func (c GraphColumn) name() string { return c.Layers[0].Name }

// draft — у колонки есть черновик.
func (c GraphColumn) draft() bool { return c.Layers[len(c.Layers)-1].Draft }
