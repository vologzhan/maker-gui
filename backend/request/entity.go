package request

import (
	"errors"

	"github.com/google/uuid"
)

type EntityCreate struct {
	ServiceId  uuid.UUID `param:"service-id"`
	Id         uuid.UUID `json:"id"`
	NameDb     string    `json:"name_db"`
	NamePlural string    `json:"name_plural"`
}

func (r EntityCreate) Validate() error {
	return errors.Join(validateName("name_db", r.NameDb), validateName("name_plural", r.NamePlural))
}

type EntityDelete struct {
	Id uuid.UUID `param:"id"`
}

type EntityUpdate struct {
	Id         uuid.UUID `param:"id"`
	NameDb     string    `json:"name_db"`
	NamePlural string    `json:"name_plural"`
}

func (r EntityUpdate) Validate() error {
	return errors.Join(validateName("name_db", r.NameDb), validateName("name_plural", r.NamePlural))
}

type EntityList struct {
	ServiceId uuid.UUID `param:"service-id"`
}
