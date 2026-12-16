package response

import "github.com/google/uuid"

type Link struct {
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
	UsedBy  []string    `json:"used_by"`
	Service string      `json:"service"`
}

type LinkNote struct {
	Id      uuid.UUID   `json:"id"`
	Kind    string      `json:"kind"`
	Text    string      `json:"text"`
	Causes  []uuid.UUID `json:"causes"`
	Service string      `json:"service"`
}

type LinkList struct {
	Version   string     `json:"version"`
	Links     []Link     `json:"links"`
	Endpoints []LinkNote `json:"endpoints"`
	Manual    []LinkNote `json:"manual"`
	External  []LinkNote `json:"external"`
}
