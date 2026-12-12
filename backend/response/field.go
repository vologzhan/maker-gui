package response

type FieldCreate struct {
	Errors []FieldFieldError `json:"errors"`
}

type FieldUpdate struct {
	Errors []FieldFieldError `json:"errors"`
}

type FieldDelete struct {
}

// dto
type FieldFieldError struct {
	Name    string `json:"name"`
	Message string `json:"message"`
}
