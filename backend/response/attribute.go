package response

type AttributeCreate struct {
	Errors []AttributeFieldError `json:"errors"`
}

type AttributeUpdate struct {
	Errors []AttributeFieldError `json:"errors"`
}

type AttributeName struct {
	Name string `json:"name"`
}

type AttributeDelete struct {
}

// dto
type AttributeFieldError struct {
	Name    string `json:"name"`
	Message string `json:"message"`
}
