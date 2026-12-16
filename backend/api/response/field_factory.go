package response

import "github.com/vologzhan/maker-gui/models"

func NewFieldCreate(errs models.FieldErrors) *FieldCreate {
	return &FieldCreate{Errors: FieldErrors(errs)}
}

func NewFieldUpdate(errs models.FieldErrors, list *models.LinkList) *FieldUpdate {
	return &FieldUpdate{Errors: FieldErrors(errs), Linked: NewLinkList(list)}
}

func NewFieldDelete(list *models.LinkList) *FieldDelete {
	return &FieldDelete{Linked: NewLinkList(list)}
}
