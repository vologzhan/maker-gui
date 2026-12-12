package request

import "github.com/google/uuid"

type EndpointCreate struct {
	ControllerId uuid.UUID `param:"controller_id"`
	Id           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	Method       string    `json:"method"`
	Path         string    `json:"path"`
	Draft        bool      `json:"draft"`
}

type EndpointUpdate struct {
	Id     uuid.UUID `param:"id"`
	Name   string    `json:"name"`
	Method string    `json:"method"`
	Path   string    `json:"path"`
}

type EndpointDelete struct {
	Id uuid.UUID `param:"id"`
}

// dto
type EndpointFieldError struct {
	Name    string `json:"name"`
	Message string `json:"message"`
}
