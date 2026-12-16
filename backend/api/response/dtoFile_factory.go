package response

import "github.com/vologzhan/maker-gui/models"

func NewDtoFileCreate(errs models.FieldErrors) *DtoFileCreate {
	return &DtoFileCreate{Errors: FieldErrors(errs)}
}

func NewDtoFileUpdate(errs models.FieldErrors, list *models.LinkList) *DtoFileUpdate {
	return &DtoFileUpdate{Errors: FieldErrors(errs), Linked: NewLinkList(list)}
}

func NewDtoFileDelete(list *models.LinkList) *DtoFileDelete {
	return &DtoFileDelete{Linked: NewLinkList(list)}
}
