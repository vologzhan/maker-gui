package response

import (
	"github.com/vologzhan/maker-gui/models"
	"github.com/vologzhan/maker-gui/repository"
)

func NewAttributeCreate(errs models.FieldErrors) *AttributeCreate {
	return &AttributeCreate{Errors: FieldErrors(errs)}
}

func NewAttributeUpdate(errs models.FieldErrors, links *repository.PkLinks) *AttributeUpdate {
	return &AttributeUpdate{Errors: FieldErrors(errs), Linked: NewAttributeLinked(links)}
}

func NewAttributeName(name string) *AttributeName {
	return &AttributeName{Name: name}
}

func NewAttributeLinked(links *repository.PkLinks) *AttributeLinked {
	if links == nil {
		return nil
	}
	list := links.List

	return &AttributeLinked{
		Version: list.Version(), Links: LinkRows(list.Links), PkName: links.Name.To, PkType: links.Name.Type,
		Recreated: list.Warning.Recreated, NotNull: list.Warning.NotNull,
		External: LinkNotes(list.External),
	}
}
