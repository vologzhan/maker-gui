package request

import "github.com/google/uuid"

type ServiceCreate struct {
	// Template — набор шаблонов; пусто — основной
	Template string    `json:"template"`
	Id       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
}

func (r ServiceCreate) Validate() error { return validateName("name", r.Name) }

type ServiceList struct {
}

type ServiceReload struct {
}
