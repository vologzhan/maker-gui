package request

import (
	"errors"

	"github.com/google/uuid"
)

type EndpointCreate struct {
	ControllerId uuid.UUID `param:"controller-id"`
	Id           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	Method       string    `json:"method"`
	// Path — путь относительно контроллера; учитывается, если шаблон его хранит
	Path string `json:"path"`
}

func (r EndpointCreate) Validate() error {
	return errors.Join(validateName("name", r.Name), validateMethod(r.Method), validatePath(r.Path))
}

type EndpointUpdate struct {
	Id     uuid.UUID `param:"id"`
	Name   string    `json:"name"`
	Method string    `json:"method"`
	Path   string    `json:"path"`
}

func (r EndpointUpdate) Validate() error {
	return errors.Join(validateName("name", r.Name), validateMethod(r.Method), validatePath(r.Path))
}

type EndpointDelete struct {
	Id uuid.UUID `param:"id"`
}
