package request

import "github.com/google/uuid"

type ControllerList struct {
	ServiceId uuid.UUID `param:"service-id"`
}

type ControllerCreate struct {
	ServiceId uuid.UUID `param:"service-id"`
	Id        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
}

func (r ControllerCreate) Validate() error { return validateName("name", r.Name) }

type ControllerUpdate struct {
	Id   uuid.UUID `param:"id"`
	Name string    `json:"name"`
}

func (r ControllerUpdate) Validate() error { return validateName("name", r.Name) }

type ControllerDelete struct {
	Id uuid.UUID `param:"id"`
}
