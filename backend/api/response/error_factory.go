package response

import "github.com/vologzhan/maker-gui/models"

func NewFieldError(e models.FieldError) *FieldError {
	return &FieldError{Name: e.Name, Message: e.Message, Confirm: e.Confirm}
}

// FieldErrors — ошибки полей в ответе; без ошибок — пустой список, а не nil.
func FieldErrors(errs models.FieldErrors) []FieldError {
	out := make([]FieldError, 0, len(errs))
	for _, e := range errs {
		out = append(out, *NewFieldError(e))
	}

	return out
}
