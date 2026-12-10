package request

import "github.com/google/uuid"

type RelationUpdate struct {
	Id   uuid.UUID `param:"id"`
	Name string    `json:"name"`
}
