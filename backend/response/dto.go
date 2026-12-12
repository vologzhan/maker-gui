package response

import "github.com/google/uuid"

type DtoCreate struct {
	Errors []DtoFieldError `json:"errors"`
}

type DtoUpdate struct {
	Errors []DtoFieldError `json:"errors"`
}

// dto
type DtoLinked struct {
	Version string    `json:"version"`
	Links   []DtoLink `json:"links"`
}

// dto
type DtoLink struct {
	Id      uuid.UUID   `json:"id"`
	Text    string      `json:"text"`
	Draft   bool        `json:"draft"`
	Kind    string      `json:"kind"`
	Actions []string    `json:"actions"`
	Default string      `json:"default"`
	Causes  []uuid.UUID `json:"causes"`
}

// dto
type DtoFieldError struct {
	Name    string `json:"name"`
	Message string `json:"message"`
}

type DtoDelete struct {
	Linked *DtoLinked `json:"linked"`
}
