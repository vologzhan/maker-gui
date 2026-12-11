package request

import "github.com/google/uuid"

type ControllerCreate struct {
	ServiceId uuid.UUID `param:"service_id"`
	Id        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Path      string    `json:"path"`
}

type ControllerUpdate struct {
	Id   uuid.UUID `param:"id"`
	Name string    `json:"name"`
	Path string    `json:"path"`
}

type ControllerDelete struct {
	Id uuid.UUID `param:"id"`
}
