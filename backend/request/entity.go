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
	Id          uuid.UUID   `param:"id"`
	Name        string      `json:"name"`
	M2m         bool        `json:"m2m"`
	LinkColumns []uuid.UUID `json:"link_columns"`
}

type EntityDelete struct {
	Id uuid.UUID `param:"id"`
}

// dto
type EntityFieldError struct {
	Name    string `json:"name"`
	Message string `json:"message"`
}
