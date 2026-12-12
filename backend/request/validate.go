package request

import (
	"regexp"
	"slices"

	"github.com/vologzhan/maker-gui/backend/models"
)

// fieldParts — части, в которых лежит поле DTO.
var fieldParts = []string{"request", "response", "dto"}

// Validate — структурная ошибка: поле с неизвестной частью не встаёт ни в один список (FAQ 24).
// Значения полей проверяет черновик.
func (r FieldCreate) Validate() error {
	if !slices.Contains(fieldParts, r.Part) {
		return models.FieldErr("part", "'%s' must be one of %v", r.Part, fieldParts)
	}
	return nil
}

// goExported — идентификатор Go, экспортируемый: имя поля struct модели (FAQ 45).
var goExported = regexp.MustCompile(`^[A-Z][A-Za-z0-9]*$`)

// Validate — имя связи; пустое — автоимя.
func (r RelationUpdate) Validate() error {
	if r.Name != "" && !goExported.MatchString(r.Name) {
		return models.FieldErr("name", "'%s' must be an exported Go identifier, e.g. Children", r.Name)
	}
	return nil
}
