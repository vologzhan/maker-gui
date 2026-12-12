package request

import "github.com/google/uuid"

type DtoCreate struct {
	ControllerId uuid.UUID `param:"controller_id"`
	Id           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	Draft        bool      `json:"draft"`
}

type DtoUpdate struct {
	Id   uuid.UUID `param:"id"`
	Name string    `json:"name"`
}

type DtoDelete struct {
	Id uuid.UUID `param:"id"`
}

// dto
type DtoFieldError struct {
	Name    string `json:"name"`
	Message string `json:"message"`
}
