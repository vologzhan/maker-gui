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
	Id         uuid.UUID `param:"id"`
	NameDb     string    `json:"name_db"`
	Default    string    `json:"default"`
	FkTable    string    `json:"fk_table"`
	Nullable   bool      `json:"nullable"`
	PrimaryKey bool      `json:"primary_key"`
	Type       string    `json:"type"`
	Length     int       `json:"length"`
	Unique     bool      `json:"unique"`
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
