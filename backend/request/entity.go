package request

import "github.com/google/uuid"

type EntityCreate struct {
	ServiceId  uuid.UUID `param:"service_id"`
	Id         uuid.UUID `json:"id"`
	Name       string    `json:"name"`
	LinkTables []string  `json:"link_tables"`
	Draft      bool      `json:"draft"`
}

type EntityUpdate struct {
	Id          uuid.UUID          `param:"id"`
	Name        string             `json:"name"`
	M2m         bool               `json:"m2m"`
	LinkColumns []uuid.UUID        `json:"link_columns"`
	LinkTables  []string           `json:"link_tables"`
	Version     string             `json:"version"`
	Choices     []EntityLinkChoice `json:"choices"`
}

type EntityDelete struct {
	Id      uuid.UUID          `param:"id"`
	Preview bool               `json:"preview"`
	Version string             `json:"version"`
	Choices []EntityLinkChoice `json:"choices"`
}

// dto
type EntityFieldError struct {
	Name    string `json:"name"`
	Message string `json:"message"`
}

// dto
type EntityLinked struct {
	Version string       `json:"version"`
	Links   []EntityLink `json:"links"`
}

// dto
type EntityLink struct {
	Id      uuid.UUID   `json:"id"`
	Text    string      `json:"text"`
	NewName string      `json:"new_name"`
	M2m     bool        `json:"m2m"`
	Draft   bool        `json:"draft"`
	Kind    string      `json:"kind"`
	Actions []string    `json:"actions"`
	Default string      `json:"default"`
	Causes  []uuid.UUID `json:"causes"`
	Owner   *uuid.UUID  `json:"owner"`
}

// dto
type EntityLinkChoice struct {
	Id     uuid.UUID `json:"id"`
	Action string    `json:"action"`
}
