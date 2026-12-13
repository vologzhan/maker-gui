package response

import "github.com/vologzhan/maker-gui/models"

func NewFieldError() *FieldError {
	return &FieldError{}
}

// FieldErrors — ошибки полей в ответе; без ошибок — пустой список, а не nil.
func FieldErrors(errs models.FieldErrors) []FieldError {
	out := make([]FieldError, 0, len(errs))
	for _, e := range errs {
		out = append(out, FieldError{Name: e.Name, Message: e.Message})
	}

	return out
}
