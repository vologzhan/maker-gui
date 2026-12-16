package response

type FieldError struct {
	Name    string `json:"name"`
	Message string `json:"message"`
	Confirm bool   `json:"confirm"`
}
