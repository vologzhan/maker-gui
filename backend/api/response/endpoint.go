package response

type EndpointCreate struct {
	Errors []FieldError `json:"errors"`
}

type EndpointUpdate struct {
	Errors []FieldError `json:"errors"`
	Linked *LinkList    `json:"linked"`
}
