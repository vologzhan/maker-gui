package models

import (
	"fmt"
	"math"
	"slices"

	"github.com/google/uuid"
	"github.com/vologzhan/maker"
	slicesHelper "github.com/vologzhan/maker-common/slices"
	"github.com/vologzhan/maker-common/strcase"
	"github.com/vologzhan/maker-gui/util/typeconv"
)

const (
	fieldName     = "name"
	fieldTypeGo   = "type_go"
	fieldTypeTs   = "type_ts"
	fieldArray    = "array"
	fieldOptional = "optional"
	fieldTags     = "tags"
	fieldSourceTs = "source_ts"
	// fieldSource — имя поля в источнике клиента, если оно другое
	fieldSource = "source"
)

// noSourceTs — источник TS у поля, которое клиент не отправляет (№40).
const noSourceTs = "none"

// Field — поле Dto.
type Field struct {
	node *maker.Node
	dto  *Dto
}

func (f *Field) Id() uuid.UUID    { return f.node.Id() }
func (f *Field) Name() string     { return strcase.ToSnake(f.node.ValueString(fieldName)) }
func (f *Field) Dto() *Dto        { return f.dto }
func (f *Field) Section() Section { return f.dto.Section() }

// Type — логический тип поля по Go-типу в коде; неизвестный тип — ошибка с именем поля.
func (f *Field) Type() (typeconv.FieldType, error) {
	t := typeconv.FieldType{Array: f.node.ValueBool(fieldArray), Optional: f.node.ValueBool(fieldOptional)}

	typeGo := f.node.ValueString(fieldTypeGo)
	if name, ok := typeconv.ScalarByGo(typeGo); ok {
		t.Name = name
		return t, nil
	}

	dto, err := f.dto.file.space.findDto(f.Section(), func(d *Dto) bool { return d.goName() == typeGo })
	if err != nil {
		return typeconv.FieldType{}, err
	}
	if dto == nil {
		return typeconv.FieldType{}, fmt.Errorf("field '%s': unknown type '%s'", f.Name(), typeGo)
	}
	t.Name, t.Dto = typeconv.Object, dto.Id()

	return t, nil
}

// Sources — источники поля Request по убыванию приоритета и имя заголовка (пусто без header).
func (f *Field) Sources() ([]string, string) {
	if f.Section() != SectionRequest {
		return nil, ""
	}

	return typeconv.ParseFieldTags(f.node.ValueString(fieldTags))
}

// Source — имя поля в источнике клиента и в запросе: своё, если не задано другое.
func (f *Field) Source() string {
	if source := f.node.ValueString(fieldSource); source != "" {
		return source
	}

	return f.Name()
}

// SetSource задаёт имя поля клиента в источнике: оно же — имя в JSON и в параметрах запроса.
func (f *Field) SetSource(name string) error {
	v, err := f.Values()
	if err != nil {
		return err
	}

	return f.update(v, name)
}

// ownTags — теги Go, которые поле раздела получает из своих значений; остальные вписаны руками.
var ownTags = map[Section][]string{
	SectionRequest:  {"path", "header", "query", "json"},
	SectionResponse: {"json"},
}

// Update меняет все значения поля; раздел берётся из Dto. Заданное имя в источнике и теги, вписанные
// руками, остаются.
func (f *Field) Update(v FieldValues) error {
	return f.update(v, f.node.ValueString(fieldSource))
}

func (f *Field) update(v FieldValues, source string) error {
	values, err := f.dto.fieldValues(f.Id(), v, source)
	if err != nil {
		return err
	}
	values[fieldTags] = typeconv.KeepTags(f.node.ValueString(fieldTags), values[fieldTags], ownTags[f.Section()])

	return f.node.SetValues(values)
}

func (f *Field) Delete() error {
	if err := f.node.Delete(); err != nil {
		return err
	}

	f.dto.fields = slicesHelper.Delete(f.dto.fields, f)

	return nil
}

// Unlink меняет тип записанного поля на string (array и optional прежние, №19.4) и возвращает его
// значения: поверх записи получает черновик с пустым типом.
func (f *Field) Unlink() (FieldValues, error) {
	if err := f.node.SetValues(scalarTypeValues("string")); err != nil {
		return FieldValues{}, err
	}

	values, err := f.Values()
	values.Type.Name = ""

	return values, err
}

// NewField создаёт поле Dto; раздел в значениях берётся из Dto.
func NewField(d *Dto, id uuid.UUID, v FieldValues) (*Field, error) {
	return newFieldAt(d, id, v, "", math.MaxInt)
}

// newFieldAt — NewField на месте index среди полей Dto; source — имя поля в источнике клиента.
func newFieldAt(d *Dto, id uuid.UUID, v FieldValues, source string, index int) (*Field, error) {
	values, err := d.fieldValues(id, v, source)
	if err != nil {
		return nil, err
	}

	node, err := d.node.CreateChildAt("field", id, values, index)
	if err != nil {
		return nil, err
	}

	field := &Field{node, d}
	d.fields = insertAt(d.fields, field, index)

	return field, nil
}

// FieldNameTaken — имя поля уже занято в Dto.
func FieldNameTaken(name string) error {
	return NameTaken("name", "field '%s' already exists", strcase.ToSnake(name))
}

// fieldValues проверяет значения поля id и переводит их в значения шаблона. source — имя поля в
// источнике клиента; пусто — то же, что у поля.
func (d *Dto) fieldValues(id uuid.UUID, v FieldValues, source string) (map[string]string, error) {
	v.Section = d.Section()
	if errs := v.Validate(); len(errs) > 0 {
		return nil, errs
	}
	if err := d.checkFieldNameFree(v.Name, id); err != nil {
		return nil, err
	}

	values, err := d.fieldTypeValues(id, v.Type)
	if err != nil {
		return nil, err
	}
	values[fieldName] = v.Name
	values[fieldArray] = typeconv.BoolToString(v.Type.Array)
	values[fieldOptional] = typeconv.BoolToString(v.Type.Optional)

	if source == v.Name {
		source = ""
	}
	values[fieldSource] = source
	if source == "" {
		source = v.Name
	}

	return values, setTagValues(values, v, source)
}

// setTagValues добавляет к values теги Go и источник TS; name — имя поля в JSON и параметрах запроса.
func setTagValues(values map[string]string, v FieldValues, name string) error {
	if v.Section == SectionResponse {
		values[fieldTags] = fmt.Sprintf("json:%q", name)
		return nil
	}

	if v.Header == "" {
		v.Header = typeconv.HeaderName(name)
	}
	tags, err := typeconv.FieldTags(name, v.Sources, v.Header)
	if err != nil {
		return err
	}
	values[fieldTags] = tags
	values[fieldSourceTs] = sourceTs(v.Sources, v.Header)

	return nil
}

func (d *Dto) checkFieldNameFree(name string, self uuid.UUID) error {
	fields, err := d.Fields()
	if err != nil {
		return err
	}
	for _, f := range fields {
		if f.Id() != self && f.Name() == strcase.ToSnake(name) {
			return FieldNameTaken(name)
		}
	}

	return nil
}

// fieldTypeValues — Go- и TS-тип поля id. У object Dto есть в разделе, и поле не замыкает круг
// без array и optional (№31).
func (d *Dto) fieldTypeValues(id uuid.UUID, t typeconv.FieldType) (map[string]string, error) {
	if t.Name != typeconv.Object {
		return scalarTypeValues(t.Name), nil
	}

	space, section := d.file.space, d.Section()
	dto, err := space.FindDto(section, t.Dto)
	if err != nil {
		return nil, err
	}
	if dto == nil {
		return nil, FieldErr("dto_id", "Dto is not found in %s", section)
	}

	refs, err := space.DtoRefs(section)
	if err != nil {
		return nil, err
	}
	refs = slices.DeleteFunc(refs, func(r DtoRef) bool { return r.Field == id })
	if RecursiveFields(append(refs, newDtoRef(id, d.Id(), t, nil)))[id] {
		return nil, RecursiveField(d.Name())
	}

	return dtoTypeValues(dto), nil
}

// RecursiveField — поле замыкает круг, из-за которого Dto name содержит сам себя.
func RecursiveField(name string) error {
	return FieldErr("dto_id", "Dto '%s' contains itself: make the field array or optional", name)
}

func scalarTypeValues(name string) map[string]string {
	return map[string]string{fieldTypeGo: typeconv.ScalarGo(name), fieldTypeTs: typeconv.ScalarTs(name)}
}

func dtoTypeValues(d *Dto) map[string]string {
	return map[string]string{fieldTypeGo: d.goName(), fieldTypeTs: d.typeName()}
}

// sourceTs — откуда TS-клиент отправляет поле: самый приоритетный источник (№40).
func sourceTs(sources []string, header string) string {
	switch source := typeconv.TopSource(sources); source {
	case "":
		return noSourceTs
	case typeconv.SourceHeader:
		return source + ":" + header
	default:
		return source
	}
}
