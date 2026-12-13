package response

type ControllerCreate struct {
	Errors []FieldError `json:"errors"`
}

type ControllerUpdate struct {
	Errors []FieldError `json:"errors"`
	Linked *LinkList    `json:"linked"`
}

type ControllerDelete struct {
	Linked *LinkList `json:"linked"`
}
