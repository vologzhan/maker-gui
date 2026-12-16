package response

type ClientCreate struct {
	Errors []FieldError `json:"errors"`
}

type ClientUpdate struct {
	Errors []FieldError `json:"errors"`
	Linked *LinkList    `json:"linked"`
}

type ClientSelection struct {
	Errors []FieldError `json:"errors"`
}

type ClientRefresh struct {
	Errors []FieldError `json:"errors"`
}
