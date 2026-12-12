package entity

import (
	"context"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
)

type Delete struct {
	rep *repository.Repository
}

// Handle удаляет таблицу со связанными сущностями по выбору (TASK п. 4, №20): linked в ответе —
// ничего не записано, нужен выбор по этому списку. Черновик таблицы — тем же путём (№18).
func (c *Delete) Handle(ctx context.Context, req request.EntityDelete) (*response.EntityDelete, error) {
	list, err := c.rep.DeleteTable(req.Id, linkRequest(req.Preview, req.Version, req.Choices))
	if err != nil || list == nil {
		return &response.EntityDelete{}, err
	}

	return &response.EntityDelete{Linked: linked(*list)}, nil
}

func linkRequest(preview bool, version string, choices []request.EntityLinkChoice) repository.LinkRequest {
	out := repository.LinkRequest{Preview: preview, Version: version}
	for _, c := range choices {
		out.Choices = append(out.Choices, models.LinkChoice{Id: c.Id, Action: models.LinkAction(c.Action)})
	}

	return out
}

// linked — список связанных сущностей в ответе.
func linked(list models.LinkList) *response.EntityLinked {
	out := &response.EntityLinked{Version: list.Version(), Links: []response.EntityLink{}}
	for _, l := range list.Links {
		row := response.EntityLink{
			Id: l.Id, Text: l.Text, NewName: l.NewName, M2m: l.M2m, Draft: l.Draft, Kind: string(l.Kind),
			Default: string(l.Default), Causes: l.Causes, Actions: []string{},
		}
		for _, a := range l.Actions {
			row.Actions = append(row.Actions, string(a))
		}
		if l.Owner != uuid.Nil {
			owner := l.Owner
			row.Owner = &owner
		}
		out.Links = append(out.Links, row)
	}

	return out
}
