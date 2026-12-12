package response

type EndpointCreate struct {
	Errors []EndpointFieldError `json:"errors"`
}

type EndpointUpdate struct {
	Errors []EndpointFieldError `json:"errors"`
}

type EndpointDelete struct {
}

// dto
type EndpointFieldError struct {
	Name    string `json:"name"`
	Message string `json:"message"`
}
