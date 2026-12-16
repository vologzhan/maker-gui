package response

type EndpointCreate struct {
	Errors []FieldError `json:"errors"`
}

type EndpointUpdate struct {
	Errors []FieldError `json:"errors"`
	Linked *LinkList    `json:"linked"`
}

type EndpointDelete struct {
	Linked *LinkList `json:"linked"`
}
