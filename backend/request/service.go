package request

import "github.com/google/uuid"

type ServiceCreate struct {
	Id       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Template string    `json:"template"`
}

type ServiceUpdate struct {
	Id   uuid.UUID `param:"id"`
	Name string    `json:"name"`
}

type ServiceDelete struct {
	Id uuid.UUID `param:"id"`
}

type ServiceReload struct {
}

type ServiceMigrate struct {
	Id uuid.UUID `param:"id"`
}

type ServiceContainers struct {
	Id uuid.UUID `param:"id"`
}

type ServiceComposeUp struct {
	Id uuid.UUID `param:"id"`
}

type ServiceComposeDown struct {
	Id uuid.UUID `param:"id"`
}

// dto
type ServiceContainer struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Ports  string `json:"ports"`
}
