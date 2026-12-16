package response

import "github.com/vologzhan/maker-gui/models"

func NewEntityCreate(errs models.FieldErrors) *EntityCreate {
	return &EntityCreate{Errors: FieldErrors(errs)}
}

func NewEntityUpdate(errs models.FieldErrors, list *models.LinkList) *EntityUpdate {
	return &EntityUpdate{Errors: FieldErrors(errs), Linked: NewLinkList(list)}
}

func NewEntityDelete(list *models.LinkList) *EntityDelete {
	return &EntityDelete{Linked: NewLinkList(list)}
}
