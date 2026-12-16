package response

import (
	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/models"
	"github.com/vologzhan/maker-gui/util/optional"
)

func NewLink(l models.Link) *Link {
	row := &Link{
		Service: l.Service, Id: l.Id, Text: l.Text, NewName: l.NewName, M2m: l.M2m, Draft: l.Draft, Kind: string(l.Kind),
		Actions: make([]string, 0, len(l.Actions)), Default: string(l.Default), Causes: append([]uuid.UUID{}, l.Causes...),
		Owner: optional.Pointer(l.Owner), UsedBy: append([]string{}, l.UsedBy...),
	}
	for _, a := range l.Actions {
		row.Actions = append(row.Actions, string(a))
	}

	return row
}

func NewLinkNote(n models.LinkNote) *LinkNote {
	return &LinkNote{Service: n.Service, Id: n.Id, Kind: string(n.Kind), Text: n.Text, Causes: append([]uuid.UUID{}, n.Causes...)}
}

// NewLinkList — список связанных узлов и предупреждения окна связей в ответе; nil — выбор не нужен.
func NewLinkList(list *models.LinkList) *LinkList {
	if list == nil {
		return nil
	}

	return &LinkList{
		Version: list.Version(), Links: LinkRows(list.Links),
		Endpoints: LinkNotes(list.Endpoints), Manual: LinkNotes(list.Manual),
		External: LinkNotes(list.External),
	}
}

// LinkRows — строки окна связей.
func LinkRows(links []models.Link) []Link {
	out := make([]Link, 0, len(links))
	for _, l := range links {
		out = append(out, *NewLink(l))
	}

	return out
}

// LinkNotes — предупреждения окна связей.
func LinkNotes(notes []models.LinkNote) []LinkNote {
	out := make([]LinkNote, 0, len(notes))
	for _, n := range notes {
		out = append(out, *NewLinkNote(n))
	}

	return out
}
