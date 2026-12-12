package response

type EntityCreate struct {
	Errors []EntityFieldError `json:"errors"`
}

type EntityUpdate struct {
	Errors []EntityFieldError `json:"errors"`
}

type EntityDelete struct {
}

// dto
type EntityFieldError struct {
	Name    string `json:"name"`
	Message string `json:"message"`
}
