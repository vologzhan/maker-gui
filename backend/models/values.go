package models

import (
	"github.com/vologzhan/maker-common/strcase"
	"github.com/vologzhan/maker-gui/backend/util/typeconv"
)

// DraftValues — значения узла из запроса создания или изменения; Missing —
// имена незаполненных обязательных полей (пусто — узел можно записать на диск).
type DraftValues interface {
	Missing() []string
}

// AttributeValues — значения колонки.
type AttributeValues struct {
	NameDb     string
	TypeDb     string
	Default    string
	FkTable    string
	FkType     string
	Nullable   bool
	PrimaryKey bool
}

func (v AttributeValues) Missing() []string {
	return missing(map[string]bool{attrTypeDb: v.TypeDb == ""}, attrTypeDb)
}

// EndpointValues — значения endpoint: имя в snake_case, метод в верхнем регистре.
type EndpointValues struct {
	Name   string
	Method string
	Path   string
}

func (v EndpointValues) Missing() []string {
	return missing(map[string]bool{endpointMethod: v.Method == ""}, endpointMethod)
}

// FieldValues — значения поля DTO; Source — только у полей request.
type FieldValues struct {
	Part   Part
	Name   string
	Type   typeconv.FieldType
	Source string
}

const (
	fieldTypeKey   = "type"
	fieldSourceKey = "source"
)

func (v FieldValues) Missing() []string {
	return missing(map[string]bool{
		fieldTypeKey:   v.Type.Name == "",
		fieldSourceKey: v.Part == PartRequest && v.Source == "",
	}, fieldTypeKey, fieldSourceKey)
}

// missing — имена из order, для которых empty истинно, в порядке order.
func missing(empty map[string]bool, order ...string) []string {
	out := []string{}
	for _, name := range order {
		if empty[name] {
			out = append(out, name)
		}
	}
	return out
}

func (a *Attribute) Values() AttributeValues {
	return AttributeValues{a.NameDb(), a.TypeDb(), a.Default(), a.FkTable(), a.FkType(), a.Nullable(), a.PrimaryKey()}
}

func (e *Endpoint) Values() EndpointValues {
	return EndpointValues{strcase.ToSnake(e.Name()), e.Method(), e.Path()}
}

// Values — значения поля; ошибка — неизвестный тип (значения без типа всё равно возвращаются).
func (f *Field) Values() (FieldValues, error) {
	t, err := f.Type()
	return FieldValues{f.part, f.Name(), t, f.Source()}, err
}
