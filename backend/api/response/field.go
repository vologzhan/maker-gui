package response

type FieldCreate struct {
	Errors []FieldError `json:"errors"`
}

type FieldUpdate struct {
	Errors []FieldError `json:"errors"`
}
