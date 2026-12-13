package request

import "github.com/google/uuid"

type ControllerCreate struct {
	ServiceId uuid.UUID `path:"service_id" json:"-"`
	Id        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Path      string    `json:"path"`
	Draft     bool      `json:"draft"`
}

type ControllerUpdate struct {
	Id      uuid.UUID    `path:"id" json:"-"`
	Name    string       `json:"name"`
	Path    string       `json:"path"`
	Version string       `json:"version"`
	Choices []LinkChoice `json:"choices"`
}

type ControllerDelete struct {
	Id      uuid.UUID    `path:"id" json:"-"`
	Preview bool         `json:"preview"`
	Version string       `json:"version"`
	Choices []LinkChoice `json:"choices"`
}
