package request

import "github.com/google/uuid"

type ControllerCreate struct {
	ServiceId uuid.UUID `param:"service_id"`
	Id        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Path      string    `json:"path"`
	Draft     bool      `json:"draft"`
}

type ControllerUpdate struct {
	Id   uuid.UUID `param:"id"`
	Name string    `json:"name"`
	Path string    `json:"path"`
}

type ControllerDelete struct {
	Id uuid.UUID `param:"id"`
}

// dto
type ControllerFieldError struct {
	Name    string `json:"name"`
	Message string `json:"message"`
}
