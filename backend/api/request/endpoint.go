package request

import "github.com/google/uuid"

type EndpointCreate struct {
	ControllerId uuid.UUID  `path:"controller_id" json:"-"`
	Id           uuid.UUID  `json:"id"`
	Name         string     `json:"name"`
	Method       string     `json:"method"`
	Path         string     `json:"path"`
	Draft        bool       `json:"draft"`
	RequestId    *uuid.UUID `json:"request_id"`
	ResponseId   *uuid.UUID `json:"response_id"`
}

type EndpointUpdate struct {
	Id         uuid.UUID    `path:"id" json:"-"`
	Name       string       `json:"name"`
	Method     string       `json:"method"`
	Path       string       `json:"path"`
	RequestId  *uuid.UUID   `json:"request_id"`
	ResponseId *uuid.UUID   `json:"response_id"`
	Version    string       `json:"version"`
	Choices    []LinkChoice `json:"choices"`
}

type EndpointDelete struct {
	Id uuid.UUID `path:"id" json:"-"`
}
