package response

import "github.com/vologzhan/maker-gui/models"

func NewClientCreate(errs models.FieldErrors) *ClientCreate {
	return &ClientCreate{Errors: FieldErrors(errs)}
}

func NewClientUpdate(errs models.FieldErrors, list *models.LinkList) *ClientUpdate {
	return &ClientUpdate{Errors: FieldErrors(errs), Linked: NewLinkList(list)}
}

func NewClientSelection() *ClientSelection {
	return &ClientSelection{Errors: FieldErrors(nil)}
}

func NewClientRefresh() *ClientRefresh {
	return &ClientRefresh{Errors: FieldErrors(nil)}
}
