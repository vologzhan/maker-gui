package request

import "github.com/google/uuid"

type ClientCreate struct {
	ServiceId uuid.UUID  `path:"service_id" json:"-"`
	Id        uuid.UUID  `json:"id"`
	Name      string     `json:"name"`
	SourceId  *uuid.UUID `json:"source_id"`
	Url       string     `json:"url"`
	Draft     bool       `json:"draft"`
}

type ClientItem struct {
	Id       uuid.UUID `json:"id"`
	Selected bool      `json:"selected"`
}

type ClientUpdate struct {
	Id        uuid.UUID    `path:"id" json:"-"`
	Name      string       `json:"name"`
	Url       string       `json:"url"`
	TimeoutMs int          `json:"timeout_ms"`
	Retries   int          `json:"retries"`
	Version   string       `json:"version"`
	Choices   []LinkChoice `json:"choices"`
}

type ClientSelection struct {
	Id    uuid.UUID    `path:"id" json:"-"`
	Items []ClientItem `json:"items"`
}

type ClientRefresh struct {
	Id uuid.UUID `path:"id" json:"-"`
}

type ClientDelete struct {
	Id uuid.UUID `path:"id" json:"-"`
}
