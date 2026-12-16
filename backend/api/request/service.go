package request

import "github.com/google/uuid"

type ServiceCreate struct {
	Id       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Template string    `json:"template"`
	Draft    bool      `json:"draft"`
}

type ServiceUpdate struct {
	Id       uuid.UUID    `path:"id" json:"-"`
	Name     string       `json:"name"`
	Template string       `json:"template"`
	Version  string       `json:"version"`
	Choices  []LinkChoice `json:"choices"`
}

type ServiceDelete struct {
	Id      uuid.UUID    `path:"id" json:"-"`
	Preview bool         `json:"preview"`
	Version string       `json:"version"`
	Choices []LinkChoice `json:"choices"`
}

type ServiceMigrate struct {
	Id uuid.UUID `path:"id" json:"-"`
}

type ServiceContainers struct {
	Id uuid.UUID `path:"id" json:"-"`
}

type ServiceComposeUp struct {
	Id uuid.UUID `path:"id" json:"-"`
}

type ServiceComposeDown struct {
	Id uuid.UUID `path:"id" json:"-"`
}
