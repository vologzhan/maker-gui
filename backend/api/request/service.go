package request

import "github.com/google/uuid"

type ServiceCreate struct {
	Id       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Template string    `json:"template"`
	Draft    bool      `json:"draft"`
}

type ServiceUpdate struct {
	Id       uuid.UUID `path:"id" json:"-"`
	Name     string    `json:"name"`
	Template string    `json:"template"`
}

type ServiceDelete struct {
	Id uuid.UUID `path:"id" json:"-"`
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
