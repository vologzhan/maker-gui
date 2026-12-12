package dto

import (
	"context"

	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Delete struct {
	rep *repository.Repository
}

// Handle удаляет DTO-тип со связанными полями по выбору (TASK п. 4, №7, №20): linked в ответе —
// ничего не записано, нужен выбор по этому списку.
func (c *Delete) Handle(ctx context.Context, req request.DtoDelete) (*response.DtoDelete, error) {
	list, err := c.rep.DeleteDtoType(req.Id, linkRequest(req.Preview, req.Version, req.Choices))
	if err != nil || list == nil {
		return &response.DtoDelete{}, err
	}

	return &response.DtoDelete{Linked: linked(*list)}, nil
}

func linkRequest(preview bool, version string, choices []request.DtoLinkChoice) repository.LinkRequest {
	out := repository.LinkRequest{Preview: preview, Version: version}
	for _, c := range choices {
		out.Choices = append(out.Choices, models.LinkChoice{Id: c.Id, Action: models.LinkAction(c.Action)})
	}

	return out
}

// linked — список связанных полей в ответе.
func linked(list models.LinkList) *response.DtoLinked {
	out := &response.DtoLinked{Version: list.Version(), Links: []response.DtoLink{}}
	for _, l := range list.Links {
		row := response.DtoLink{
			Id: l.Id, Text: l.Text, Draft: l.Draft, Kind: string(l.Kind),
			Default: string(l.Default), Causes: l.Causes, Actions: []string{},
		}
		for _, a := range l.Actions {
			row.Actions = append(row.Actions, string(a))
		}
		out.Links = append(out.Links, row)
	}

	return out
}
