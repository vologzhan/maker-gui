package response

type DtoFileCreate struct {
	Errors []FieldError `json:"errors"`
}

type DtoFileUpdate struct {
	Errors []FieldError `json:"errors"`
	Linked *LinkList    `json:"linked"`
}

type DtoFileDelete struct {
	Linked *LinkList `json:"linked"`
}
