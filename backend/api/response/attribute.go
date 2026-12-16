package response

type AttributeCreate struct {
	Errors []FieldError `json:"errors"`
}

type AttributeUpdate struct {
	Errors []FieldError     `json:"errors"`
	Linked *AttributeLinked `json:"linked"`
}

type AttributeName struct {
	Name string `json:"name"`
}

type AttributeLinked struct {
	Version   string     `json:"version"`
	Links     []Link     `json:"links"`
	PkName    string     `json:"pk_name"`
	PkType    string     `json:"pk_type"`
	Recreated int        `json:"recreated"`
	NotNull   bool       `json:"not_null"`
	External  []LinkNote `json:"external"`
}
