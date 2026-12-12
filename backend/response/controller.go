package response

type ControllerCreate struct {
	Errors []ControllerFieldError `json:"errors"`
}

type ControllerUpdate struct {
	Errors []ControllerFieldError `json:"errors"`
}

type ControllerDelete struct {
}

// dto
type ControllerFieldError struct {
	Name    string `json:"name"`
	Message string `json:"message"`
}
