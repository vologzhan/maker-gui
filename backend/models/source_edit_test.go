package models

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/vologzhan/maker-gui/util/typeconv"
)

// Правка снимка даёт то же, что прочитается из кода после записи, и не трогает исходный снимок; узла нет —
// снимок прежний.
func TestSourceEdit(t *testing.T) {
	ctl, get, user, profile, field := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	object := typeconv.FieldType{Name: typeconv.Object, Dto: profile, Array: true}
	src := func() SourceApi {
		return SourceApi{
			Controllers: []SourceController{{Id: ctl, Name: "user"}},
			Endpoints:   []SourceEndpoint{{Id: get, Controller: ctl, Name: "get", Request: profile, Response: user}},
			Dtos: []SourceDto{
				{Id: user, Section: SectionResponse, Name: "user", Fields: []SourceField{{Id: field, Name: "profile", Type: object}}},
				{Id: profile, Section: SectionResponse, Name: "profile"},
			},
		}
	}
	before := src()

	after := before.with(DeleteFromSource(profile))
	assert.Equal(t, uuid.Nil, after.Endpoints[0].Request)
	assert.Equal(t, user, after.Endpoints[0].Response)
	assert.Len(t, after.Dtos, 1)
	assert.Equal(t, typeconv.FieldType{Name: "string", Array: true}, after.Dtos[0].Fields[0].Type)
	assert.Empty(t, before.with(DeleteFromSource(ctl)).Endpoints)
	assert.Empty(t, before.with(DeleteFromSource(field)).Dtos[0].Fields)

	// у скаляра в черновике остаётся Dto прежнего выбора, у поля Response — заголовок
	values := FieldValues{Section: SectionResponse, Name: "age", Type: typeconv.FieldType{Name: "int", Dto: profile}, Header: "Age"}
	want := SourceField{Id: field, Name: "age", Type: typeconv.FieldType{Name: "int"}}
	assert.Equal(t, []SourceField{want}, before.with(PutSourceField(user, field, values)).Dtos[0].Fields)
	assert.Equal(t, []SourceField{{Id: field, Name: "profile", Type: object}}, before.Dtos[0].Fields)

	gone := uuid.New()
	for _, edit := range []SourceEdit{
		nil, PutSourceField(gone, field, values), RenameSourceDto(gone, "x"), renameSourceController(gone, "x"), DeleteFromSource(gone),
	} {
		assert.Equal(t, src(), before.with(edit))
	}
}
