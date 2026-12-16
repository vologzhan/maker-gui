package models

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/vologzhan/maker-common/strcase"
)

func TestTakenName(t *testing.T) {
	self, other := uuid.New(), uuid.New()
	siblings := []Named{{self, "my-shop"}, {other, "blog"}, {uuid.New(), ""}}
	format := "service '%s' already exists"

	assert.Nil(t, TakenName("name", "my-shop", self, siblings, strcase.ToKebab, format), "своё имя")
	assert.Equal(t, FieldErrors{{"name", "service 'my_shop' already exists", false, false, false}}, TakenName("name", "my_shop", other, siblings, strcase.ToKebab, format))
	assert.Nil(t, TakenName("name", "", other, siblings, strcase.ToKebab, format), "пустое имя — забота Validate")
	assert.Nil(t, TakenName("name", "shop", other, siblings, strcase.ToKebab, format))
}

func TestRefErrors(t *testing.T) {
	named, unnamed := uuid.New(), uuid.New()
	drafts := map[uuid.UUID]string{named: "order", unnamed: ""}
	written := []string{"product"}

	assert.Nil(t, RefErrors("fk_table", "product", "table", written, drafts))
	assert.Nil(t, RefErrors("fk_table", "", "table", written, drafts))
	assert.Equal(t, FieldErrors{{"fk_table", "table 'order' is not saved", false, false, true}}, RefErrors("fk_table", named.String(), "table", written, drafts))
	assert.Equal(t, FieldErrors{{"fk_table", "table '" + unnamed.String() + "' is not saved", false, false, true}}, RefErrors("fk_table", unnamed.String(), "table", written, drafts))
	assert.Equal(t, FieldErrors{{"fk_table", "table 'nope' not found", false, false, false}}, RefErrors("fk_table", "nope", "table", written, drafts))
	other := uuid.NewString()
	assert.Equal(t, FieldErrors{{"fk_table", "table '" + other + "' not found", false, false, false}}, RefErrors("fk_table", other, "table", written, drafts))
}
