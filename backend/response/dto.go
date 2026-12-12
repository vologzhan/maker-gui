package response

type DtoCreate struct {
	Errors []DtoFieldError `json:"errors"`
}

type DtoUpdate struct {
	Errors []DtoFieldError `json:"errors"`
}

type DtoDelete struct {
}

// dto
type DtoFieldError struct {
	Name    string `json:"name"`
	Message string `json:"message"`
}
