package request

import "github.com/google/uuid"

type RelationUpdate struct {
	Id   uuid.UUID `path:"id" json:"-"`
	Name string    `json:"name"`
}
