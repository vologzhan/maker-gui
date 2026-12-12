package request

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Поле: неизвестная часть — структурная ошибка запроса (FAQ 24); значения проверяет черновик.
func TestFieldPart(t *testing.T) {
	for part, ok := range map[string]bool{"request": true, "response": true, "dto": true, "body": false, "": false} {
		assert.Equal(t, ok, FieldCreate{Part: part, Name: "CreatedAt"}.Validate() == nil, "part %q", part)
	}
}

// Имя связи — экспортируемый идентификатор Go (FAQ 45); пустое — автоимя.
func TestRelationNameIsGoExported(t *testing.T) {
	for name, ok := range map[string]bool{
		"Children": true,
		"Up2":      true,
		"":         true,
		"children": false,
		"Parent_1": false,
		"2Parent":  false,
		"Par ent":  false,
	} {
		assert.Equal(t, ok, RelationUpdate{Name: name}.Validate() == nil, "name %q", name)
	}
}
