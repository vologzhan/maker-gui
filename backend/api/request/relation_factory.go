package request

import (
	"regexp"

	"github.com/vologzhan/maker-gui/models"
)

func NewRelationUpdate() *RelationUpdate {
	return &RelationUpdate{}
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
