package request

import "github.com/google/uuid"

type AttributeCreate struct {
	EntityId   uuid.UUID `param:"entity_id"`
	Id         uuid.UUID `json:"id"`
	NameDb     string    `json:"name_db"`
	Default    string    `json:"default"`
	FkTable    string    `json:"fk_table"`
	Nullable   bool      `json:"nullable"`
	PrimaryKey bool      `json:"primary_key"`
	Type       string    `json:"type"`
	Length     int       `json:"length"`
	Unique     bool      `json:"unique"`
}

type AttributeUpdate struct {
	Id         uuid.UUID             `param:"id"`
	NameDb     string                `json:"name_db"`
	Default    string                `json:"default"`
	FkTable    string                `json:"fk_table"`
	Nullable   bool                  `json:"nullable"`
	PrimaryKey bool                  `json:"primary_key"`
	Type       string                `json:"type"`
	Length     int                   `json:"length"`
	Unique     bool                  `json:"unique"`
	Version    string                `json:"version"`
	Choices    []AttributeLinkChoice `json:"choices"`
}

type AttributeName struct {
	EntityId uuid.UUID `json:"entity_id"`
	Id       uuid.UUID `json:"id"`
	FkTable  string    `json:"fk_table"`
}

type AttributeDelete struct {
	Id uuid.UUID `param:"id"`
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
