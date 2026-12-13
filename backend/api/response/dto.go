package response

type DtoCreate struct {
	Errors []FieldError `json:"errors"`
}

type DtoUpdate struct {
	Errors []FieldError `json:"errors"`
	Linked *LinkList    `json:"linked"`
}

type DtoDelete struct {
	Linked *LinkList `json:"linked"`
}

type DtoName struct {
	Name string `json:"name"`
}
