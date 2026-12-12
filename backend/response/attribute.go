package response

import "github.com/google/uuid"

type AttributeCreate struct {
	Errors []AttributeFieldError `json:"errors"`
}

type AttributeUpdate struct {
	Errors []AttributeFieldError `json:"errors"`
	Linked *AttributeLinked      `json:"linked"`
}

type AttributeName struct {
	Name string `json:"name"`
}

type AttributeDelete struct {
}

// dto
type AttributeFieldError struct {
	Name    string `json:"name"`
	Message string `json:"message"`
}

// dto
type AttributeLinked struct {
	Version   string          `json:"version"`
	Links     []AttributeLink `json:"links"`
	PkName    string          `json:"pk_name"`
	PkType    string          `json:"pk_type"`
	Recreated int             `json:"recreated"`
	NotNull   bool            `json:"not_null"`
}

// dto
type AttributeLink struct {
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
type AttributeLinkChoice struct {
	Id     uuid.UUID `json:"id"`
	Action string    `json:"action"`
}
