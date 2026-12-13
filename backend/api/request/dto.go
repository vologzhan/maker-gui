package request

import "github.com/google/uuid"

type DtoCreate struct {
	FileId uuid.UUID `path:"file_id" json:"-"`
	Id     uuid.UUID `json:"id"`
	Name   string    `json:"name"`
	Draft  bool      `json:"draft"`
}

type DtoUpdate struct {
	Id      uuid.UUID    `path:"id" json:"-"`
	Name    string       `json:"name"`
	FileId  uuid.UUID    `json:"file_id"`
	Version string       `json:"version"`
	Choices []LinkChoice `json:"choices"`
}

type DtoDelete struct {
	Id      uuid.UUID    `path:"id" json:"-"`
	Preview bool         `json:"preview"`
	Version string       `json:"version"`
	Choices []LinkChoice `json:"choices"`
}

type DtoCreateForEndpoint struct {
	EndpointId uuid.UUID `path:"endpoint_id" json:"-"`
	Id         uuid.UUID `json:"id"`
	Section    string    `json:"section"`
	Name       string    `json:"name"`
	FileId     uuid.UUID `json:"file_id"`
	FileName   string    `json:"file_name"`
}

type DtoName struct {
	EndpointId uuid.UUID `json:"endpoint_id"`
	Section    string    `json:"section"`
}
