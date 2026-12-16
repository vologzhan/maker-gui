package response

import "github.com/vologzhan/maker-gui/models"

func NewDtoCreate(errs models.FieldErrors) *DtoCreate {
	return &DtoCreate{Errors: FieldErrors(errs)}
}

func NewDtoUpdate(errs models.FieldErrors, list *models.LinkList) *DtoUpdate {
	return &DtoUpdate{Errors: FieldErrors(errs), Linked: NewLinkList(list)}
}

func NewDtoDelete(list *models.LinkList) *DtoDelete {
	return &DtoDelete{Linked: NewLinkList(list)}
}

func NewDtoName(name string) *DtoName {
	return &DtoName{Name: name}
}
