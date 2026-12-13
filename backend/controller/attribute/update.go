package attribute

import (
	"context"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/repository"
	"github.com/vologzhan/maker-gui/backend/request"
	"github.com/vologzhan/maker-gui/backend/response"
	"github.com/vologzhan/maker-gui/backend/util/typeconv"
)

type Update struct {
	rep *repository.Repository
}

// Handle сохраняет колонку; у строки PK linked в ответе — ничего не записано, нужен выбор по
// этому списку (TASK п. 3, №20).
func (c *Update) Handle(ctx context.Context, req request.AttributeUpdate) (*response.AttributeUpdate, error) {
	v := models.AttributeValues{
		NameDb:     req.NameDb,
		Type:       typeconv.ColumnType{Name: req.Type, Length: req.Length},
		Default:    req.Default,
		FkTable:    req.FkTable,
		Nullable:   req.Nullable,
		PrimaryKey: req.PrimaryKey,
		Unique:     req.Unique,
	}
	errs, links, err := c.rep.UpdateAttribute(req.Id, v, linkRequest(req))
	if err != nil {
		return nil, err
	}
	if links == nil {
		return &response.AttributeUpdate{Errors: fieldErrors(errs)}, nil
	}

	return &response.AttributeUpdate{Errors: []response.AttributeFieldError{}, Linked: linked(*links)}, nil
}

func linkRequest(req request.AttributeUpdate) repository.LinkRequest {
	out := repository.LinkRequest{Version: req.Version}
	for _, c := range req.Choices {
		out.Choices = append(out.Choices, models.LinkChoice{Id: c.Id, Action: models.LinkAction(c.Action)})
	}

	return out
}

// linked — список правки PK в ответе: строки, итоговый PK и предупреждение (№15, №24).
func linked(links repository.PkLinks) *response.AttributeLinked {
	list := links.List
	out := &response.AttributeLinked{
		Version: list.Version(), Links: []response.AttributeLink{}, PkName: links.Name.To, PkType: links.PkType,
		Recreated: list.Warning.Recreated, NotNull: list.Warning.NotNull,
	}
	for _, l := range list.Links {
		row := response.AttributeLink{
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
