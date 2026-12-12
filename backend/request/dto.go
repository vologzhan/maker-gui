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
	Id      uuid.UUID       `param:"id"`
	Preview bool            `json:"preview"`
	Version string          `json:"version"`
	Choices []DtoLinkChoice `json:"choices"`
}

// dto
type DtoLinkChoice struct {
	Id     uuid.UUID `json:"id"`
	Action string    `json:"action"`
}

// dto
type DtoFieldError struct {
	Name    string `json:"name"`
	Message string `json:"message"`
}
