package response

import "github.com/vologzhan/maker-gui/models"

func NewEndpointCreate(errs models.FieldErrors) *EndpointCreate {
	return &EndpointCreate{Errors: FieldErrors(errs)}
}

func NewEndpointUpdate(errs models.FieldErrors, list *models.LinkList) *EndpointUpdate {
	return &EndpointUpdate{Errors: FieldErrors(errs), Linked: NewLinkList(list)}
}

func NewEndpointDelete(list *models.LinkList) *EndpointDelete {
	return &EndpointDelete{Linked: NewLinkList(list)}
}
