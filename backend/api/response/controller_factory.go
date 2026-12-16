package response

import "github.com/vologzhan/maker-gui/models"

func NewControllerCreate(errs models.FieldErrors) *ControllerCreate {
	return &ControllerCreate{Errors: FieldErrors(errs)}
}

func NewControllerUpdate(errs models.FieldErrors, list *models.LinkList) *ControllerUpdate {
	return &ControllerUpdate{Errors: FieldErrors(errs), Linked: NewLinkList(list)}
}

func NewControllerDelete(list *models.LinkList) *ControllerDelete {
	return &ControllerDelete{Linked: NewLinkList(list)}
}
