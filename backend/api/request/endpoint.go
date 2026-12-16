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
	TimeoutMs    *int       `json:"timeout_ms"`
	Retries      *int       `json:"retries"`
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
	TimeoutMs  *int         `json:"timeout_ms"`
	Retries    *int         `json:"retries"`
}

type EndpointDelete struct {
	Id      uuid.UUID    `path:"id" json:"-"`
	Preview bool         `json:"preview"`
	Version string       `json:"version"`
	Choices []LinkChoice `json:"choices"`
}
