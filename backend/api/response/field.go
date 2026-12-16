package response

type FieldCreate struct {
	Errors []FieldError `json:"errors"`
}

type FieldUpdate struct {
	Errors []FieldError `json:"errors"`
	Linked *LinkList    `json:"linked"`
}

type FieldDelete struct {
	Linked *LinkList `json:"linked"`
}
