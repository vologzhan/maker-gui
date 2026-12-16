package request

import "github.com/google/uuid"

type AttributeCreate struct {
	EntityId   uuid.UUID `path:"entity_id" json:"-"`
	Id         uuid.UUID `json:"id"`
	NameDb     string    `json:"name_db"`
	Default    string    `json:"default"`
	FkTable    string    `json:"fk_table"`
	Nullable   bool      `json:"nullable"`
	PrimaryKey bool      `json:"primary_key"`
	Type       string    `json:"type"`
	Length     int       `json:"length"`
	Unique     bool      `json:"unique"`
	EkService  string    `json:"ek_service"`
	EkTable    string    `json:"ek_table"`
}

type AttributeUpdate struct {
	Id         uuid.UUID    `path:"id" json:"-"`
	NameDb     string       `json:"name_db"`
	Default    string       `json:"default"`
	FkTable    string       `json:"fk_table"`
	Nullable   bool         `json:"nullable"`
	PrimaryKey bool         `json:"primary_key"`
	Type       string       `json:"type"`
	Length     int          `json:"length"`
	Unique     bool         `json:"unique"`
	Version    string       `json:"version"`
	Choices    []LinkChoice `json:"choices"`
	EkService  string       `json:"ek_service"`
	EkTable    string       `json:"ek_table"`
}

type AttributeName struct {
	EntityId  uuid.UUID `json:"entity_id"`
	Id        uuid.UUID `json:"id"`
	FkTable   string    `json:"fk_table"`
	EkService string    `json:"ek_service"`
	EkTable   string    `json:"ek_table"`
}

type AttributeDelete struct {
	Id uuid.UUID `path:"id" json:"-"`
}
