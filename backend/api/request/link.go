package request

import "github.com/google/uuid"

type LinkChoice struct {
	Id     uuid.UUID `json:"id"`
	Action string    `json:"action"`
}
