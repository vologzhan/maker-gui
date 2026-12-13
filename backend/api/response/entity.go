package response

type EntityCreate struct {
	Errors []FieldError `json:"errors"`
}

type EntityUpdate struct {
	Errors []FieldError `json:"errors"`
	Linked *LinkList    `json:"linked"`
}

type EntityDelete struct {
	Linked *LinkList `json:"linked"`
}
