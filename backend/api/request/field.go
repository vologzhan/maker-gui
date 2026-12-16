package request

import "github.com/google/uuid"

type FieldCreate struct {
	ParentId   uuid.UUID  `path:"parent_id" json:"-"`
	Id         uuid.UUID  `json:"id"`
	DtoId      *uuid.UUID `json:"dto_id"`
	Name       string     `json:"name"`
	Type       string     `json:"type"`
	Array      bool       `json:"array"`
	Optional   bool       `json:"optional"`
	Header     string     `json:"header"`
	Draft      bool       `json:"draft"`
	FromPath   bool       `json:"from_path"`
	FromHeader bool       `json:"from_header"`
	FromBody   bool       `json:"from_body"`
	FromQuery  bool       `json:"from_query"`
}

type FieldUpdate struct {
	Id         uuid.UUID    `path:"id" json:"-"`
	Name       string       `json:"name"`
	Type       string       `json:"type"`
	Array      bool         `json:"array"`
	Optional   bool         `json:"optional"`
	Header     string       `json:"header"`
	FromPath   bool         `json:"from_path"`
	FromHeader bool         `json:"from_header"`
	FromBody   bool         `json:"from_body"`
	FromQuery  bool         `json:"from_query"`
	DtoId      *uuid.UUID   `json:"dto_id"`
	Version    string       `json:"version"`
	Choices    []LinkChoice `json:"choices"`
}

type FieldDelete struct {
	Id      uuid.UUID    `path:"id" json:"-"`
	Preview bool         `json:"preview"`
	Version string       `json:"version"`
	Choices []LinkChoice `json:"choices"`
}
