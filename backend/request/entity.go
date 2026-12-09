package request

import "github.com/google/uuid"

type EntityCreate struct {
	ServiceId uuid.UUID `param:"service_id"`
	Id        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
}

type EntityUpdate struct {
	Id   uuid.UUID `param:"id"`
	Name string    `json:"name"`
}

type EntityDelete struct {
	Id uuid.UUID `param:"id"`
}
