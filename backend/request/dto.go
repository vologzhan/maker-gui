package request

import "github.com/google/uuid"

type DtoCreate struct {
	ControllerId uuid.UUID `param:"controller_id"`
	Id           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
}

type DtoUpdate struct {
	Id   uuid.UUID `param:"id"`
	Name string    `json:"name"`
}

type DtoDelete struct {
	Id uuid.UUID `param:"id"`
}
