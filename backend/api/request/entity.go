package request

import "github.com/google/uuid"

type EntityCreate struct {
	ServiceId  uuid.UUID `path:"service_id" json:"-"`
	Id         uuid.UUID `json:"id"`
	Name       string    `json:"name"`
	LinkTables []string  `json:"link_tables"`
	Draft      bool      `json:"draft"`
}

type EntityUpdate struct {
	Id          uuid.UUID    `path:"id" json:"-"`
	Name        string       `json:"name"`
	M2m         bool         `json:"m2m"`
	LinkColumns []uuid.UUID  `json:"link_columns"`
	LinkTables  []string     `json:"link_tables"`
	Version     string       `json:"version"`
	Choices     []LinkChoice `json:"choices"`
}

type EntityDelete struct {
	Id      uuid.UUID    `path:"id" json:"-"`
	Preview bool         `json:"preview"`
	Version string       `json:"version"`
	Choices []LinkChoice `json:"choices"`
}
