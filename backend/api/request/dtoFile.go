package request

import "github.com/google/uuid"

type DtoFileCreate struct {
	ServiceId uuid.UUID `path:"service_id" json:"-"`
	Id        uuid.UUID `json:"id"`
	Section   string    `json:"section"`
	Name      string    `json:"name"`
	Draft     bool      `json:"draft"`
}

type DtoFileUpdate struct {
	Id      uuid.UUID    `path:"id" json:"-"`
	Name    string       `json:"name"`
	Version string       `json:"version"`
	Choices []LinkChoice `json:"choices"`
}

type DtoFileDelete struct {
	Id      uuid.UUID    `path:"id" json:"-"`
	Preview bool         `json:"preview"`
	Version string       `json:"version"`
	Choices []LinkChoice `json:"choices"`
}
