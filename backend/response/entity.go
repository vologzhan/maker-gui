package response

import "github.com/google/uuid"

type EntityCreate struct {
	Errors []EntityFieldError `json:"errors"`
}

type EntityUpdate struct {
	Errors []EntityFieldError `json:"errors"`
	Linked *EntityLinked      `json:"linked"`
}

type EntityDelete struct {
	Linked *EntityLinked `json:"linked"`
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
