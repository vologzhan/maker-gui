package request

import "github.com/google/uuid"

type FieldCreate struct {
	ParentId uuid.UUID `param:"parent_id"`
	Id       uuid.UUID `json:"id"`
	Part     string    `json:"part"`
	Name     string    `json:"name"`
	Type     string    `json:"type"`
	Array    bool      `json:"array"`
	Optional bool      `json:"optional"`
	Source   string    `json:"source"`
	Draft    bool      `json:"draft"`
}

type FieldUpdate struct {
	Id       uuid.UUID `param:"id"`
	Name     string    `json:"name"`
	Type     string    `json:"type"`
	Array    bool      `json:"array"`
	Optional bool      `json:"optional"`
	Source   string    `json:"source"`
}

type FieldDelete struct {
	Id uuid.UUID `param:"id"`
}

// dto
type FieldFieldError struct {
	Name    string `json:"name"`
	Message string `json:"message"`
}
