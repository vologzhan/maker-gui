package request

import "github.com/vologzhan/maker-gui/models"

func NewLinkChoice() *LinkChoice {
	return &LinkChoice{}
}

// LinkChoices — выбор пользователя в строках окна связей.
func LinkChoices(choices []LinkChoice) []models.LinkChoice {
	out := make([]models.LinkChoice, 0, len(choices))
	for _, c := range choices {
		out = append(out, models.LinkChoice{Id: c.Id, Action: models.LinkAction(c.Action)})
	}

	return out
}
